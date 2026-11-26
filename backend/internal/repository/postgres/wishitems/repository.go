package repository_wishitems

import (
	"context"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/repository"
)

type Repository struct{ txManager repository.TxManager }

func NewRepository(tx repository.TxManager) *Repository { return &Repository{tx} }

func (r *Repository) List(ctx context.Context, id core_domain.ID) ([]core_domain.WishItem, error) {
	rows, err := r.txManager.GetExecutor(ctx).Query(ctx, "SELECT id::text,title,position,booked_by::text FROM wish_items WHERE wish_id=$1::text::uuid ORDER BY position", string(id))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []core_domain.WishItem
	for rows.Next() {
		var row struct {
			id, title string
			position  int
			booker    *core_domain.ID
		}
		if err := rows.Scan(&row.id, &row.title, &row.position, &row.booker); err != nil {
			return nil, err
		}
		items = append(items, core_domain.WishItem{ID: core_domain.ID(row.id), WishID: id, Title: row.title, Position: row.position, BookedBy: row.booker})
	}
	return items, rows.Err()
}

func (r *Repository) Replace(ctx context.Context, wish core_domain.ID, drafts []core_domain.WishItemDraft) ([]core_domain.WishItem, error) {
	executor := r.txManager.GetExecutor(ctx)
	_, err := executor.Exec(ctx, "DELETE FROM wish_items WHERE wish_id=$1::text::uuid", string(wish))
	if err != nil {
		return nil, err
	}
	items := make([]core_domain.WishItem, 0, len(drafts))
	for _, draft := range drafts {
		var id string
		err := executor.QueryRow(ctx, `INSERT INTO wish_items(id,wish_id,title,position) VALUES(COALESCE($1::text::uuid,gen_random_uuid()),$2::text::uuid,$3,$4) RETURNING id::text`, draft.ID, string(wish), draft.Title, draft.Position).Scan(&id)
		if err != nil {
			return nil, err
		}
		items = append(items, core_domain.WishItem{ID: core_domain.ID(id), WishID: wish, Title: draft.Title, Position: draft.Position})
	}
	return items, nil
}

func (r *Repository) SetBooking(ctx context.Context, wish core_domain.ID, ids []string, booker *core_domain.ID) error {
	_, err := r.txManager.GetExecutor(ctx).Exec(ctx, `UPDATE wish_items SET booked_by=$3::text::uuid WHERE wish_id=$1::text::uuid AND id=ANY($2::text[]::uuid[])`, string(wish), ids, booker)
	return err
}
