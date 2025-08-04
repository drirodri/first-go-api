package handlers

import (
	"api/internal/store"
	"database/sql"
)

type Handler struct {
	// DB instance
	DB *sql.DB
	// Query stores
	Queries *store.Queries
	SecretKey []byte
}

func NewHandlers(db *sql.DB, queries *store.Queries, secretKey string) *Handler {
	return &Handler{
		DB: db,
		Queries: queries,
		SecretKey: []byte(secretKey),
	}
}