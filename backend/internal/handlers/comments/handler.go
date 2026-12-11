package handlers_comments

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
		{Method: http.MethodGet, Path: "/wishes/{wishId}/comments", Handler: h.List, Middlewares: []core_middleware.Middleware{core_middleware.OptionalAuth(h.auth)}},
		{Method: http.MethodPost, Path: "/wishes/{wishId}/comments", Handler: h.Create, Middlewares: auth},
	}
}

// @Summary Прочитать обсуждение карточки
// @Tags comments (1.1)
// @x-since "1.1"
// @Produce json
// @Param Authorization header string false "Bearer access_token"
// @Param wishId path string true "UUID" format(uuid)
// @Param share_token query string false "UUID" format(uuid)
// @Success 200 {array} handlers_dto.CommentResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishes/{wishId}/comments [get]
func (h *Handler) List(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	user, ok := core_middleware.CurrentIdentity(ctx)
	parsed, err := uuid.Parse(r.PathValue("wishId"))
	if err != nil {
		w.WriteError(core_errors.ErrInvalidRequest)
		return
	}
	id := core_domain.ID(parsed.String())
	var shareToken *core_domain.ID
	if q := r.URL.Query(); q.Has("share_token") {
		v, err := uuid.Parse(q.Get("share_token"))
		if err != nil {
			w.WriteError(core_errors.ErrInvalidRequest)
			return
		}
		value := core_domain.ID(v.String())
		shareToken = &value
	}
	access := core_domain.WishlistAccess{ShareToken: shareToken}
	if ok {
		access.ViewerID = &user.ID
	}
	items, err := h.service.List(ctx, id, access)
	if err != nil {
		w.WriteError(err)
		return
	}
	out := make([]handlers_dto.CommentResponse, 0, len(items))
	for _, c := range items {
		out = append(out, handlers_dto.CommentFromDomain(c))
	}
	w.WriteJSON(200, out)
}

// @Summary Оставить анонимный комментарий или подписанный ответ владельца
// @Tags comments (1.1)
// @x-since "1.1"
// @Produce json
// @Security BearerAuth
// @Param wishId path string true "UUID" format(uuid)
// @Param share_token query string false "UUID" format(uuid)
// @Accept json
// @Param request body handlers_dto.CommentRequest true "Тело запроса"
// @Success 201 {object} handlers_dto.CommentResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishes/{wishId}/comments [post]
func (h *Handler) Create(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	user, ok := core_middleware.CurrentIdentity(ctx)
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}
	parsed, err := uuid.Parse(r.PathValue("wishId"))
	if err != nil {
		w.WriteError(core_errors.ErrInvalidRequest)
		return
	}
	id := core_domain.ID(parsed.String())
	var shareToken *core_domain.ID
	if q := r.URL.Query(); q.Has("share_token") {
		v, err := uuid.Parse(q.Get("share_token"))
		if err != nil {
			w.WriteError(core_errors.ErrInvalidRequest)
			return
		}
		value := core_domain.ID(v.String())
		shareToken = &value
	}
	access := core_domain.WishlistAccess{ShareToken: shareToken}
	if ok {
		access.ViewerID = &user.ID
	}
	var input handlers_dto.CommentRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, 64<<10)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}
	c, err := h.service.Create(ctx, id, access, input.Text)
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(201, handlers_dto.CommentFromDomain(c))
}
