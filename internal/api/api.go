package api

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dlior/go-json/config"
	"github.com/dlior/go-json/internal/domain/user"
	"github.com/dlior/go-json/internal/router"
	"github.com/dlior/go-json/pkg/logger"
	"github.com/go-chi/chi/v5"
)

type App struct {
	config *config.Config
	db     *sql.DB
	router *chi.Mux
	server *http.Server
}

func New(config *config.Config, db *sql.DB) *App {
	userRepository := user.NewUserRepository(db)
	usersService := user.NewUsersService(userRepository)
	usersHandler := user.NewHandler(usersService)

	return &App{
		config: config,
		db:     db,
		router: router.NewRouter(usersHandler),
	}
}

func (a *App) Bootstrap() error {
	a.server = &http.Server{
		Addr:         a.config.Addr,
		Handler:      a.router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  time.Minute,
	}

	logger := logger.New()
	logger.Info("Starting server", "addr", a.config.Addr)
	if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (a *App) shutdown(ctx context.Context) error {
	if a.server == nil {
		return nil
	}
	return a.server.Shutdown(ctx)
}

func (a *App) GracefulShutdown() error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger := logger.New()
	logger.Debug("received signal to shutdown application")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := a.shutdown(ctx); err != nil {
		logger.Error("error during shutdown", "error", err)
	}

	logger.Info("application stopped")
	return nil
}
