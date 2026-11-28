package core_middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"
	"Wishlist/internal/core/http/handler"
	"Wishlist/internal/core/http/response"
)

func Auth(verifier accessTokenVerifier, users userGetter) Middleware {
	return func(next http.Handler) http.Handler {
		return core_handler.HandlerFunc(func(w *core_response.Writer, r *http.Request) {
			header := strings.Fields(r.Header.Get("Authorization"))
			if len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
				w.WriteError(core_errors.ErrNotAuthorized)
				return
			}

			userID, err := verifier.VerifyAccessToken(header[1])
			if err != nil {
				w.WriteError(err)
				return
			}

			user, err := users.GetUser(r.Context(), userID)
			if errors.Is(err, core_domain.ErrUserNotFound) {
				w.WriteError(core_errors.ErrNotAuthorized)
				return
			}
			if err != nil {
				w.WriteError(err)
				return
			}

			ctx := context.WithValue(r.Context(), currentUserKey{}, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuth verifies supplied credentials and lets anonymous requests through.
func OptionalAuth(auth Middleware) Middleware {
	return func(next http.Handler) http.Handler {
		authenticated := auth(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, present := r.Header["Authorization"]; present {
				authenticated.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
