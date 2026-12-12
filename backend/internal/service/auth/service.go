package service_auth

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"Wishlist/internal/core/domain"
)

type Service struct {
	users  userRepository
	hasher passwordHasher
	tokens accessTokenGenerator
}

func NewService(users userRepository, hasher passwordHasher, tokens accessTokenGenerator) *Service {
	return &Service{users: users, hasher: hasher, tokens: tokens}
}

func (s *Service) Register(ctx context.Context, registration core_domain.Registration) (core_domain.User, error) {
	email := normalizeEmail(registration.Email)
	address, err := mail.ParseAddress(email)
	if err != nil || len(email) > 254 || address.Address != email {
		return core_domain.User{}, fmt.Errorf("%w: invalid email address", core_domain.ErrInvalidRegistration)
	}

	nickname := strings.TrimSpace(registration.Nickname)
	if nickname == "" || utf8.RuneCountInString(nickname) > 64 {
		return core_domain.User{}, fmt.Errorf("%w: nickname must contain 1 to 64 characters", core_domain.ErrInvalidRegistration)
	}
	if len(registration.Password) < 8 || len(registration.Password) > 72 {
		return core_domain.User{}, fmt.Errorf("%w: password must contain 8 to 72 bytes", core_domain.ErrInvalidRegistration)
	}
	if registration.Birthday != nil && registration.Birthday.After(time.Now()) {
		return core_domain.User{}, fmt.Errorf("%w: birthday cannot be in the future", core_domain.ErrInvalidRegistration)
	}

	hash, err := s.hasher.HashPassword(registration.Password)
	if err != nil {
		return core_domain.User{}, fmt.Errorf("hash password: %w", err)
	}
	return s.users.CreateUser(ctx, core_domain.User{
		PublicProfile: core_domain.PublicProfile{Nickname: nickname},
		Email:         email,
		Birthday:      registration.Birthday,
	}, hash)
}

func (s *Service) Login(ctx context.Context, credentials core_domain.Credentials) (core_domain.AccessToken, error) {
	credentials.Email = normalizeEmail(credentials.Email)
	if credentials.Email == "" || len(credentials.Email) > 254 || credentials.Password == "" || len(credentials.Password) > 72 {
		return core_domain.AccessToken{}, core_domain.ErrInvalidCredentials
	}
	identity, err := s.users.VerifyCredentials(ctx, credentials)
	if err != nil {
		return core_domain.AccessToken{}, err
	}
	return s.tokens.GenerateAccessToken(ctx, identity)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
