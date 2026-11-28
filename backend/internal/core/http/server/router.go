package core_server

import (
	"fmt"
	"net/http"

	"Wishlist/internal/core/http/middleware"
)

type APIVersion string

const Version1 APIVersion = "v1"

type Router struct {
	mux         *http.ServeMux
	version     APIVersion
	middlewares []core_middleware.Middleware
}

func NewAPIVersionRouter(version APIVersion, middlewares ...core_middleware.Middleware) *Router {
	return &Router{
		mux:         http.NewServeMux(),
		version:     version,
		middlewares: middlewares,
	}
}

func (router *Router) ChainRoutes(routes ...Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)
		router.mux.Handle(pattern, core_middleware.Chain(route.Handler, route.Middlewares...))
	}
}
