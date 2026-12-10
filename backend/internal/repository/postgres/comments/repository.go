package repository_comments

import (
	"context"
	"errors"
	"time"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/repository"

	"github.com/jackc/pgx/v5"
)

type Repository struct{ tx repository.TxManager }

func NewRepository(tx repository.TxManager) *Repository { return &Repository{tx} }

func (r *Repository) WishlistID(ctx context.Context, wish core_domain.ID) (core_domain.ID, error) {
	var list string
	err := r.tx.GetExecutor(ctx).QueryRow(ctx, "SELECT wishlist_id::text FROM wishes WHERE id=$1::text::uuid FOR SHARE", wish).Scan(&list)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", core_domain.ErrWishNotFound
	}
	return core_domain.ID(list), err
}

type commentRow struct {
	id, text string
	owner    bool
	created  time.Time
}

func (r *Repository) List(ctx context.Context, wish, owner core_domain.ID) ([]core_domain.Comment, error) {
	rows, err := r.tx.GetExecutor(ctx).Query(ctx, `SELECT id::text,text,user_id=$2::text::uuid,created_at FROM comments WHERE wish_id=$1::text::uuid ORDER BY created_at,id`, wish, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []core_domain.Comment{}
	for rows.Next() {
		var row commentRow
		if err := rows.Scan(&row.id, &row.text, &row.owner, &row.created); err != nil {
			return nil, err
		}
		out = append(out, core_domain.Comment{ID: core_domain.ID(row.id), Text: row.text, IsOwner: row.owner, CreatedAt: row.created})
	}
	return out, rows.Err()
}

func (r *Repository) Create(ctx context.Context, wish, actor, owner core_domain.ID, text string) (core_domain.Comment, error) {
	exec := r.tx.GetExecutor(ctx)
	var row commentRow
	err := exec.QueryRow(ctx, `INSERT INTO comments(wish_id,user_id,text) VALUES($1::text::uuid,$2::text::uuid,$3) RETURNING id::text,created_at`, wish, actor, text).Scan(&row.id, &row.created)
	if err != nil {
		return core_domain.Comment{}, err
	}
	_, err = exec.Exec(ctx, `INSERT INTO notifications(user_id,kind,comment_id)
 SELECT u.id,'comment',$4::text::uuid FROM users u WHERE u.notifications_enabled AND u.id<>$2::text::uuid AND
 (u.id=$3::text::uuid OR ($2::text::uuid=$3::text::uuid AND EXISTS (
 SELECT 1 FROM comments c WHERE c.wish_id=$1::text::uuid AND c.user_id=u.id)))`, wish, actor, owner, row.id)
	return core_domain.Comment{ID: core_domain.ID(row.id), Text: text, IsOwner: actor == owner, CreatedAt: row.created}, err
}
