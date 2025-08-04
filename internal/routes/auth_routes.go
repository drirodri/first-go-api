package routes

import (
	"api/internal/handlers"
	"net/http"
)

func SetupAuthRoutes(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("POST /auth/login", handler.LoginHandler())
}