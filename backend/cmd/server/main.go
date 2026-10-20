package main

import (
	"log"

	"github.com/IT-TEPPEN/auth/internal/config"
	"github.com/IT-TEPPEN/auth/internal/interfaces/httpapi"
)

func main() {
	cfg := config.Load()
	router := httpapi.NewRouter(cfg)

	log.Printf("Starting server on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
