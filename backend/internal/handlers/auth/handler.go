package handlers_auth

import (
	"fmt"
	"net/http"
	"time"

	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/http/handler"
	"Wishlist/internal/core/http/request"
	"Wishlist/internal/core/http/response"
	"Wishlist/internal/core/http/server"
	"Wishlist/internal/handlers/dto"
)

const maxAuthRequestBytes = 16 << 10

type Handler struct {
	service   authService
	validator core_request.Validator
}

func NewHandler(service authService, validator core_request.Validator) *Handler {
	return &Handler{service: service, validator: validator}
}

func (h *Handler) Routes() []core_server.Route {
	return []core_server.Route{
		{Method: http.MethodPost, Path: "/register", Handler: core_handler.HandlerFunc(h.Register)},
		{Method: http.MethodPost, Path: "/login", Handler: core_handler.HandlerFunc(h.Login)},
	}
}

func (h *Handler) Register(w *core_response.Writer, r *http.Request) {
	var input handlers_dto.RegisterRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, maxAuthRequestBytes)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}

	registration := core_domain.Registration{
		Credentials: core_domain.Credentials{Email: input.Email, Password: input.Password},
		Nickname:    input.Nickname,
	}
	if input.Birthday != nil {
		birthday, err := time.Parse(time.DateOnly, *input.Birthday)
		if err != nil {
			w.WriteError(fmt.Errorf("birthday must be YYYY-MM-DD or null: %w", core_domain.ErrInvalidRegistration))
			return
		}
		registration.Birthday = &birthday
	}

	user, err := h.service.Register(r.Context(), registration)
	if err != nil {
		w.WriteError(err)
		return
	}
	w.WriteJSON(http.StatusCreated, handlers_dto.ProfileFromDomain(user))
}

func (h *Handler) Login(w *core_response.Writer, r *http.Request) {
	var input handlers_dto.LoginRequest
	r.Body = http.MaxBytesReader(w.Unwrap(), r.Body, maxAuthRequestBytes)
	if err := core_request.DecodeAndValidate(r, &input, h.validator); err != nil {
		w.WriteError(err)
		return
	}

	token, err := h.service.Login(r.Context(), core_domain.Credentials{Email: input.Email, Password: input.Password})
	if err != nil {
		w.WriteError(err)
		return
	}
	dtoResponse := handlers_dto.LoginResponse{
		AccessToken: token.Value,
		TokenType:   "Bearer",
		ExpiresAt:   token.ExpiresAt,
	}
	w.WriteJSON(http.StatusOK, dtoResponse)
}
