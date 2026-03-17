package main

import (
	"log"
	"net/http"

	"go-api-service/handlers"
)

func main() {
	store := handlers.NewUserStore()
	handler := handlers.NewHandler(store)

	mux := http.NewServeMux()
	mux.Handle("/users", handler)
	mux.Handle("/users/", handler)

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	log.Println("Starting Go API service on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
