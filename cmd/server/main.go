package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DrummDaddy/document-server/internal/cache"
	"github.com/DrummDaddy/document-server/internal/config"
	deliveryhttp "github.com/DrummDaddy/document-server/internal/delivery/http"
	"github.com/DrummDaddy/document-server/internal/repository/postgres"
	"github.com/DrummDaddy/document-server/internal/service"
	"github.com/DrummDaddy/document-server/internal/storage/localfs"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config:", "error", err)
		os.Exit(1)
	}
	level := slog.LevelInfo
	if cfg.LogLevel == "debug" {
		level = slog.LevelDebug
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)

	slog.Info("starting server", "port", cfg.HTTPPort)

	poolConfig, err := pgxpool.ParseConfig(cfg.PostgresDSN)
	if err != nil {
		slog.Error("failed to parse dsn", "error", err)
		os.Exit(1)
	}
	poolConfig.MaxConns = 20
	poolConfig.MinConns = 5

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		slog.Error("failed to ping database", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to database")

	if err := runMigrations(pool); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	userRepo := postgres.NewUserRepository(pool)
	docRepo := postgres.NewDocumentRepository(pool)
	fileStore := localfs.NewLocalFS(cfg.UploadDir)

	cacheStore, err := cache.NewRistrettoCache(cfg.CacheNumCounters, cfg.CacheMaxCost, cfg.CacheTTL)
	if err != nil {
		slog.Error("failed to init cache", "error", err)
		os.Exit(1)
	}
	defer cacheStore.Close()

	authService := service.NewAuthService(userRepo, cfg.AdminToken)
	docService := service.NewDocumentService(docRepo, fileStore, cacheStore)

	router := deliveryhttp.NewRouter(authService, docService)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("server id listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", "error", err)
	}
	slog.Info("server exiting")
}

func runMigrations(pool *pgxpool.Pool) error {
	sqlBytes, err := os.ReadFile("migrations/00001_init_schema.up.sql")
	if err != nil {
		slog.Warn("failed to read migrations file", "error", err)
		return err
	}
	_, err = pool.Exec(context.Background(), string(sqlBytes))
	if err != nil {
		return fmt.Errorf("migrations failed: %w", err)
	}
	slog.Info("migrations applied successfully")
	return nil
}
