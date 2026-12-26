package httpx

import (
	"ClearOTC/internal/apperror"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestErrorMiddleware(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		statusCode int
	}{
		{
			name:       "status created",
			err:        nil,
			statusCode: http.StatusCreated,
		},
		{
			name:       "internal server error",
			err:        errors.New("unexpected error"),
			statusCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/users/register", nil)
			rec := httptest.NewRecorder()

			handler := func(w http.ResponseWriter, r *http.Request) error {
				if tt.err == nil {
					w.WriteHeader(http.StatusCreated)
				}
				return tt.err
			}

			middleware := ErrorMiddleware(handler)
			middleware.ServeHTTP(rec, req)

			if rec.Code != tt.statusCode {
				t.Errorf("expected status %d, got %d", tt.statusCode, rec.Code)
			}
		})
	}
}

func TestHandleError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		statusCode int
		message    string
	}{
		{
			name:       "email already exists",
			err:        apperror.ErrEmailAlreadyExists,
			statusCode: http.StatusConflict,
			message:    "Email already exists",
		},
		{
			name:       "unknown error",
			err:        errors.New("unexpected error"),
			statusCode: http.StatusInternalServerError,
			message:    "Internal Server Error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			HandleError(rec, tt.err)

			if rec.Code != tt.statusCode {
				t.Errorf("expected status %d, got %d", tt.statusCode, rec.Code)
			}

			var body map[string]string
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode response body: %v", err)
			}

			if body["message"] != tt.message {
				t.Errorf("expected message %q, got %q", tt.message, body["message"])
			}
		})
	}
}
