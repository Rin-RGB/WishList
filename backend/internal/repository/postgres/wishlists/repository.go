package repository_wishlists

import (
	"context"
	"errors"
	"fmt"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/repository"
	"Wishlist/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
)

type Repository struct{ txManager repository.TxManager }

func NewRepository(txManager repository.TxManager) *Repository {
	return &Repository{txManager: txManager}
}

func (r *Repository) Create(ctx context.Context, ownerID core_domain.ID, draft core_domain.WishlistDraft) (core_domain.Wishlist, error) {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()
	const query = `
		INSERT INTO wishlists (user_id,title,description,booking_visibility_mode)
		VALUES ($1::text::uuid,$2,$3,$4)
		RETURNING id::text, user_id::text, title, description, share_token::text, booking_visibility_mode
	`
	var row wishlistRow
	err := r.txManager.GetExecutor(ctx).QueryRow(ctx, query, string(ownerID), draft.Title, draft.Description, string(draft.BookingVisibilityMode)).Scan(&row.id, &row.userID, &row.title, &row.description, &row.shareToken, &row.visibility)

	if err != nil {
		return core_domain.Wishlist{}, fmt.Errorf("create wishlist: %w", err)
	}
	return core_domain.Wishlist{
		ID: core_domain.ID(row.id), UserID: core_domain.ID(row.userID),
		Title: row.title, Description: row.description,
		ShareToken: core_domain.ID(row.shareToken), BookingVisibilityMode: core_domain.BookingVisibilityMode(row.visibility),
	}, nil
}

func (r *Repository) Update(ctx context.Context, ownerID, wishlistID core_domain.ID, patch core_domain.WishlistPatch) (core_domain.Wishlist, error) {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()
	const query = `
		UPDATE wishlists SET title=COALESCE($3,title), description=COALESCE($4,description),
		booking_visibility_mode=COALESCE($5,booking_visibility_mode)
		WHERE user_id=$1::text::uuid AND id=$2::text::uuid
		RETURNING id::text, user_id::text, title, description, share_token::text, booking_visibility_mode
	`
	var row wishlistRow
	err := r.txManager.GetExecutor(ctx).QueryRow(ctx, query, string(ownerID), string(wishlistID), patch.Title, patch.Description, patch.BookingVisibilityMode).Scan(&row.id, &row.userID, &row.title, &row.description, &row.shareToken, &row.visibility)
	if errors.Is(err, pgx.ErrNoRows) {
		return core_domain.Wishlist{}, core_domain.ErrWishlistNotFound
	}
	if err != nil {
		return core_domain.Wishlist{}, fmt.Errorf("update wishlist: %w", err)
	}
	return core_domain.Wishlist{
		ID: core_domain.ID(row.id), UserID: core_domain.ID(row.userID),
		Title: row.title, Description: row.description,
		ShareToken: core_domain.ID(row.shareToken), BookingVisibilityMode: core_domain.BookingVisibilityMode(row.visibility),
	}, nil
}

func (r *Repository) Delete(ctx context.Context, ownerID, wishlistID core_domain.ID) error {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()
	const query = `DELETE FROM wishlists WHERE user_id=$1::text::uuid AND id=$2::text::uuid`
	result, err := r.txManager.GetExecutor(ctx).Exec(ctx, query, string(ownerID), string(wishlistID))
	if err != nil {
		return fmt.Errorf("delete wishlist: %w", repository_postgres.MapWishDeletionError(err))
	}
	if result.RowsAffected() == 0 {
		return core_domain.ErrWishlistNotFound
	}
	return nil
}

// $1 is the viewer. Only the owner receives the token for sharing a list.
const selectWishlist = `
 SELECT w.id::text, w.user_id::text, w.title, w.description,
        CASE WHEN w.user_id = $1::text::uuid THEN w.share_token::text ELSE '' END,
        w.booking_visibility_mode
 FROM wishlists w
`
const ownerOrFriend = `
 w.user_id = $1::text::uuid OR EXISTS (
   SELECT 1 FROM friendships f
   WHERE f.status = 'accepted'
     AND ((f.user_id = w.user_id AND f.friend_id = $1::text::uuid)
       OR (f.friend_id = w.user_id AND f.user_id = $1::text::uuid))
 )
`

func (r *Repository) ListWishlists(ctx context.Context, viewerID, ownerID core_domain.ID) ([]core_domain.Wishlist, error) {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()
	const query = selectWishlist + " WHERE w.user_id = $2::text::uuid AND (" + ownerOrFriend + ") ORDER BY w.title, w.id"
	rows, err := r.txManager.GetExecutor(ctx).Query(ctx, query, string(viewerID), string(ownerID))
	if err != nil {
		return nil, fmt.Errorf("list wishlists: %w", err)
	}
	defer rows.Close()
	var lists []core_domain.Wishlist
	for rows.Next() {
		var row wishlistRow
		if err := rows.Scan(&row.id, &row.userID, &row.title, &row.description, &row.shareToken, &row.visibility); err != nil {
			return nil, fmt.Errorf("read wishlist: %w", err)
		}
		lists = append(lists, core_domain.Wishlist{ID: core_domain.ID(row.id), UserID: core_domain.ID(row.userID),
			Title: row.title, Description: row.description, ShareToken: core_domain.ID(row.shareToken), BookingVisibilityMode: core_domain.BookingVisibilityMode(row.visibility)})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list wishlists: %w", err)
	}
	return lists, nil
}

func (r *Repository) GetWishlist(ctx context.Context, wishlistID core_domain.ID, access core_domain.WishlistAccess) (core_domain.Wishlist, error) {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()
	const query = selectWishlist + " WHERE w.id = $2::text::uuid AND (" + ownerOrFriend + " OR w.share_token = $3::text::uuid) FOR SHARE OF w"
	var row wishlistRow
	err := r.txManager.GetExecutor(ctx).QueryRow(ctx, query, access.ViewerID, string(wishlistID), access.ShareToken).
		Scan(&row.id, &row.userID, &row.title, &row.description, &row.shareToken, &row.visibility)
	if errors.Is(err, pgx.ErrNoRows) {
		return core_domain.Wishlist{}, core_domain.ErrWishlistNotFound
	}
	if err != nil {
		return core_domain.Wishlist{}, fmt.Errorf("get wishlist: %w", err)
	}
	return core_domain.Wishlist{ID: core_domain.ID(row.id), UserID: core_domain.ID(row.userID),
		Title: row.title, Description: row.description, ShareToken: core_domain.ID(row.shareToken), BookingVisibilityMode: core_domain.BookingVisibilityMode(row.visibility)}, nil
}
