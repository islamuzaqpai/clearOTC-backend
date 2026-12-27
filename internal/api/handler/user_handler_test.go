package handler

import (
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
}

func (m *userServiceMock) Register(ctx context.Context, req *models.CreateUserParams) (*models.UserRes, error) {
	m.called = true
	m.gotUser = req

	return m.result, m.err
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

			handler := NewUserHandler(mock)

			req := httptest.NewRequest(
				http.MethodPost,
				"/users/register",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()

			err := handler.Register(rec, req)

			if (err != nil) != tt.wantErr {
				t.Fatalf("expected error: %v, got: %v", tt.wantErr, err)
			}

			if mock.called != tt.wantCalled {
				t.Errorf("expected service called: %v, got: %v", tt.wantCalled, mock.called)
			}

			if tt.statusCode != 0 && rec.Code != tt.statusCode {
				t.Errorf("expected status %d, got %d", tt.statusCode, rec.Code)
			}

			if tt.name == "successful registration" {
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
					t.Errorf("expected user params %+v, got %+v", tt.wantUser, mock.gotUser)
				}
			}
		})
	}
}
