package handlers

import (
	"api/dtos"
	"api/internal/store"
	"api/internal/utils"
	"encoding/json"
	"net/http"
)

func (h *Handler) CreateBlogHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var req dtos.CreateBlogRequest

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			utils.RespondWithError(w, http.StatusBadRequest,  "Invalid request payload")
			return
		}

		if req.Token == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Token is required")
			return
		}

		claims, err := utils.ValidateJWT(req.Token, h.SecretKey)
		if err != nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		blog, err := h.Queries.CreateBlog(ctx, store.CreateBlogParams{
			Title: req.Title,
			Content: req.Content,
			UserID: int32(claims.UserID),
		})

		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Error creating blog")
			return
		}

		utils.RespondWithSuccess(w, http.StatusCreated, "Blog created", blog)
	}
}