package main

import (
	"log"
	"net/http"

	"github.com/Tigr195/Aibolit/internal/config"
	"github.com/Tigr195/Aibolit/internal/handler"
	"github.com/Tigr195/Aibolit/internal/repository"
	"github.com/Tigr195/Aibolit/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	store, err := repository.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}
	defer store.Close()

	svc := service.New(store, cfg.NextTakingsWindow)
	h := handler.New(svc)

	log.Printf("listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, h.Routes()))
}
