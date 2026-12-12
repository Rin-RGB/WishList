package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	_ "Wishlist/docs"
	"Wishlist/internal/core/auth"
	"Wishlist/internal/core/config"
	"Wishlist/internal/core/domain"
	"Wishlist/internal/core/http/middleware"
	"Wishlist/internal/core/http/server"
	"Wishlist/internal/core/logger"
	"Wishlist/internal/handlers"
	"Wishlist/internal/handlers/ads"
	"Wishlist/internal/handlers/auth"
	"Wishlist/internal/handlers/comments"
	"Wishlist/internal/handlers/friendships"
	"Wishlist/internal/handlers/notifications"
	"Wishlist/internal/handlers/users"
	"Wishlist/internal/handlers/wishes"
	"Wishlist/internal/handlers/wishlists"
	"Wishlist/internal/repository/postgres"
	"Wishlist/internal/repository/postgres/ads"
	"Wishlist/internal/repository/postgres/comments"
	"Wishlist/internal/repository/postgres/friendships"
	"Wishlist/internal/repository/postgres/notifications"
	"Wishlist/internal/repository/postgres/users"
	"Wishlist/internal/repository/postgres/wishes"
	"Wishlist/internal/repository/postgres/wishitems"
	"Wishlist/internal/repository/postgres/wishlists"
	"Wishlist/internal/service/ads"
	"Wishlist/internal/service/auth"
	"Wishlist/internal/service/comments"
	"Wishlist/internal/service/friendships"
	"Wishlist/internal/service/notifications"
	"Wishlist/internal/service/users"
	"Wishlist/internal/service/wishes"
	"Wishlist/internal/service/wishlists"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

// @title Wishlist API
// @version 1.1
// @description Вишлисты, желания, друзья, бронирования, реклама, комментарии и уведомления.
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
	authMiddleware := core_middleware.Auth(tokenProvider, core_domain.RoleUser, core_domain.RoleAdmin)
	adminMiddleware := core_middleware.Auth(tokenProvider, core_domain.RoleAdmin)

	authHandler := handlers_auth.NewHandler(authService, requestValidator)
	usersHandler := handlers_users.NewHandler(usersService, authMiddleware)
	friendshipsHandler := handlers_friendships.NewHandler(friendshipsService, requestValidator, authMiddleware)
	wishHandler := handlers_wishes.NewHandler(wishService, requestValidator, authMiddleware)
	wishlistsHandler := handlers_wishlists.NewHandler(wishlistsService, requestValidator, authMiddleware)

	adsService := service_ads.NewService(repository_ads.NewRepository(txManager), wishService, txManager)
	commentsService := service_comments.NewService(repository_comments.NewRepository(txManager), wishlistsRepository, txManager)
	notificationService := service_notifications.NewService(repository_notifications.NewRepository(txManager))
	workerCtx, cancelWorker := context.WithCancel(ctx)
	workerDone := make(chan struct{})
	go func() { defer close(workerDone); notificationService.RunBirthdayReminders(workerCtx) }()
	defer func() { cancelWorker(); <-workerDone }()
	adsHandler := handlers_ads.NewHandler(adsService, requestValidator, authMiddleware, adminMiddleware)
	commentsHandler := handlers_comments.NewHandler(commentsService, requestValidator, authMiddleware)
	notificationsHandler := handlers_notifications.NewHandler(notificationService, requestValidator, authMiddleware)
	routerV1 := core_server.NewAPIVersionRouter(core_server.Version1)
	routerV1.ChainRoutes(handlers.GetAllRoutes(authHandler, usersHandler, friendshipsHandler, wishlistsHandler, wishHandler, adsHandler, commentsHandler, notificationsHandler)...)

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
