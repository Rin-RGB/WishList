package repository_friendships

import (
	"context"
	"errors"
	"fmt"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/repository"

	"github.com/jackc/pgx/v5"
)

type Repository struct {
	txManager repository.TxManager
}

func NewRepository(txManager repository.TxManager) *Repository {
	return &Repository{txManager: txManager}
}

func (r *Repository) ListByUser(ctx context.Context, userID core_domain.ID) ([]core_domain.Friendship, error) {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()

	const query = `
		SELECT id::text, user_id::text, friend_id::text, status::text
		FROM friendships
		WHERE user_id = $1::text::uuid OR friend_id = $1::text::uuid
		ORDER BY (status = 'accepted') DESC, id
	`
	rows, err := r.txManager.GetExecutor(ctx).Query(ctx, query, string(userID))
	if err != nil {
		return nil, fmt.Errorf("list friendships: %w", err)
	}
	defer rows.Close()

	var friendships []core_domain.Friendship
	for rows.Next() {
		var row friendshipRow
		if err := rows.Scan(&row.id, &row.userID, &row.friendID, &row.status); err != nil {
			return nil, fmt.Errorf("read friendship row: %w", err)
		}
		friendships = append(friendships, core_domain.Friendship{
			ID:       core_domain.ID(row.id),
			UserID:   core_domain.ID(row.userID),
			FriendID: core_domain.ID(row.friendID),
			Status:   core_domain.FriendshipStatus(row.status),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list friendships: %w", err)
	}
	return friendships, nil
}

func (r *Repository) CreateRequest(ctx context.Context, senderID, recipientID core_domain.ID) (core_domain.Friendship, error) {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()

	// Lock both participants in a consistent order to serialize reciprocal requests.
	const lockParticipants = `
		SELECT id
		FROM users
		WHERE id IN ($1::text::uuid, $2::text::uuid)
		ORDER BY id
		FOR NO KEY UPDATE
	`
	const insertRequest = `
		INSERT INTO friendships (user_id, friend_id, status)
		SELECT $1::text::uuid, $2::text::uuid, 'applied'
		WHERE NOT EXISTS (
			SELECT 1
			FROM friendships
			WHERE (user_id = $1::text::uuid AND friend_id = $2::text::uuid)
			   OR (user_id = $2::text::uuid AND friend_id = $1::text::uuid)
		)
		ON CONFLICT DO NOTHING
		RETURNING id::text, user_id::text, friend_id::text, status::text
	`
	var row friendshipRow
	err := r.txManager.WithinTx(ctx, func(txCtx context.Context) error {
		executor := r.txManager.GetExecutor(txCtx)
		participants, err := executor.Exec(txCtx, lockParticipants, string(senderID), string(recipientID))
		if err != nil {
			return fmt.Errorf("lock friendship participants: %w", err)
		}
		if participants.RowsAffected() != 2 {
			return core_domain.ErrUserNotFound
		}

		err = executor.QueryRow(txCtx, insertRequest, string(senderID), string(recipientID)).
			Scan(&row.id, &row.userID, &row.friendID, &row.status)
		if errors.Is(err, pgx.ErrNoRows) {
			return core_domain.ErrFriendshipExists
		}
		if err != nil {
			return fmt.Errorf("insert friend request: %w", err)
		}
		_, err = executor.Exec(txCtx, `INSERT INTO notifications(user_id,kind,friendship_id)
          SELECT id,'friend_request',$2::text::uuid FROM users WHERE id=$1::text::uuid AND notifications_enabled`, string(recipientID), row.id)
		return err
	})
	if err != nil {
		return core_domain.Friendship{}, err
	}
	return core_domain.Friendship{
		ID:       core_domain.ID(row.id),
		UserID:   core_domain.ID(row.userID),
		FriendID: core_domain.ID(row.friendID),
		Status:   core_domain.FriendshipStatus(row.status),
	}, nil
}

func (r *Repository) AcceptRequest(ctx context.Context, friendshipID, userID core_domain.ID) (core_domain.Friendship, error) {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()

	const updatePending = `
		UPDATE friendships
		SET status = 'accepted'
		WHERE id = $1::text::uuid AND friend_id = $2::text::uuid AND status = 'applied'
		RETURNING id::text, user_id::text, friend_id::text, status::text
	`
	const selectExisting = `
		SELECT id::text, user_id::text, friend_id::text, status::text
		FROM friendships
		WHERE id = $1::text::uuid
		  AND (user_id = $2::text::uuid OR (friend_id = $2::text::uuid AND status = 'accepted'))
	`
	executor := r.txManager.GetExecutor(ctx)
	var row friendshipRow
	err := executor.QueryRow(ctx, updatePending, string(friendshipID), string(userID)).
		Scan(&row.id, &row.userID, &row.friendID, &row.status)
	if errors.Is(err, pgx.ErrNoRows) {
		err = executor.QueryRow(ctx, selectExisting, string(friendshipID), string(userID)).
			Scan(&row.id, &row.userID, &row.friendID, &row.status)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return core_domain.Friendship{}, core_domain.ErrFriendshipNotFound
	}
	if err != nil {
		return core_domain.Friendship{}, fmt.Errorf("accept friend request: %w", err)
	}
	if core_domain.ID(row.friendID) != userID {
		return core_domain.Friendship{}, core_domain.ErrFriendRequestAcceptForbidden
	}
	return core_domain.Friendship{
		ID:       core_domain.ID(row.id),
		UserID:   core_domain.ID(row.userID),
		FriendID: core_domain.ID(row.friendID),
		Status:   core_domain.FriendshipStatus(row.status),
	}, nil
}

func (r *Repository) DeleteForUser(ctx context.Context, friendshipID, userID core_domain.ID) error {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()

	const query = `
		DELETE FROM friendships
		WHERE id = $1::text::uuid AND (user_id = $2::text::uuid OR friend_id = $2::text::uuid)
	`
	result, err := r.txManager.GetExecutor(ctx).Exec(ctx, query, string(friendshipID), string(userID))
	if err != nil {
		return fmt.Errorf("delete friendship: %w", err)
	}
	if result.RowsAffected() == 0 {
		return core_domain.ErrFriendshipNotFound
	}
	return nil
}
