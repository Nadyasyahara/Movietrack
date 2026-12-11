package model

import (
	"errors"
	"fmt"
	"net/http"
)

// Common sentinel errors mapped cleanly to HTTP status codes in handlers.
var (
	ErrNotFound     = errors.New("resource not found")
	ErrConflict     = errors.New("resource already exists")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrBadRequest   = errors.New("bad request")
)

// AppError wraps an HTTP-safe error message with a status code and underlying cause.
type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// NewAppError builds an AppError with the given status code, message, and optional cause.
func NewAppError(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// BadRequestError constructs a 400 AppError wrapping ErrBadRequest.
func BadRequestError(message string) *AppError {
	return NewAppError(http.StatusBadRequest, message, ErrBadRequest)
}

// UnauthorizedError constructs a 401 AppError wrapping ErrUnauthorized.
func UnauthorizedError(message string) *AppError {
	return NewAppError(http.StatusUnauthorized, message, ErrUnauthorized)
}

// ForbiddenError constructs a 403 AppError wrapping ErrForbidden.
func ForbiddenError(message string) *AppError {
	return NewAppError(http.StatusForbidden, message, ErrForbidden)
}

// NotFoundError constructs a 404 AppError wrapping ErrNotFound.
func NotFoundError(message string) *AppError {
	return NewAppError(http.StatusNotFound, message, ErrNotFound)
}

// ConflictError constructs a 409 AppError wrapping ErrConflict.
func ConflictError(message string) *AppError {
	return NewAppError(http.StatusConflict, message, ErrConflict)
}
