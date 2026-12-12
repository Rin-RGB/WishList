package handlers_notifications

import (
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

type Handler struct {
	service   service
	validator core_request.Validator
	auth      core_middleware.Middleware
}

func NewHandler(s service, v core_request.Validator, a core_middleware.Middleware) *Handler {
	return &Handler{s, v, a}
}

func (h *Handler) Routes() []core_server.Route {
	auth := []core_middleware.Middleware{h.auth}
	return []core_server.Route{
		{Method: http.MethodGet, Path: "/notifications", Handler: h.Inbox, Middlewares: auth},
		{Method: http.MethodPatch, Path: "/notifications/{notificationId}/read", Handler: h.MarkRead, Middlewares: auth},
		{Method: http.MethodPatch, Path: "/me/notification-settings", Handler: h.SetEnabled, Middlewares: auth},
	}
}

// @Summary Получить свои уведомления и состояние настройки
// @Tags notifications (1.1)
// @x-since "1.1"
// @Produce json
// @Security BearerAuth
// @Success 200 {object} handlers_dto.InboxResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /notifications [get]
func (h *Handler) Inbox(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	user, ok := core_middleware.CurrentIdentity(ctx)
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}
	enabled, items, err := h.service.Inbox(ctx, user.ID)
	if err != nil {
		w.WriteError(err)
		return
	}
	out := handlers_dto.InboxResponse{Enabled: enabled, Notifications: make([]handlers_dto.NotificationResponse, 0, len(items))}
	for _, n := range items {
		out.Notifications = append(out.Notifications, handlers_dto.NotificationResponse{ID: n.ID, Kind: n.Kind, FriendshipID: n.FriendshipID, WishID: n.WishID, CommentID: n.CommentID, BirthdayUserID: n.BirthdayUserID, BirthdayDate: n.BirthdayDate, CreatedAt: n.CreatedAt, IsRead: n.IsRead})
	}
	w.WriteJSON(200, out)
}

// @Summary Отметить своё уведомление прочитанным
// @Tags notifications (1.1)
// @x-since "1.1"
// @Produce json
// @Security BearerAuth
// @Param notificationId path string true "UUID" format(uuid)
// @Success 204 "Без тела ответа"
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /notifications/{notificationId}/read [patch]
func (h *Handler) MarkRead(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	user, ok := core_middleware.CurrentIdentity(ctx)
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}
	parsed, err := uuid.Parse(r.PathValue("notificationId"))
	if err != nil {
		w.WriteError(core_errors.ErrInvalidRequest)
		return
	}
	id := core_domain.ID(parsed.String())
	if err := h.service.MarkRead(ctx, user.ID, id); err != nil {
		w.WriteError(err)
		return
	}
	w.WriteHeader(204)
}

// @Summary Включить или отключить новые уведомления
// @Tags notifications (1.1)
// @x-since "1.1"
// @Produce json
// @Security BearerAuth
// @Accept json
// @Param request body handlers_dto.NotificationSettingsRequest true "Тело запроса"
// @Success 204 "Без тела ответа"
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /me/notification-settings [patch]
func (h *Handler) SetEnabled(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	user, ok := core_middleware.CurrentIdentity(ctx)
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}
	var input handlers_dto.NotificationSettingsRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, 64<<10)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}
	if err := h.service.SetEnabled(ctx, user.ID, *input.Enabled); err != nil {
		w.WriteError(err)
		return
	}
	w.WriteHeader(204)
}
