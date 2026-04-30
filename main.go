package main

import (
	"log"
	"net/http"
	"os"

	"stockai2api/internal/config"
	"stockai2api/internal/handler"
	"stockai2api/internal/middleware"
)

func main() {
	cfg := config.Load()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.Health)
	mux.HandleFunc("/v1/models", handler.Models)
	mux.HandleFunc("/v1/chat/completions", middleware.Auth(cfg)(handler.ChatCompletions(cfg)))

	port := cfg.Port
	if port == "" {
		port = "8267"
	}

	log.Printf("StockAI2API starting on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
