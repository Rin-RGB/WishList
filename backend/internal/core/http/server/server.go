package core_server

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	"Wishlist/internal/core/config"
	"Wishlist/internal/core/http/handler"
	"Wishlist/internal/core/http/middleware"
)

type Route struct {
	Method      string
	Path        string
	Handler     core_handler.HandlerFunc
	Middlewares []core_middleware.Middleware
}

func New(config core_config.ServerConfig, routers []*Router, middlewares ...core_middleware.Middleware) *http.Server {
	return &http.Server{
		Addr:              config.Addr,
		Handler:           core_middleware.Chain(registerRouters(routers...), middlewares...),
		ReadHeaderTimeout: config.ReadHeaderTimeout,
		ReadTimeout:       config.ReadTimeout,
		WriteTimeout:      config.WriteTimeout,
	}
}

func registerRouters(routers ...*Router) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)
	for _, router := range routers {
		prefix := "/api/" + string(router.version)
		handler := core_middleware.Chain(router.mux, router.middlewares...)
		mux.Handle(prefix+"/", http.StripPrefix(prefix, handler))
	}
	return mux
}
