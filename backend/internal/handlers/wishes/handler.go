package handlers_wishes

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
	service   wishService
	validator core_request.Validator
	auth      core_middleware.Middleware
}

func NewHandler(service wishService, validator core_request.Validator, auth core_middleware.Middleware) *Handler {
	return &Handler{service, validator, auth}
}

func (h *Handler) Routes() []core_server.Route {
	auth := []core_middleware.Middleware{h.auth}
	return []core_server.Route{
		{Method: http.MethodPost, Path: "/wishlists/{wishlistId}/wishes", Handler: h.Create, Middlewares: auth},
		{Method: http.MethodPatch, Path: "/wishes/{wishId}", Handler: h.Update, Middlewares: auth},
		{Method: http.MethodDelete, Path: "/wishes/{wishId}", Handler: h.Delete, Middlewares: auth},
		{Method: http.MethodPost, Path: "/wishes/{wishId}/bookings", Handler: h.Book, Middlewares: auth},
		{Method: http.MethodDelete, Path: "/wishes/{wishId}/bookings", Handler: h.CancelBooking, Middlewares: auth},
	}
}

func requestIDs(r *http.Request, param string) (core_domain.ID, core_domain.ID, error) {
	user, ok := core_middleware.CurrentIdentity(r.Context())
	if !ok {
		return "", "", core_errors.ErrNotAuthorized
	}
	id, err := uuid.Parse(r.PathValue(param))
	if err != nil {
		return "", "", fmt.Errorf("%w: invalid %s", core_errors.ErrInvalidRequest, param)
	}
	return user.ID, core_domain.ID(id.String()), nil
}

func (h *Handler) decode(w *core_response.Writer, r *http.Request, input any) error {
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, 64<<10)
	return core_request.DecodeAndValidate(r, input, h.validator)
}

// @Summary Создать карточку с 1–20 поджеланиями
// @Tags wishes
// @Produce json
// @Security BearerAuth
// @Param wishlistId path string true "UUID" format(uuid)
// @Accept json
// @Param request body handlers_dto.CreateWishRequest true "Тело запроса"
// @Success 201 {object} handlers_dto.WishResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishlists/{wishlistId}/wishes [post]
func (h *Handler) Create(w *core_response.Writer, r *http.Request) {
	actor, id, err := requestIDs(r, "wishlistId")
	if err != nil {
		w.WriteError(err)
		return
	}
	var input handlers_dto.CreateWishRequest
	if err := h.decode(w, r, &input); err != nil {
		w.WriteError(err)
		return
	}
	wish, err := h.service.Create(r.Context(), actor, id, input.Draft())
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(http.StatusCreated, handlers_dto.WishFromDomain(wish))
}

// @Summary Изменить карточку желания
// @Tags wishes
// @Produce json
// @Security BearerAuth
// @Param wishId path string true "UUID" format(uuid)
// @Description В скрытом режиме для редактирования передайте confirm_hidden_edit=true. Поля image, product_link и price можно очистить значением null.
// @Accept json
// @Param request body handlers_dto.UpdateWishRequest{price=handlers_dto.Money} true "Тело запроса"
// @Success 200 {object} handlers_dto.WishResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 409 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishes/{wishId} [patch]
func (h *Handler) Update(w *core_response.Writer, r *http.Request) {
	actor, id, err := requestIDs(r, "wishId")
	if err != nil {
		w.WriteError(err)
		return
	}
	var input handlers_dto.UpdateWishRequest
	if err := h.decode(w, r, &input); err != nil {
		w.WriteError(err)
		return
	}
	wish, err := h.service.Update(r.Context(), actor, id, input.Patch())
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(http.StatusOK, handlers_dto.WishFromDomain(wish))
}

// @Summary Удалить карточку желания
// @Tags wishes
// @Produce json
// @Security BearerAuth
// @Param wishId path string true "UUID" format(uuid)
// @Success 204 "Без тела ответа"
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 409 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishes/{wishId} [delete]
func (h *Handler) Delete(w *core_response.Writer, r *http.Request) {
	actor, id, err := requestIDs(r, "wishId")
	if err != nil {
		w.WriteError(err)
		return
	}
	if err := h.service.Delete(r.Context(), actor, id); err != nil {
		w.WriteError(err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// @Summary Забронировать поджелания или всю карточку
// @Tags wishes
// @Produce json
// @Security BearerAuth
// @Param wishId path string true "UUID" format(uuid)
// @Param share_token query string false "UUID из ссылки на вишлист" format(uuid)
// @Accept json
// @Param request body handlers_dto.BookingRequest false "Без тела или с {} применяется ко всей карточке. Для выбора передайте item_ids."
// @Success 204 "Без тела ответа"
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 403 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 409 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishes/{wishId}/bookings [post]
func (h *Handler) Book(w *core_response.Writer, r *http.Request) {
	h.changeBooking(w, r, h.service.Book)
}

// @Summary Снять свои брони
// @Tags wishes
// @Produce json
// @Security BearerAuth
// @Param wishId path string true "UUID" format(uuid)
// @Param share_token query string false "UUID из ссылки на вишлист" format(uuid)
// @Accept json
// @Param request body handlers_dto.BookingRequest false "Без тела или с {} применяется ко всей карточке. Для выбора передайте item_ids."
// @Success 204 "Без тела ответа"
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 403 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 409 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /wishes/{wishId}/bookings [delete]
func (h *Handler) CancelBooking(w *core_response.Writer, r *http.Request) {
	h.changeBooking(w, r, h.service.CancelBooking)
}

func (h *Handler) changeBooking(w *core_response.Writer, r *http.Request, change bookingAction) {
	actor, id, err := requestIDs(r, "wishId")
	if err != nil {
		w.WriteError(err)
		return
	}
	var token *core_domain.ID
	if q := r.URL.Query(); q.Has("share_token") {
		v, err := uuid.Parse(q.Get("share_token"))
		if err != nil {
			w.WriteError(fmt.Errorf("%w: invalid share_token", core_errors.ErrInvalidRequest))
			return
		}
		value := core_domain.ID(v.String())
		token = &value
	}
	input := &handlers_dto.BookingRequest{}
	if r.Body != nil && r.Body != http.NoBody {
		var body handlers_dto.OptionalField[handlers_dto.BookingRequest]
		if err := h.decode(w, r, &body); err != nil {
			w.WriteError(err)
			return
		}
		input = body.Value
	}
	if input == nil {
		w.WriteError(fmt.Errorf("%w: expected a booking object", core_errors.ErrInvalidRequest))
		return
	}
	var selection core_domain.BookingSelection
	if input.ItemIDs.Present {
		if input.ItemIDs.Value == nil || len(*input.ItemIDs.Value) == 0 || len(*input.ItemIDs.Value) > 20 {
			w.WriteError(fmt.Errorf("%w: provide 1 to 20 item_ids", core_errors.ErrInvalidRequest))
			return
		}
		for _, value := range *input.ItemIDs.Value {
			v, err := uuid.Parse(string(value))
			if err != nil {
				w.WriteError(fmt.Errorf("%w: invalid item id", core_errors.ErrInvalidRequest))
				return
			}
			selection.ItemIDs = append(selection.ItemIDs, core_domain.ID(v.String()))
		}
	}
	if err := change(r.Context(), id, actor, token, selection); err != nil {
		w.WriteError(err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
