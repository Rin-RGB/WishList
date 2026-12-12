package repository_ads

import (
	"context"
	"errors"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/repository"

	"github.com/jackc/pgx/v5"
)

type Repository struct{ tx repository.TxManager }

func NewRepository(tx repository.TxManager) *Repository { return &Repository{tx} }

type productRow struct {
	id, title, description, link string
	image                        *string
	amount                       *int64
	currency                     *string
	categoryIDs, categoryTitles  []string
}

func (r *Repository) Products(ctx context.Context, category, product *core_domain.ID) ([]core_domain.AdProduct, error) {
	rows, err := r.tx.GetExecutor(ctx).Query(ctx, `SELECT p.id::text,p.title,p.description,p.referral_link,p.image,p.amount_minor,p.currency,
 array_agg(c.id::text ORDER BY c.title),array_agg(c.title ORDER BY c.title)
 FROM ad_products p JOIN ad_product_categories pc ON pc.product_id=p.id JOIN ad_categories c ON c.id=pc.category_id
 WHERE ($1::text::uuid IS NULL OR EXISTS (SELECT 1 FROM ad_product_categories f WHERE f.product_id=p.id AND f.category_id=$1::text::uuid))
 AND ($2::text::uuid IS NULL OR p.id=$2::text::uuid) GROUP BY p.id ORDER BY p.title,p.id`, category, product)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products := []core_domain.AdProduct{}
	for rows.Next() {
		var row productRow
		if err := rows.Scan(&row.id, &row.title, &row.description, &row.link, &row.image, &row.amount, &row.currency, &row.categoryIDs, &row.categoryTitles); err != nil {
			return nil, err
		}
		p := core_domain.AdProduct{ID: core_domain.ID(row.id), WishFields: core_domain.WishFields{Title: row.title, Description: row.description, Image: row.image, ProductLink: &row.link}}
		if row.amount != nil {
			p.Price = &core_domain.Money{AmountMinor: *row.amount, Currency: *row.currency}
		}
		for i, id := range row.categoryIDs {
			p.Categories = append(p.Categories, core_domain.AdCategory{ID: core_domain.ID(id), Title: row.categoryTitles[i]})
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *Repository) Categories(ctx context.Context) ([]core_domain.AdCategory, error) {
	rows, err := r.tx.GetExecutor(ctx).Query(ctx, "SELECT id::text,title FROM ad_categories ORDER BY title")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []core_domain.AdCategory{}
	for rows.Next() {
		var id, title string
		if err := rows.Scan(&id, &title); err != nil {
			return nil, err
		}
		result = append(result, core_domain.AdCategory{ID: core_domain.ID(id), Title: title})
	}
	return result, rows.Err()
}

func (r *Repository) CreateCategory(ctx context.Context, title string) (core_domain.AdCategory, error) {
	var id string
	var category core_domain.AdCategory
	err := r.tx.GetExecutor(ctx).QueryRow(ctx, `
		INSERT INTO ad_categories(title) VALUES ($1)
		ON CONFLICT (title) DO NOTHING
		RETURNING id::text, title`, title).Scan(&id, &category.Title)
	if errors.Is(err, pgx.ErrNoRows) {
		return core_domain.AdCategory{}, core_domain.ErrCategoryExists
	}
	if err != nil {
		return core_domain.AdCategory{}, err
	}
	category.ID = core_domain.ID(id)
	return category, nil
}

func (r *Repository) SaveProduct(ctx context.Context, id *core_domain.ID, f core_domain.WishFields, categories []string) (core_domain.ID, error) {
	exec := r.tx.GetExecutor(ctx)
	var amount, currency any
	if f.Price != nil {
		amount = f.Price.AmountMinor
		currency = f.Price.Currency
	}
	args := []any{f.Title, f.Description, f.Image, f.ProductLink, amount, currency}
	query := `INSERT INTO ad_products(title,description,image,referral_link,amount_minor,currency)
 VALUES ($1,$2,$3,$4,$5,$6) RETURNING id::text`
	if id != nil {
		query = `UPDATE ad_products SET title=$1,description=$2,image=$3,referral_link=$4,amount_minor=$5,currency=$6 WHERE id=$7::text::uuid RETURNING id::text`
		args = append(args, *id)
	}
	var saved string
	err := exec.QueryRow(ctx, query, args...).Scan(&saved)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", core_domain.ErrProductNotFound
	}
	if err != nil {
		return "", err
	}
	if id != nil {
		if _, err = exec.Exec(ctx, "DELETE FROM ad_product_categories WHERE product_id=$1::text::uuid", saved); err != nil {
			return "", err
		}
	}
	// Insert names in a stable order across concurrent catalog edits.
	for _, name := range categories {
		_, err = exec.Exec(ctx, `WITH category AS (
 INSERT INTO ad_categories(title) VALUES ($2) ON CONFLICT(title) DO UPDATE SET title=EXCLUDED.title RETURNING id)
 INSERT INTO ad_product_categories(product_id,category_id) SELECT $1::text::uuid,id FROM category`, saved, name)
		if err != nil {
			return "", err
		}
	}
	return core_domain.ID(saved), nil
}

func (r *Repository) DeleteProduct(ctx context.Context, id core_domain.ID) error {
	tag, err := r.tx.GetExecutor(ctx).Exec(ctx, "DELETE FROM ad_products WHERE id=$1::text::uuid", id)
	if err == nil && tag.RowsAffected() == 0 {
		return core_domain.ErrProductNotFound
	}
	return err
}
