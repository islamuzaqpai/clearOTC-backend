package handler

import (
	"ClearOTC/internal/api/httpx"
	"ClearOTC/internal/apperror"
	"ClearOTC/internal/models"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type UserService interface {
	Register(ctx context.Context, req *models.CreateUserParams) (*models.UserRes, error)
	Login(ctx context.Context, req *models.LoginParams) (*models.LoginRes, error)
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

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) error {
	var req models.LoginParams

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return fmt.Errorf("%w: %v", apperror.ErrInvalidInput, err)
	}

	res, err := h.service.Login(r.Context(), &req)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, res)
	return nil
}
