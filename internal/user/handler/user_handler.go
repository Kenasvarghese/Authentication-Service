package handler

import (
	"github.com/go-chi/chi/v5"
)

type userHandler struct {
}

// NewUserHandler creates a new user handler.
func NewUserHandler(r chi.Router) {
	_ = &userHandler{}
}
