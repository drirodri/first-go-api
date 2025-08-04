package routes

import (
	"api/internal/handlers"
	"net/http"
)

func SetupHealtheRoute(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("/health", handler.HealthHandler())
}