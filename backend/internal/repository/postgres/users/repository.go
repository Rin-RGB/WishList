package repository_users

import (
	"context"
	"errors"
	"fmt"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/repository"
	"Wishlist/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
)

type Repository struct {
	txManager        repository.TxManager
	passwordVerifier passwordVerifier
}

func NewRepository(txManager repository.TxManager, verifier passwordVerifier) *Repository {
	return &Repository{txManager: txManager, passwordVerifier: verifier}
}

func (r *Repository) CreateUser(ctx context.Context, user core_domain.User, passwordHash string) (core_domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()

	const query = `
		INSERT INTO users (email, password, nickname, birthday)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO NOTHING
		RETURNING id::text, email, nickname, birthday
	`
	var row userRow
	err := r.txManager.GetExecutor(ctx).QueryRow(
		ctx, query, user.Email, passwordHash, user.Nickname, user.Birthday,
	).Scan(&row.id, &row.email, &row.nickname, &row.birthday)
	if errors.Is(err, pgx.ErrNoRows) {
		return core_domain.User{}, core_domain.ErrEmailTaken
	}
	if err != nil {
		return core_domain.User{}, fmt.Errorf("insert user: %w", err)
	}
	return core_domain.User{
		PublicProfile: core_domain.PublicProfile{ID: core_domain.ID(row.id), Nickname: row.nickname},
		Email:         row.email,
		Birthday:      row.birthday,
	}, nil
}

func (r *Repository) GetUserByID(ctx context.Context, userID core_domain.ID) (core_domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()

	const query = `
		SELECT id::text, email, nickname, birthday
		FROM users
		WHERE id = $1::text::uuid
	`
	var row userRow
	err := r.txManager.GetExecutor(ctx).QueryRow(ctx, query, string(userID)).
		Scan(&row.id, &row.email, &row.nickname, &row.birthday)
	if errors.Is(err, pgx.ErrNoRows) {
		return core_domain.User{}, core_domain.ErrUserNotFound
	}
	if err != nil {
		return core_domain.User{}, fmt.Errorf("select user by id: %w", err)
	}
	return core_domain.User{
		PublicProfile: core_domain.PublicProfile{ID: core_domain.ID(row.id), Nickname: row.nickname},
		Email:         row.email,
		Birthday:      row.birthday,
	}, nil
}

func (r *Repository) VerifyCredentials(ctx context.Context, credentials core_domain.Credentials) (core_domain.Identity, error) {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()

	const query = `
		SELECT id::text, password, is_admin
		FROM users
		WHERE email = $1
	`
	var row userCredentialsRow
	err := r.txManager.GetExecutor(ctx).QueryRow(ctx, query, credentials.Email).
		Scan(&row.id, &row.passwordHash, &row.isAdmin)
	if errors.Is(err, pgx.ErrNoRows) {
		return core_domain.Identity{}, core_domain.ErrInvalidCredentials
	}
	if err != nil {
		return core_domain.Identity{}, fmt.Errorf("select user credentials: %w", err)
	}
	if err := r.passwordVerifier.VerifyPassword(credentials.Password, row.passwordHash); err != nil {
		return core_domain.Identity{}, core_domain.ErrInvalidCredentials
	}
	role := core_domain.RoleUser
	if row.isAdmin {
		role = core_domain.RoleAdmin
	}
	return core_domain.Identity{ID: core_domain.ID(row.id), Role: role}, nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID core_domain.ID) error {
	ctx, cancel := context.WithTimeout(ctx, r.txManager.GetTimeout())
	defer cancel()

	const query = `DELETE FROM users WHERE id = $1::text::uuid`
	result, err := r.txManager.GetExecutor(ctx).Exec(ctx, query, string(userID))
	if err != nil {
		return fmt.Errorf("delete user: %w", repository_postgres.MapWishDeletionError(err))
	}
	if result.RowsAffected() == 0 {
		return core_domain.ErrUserNotFound
	}
	return nil
}
