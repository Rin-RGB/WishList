package core_auth

import (
	"context"
	"errors"
	"time"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"

	"github.com/golang-jwt/jwt/v5"
)

const issuer = "wishlist"

type AccessTokenProvider struct {
	key []byte
	ttl time.Duration
}

func NewAccessTokenProvider(signingKey string, ttl time.Duration) (*AccessTokenProvider, error) {
	if len(signingKey) < 32 {
		return nil, errors.New("JWT_SIGNING_KEY must be at least 32 bytes")
	}
	if ttl < time.Second {
		return nil, errors.New("JWT_ACCESS_TOKEN_TTL must be at least one second")
	}
	return &AccessTokenProvider{key: []byte(signingKey), ttl: ttl}, nil
}

func (t *AccessTokenProvider) GenerateAccessToken(_ context.Context, userID core_domain.ID) (core_domain.AccessToken, error) {
	now := time.Now().UTC()
	expiresAt := jwt.NewNumericDate(now.Add(t.ttl))
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Issuer: issuer, Subject: string(userID),
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: expiresAt,
	})

	value, err := token.SignedString(t.key)
	if err != nil {
		return core_domain.AccessToken{}, err
	}
	return core_domain.AccessToken{Value: value, ExpiresAt: expiresAt.Time}, nil
}

func (t *AccessTokenProvider) VerifyAccessToken(value string) (core_domain.ID, error) {
	var claims jwt.RegisteredClaims
	token, err := jwt.ParseWithClaims(value, &claims, func(*jwt.Token) (any, error) {
		return t.key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(issuer), jwt.WithExpirationRequired())
	if err != nil || !token.Valid || claims.Subject == "" {
		return "", core_errors.ErrInvalidToken
	}
	return core_domain.ID(claims.Subject), nil
}
