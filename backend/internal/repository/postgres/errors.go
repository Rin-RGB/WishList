package repository_postgres

import (
	"errors"

	"Wishlist/internal/core/domain"
	"github.com/jackc/pgx/v5/pgconn"
)

// MapWishDeletionError also handles a wish deleted by a foreign-key cascade.
func MapWishDeletionError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23514" && pgErr.ConstraintName == "wish_has_active_booking" {
		return core_domain.ErrWishBooked
	}
	return err
}
