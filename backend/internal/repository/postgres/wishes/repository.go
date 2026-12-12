package repository_wishes

import (
	"context"
	"errors"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/repository"
	"Wishlist/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
)

type Repository struct{ txManager repository.TxManager }

func NewRepository(tx repository.TxManager) *Repository { return &Repository{tx} }

func (r *Repository) Create(ctx context.Context, owner, list core_domain.ID, f core_domain.WishFields) (core_domain.ID, core_domain.BookingVisibilityMode, error) {
	const q = `WITH parent AS (
 SELECT id,booking_visibility_mode FROM wishlists WHERE id=$1::text::uuid AND user_id=$2::text::uuid FOR SHARE
 ), created AS (
 INSERT INTO wishes(wishlist_id,title,description,image,product_link,amount_minor,currency)
 SELECT id,$3,$4,$5,$6,$7,$8 FROM parent RETURNING id
 ) SELECT created.id::text,parent.booking_visibility_mode FROM created,parent`
	amount, currency := priceColumns(f.Price)
	var id, mode string
	err := r.txManager.GetExecutor(ctx).QueryRow(ctx, q, string(list), string(owner), f.Title, f.Description, f.Image, f.ProductLink, amount, currency).Scan(&id, &mode)
	if errors.Is(err, pgx.ErrNoRows) {
		err = core_domain.ErrWishlistNotFound
	}
	return core_domain.ID(id), core_domain.BookingVisibilityMode(mode), err
}

const fields = `w.id::text,w.wishlist_id::text,w.title,w.description,w.image,w.product_link,w.amount_minor,w.currency`

func (r *Repository) Lock(ctx context.Context, id, actor core_domain.ID, token *core_domain.ID) (core_domain.Wish, core_domain.ID, core_domain.BookingVisibilityMode, error) {
	const q = "SELECT " + fields + `,l.user_id::text,l.booking_visibility_mode
 FROM wishes w JOIN wishlists l ON l.id=w.wishlist_id WHERE w.id=$1::text::uuid AND
 (l.user_id=$2::text::uuid OR l.share_token=$3::text::uuid OR EXISTS(
 SELECT 1 FROM friendships f WHERE f.status='accepted' AND
 ((f.user_id=l.user_id AND f.friend_id=$2::text::uuid) OR (f.friend_id=l.user_id AND f.user_id=$2::text::uuid))))
 FOR UPDATE OF w FOR SHARE OF l`
	var row wishRow
	var owner, mode string
	err := r.txManager.GetExecutor(ctx).QueryRow(ctx, q, string(id), string(actor), token).Scan(&row.id, &row.list, &row.title, &row.description, &row.image, &row.link, &row.amount, &row.currency, &owner, &mode)
	if errors.Is(err, pgx.ErrNoRows) {
		err = core_domain.ErrWishNotFound
	}
	return row.domain(), core_domain.ID(owner), core_domain.BookingVisibilityMode(mode), err
}

func (r *Repository) Update(ctx context.Context, w core_domain.Wish) error {
	amount, currency := priceColumns(w.Price)
	_, err := r.txManager.GetExecutor(ctx).Exec(ctx, `UPDATE wishes SET title=$2,description=$3,image=$4,product_link=$5,amount_minor=$6,currency=$7 WHERE id=$1::text::uuid`, string(w.ID), w.Title, w.Description, w.Image, w.ProductLink, amount, currency)
	return err
}

func (r *Repository) Delete(ctx context.Context, id core_domain.ID) error {
	_, err := r.txManager.GetExecutor(ctx).Exec(ctx, "DELETE FROM wishes WHERE id=$1::text::uuid", string(id))
	return repository_postgres.MapWishDeletionError(err)
}

func (r *Repository) ListViews(ctx context.Context, list core_domain.Wishlist, viewer *core_domain.ID) ([]core_domain.WishView, error) {
	const q = "SELECT " + fields + `,i.id::text,i.title,i.position,i.booked_by::text
 FROM wishes w JOIN wish_items i ON i.wish_id=w.id WHERE w.wishlist_id=$1::text::uuid ORDER BY w.id,i.position`
	rows, err := r.txManager.GetExecutor(ctx).Query(ctx, q, string(list.ID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	views := make([]core_domain.WishView, 0)
	var current core_domain.Wish
	var items []core_domain.WishItem
	for rows.Next() {
		var row wishRow
		var item struct {
			id, title string
			position  int
			booker    *core_domain.ID
		}
		if err := rows.Scan(&row.id, &row.list, &row.title, &row.description, &row.image, &row.link, &row.amount, &row.currency, &item.id, &item.title, &item.position, &item.booker); err != nil {
			return nil, err
		}
		if core_domain.ID(row.id) != current.ID {
			if current.ID != "" {
				views = append(views, core_domain.NewWishView(current, items, list.UserID, list.BookingVisibilityMode, viewer))
			}
			current = row.domain()
			items = nil
		}
		items = append(items, core_domain.WishItem{ID: core_domain.ID(item.id), Title: item.title, Position: item.position, BookedBy: item.booker})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if current.ID != "" {
		views = append(views, core_domain.NewWishView(current, items, list.UserID, list.BookingVisibilityMode, viewer))
	}
	return views, nil
}
