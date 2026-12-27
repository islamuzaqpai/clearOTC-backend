package service

import (
	"ClearOTC/internal/apperror"
	"ClearOTC/internal/models"
	"ClearOTC/internal/utils"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testSecretKey = "test-secret-key-for-clearotc"

type userRepositoryMock struct {
	createErr error
	getUser   *models.User
	getErr    error

	createCalled int
	getCalled    int
	createdUser  *models.User
}

func (m *userRepositoryMock) Create(ctx context.Context, user *models.User) error {
	m.createCalled++
	m.createdUser = user

	if m.createErr != nil {
		return m.createErr
	}

	user.ID = uuid.New()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	return nil
}

func (m *userRepositoryMock) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	m.getCalled++

	if m.getErr != nil {
		return nil, m.getErr
	}

	return m.getUser, nil
}

func TestUserService_Register(t *testing.T) {
	tests := []struct {
		name       string
		req        *models.CreateUserParams
		repoErr    error
		wantErr    bool
		wantCalled int
	}{
		{
			name: "successful registration",
			req: &models.CreateUserParams{
				Name:     "Test",
				Lastname: "User",
				Email:    "test@example.com",
				Password: "password123",
			},
			wantCalled: 1,
		},
		{
			name:       "validation error",
			req:        &models.CreateUserParams{},
			wantErr:    true,
			wantCalled: 0,
		},
		{
			name: "repository error",
			req: &models.CreateUserParams{
				Name:     "Test",
				Lastname: "User",
				Email:    "test@example.com",
				Password: "password123",
			},
			repoErr:    errors.New("database error"),
			wantErr:    true,
			wantCalled: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &userRepositoryMock{
				createErr: tt.repoErr,
			}

			svc := NewUserService(repo, testSecretKey)

			result, err := svc.Register(context.Background(), tt.req)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error: %v, got: %v", tt.wantErr, err)
			}

			if repo.createCalled != tt.wantCalled {
				t.Fatalf("expected Create called %d times, got %d",
					tt.wantCalled, repo.createCalled)
			}

			if tt.wantErr {
				return
			}

			if result == nil {
				t.Fatal("expected user response, got nil")
			}

			if result.Name != tt.req.Name {
				t.Errorf("expected name %q, got %q", tt.req.Name, result.Name)
			}

			if result.Lastname != tt.req.Lastname {
				t.Errorf("expected lastname %q, got %q", tt.req.Lastname, result.Lastname)
			}

			if result.Email != tt.req.Email {
				t.Errorf("expected email %q, got %q", tt.req.Email, result.Email)
			}

			if result.ID == uuid.Nil {
				t.Error("expected generated user ID")
			}

			if repo.createdUser == nil {
				t.Fatal("expected repository to receive user")
			}

			if err := utils.ComparePassword(
				repo.createdUser.PasswordHash,
				tt.req.Password,
			); err != nil {
				t.Errorf("password was not hashed correctly: %v", err)
			}
		})
	}
}

func TestUserService_Login(t *testing.T) {
	passwordHash, err := utils.HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}

	repoFailure := errors.New("database connection error")

	tests := []struct {
		name     string
		user     *models.User
		repoErr  error
		password string
		wantErr  error
	}{
		{
			name: "successful login",
			user: &models.User{
				ID:           uuid.New(),
				Email:        "test@example.com",
				PasswordHash: passwordHash,
			},
			password: "password123",
		},
		{
			name:     "user not found",
			repoErr:  apperror.ErrUserNotFound,
			password: "password123",
			wantErr:  apperror.ErrInvalidCredentials,
		},
		{
			name: "incorrect password",
			user: &models.User{
				ID:           uuid.New(),
				Email:        "test@example.com",
				PasswordHash: passwordHash,
			},
			password: "wrongpassword",
			wantErr:  apperror.ErrInvalidCredentials,
		},
		{
			name:     "repository error",
			repoErr:  repoFailure,
			password: "password123",
			wantErr:  repoFailure,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &userRepositoryMock{
				getUser: tt.user,
				getErr:  tt.repoErr,
			}

			svc := NewUserService(repo, testSecretKey)

			result, err := svc.Login(context.Background(), &models.LoginParams{
				Email:    "test@example.com",
				Password: tt.password,
			})

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}

				if result != nil {
					t.Error("expected nil result on error")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if result == nil || result.AccessToken == "" {
				t.Fatal("expected access token")
			}

			parsedToken, err := jwt.Parse(
				result.AccessToken,
				func(token *jwt.Token) (any, error) {
					if token.Method != jwt.SigningMethodHS256 {
						return nil, fmt.Errorf(
							"unexpected signing method: %v",
							token.Header["alg"],
						)
					}

					return []byte(testSecretKey), nil
				},
			)

			if err != nil {
				t.Fatalf("failed to parse JWT: %v", err)
			}

			if !parsedToken.Valid {
				t.Error("expected valid JWT")
			}
		})
	}
}
