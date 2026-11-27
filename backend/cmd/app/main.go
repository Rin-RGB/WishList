package main

import (
	"context"

	_ "Wishlist/docs"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"Wishlist/internal/core/auth"
	"Wishlist/internal/core/config"
	"Wishlist/internal/core/http/middleware"
	"Wishlist/internal/core/http/server"
	"Wishlist/internal/core/logger"
	"Wishlist/internal/handlers"
	"Wishlist/internal/handlers/auth"
	"Wishlist/internal/handlers/friendships"
	"Wishlist/internal/handlers/users"
	"Wishlist/internal/handlers/wishes"
	"Wishlist/internal/handlers/wishlists"
	"Wishlist/internal/repository/postgres"
	"Wishlist/internal/repository/postgres/friendships"
	"Wishlist/internal/repository/postgres/users"
	"Wishlist/internal/repository/postgres/wishes"
	"Wishlist/internal/repository/postgres/wishitems"
	"Wishlist/internal/repository/postgres/wishlists"
	"Wishlist/internal/service/auth"
	"Wishlist/internal/service/friendships"
	"Wishlist/internal/service/users"
	"Wishlist/internal/service/wishes"
	"Wishlist/internal/service/wishlists"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

// @title Wishlist API
// @version 1.0
// @description Вишлисты, желания, друзья и бронирования.
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите Bearer и access_token через пробел.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Printf("application stopped: %v", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := core_config.Load()
	if err != nil {
		return err
	}
	logger, err := core_logger.NewLogger(cfg.Logger)
	if err != nil {
		return err
	}
	defer func() {
		if err := logger.Close(); err != nil {
			log.Printf("close logger: %v", err)
		}
	}()
	ctx = core_logger.CtxWithLogger(ctx, logger.Logger)

	tokenProvider, err := core_auth.NewAccessTokenProvider(cfg.Auth.SigningKey, cfg.Auth.AccessTokenTTL)
	if err != nil {
		return err
	}

	logger.Debug("creating postgres pool")
	connectCtx, cancel := context.WithTimeout(ctx, cfg.Database.Timeout)
	pool, err := repository_postgres.NewPool(connectCtx, &cfg.Database)
	cancel()
	if err != nil {
		return err
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()
		if err := repository_postgres.PoolShutdown(closeCtx, pool); err != nil {
			logger.Error("postgres shutdown failed", zap.Error(err))
		}
	}()

	txManager := repository_postgres.NewTxManager(pool, cfg.Database.Timeout)
	passwordHasher := core_auth.PasswordHasher{}
	usersRepository := repository_users.NewRepository(txManager, passwordHasher)
	friendshipsRepository := repository_friendships.NewRepository(txManager)
	wishlistsRepository := repository_wishlists.NewRepository(txManager)

	authService := service_auth.NewService(usersRepository, passwordHasher, tokenProvider)
	usersService := service_users.NewService(usersRepository)
	friendshipsService := service_friendships.NewService(friendshipsRepository)
	wishRepo := repository_wishes.NewRepository(txManager)
	itemRepo := repository_wishitems.NewRepository(txManager)
	wishService := service_wishes.NewService(wishRepo, itemRepo, txManager)
	wishlistsService := service_wishlists.NewService(wishlistsRepository, wishRepo, txManager)
	requestValidator := validator.New()
	authMiddleware := core_middleware.Auth(tokenProvider, usersService)

	authHandler := handlers_auth.NewHandler(authService, requestValidator)
	usersHandler := handlers_users.NewHandler(usersService, authMiddleware)
	friendshipsHandler := handlers_friendships.NewHandler(friendshipsService, requestValidator, authMiddleware)
	wishHandler := handlers_wishes.NewHandler(wishService, requestValidator, authMiddleware)
	wishlistsHandler := handlers_wishlists.NewHandler(wishlistsService, requestValidator, authMiddleware)

	routerV1 := core_server.NewAPIVersionRouter(core_server.Version1)
	routerV1.ChainRoutes(handlers.GetAllRoutes(authHandler, usersHandler, friendshipsHandler, wishlistsHandler, wishHandler)...)

	httpServer := core_server.New(
		cfg.Server,
		[]*core_server.Router{routerV1},
		core_middleware.RequestID(),
		core_middleware.Logger(logger),
		core_middleware.Trace(),
		core_middleware.PanicRecoverer(),
	)

	serverError := make(chan error, 1)
	go func() {
		logger.Info("http server starting", zap.String("address", httpServer.Addr))
		serverError <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverError:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve HTTP: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	logger.Info("shutting down http server")
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down HTTP server: %w", err)
	}
	return nil
}
