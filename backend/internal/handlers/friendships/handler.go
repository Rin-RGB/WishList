package handlers_friendships

import (
	"fmt"
	"net/http"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/errors"
	"Wishlist/internal/core/http/middleware"
	"Wishlist/internal/core/http/request"
	"Wishlist/internal/core/http/response"
	"Wishlist/internal/core/http/server"
	"Wishlist/internal/handlers/dto"

	"github.com/google/uuid"
)

const maxFriendshipRequestBytes = 16 << 10

type Handler struct {
	service        friendshipService
	validator      core_request.Validator
	authMiddleware core_middleware.Middleware
}

func NewHandler(service friendshipService, validator core_request.Validator, authMiddleware core_middleware.Middleware) *Handler {
	return &Handler{service: service, validator: validator, authMiddleware: authMiddleware}
}

func (h *Handler) Routes() []core_server.Route {
	auth := []core_middleware.Middleware{h.authMiddleware}
	return []core_server.Route{
		{Method: http.MethodGet, Path: "/friendships", Handler: h.ListFriendships, Middlewares: auth},
		{Method: http.MethodPost, Path: "/friendships", Handler: h.SendFriendRequest, Middlewares: auth},
		{Method: http.MethodPatch, Path: "/friendships/{friendshipId}", Handler: h.AcceptFriendRequest, Middlewares: auth},
		{Method: http.MethodDelete, Path: "/friendships/{friendshipId}", Handler: h.DeleteFriendship, Middlewares: auth},
	}
}

// @Summary Получить друзей и заявки
// @Tags friendships
// @Produce json
// @Security BearerAuth
// @Success 200 {array} handlers_dto.FriendshipResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /friendships [get]
func (h *Handler) ListFriendships(w *core_response.Writer, r *http.Request) {
	user, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}

	friendships, err := h.service.List(r.Context(), user.ID)
	if err != nil {
		w.WriteError(err)
		return
	}
	dtoResponse := make([]handlers_dto.FriendshipResponse, 0, len(friendships))
	for _, friendship := range friendships {
		dtoResponse = append(dtoResponse, handlers_dto.FriendshipFromDomain(friendship))
	}
	w.WriteJSON(http.StatusOK, dtoResponse)
}

// @Summary Отправить заявку в друзья
// @Tags friendships
// @Produce json
// @Security BearerAuth
// @Accept json
// @Param request body handlers_dto.CreateFriendshipRequest true "Тело запроса"
// @Success 201 {object} handlers_dto.FriendshipResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 409 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /friendships [post]
func (h *Handler) SendFriendRequest(w *core_response.Writer, r *http.Request) {
	user, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}

	var input handlers_dto.CreateFriendshipRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, maxFriendshipRequestBytes)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}
	friendID, err := uuid.Parse(input.FriendID)
	if err != nil {
		w.WriteError(fmt.Errorf("%w: friend_id must be a UUID", core_errors.ErrInvalidRequest))
		return
	}

	friendship, err := h.service.SendRequest(r.Context(), user.ID, core_domain.ID(friendID.String()))
	if err != nil {
		w.WriteError(err)
		return
	}
	dtoResponse := handlers_dto.FriendshipFromDomain(friendship)
	w.WriteJSON(http.StatusCreated, dtoResponse)
}

// @Summary Принять заявку в друзья
// @Tags friendships
// @Produce json
// @Security BearerAuth
// @Param friendshipId path string true "UUID" format(uuid)
// @Accept json
// @Param request body handlers_dto.UpdateFriendshipRequest true "Тело запроса"
// @Success 200 {object} handlers_dto.FriendshipResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 403 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /friendships/{friendshipId} [patch]
func (h *Handler) AcceptFriendRequest(w *core_response.Writer, r *http.Request) {
	user, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}

	friendshipID, err := uuid.Parse(r.PathValue("friendshipId"))
	if err != nil {
		w.WriteError(fmt.Errorf("%w: friendshipId must be a UUID", core_errors.ErrInvalidRequest))
		return
	}

	var input handlers_dto.UpdateFriendshipRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, maxFriendshipRequestBytes)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}

	friendship, err := h.service.AcceptRequest(r.Context(), core_domain.ID(friendshipID.String()), user.ID)
	if err != nil {
		w.WriteError(err)
		return
	}
	dtoResponse := handlers_dto.FriendshipFromDomain(friendship)
	w.WriteJSON(http.StatusOK, dtoResponse)
}

// @Summary Отозвать или отклонить заявку либо удалить друга
// @Tags friendships
// @Produce json
// @Security BearerAuth
// @Param friendshipId path string true "UUID" format(uuid)
// @Success 204 "Без тела ответа"
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /friendships/{friendshipId} [delete]
func (h *Handler) DeleteFriendship(w *core_response.Writer, r *http.Request) {
	user, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}

	friendshipID, err := uuid.Parse(r.PathValue("friendshipId"))
	if err != nil {
		w.WriteError(fmt.Errorf("%w: friendshipId must be a UUID", core_errors.ErrInvalidRequest))
		return
	}

	if err := h.service.DeleteFriendship(r.Context(), core_domain.ID(friendshipID.String()), user.ID); err != nil {
		w.WriteError(err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
