package core_middleware

import (
	"Wishlist/internal/core/domain"
)

type accessTokenVerifier interface {
	VerifyAccessToken(value string) (core_domain.Identity, error)
}
