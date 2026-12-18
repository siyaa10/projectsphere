package util

import (
	"errors"
	"net/http"
)

// AppError represents a structured application error safe to return to API clients.
type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	StatusCode int    `json:"-"`
	Err        error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// NewBadRequestError creates a 400 Bad Request AppError.
func NewBadRequestError(code, message string) *AppError {
	return &AppError{Code: code, Message: message, StatusCode: http.StatusBadRequest}
}

// NewUnauthorizedError creates a 401 Unauthorized AppError.
func NewUnauthorizedError(code, message string) *AppError {
	return &AppError{Code: code, Message: message, StatusCode: http.StatusUnauthorized}
}

// NewForbiddenError creates a 403 Forbidden AppError.
func NewForbiddenError(code, message string) *AppError {
	return &AppError{Code: code, Message: message, StatusCode: http.StatusForbidden}
}

// NewNotFoundError creates a 404 Not Found AppError.
func NewNotFoundError(code, message string) *AppError {
	return &AppError{Code: code, Message: message, StatusCode: http.StatusNotFound}
}

// NewConflictError creates a 409 Conflict AppError.
func NewConflictError(code, message string) *AppError {
	return &AppError{Code: code, Message: message, StatusCode: http.StatusConflict}
}

// NewInternalError creates a 500 Internal Server Error without leaking internal details.
func NewInternalError(err error) *AppError {
	return &AppError{
		Code:       "INTERNAL_ERROR",
		Message:    "An internal server error occurred",
		StatusCode: http.StatusInternalServerError,
		Err:        err,
	}
}

// AsAppError extracts an *AppError from err or wraps unknown errors as InternalError.
func AsAppError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return NewInternalError(err)
}
