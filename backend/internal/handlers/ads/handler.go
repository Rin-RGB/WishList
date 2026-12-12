package handlers_ads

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
	service     service
	validator   core_request.Validator
	auth, admin core_middleware.Middleware
}

func NewHandler(s service, v core_request.Validator, auth, admin core_middleware.Middleware) *Handler {
	return &Handler{s, v, auth, admin}
}

func (h *Handler) Routes() []core_server.Route {
	auth := []core_middleware.Middleware{h.auth}
	admin := []core_middleware.Middleware{h.admin}
	return []core_server.Route{
		{Method: http.MethodGet, Path: "/ads/products", Handler: h.Products},
		{Method: http.MethodGet, Path: "/ads/categories", Handler: h.Categories},
		{Method: http.MethodPost, Path: "/ads/categories", Handler: h.CreateCategory, Middlewares: admin},
		{Method: http.MethodPost, Path: "/ads/products", Handler: h.Create, Middlewares: admin},
		{Method: http.MethodPut, Path: "/ads/products/{productId}", Handler: h.Replace, Middlewares: admin},
		{Method: http.MethodDelete, Path: "/ads/products/{productId}", Handler: h.Delete, Middlewares: admin},
		{Method: http.MethodPost, Path: "/ads/products/{productId}/wishes", Handler: h.AddToWishlist, Middlewares: auth},
	}
}

// @Summary Каталог рекламных товаров
// @Tags ads (1.1)
// @x-since "1.1"
// @Produce json
// @Param category_id query string false "UUID" format(uuid)
// @Success 200 {array} handlers_dto.ProductResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /ads/products [get]
func (h *Handler) Products(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	var categoryID *core_domain.ID
	if q := r.URL.Query(); q.Has("category_id") {
		v, err := uuid.Parse(q.Get("category_id"))
		if err != nil {
			w.WriteError(core_errors.ErrInvalidRequest)
			return
		}
		value := core_domain.ID(v.String())
		categoryID = &value
	}
	items, err := h.service.List(ctx, categoryID)
	if err != nil {
		w.WriteError(err)
		return
	}
	out := make([]handlers_dto.ProductResponse, 0, len(items))
	for _, p := range items {
		out = append(out, handlers_dto.ProductFromDomain(p))
	}
	w.WriteJSON(200, out)
}

// @Summary Категории рекламных товаров
// @Tags ads (1.1)
// @x-since "1.1"
// @Produce json
// @Success 200 {array} handlers_dto.CategoryResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /ads/categories [get]
func (h *Handler) Categories(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	items, err := h.service.Categories(ctx)
	if err != nil {
		w.WriteError(err)
		return
	}
	out := make([]handlers_dto.CategoryResponse, 0, len(items))
	for _, c := range items {
		out = append(out, handlers_dto.CategoryResponse{ID: c.ID, Title: c.Title})
	}
	w.WriteJSON(200, out)
}

// @Summary Создать категорию рекламных товаров
// @Tags ads (1.1)
// @x-since "1.1"
// @Description Только для администратора.
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body handlers_dto.CreateCategoryRequest true "Название категории"
// @Success 201 {object} handlers_dto.CategoryResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 403 {object} core_response.ErrorResponse
// @Failure 409 {object} core_response.ErrorResponse "Категория с таким названием уже существует"
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /ads/categories [post]
func (h *Handler) CreateCategory(w *core_response.Writer, r *http.Request) {
	var input handlers_dto.CreateCategoryRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, 64<<10)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}
	category, err := h.service.CreateCategory(r.Context(), input.Title)
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(http.StatusCreated, handlers_dto.CategoryResponse{ID: category.ID, Title: category.Title})
}

// @Summary Создать рекламный товар и присвоить категории
// @Tags ads (1.1)
// @x-since "1.1"
// @Produce json
// @Description Только для администратора.
// @Security BearerAuth
// @Accept json
// @Param request body handlers_dto.AdProductRequest true "Тело запроса"
// @Success 201 {object} handlers_dto.ProductIDResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 403 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /ads/products [post]
func (h *Handler) Create(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	var input handlers_dto.AdProductRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, 64<<10)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}
	saved, err := h.service.Save(ctx, nil, input.Fields(), input.Categories)
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(201, handlers_dto.ProductIDResponse{ID: saved})
}

// @Summary Заменить поля и категории рекламного товара
// @Tags ads (1.1)
// @x-since "1.1"
// @Produce json
// @Description Только для администратора.
// @Security BearerAuth
// @Param productId path string true "UUID" format(uuid)
// @Accept json
// @Param request body handlers_dto.AdProductRequest true "Тело запроса"
// @Success 200 {object} handlers_dto.ProductIDResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 403 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /ads/products/{productId} [put]
func (h *Handler) Replace(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	parsed, err := uuid.Parse(r.PathValue("productId"))
	if err != nil {
		w.WriteError(core_errors.ErrInvalidRequest)
		return
	}
	id := core_domain.ID(parsed.String())
	var input handlers_dto.AdProductRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, 64<<10)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}
	saved, err := h.service.Save(ctx, &id, input.Fields(), input.Categories)
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(200, handlers_dto.ProductIDResponse{ID: saved})
}

// @Summary Удалить рекламный товар
// @Tags ads (1.1)
// @x-since "1.1"
// @Produce json
// @Description Только для администратора.
// @Security BearerAuth
// @Param productId path string true "UUID" format(uuid)
// @Success 204 "Без тела ответа"
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 403 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /ads/products/{productId} [delete]
func (h *Handler) Delete(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	parsed, err := uuid.Parse(r.PathValue("productId"))
	if err != nil {
		w.WriteError(core_errors.ErrInvalidRequest)
		return
	}
	id := core_domain.ID(parsed.String())
	if err := h.service.Delete(ctx, id); err != nil {
		w.WriteError(err)
		return
	}
	w.WriteHeader(204)
}

// @Summary Скопировать товар в выбранный собственный вишлист
// @Tags ads (1.1)
// @x-since "1.1"
// @Produce json
// @Security BearerAuth
// @Param productId path string true "UUID" format(uuid)
// @Accept json
// @Param request body handlers_dto.AddProductRequest true "Тело запроса"
// @Success 201 {object} handlers_dto.WishResponse
// @Failure 400 {object} core_response.ErrorResponse
// @Failure 401 {object} core_response.ErrorResponse
// @Failure 404 {object} core_response.ErrorResponse
// @Failure 413 {object} core_response.ErrorResponse
// @Failure 500 {object} core_response.ErrorResponse
// @Router /ads/products/{productId}/wishes [post]
func (h *Handler) AddToWishlist(w *core_response.Writer, r *http.Request) {
	ctx := r.Context()
	user, ok := core_middleware.CurrentIdentity(ctx)
	if !ok {
		w.WriteError(core_errors.ErrNotAuthorized)
		return
	}
	parsed, err := uuid.Parse(r.PathValue("productId"))
	if err != nil {
		w.WriteError(core_errors.ErrInvalidRequest)
		return
	}
	id := core_domain.ID(parsed.String())
	var input handlers_dto.AddProductRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, 64<<10)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}
	wish, err := h.service.AddToWishlist(ctx, user.ID, input.WishlistID, id)
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(201, handlers_dto.WishFromDomain(wish))
}
