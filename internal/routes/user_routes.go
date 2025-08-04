package routes

import (
	"api/internal/handlers"
	"net/http"
)

func SetupUserRoutes(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("POST /user/register", handler.CreateUserHandler())
	mux.HandleFunc("GET /user/users", handler.GetUsersHandler())
}