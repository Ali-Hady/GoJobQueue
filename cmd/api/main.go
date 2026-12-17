package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/Ali-Hady/GoJobQueue/internal/api"
	"github.com/Ali-Hady/GoJobQueue/internal/config"
	"github.com/Ali-Hady/GoJobQueue/internal/engine"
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

	logger.Info("starting GoJobQueue", "version", "1.0.0")

	if err := godotenv.Load(); err != nil {
		logger.Warn("error loading .env file, using os env vars instead", "error", err)
	}

	db := queue.NewPostgresDB()
	defer db.Close()

	managerLogger := logger.With("component", "queue_manager")
	manager := engine.NewQueueManager(db, cfg.Engine, managerLogger)

	go manager.Run(context.Background())

	apiLogger := logger.With("component", "API_handler")
	apiHandler := api.NewAPIHandler(db, apiLogger, cfg.HandlerConfig())
	mux := api.NewRouter(apiHandler)
	http.ListenAndServe(os.Getenv("SERVER_ADDR"), mux)
}
