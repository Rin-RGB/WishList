package handlers

import "Wishlist/internal/core/http/server"

type Handler interface {
	Routes() []core_server.Route
}
