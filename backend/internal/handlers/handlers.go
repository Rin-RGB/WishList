package handlers

import "Wishlist/internal/core/http/server"

func GetAllRoutes(handlers ...Handler) []core_server.Route {
	var routes []core_server.Route
	for _, handler := range handlers {
		routes = append(routes, handler.Routes()...)
	}
	return routes
}
