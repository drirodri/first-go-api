package handlers

import (
	"api/dtos"
	"api/internal/store"
	"api/internal/utils"
	"api/models"
	"encoding/json"
	"log"
	"net/http"
)

func (h *Handler) CreateUserHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var req dtos.CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		userRole, err := models.UserRoleFromString(req.Role)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid user role")
			return
		}


		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Error while hashing password")
			return
		}

		_, err = h.Queries.CreateUser(ctx, store.CreateUserParams{
			Username: req.Username,
			Email: req.Email,
			Password: hashedPassword,
			Role: string(userRole),
		})

		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Error creating user")
			return
		}

		utils.RespondWithSuccess(w, http.StatusCreated, "User created", req.Username)
	}
}

func (h *Handler) GetUsersHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		var req dtos.GetUsersRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		claims, err := utils.ValidateJWT(req.Token, h.SecretKey)
		if err != nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Invalid token")
			return
		}

		if claims.Role != "admin" {
			log.Print(claims.Role)
			utils.RespondWithError(w, http.StatusUnauthorized, "Admin privileges required")
			return
		}

		users, err := h.Queries.ListUsers(ctx)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed listing users")
			return
		}

		log.Printf("Listing users for admin: %s", claims.Username)
		utils.RespondWithSuccess(w, http.StatusOK, "Listing all users", users)
	}
}