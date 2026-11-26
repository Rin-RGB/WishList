package handlers_users

import (
	"fmt"
	"net/http"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"
	"Wishlist/internal/core/http/middleware"
	"Wishlist/internal/core/http/response"
	"Wishlist/internal/core/http/server"
	"Wishlist/internal/handlers/dto"

	"github.com/google/uuid"
)

type Handler struct {
	service        userService
	authMiddleware core_middleware.Middleware
}

func NewHandler(service userService, authMiddleware core_middleware.Middleware) *Handler {
	return &Handler{service: service, authMiddleware: authMiddleware}
}

func (h *Handler) Routes() []core_server.Route {
	auth := []core_middleware.Middleware{h.authMiddleware}
	return []core_server.Route{
		{Method: http.MethodGet, Path: "/me", Handler: h.GetCurrentProfile, Middlewares: auth},
		{Method: http.MethodDelete, Path: "/me", Handler: h.DeleteAccount, Middlewares: auth},
		{Method: http.MethodGet, Path: "/users/{userId}", Handler: h.GetPublicProfile, Middlewares: auth},
	}
}

func (h *Handler) GetCurrentProfile(w *core_response.Writer, r *http.Request) {
	user, ok := core_middleware.CurrentUser(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}

	w.WriteJSON(http.StatusOK, handlers_dto.ProfileFromDomain(user))
}

func (h *Handler) GetPublicProfile(w *core_response.Writer, r *http.Request) {
	userID, err := uuid.Parse(r.PathValue("userId"))
	if err != nil {
		w.WriteError(fmt.Errorf("%w: userId must be a UUID", core_errors.ErrInvalidRequest))
		return
	}

	user, err := h.service.GetUser(r.Context(), core_domain.ID(userID.String()))
	if err != nil {
		w.WriteError(err)
		return
	}
	profile := user.PublicProfile
	dtoResponse := handlers_dto.PublicProfileResponse{ID: profile.ID, Nickname: profile.Nickname}
	w.WriteJSON(http.StatusOK, dtoResponse)
}

func (h *Handler) DeleteAccount(w *core_response.Writer, r *http.Request) {
	user, ok := core_middleware.CurrentUser(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}

	if err := h.service.DeleteAccount(r.Context(), user.ID); err != nil {
		w.WriteError(err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
