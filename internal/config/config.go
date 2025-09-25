package config

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort  string
	Environment string
	Domain      string
	DbUrl       string
}

func Load(logger *slog.Logger) (*Config, error) {
	if err := godotenv.Load(); err != nil {
		logger.Info("No .env file found, using system environment variables", slog.String("error", err.Error()))
	}

	config := &Config{
		ServerPort:  os.Getenv("SERVER_PORT"),
		Environment: os.Getenv("ENVIRONMENT"),
		Domain:      os.Getenv("DOMAIN"),
		DbUrl:       os.Getenv("DB_URL"),
	}

	if config.ServerPort == "" {
		config.ServerPort = "8080"
	}
	if config.Environment == "" {
		config.Environment = "development"
	}
	if config.Domain == "" {
		config.Domain = "localhost"
	}
	if config.DbUrl == "" {
		config.DbUrl = "postgres://postgres:password@localhost:5432/postgres?sslmode=disable"
	}

	return config, nil
}
