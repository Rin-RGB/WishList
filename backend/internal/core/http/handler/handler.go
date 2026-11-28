package core_handler

import (
	"net/http"

	"Wishlist/internal/core/http/response"
)

type HandlerFunc func(*core_response.Writer, *http.Request)

func (handle HandlerFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	handle(core_response.WrapWriter(w, r.Context()), r)
}
