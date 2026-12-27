package handler

import (
	"ClearOTC/internal/api/httpx"
	"ClearOTC/internal/models"
	"context"
	"encoding/json"
	"net/http"
)

type UserService interface {
	Register(ctx context.Context, req *models.CreateUserParams) (*models.UserRes, error)
}

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) error {
	var req models.CreateUserParams

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidInput, err)
	}

	res, err := h.service.Register(r.Context(), &req)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusCreated, res)
	return nil
}
