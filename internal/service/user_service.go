package service

import (
	"ClearOTC/internal/apperror"
	"ClearOTC/internal/auth"
	"ClearOTC/internal/models"
	"ClearOTC/internal/utils"
	"context"
	"errors"
	"fmt"
	"strings"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
}

type UserService struct {
	repository UserRepository
	secretKey  string
}

func NewUserService(repository UserRepository, secretKey string) *UserService {
	return &UserService{repository: repository, secretKey: secretKey}
}

func (s *UserService) Register(ctx context.Context, req *models.CreateUserParams) (*models.UserRes, error) {
	if err := utils.ValidateRegister(req); err != nil {
		return nil, fmt.Errorf("validate registration: %w", err)
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &models.User{
		Name:         strings.TrimSpace(req.Name),
		Lastname:     strings.TrimSpace(req.Lastname),
		Email:        strings.TrimSpace(req.Email),
		PasswordHash: hashedPassword,
	}

	if err := s.repository.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return &models.UserRes{
		ID:        user.ID,
		Name:      user.Name,
		Lastname:  user.Lastname,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func (s *UserService) Login(ctx context.Context, req *models.LoginParams) (*models.LoginRes, error) {
	user, err := s.repository.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, apperror.ErrUserNotFound) {
			return nil, apperror.ErrInvalidCredentials
		}

		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	if err := utils.ComparePassword(user.PasswordHash, req.Password); err != nil {
		return nil, apperror.ErrInvalidCredentials
	}

	claims := auth.NewClaims(user.ID)
	token, err := auth.GenerateJWT(claims, s.secretKey)
	if err != nil {
		return nil, fmt.Errorf("failed to generate JWT: %w", err)
	}

	return &models.LoginRes{AccessToken: token}, nil
}
