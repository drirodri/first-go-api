package handlers

import (
	"api/dtos"
	"api/internal/utils"
	"encoding/json"
	"log"
	"net/http"
)

func (h *Handler) LoginHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var req dtos.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req) ; err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		user, err := h.Queries.GetUserByUsername(ctx, req.Username)
		if err != nil || !utils.ComparePassword(user.Password, req.Password) {
			utils.RespondWithError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}
		
		token, err := utils.GenerateJWT(int64(user.ID), user.Username, user.Role, h.SecretKey)

		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Error generating token")
			return
		}

		resp := dtos.LoginResponse {
			Username: user.Username,
			Email: user.Email,
			Token: token,
		}

		log.Printf("Successful login for user: %s - %v", user.Username, user.Role)
		utils.RespondWithSuccess(w, http.StatusOK, "Logged in", resp)
	}
}