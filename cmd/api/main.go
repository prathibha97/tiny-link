package main

import (
	"log"
	"net/http"

	"github.com/prathibha97/tiny-link/internal/shortener"
	"github.com/prathibha97/tiny-link/internal/shortener/memory"
)

func main() {
	repo := memory.NewRepository()
	store := shortener.NewService(repo)
	handler := shortener.NewHandler(store, "http://localhost:8080")

	mux := http.NewServeMux()

	handler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	log.Println("URL shortener listening on :8080")

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
