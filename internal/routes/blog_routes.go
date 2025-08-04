package routes

import (
	"api/internal/handlers"
	"net/http"
)

func SetupBlogRoutes(mux *http.ServeMux, handler *handlers.Handler) {
	mux.HandleFunc("POST /blog/post", handler.CreateBlogHandler())
}