package routes

import (
	"api/internal/handlers"
	"net/http"
)

func SetupRoutes(mux *http.ServeMux, handler *handlers.Handler) {
	SetupHealtheRoute(mux, handler)
	SetupUserRoutes(mux, handler)
	SetupAuthRoutes(mux, handler)
	SetupBlogRoutes(mux, handler)
}