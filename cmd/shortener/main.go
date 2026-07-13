package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"shortener/internal/config"
	"shortener/internal/database"
	httpserver "shortener/internal/http"
	"shortener/internal/http/handlers"
	"shortener/internal/logger"
	"shortener/internal/storage/postgres"
	"shortener/internal/storage/redis"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("config error: " + err.Error() + "\n")
		os.Exit(1)
	}
	log := logger.New(cfg)
	slog.SetDefault(log)
	log.Info("config loaded", slog.String("env", cfg.Env))
	if err := database.RunMigrations(cfg.DatabaseURL, log); err != nil {
		log.Error("migrations failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	log.Info("migrations applied")
	db, err := database.InitDB(cfg.DatabaseURL)
	if err != nil {
		log.Error("db connection failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()
	log.Info("db connected")
	redisCache, err := redis.NewURLCache(cfg.RedisAddr, log)
	if err != nil {
		log.Error("redis connection failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer redisCache.Close()
	log.Info("redis connected")
	urlRepo := postgres.NewURLRepo(db, log)
	urlHandler := handlers.NewURLHandler(urlRepo, redisCache, log)
	router := httpserver.NewRouter(urlHandler)
	server := httpserver.NewServer(cfg.HTTPPort, router)

	go func() {
		log.Info("starting http server", slog.Int("port", cfg.HTTPPort))
		if err := server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	log.Info("app started")

	<-ctx.Done()
	log.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", slog.String("error", err.Error()))
	}

	log.Info("server stopped gracefully")
}
