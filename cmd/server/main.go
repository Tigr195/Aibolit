package main

import (
	"go.uber.org/zap"
	"net/http"

	"github.com/Tigr195/Aibolit/internal/config"
	"github.com/Tigr195/Aibolit/internal/handler"
	"github.com/Tigr195/Aibolit/internal/logger"
	"github.com/Tigr195/Aibolit/internal/repository"
	"github.com/Tigr195/Aibolit/internal/service"
)

func main() {
	log := logger.NewLoggerMust(logger.NewConfigMust())
	defer log.Close()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("config", zap.Error(err))
	}

	store, err := repository.New(cfg.DBPath)
	if err != nil {
		log.Fatal("storage", zap.Error(err))
	}
	defer store.Close()

	svc := service.New(store, cfg.NextTakingsWindow)
	h := handler.New(svc, log.Logger)

	log.Info("listening", zap.String("port", cfg.Port))
	if err := http.ListenAndServe(":"+cfg.Port, h.Routes()); err != nil {
		log.Fatal("server stopped", zap.Error(err))
	}
}
