package handler

import (
	"ClearOTC/internal/api/httpx"
	"ClearOTC/internal/apperror"
	"ClearOTC/internal/models"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type userServiceMock struct {
	result  *models.UserRes
	err     error
	called  bool
	gotUser *models.CreateUserParams

	loginResult *models.LoginRes
	loginErr    error
	loginCalled bool
	loginParams *models.LoginParams
}

func (m *userServiceMock) Register(
	ctx context.Context,
	req *models.CreateUserParams,
) (*models.UserRes, error) {
	m.called = true
	m.gotUser = req

	return m.result, m.err
}

func (m *userServiceMock) Login(
	ctx context.Context,
	req *models.LoginParams,
) (*models.LoginRes, error) {
	m.loginCalled = true
	m.loginParams = req

	return m.loginResult, m.loginErr
}

func TestUserHandler_Register(t *testing.T) {
	tests := []struct {
		name          string
		body          string
		serviceResult *models.UserRes
		serviceErr    error
		wantErr       bool
		wantCalled    bool
		statusCode    int
		wantUser      *models.CreateUserParams
	}{
		{
			name: "successful registration",
			body: `{"name":"Test","lastname":"Test","email":"test@example.com","password":"password123"}`,
			serviceResult: &models.UserRes{
				Name:     "Test",
				Lastname: "Test",
				Email:    "test@example.com",
			},
			wantCalled: true,
			statusCode: http.StatusCreated,
			wantUser: &models.CreateUserParams{
				Name:     "Test",
				Lastname: "Test",
				Email:    "test@example.com",
				Password: "password123",
			},
		},
		{
			name:       "invalid JSON",
			body:       `{"name":`,
			wantErr:    true,
			wantCalled: false,
		},
		{
			name:       "service error",
			body:       `{}`,
			serviceErr: errors.New("database error"),
			wantErr:    true,
			wantCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &userServiceMock{
				result: tt.serviceResult,
				err:    tt.serviceErr,
			}

			userHandler := NewUserHandler(mock)

			req := httptest.NewRequest(
				http.MethodPost,
				"/users/register",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()

			err := userHandler.Register(rec, req)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error: %v, got: %v", tt.wantErr, err)
			}

			if mock.called != tt.wantCalled {
				t.Errorf(
					"expected service called: %v, got: %v",
					tt.wantCalled,
					mock.called,
				)
			}

			if tt.statusCode != 0 && rec.Code != tt.statusCode {
				t.Errorf(
					"expected status %d, got %d",
					tt.statusCode,
					rec.Code,
				)
			}

			if tt.serviceResult != nil {
				var got models.UserRes

				if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
					t.Fatalf("failed to decode response body: %v", err)
				}

				if got.ID != tt.serviceResult.ID {
					t.Errorf("expected ID %s, got %s", tt.serviceResult.ID, got.ID)
				}

				if got.Name != tt.serviceResult.Name {
					t.Errorf("expected name %s, got %s", tt.serviceResult.Name, got.Name)
				}

				if got.Lastname != tt.serviceResult.Lastname {
					t.Errorf("expected lastname %s, got %s", tt.serviceResult.Lastname, got.Lastname)
				}

				if got.Email != tt.serviceResult.Email {
					t.Errorf("expected email %s, got %s", tt.serviceResult.Email, got.Email)
				}
			}

			if tt.wantUser != nil {
				if mock.gotUser == nil {
					t.Fatal("expected user params, got nil")
				}

				if *mock.gotUser != *tt.wantUser {
					t.Errorf(
						"expected user params %+v, got %+v",
						tt.wantUser,
						mock.gotUser,
					)
				}
			}
		})
	}
}

func TestUserHandler_Login(t *testing.T) {
	tests := []struct {
		name              string
		body              string
		loginResult       *models.LoginRes
		loginErr          error
		wantStatus        int
		wantToken         string
		wantServiceCalled bool
		wantEmail         string
		wantPassword      string
	}{
		{
			name: "successful login",
			body: `{"email":"test@example.com","password":"password123"}`,
			loginResult: &models.LoginRes{
				AccessToken: "test.jwt.token",
			},
			wantStatus:        http.StatusOK,
			wantToken:         "test.jwt.token",
			wantServiceCalled: true,
			wantEmail:         "test@example.com",
			wantPassword:      "password123",
		},
		{
			name:              "invalid JSON",
			body:              `{"email":`,
			wantStatus:        http.StatusBadRequest,
			wantServiceCalled: false,
		},
		{
			name:              "invalid credentials",
			body:              `{"email":"test@example.com","password":"wrong"}`,
			loginErr:          apperror.ErrInvalidCredentials,
			wantStatus:        http.StatusUnauthorized,
			wantServiceCalled: true,
			wantEmail:         "test@example.com",
			wantPassword:      "wrong",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &userServiceMock{
				loginResult: tt.loginResult,
				loginErr:    tt.loginErr,
			}

			userHandler := NewUserHandler(service)

			req := httptest.NewRequest(
				http.MethodPost,
				"/users/login",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()

			handler := httpx.ErrorMiddleware(userHandler.Login)
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf(
					"expected status %d, got %d",
					tt.wantStatus,
					rec.Code,
				)
			}

			if service.loginCalled != tt.wantServiceCalled {
				t.Errorf(
					"expected service called: %v, got: %v",
					tt.wantServiceCalled,
					service.loginCalled,
				)
			}

			if tt.wantToken != "" {
				var response models.LoginRes

				if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response.AccessToken != tt.wantToken {
					t.Errorf(
						"expected token %q, got %q",
						tt.wantToken,
						response.AccessToken,
					)
				}
			}

			if tt.wantServiceCalled {
				if service.loginParams == nil {
					t.Fatal("expected login params, got nil")
				}

				if service.loginParams.Email != tt.wantEmail {
					t.Errorf(
						"expected email %s, got %s",
						tt.wantEmail,
						service.loginParams.Email,
					)
				}

				if service.loginParams.Password != tt.wantPassword {
					t.Errorf(
						"expected password %s, got %s",
						tt.wantPassword,
						service.loginParams.Password,
					)
				}
			}
		})
	}
}
