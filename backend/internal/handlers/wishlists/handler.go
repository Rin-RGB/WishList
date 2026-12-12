package handlers_wishlists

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

type Handler struct {
	service        wishlistService
	validator      core_request.Validator
	authMiddleware core_middleware.Middleware
}

func NewHandler(service wishlistService, validator core_request.Validator, authMiddleware core_middleware.Middleware) *Handler {
	return &Handler{service: service, validator: validator, authMiddleware: authMiddleware}
}

func (h *Handler) Routes() []core_server.Route {
	auth := []core_middleware.Middleware{h.authMiddleware}
	return []core_server.Route{
		{Method: http.MethodGet, Path: "/wishlists", Handler: h.ListWishlists, Middlewares: auth},
		{Method: http.MethodGet, Path: "/wishlists/{wishlistId}", Handler: h.GetWishlist, Middlewares: []core_middleware.Middleware{core_middleware.OptionalAuth(h.authMiddleware)}},
		{Method: http.MethodPost, Path: "/wishlists", Handler: h.CreateWishlist, Middlewares: auth},
		{Method: http.MethodPatch, Path: "/wishlists/{wishlistId}", Handler: h.UpdateWishlist, Middlewares: auth},
		{Method: http.MethodDelete, Path: "/wishlists/{wishlistId}", Handler: h.DeleteWishlist, Middlewares: auth},
	}
}

// @Summary Создать вишлист
// @Tags wishlists
// @Produce json
// @Security BearerAuth
// @Accept json
// @Param request body handlers_dto.CreateWishlistRequest true "Тело запроса"
// @Success 201 {object} handlers_dto.WishlistResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishlists [post]
func (h *Handler) CreateWishlist(w *core_response.Writer, r *http.Request) {
	user, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}

	var input handlers_dto.CreateWishlistRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, 16<<10)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}
	list, err := h.service.Create(r.Context(), user.ID, core_domain.WishlistDraft{
		Title: input.Title, Description: input.Description, BookingVisibilityMode: input.BookingVisibilityMode,
	})
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(http.StatusCreated, handlers_dto.WishlistFromDomain(list))
}

// @Summary Изменить свой вишлист
// @Tags wishlists
// @Produce json
// @Security BearerAuth
// @Param wishlistId path string true "UUID" format(uuid)
// @Accept json
// @Param request body handlers_dto.UpdateWishlistRequest true "Тело запроса"
// @Success 200 {object} handlers_dto.WishlistResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishlists/{wishlistId} [patch]
func (h *Handler) UpdateWishlist(w *core_response.Writer, r *http.Request) {
	user, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}
	id, err := uuid.Parse(r.PathValue("wishlistId"))
	if err != nil {
		w.WriteError(fmt.Errorf("%w: wishlistId must be a UUID", core_errors.ErrInvalidRequest))
		return
	}
	var input handlers_dto.UpdateWishlistRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, 16<<10)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}
	list, err := h.service.Update(r.Context(), user.ID, core_domain.ID(id.String()), core_domain.WishlistPatch{
		Title: input.Title, Description: input.Description, BookingVisibilityMode: input.BookingVisibilityMode,
	})
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(http.StatusOK, handlers_dto.WishlistFromDomain(list))
}

// @Summary Удалить свой вишлист
// @Tags wishlists
// @Produce json
// @Security BearerAuth
// @Param wishlistId path string true "UUID" format(uuid)
// @Success 204 "Без тела ответа"
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 409 {object} core_response.ErrorResponse "Есть активная бронь в удаляемом вишлисте"
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishlists/{wishlistId} [delete]
func (h *Handler) DeleteWishlist(w *core_response.Writer, r *http.Request) {
	user, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}
	id, err := uuid.Parse(r.PathValue("wishlistId"))
	if err != nil {
		w.WriteError(fmt.Errorf("%w: wishlistId must be a UUID", core_errors.ErrInvalidRequest))
		return
	}
	if err := h.service.Delete(r.Context(), user.ID, core_domain.ID(id.String())); err != nil {
		w.WriteError(err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// @Summary Получить свои вишлисты или вишлисты друга
// @Tags wishlists
// @Produce json
// @Security BearerAuth
// @Param user_id query string false "UUID владельца" format(uuid)
// @Success 200 {array} handlers_dto.WishlistResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishlists [get]
func (h *Handler) ListWishlists(w *core_response.Writer, r *http.Request) {
	user, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}
	ownerID := user.ID
	query := r.URL.Query()
	if query.Has("user_id") {
		id, err := uuid.Parse(query.Get("user_id"))
		if err != nil {
			w.WriteError(fmt.Errorf("%w: user_id must be a UUID", core_errors.ErrInvalidRequest))
			return
		}
		ownerID = core_domain.ID(id.String())
	}
	lists, err := h.service.ListWishlists(r.Context(), user.ID, ownerID)
	if err != nil {
		w.WriteError(err)
		return
	}
	result := make([]handlers_dto.WishlistResponse, 0, len(lists))
	for _, list := range lists {
		result = append(result, handlers_dto.WishlistFromDomain(list))
	}
	w.WriteJSON(http.StatusOK, result)
}

// @Summary Открыть вишлист с карточками
// @Tags wishlists
// @Produce json
// @Description Владелец и друзья могут передать Bearer-токен. Для гостевого доступа укажите share_token.
// @Param Authorization header string false "Bearer access_token"
// @Param wishlistId path string true "UUID" format(uuid)
// @Param share_token query string false "UUID из ссылки на вишлист" format(uuid)
// @Success 200 {object} handlers_dto.WishlistDetailsResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishlists/{wishlistId} [get]
func (h *Handler) GetWishlist(w *core_response.Writer, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("wishlistId"))
	if err != nil {
		w.WriteError(fmt.Errorf("%w: wishlistId must be a UUID", core_errors.ErrInvalidRequest))
		return
	}
	var access core_domain.WishlistAccess
	if user, ok := core_middleware.CurrentIdentity(r.Context()); ok {
		access.ViewerID = &user.ID
	}
	query := r.URL.Query()
	if query.Has("share_token") {
		token, err := uuid.Parse(query.Get("share_token"))
		if err != nil {
			w.WriteError(fmt.Errorf("%w: share_token must be a UUID", core_errors.ErrInvalidRequest))
			return
		}
		tokenID := core_domain.ID(token.String())
		access.ShareToken = &tokenID
	}
	list, err := h.service.GetWishlist(r.Context(), core_domain.ID(id.String()), access)
	if err != nil {
		w.WriteError(err)
		return
	}
	result := handlers_dto.WishlistDetailsResponse{WishlistResponse: handlers_dto.WishlistFromDomain(list.Wishlist), Wishes: make([]handlers_dto.WishResponse, 0, len(list.Wishes))}
	for _, wish := range list.Wishes {
		result.Wishes = append(result.Wishes, handlers_dto.WishFromDomain(wish))
	}
	w.WriteJSON(http.StatusOK, result)
}
