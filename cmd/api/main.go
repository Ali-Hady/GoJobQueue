package main

import (
	"log/slog"
	"os"

	"github.com/Ali-Hady/GoJobQueue/internal/config"
	"github.com/Ali-Hady/GoJobQueue/internal/queue"
	"github.com/BurntSushi/toml"
	"github.com/joho/godotenv"
)

func main() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(handler)

	slog.SetDefault(logger)

	var cfg config.Config
	if _, err := toml.DecodeFile("config.toml", &cfg); err != nil {
		logger.Error("failed to decode config file", "error", err)
		os.Exit(1)
	}

	if err := godotenv.Load(); err != nil {
		logger.Warn("error loading .env file, using os env vars instead", "error", err)
	}

	db := queue.NewPostgresDB()
	defer db.Close()

	// managerLogger := logger.With("component", "queue_manager")
	// manager := engine.NewQueueManager(db, config.Engine, managerLogger)
}
