package handlers_users

import (
	"errors"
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

// @Summary Получить свой профиль
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} handlers_dto.CurrentProfileResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /me [get]
func (h *Handler) GetCurrentProfile(w *core_response.Writer, r *http.Request) {
	identity, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}

	user, err := h.service.GetUser(r.Context(), identity.ID)
	if errors.Is(err, core_domain.ErrUserNotFound) {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(http.StatusOK, handlers_dto.CurrentProfileResponse{
		ProfileResponse: handlers_dto.ProfileFromDomain(user),
		Role:            identity.Role,
	})
}

// @Summary Получить публичный профиль
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param userId path string true "UUID" format(uuid)
// @Success 200 {object} handlers_dto.PublicProfileResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /users/{userId} [get]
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

// @Summary Удалить свой аккаунт
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 204 "Без тела ответа"
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 409 {object} core_response.ErrorResponse "Есть активная бронь в удаляемом вишлисте"
// @Failure 500 {object} core_response.ErrorResponse
// @Router /me [delete]
func (h *Handler) DeleteAccount(w *core_response.Writer, r *http.Request) {
	identity, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}

	if err := h.service.DeleteAccount(r.Context(), identity.ID); err != nil {
		w.WriteError(err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
