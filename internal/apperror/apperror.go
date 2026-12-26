package apperror

import "errors"

var (
	// Validation errors
	ErrRequiredField   = errors.New("required field is empty")
	ErrInvalidEmail    = errors.New("invalid email format")
	ErrInvalidPassword = errors.New("invalid password")
	ErrInvalidInput    = errors.New("invalid input")

	// User errors
	ErrEmailAlreadyExists  = errors.New("email already exists")
	ErrWalletAlreadyExists = errors.New("wallet already exists")
	ErrUserNotFound        = errors.New("user not found")

	// Authentication and authorization errors
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")

	// Internal errors
	ErrInternal = errors.New("internal server error")
)
