package app

import (
	"context"
	"link_shortener/internal/config"
	"link_shortener/internal/db"
	"link_shortener/internal/logger"
	"link_shortener/internal/repository/token/postgres"
	"link_shortener/internal/services"
	"link_shortener/internal/transport/rest"
	"path/filepath"
)

func Run() {
	log := logger.NewLogger()
	cfg, err := config.Load(log)
	if err != nil {
		log.Error("Error loading config", err)
		return
	}
	log.Info("Successfully loaded config")

	ctx := context.Background()

	pool, err := db.NewDbPool(ctx, cfg.DbUrl)
	if err != nil {
		log.Error("Error connecting to database", err)
		return
	}
	defer pool.Close()
	log.Info("Successfully connected to database")

	absPath, err := filepath.Abs("internal/db/migrations")
	if err != nil {
		log.Error("Error to create absolute path", err)
		return
	}
	if err := db.UpMigrations(cfg, absPath); err != nil {
		log.Error("Failed to run migrations", err)
		return
	}
	log.Info("Successfully up migrations")

	tokenRepo := postgres.NewTokenPostgresRepo(pool)
	tokenService := services.NewTokenService(cfg.Domain, cfg.ServerPort, log, tokenRepo)
	handlers := rest.NewHandlers(tokenService, log)
	server := rest.NewServer(handlers, cfg.ServerPort, log)
	if err := server.StartServer(); err != nil {
		log.Error("Error starting server", err)
		return
	}
	log.Info("Server started on port " + cfg.ServerPort)
}
