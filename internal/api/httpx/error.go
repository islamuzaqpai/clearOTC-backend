package httpx

import (
	"ClearOTC/internal/apperror"
	"errors"
	"net/http"
)

type AppHandler func(w http.ResponseWriter, r *http.Request) error

func ErrorMiddleware(handler AppHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := handler(w, r)

		if err != nil {
			HandleError(w, err)
		}
	})
}

func HandleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperror.ErrEmailAlreadyExists):
		WriteError(w, http.StatusConflict, "Email already exists")

	case errors.Is(err, apperror.ErrWalletAlreadyExists):
		WriteError(w, http.StatusConflict, "Wallet already exists")

	case errors.Is(err, apperror.ErrUserNotFound):
		WriteError(w, http.StatusNotFound, "User not found")

	case errors.Is(err, apperror.ErrInvalidCredentials):
		WriteError(w, http.StatusUnauthorized, "Invalid credentials")

	case errors.Is(err, apperror.ErrUnauthorized):
		WriteError(w, http.StatusUnauthorized, "Unauthorized")

	case errors.Is(err, apperror.ErrForbidden):
		WriteError(w, http.StatusForbidden, "Forbidden")

	case errors.Is(err, apperror.ErrInvalidInput):
		WriteError(w, http.StatusBadRequest, "Invalid input")
	case errors.Is(err, apperror.ErrRequiredField),
		errors.Is(err, apperror.ErrInvalidEmail),
		errors.Is(err, apperror.ErrInvalidPassword):
		WriteError(w, http.StatusBadRequest, "Invalid input")

	default:
		WriteError(w, http.StatusInternalServerError, "Internal Server Error")
	}
}
