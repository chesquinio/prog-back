package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	
	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	
	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// Aquí se registrarán los handlers cuando se implementen features
	// ejemplo: r.Mount("/api/v1", handlers.NewHandler(usecase))

	log.Println("Server starting on :8080")
	http.ListenAndServe(":8080", r)
}
