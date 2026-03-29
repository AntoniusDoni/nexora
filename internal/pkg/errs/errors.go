package errs

import (
	"errors"
	"fmt"
	"net/http"
)

// Error codes
const (
	CodeValidation    = "VALIDATION_ERROR"
	CodeUnauthorized  = "UNAUTHORIZED"
	CodeForbidden     = "FORBIDDEN"
	CodeNotFound      = "NOT_FOUND"
	CodeConflict      = "CONFLICT"
	CodeInternal      = "INTERNAL_ERROR"
	CodeBadRequest    = "BAD_REQUEST"
	CodeUnprocessable = "UNPROCESSABLE_ENTITY"
)

// AppError represents an application error
type AppError struct {
	HTTPCode int               `json:"-"`
	Code     string            `json:"code"`
	Message  string            `json:"message"`
	Details  map[string]string `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

// NewAppError creates a new application error
func NewAppError(httpCode int, code, message string) *AppError {
	return &AppError{
		HTTPCode: httpCode,
		Code:     code,
		Message:  message,
	}
}

// NewValidationError creates a validation error
func NewValidationError(field, message string) *AppError {
	return &AppError{
		HTTPCode: http.StatusBadRequest,
		Code:     CodeValidation,
		Message:  fmt.Sprintf("Validation failed: %s", message),
		Details:  map[string]string{field: message},
	}
}

// NewValidationErrors creates a validation error with multiple field errors
func NewValidationErrors(details map[string]string) *AppError {
	return &AppError{
		HTTPCode: http.StatusBadRequest,
		Code:     CodeValidation,
		Message:  "Validation failed",
		Details:  details,
	}
}

// NewUnauthorizedError creates an unauthorized error
func NewUnauthorizedError(message string) *AppError {
	if message == "" {
		message = "Unauthorized"
	}
	return &AppError{
		HTTPCode: http.StatusUnauthorized,
		Code:     CodeUnauthorized,
		Message:  message,
	}
}

// NewForbiddenError creates a forbidden error
func NewForbiddenError(message string) *AppError {
	if message == "" {
		message = "Access denied"
	}
	return &AppError{
		HTTPCode: http.StatusForbidden,
		Code:     CodeForbidden,
		Message:  message,
	}
}

// NewNotFoundError creates a not found error
func NewNotFoundError(resource string) *AppError {
	message := "Resource not found"
	if resource != "" {
		message = fmt.Sprintf("%s not found", resource)
	}
	return &AppError{
		HTTPCode: http.StatusNotFound,
		Code:     CodeNotFound,
		Message:  message,
	}
}

// NewConflictError creates a conflict error (e.g., duplicate entry)
func NewConflictError(message string) *AppError {
	if message == "" {
		message = "Resource already exists"
	}
	return &AppError{
		HTTPCode: http.StatusConflict,
		Code:     CodeConflict,
		Message:  message,
	}
}

// NewBadRequestError creates a bad request error
func NewBadRequestError(message string) *AppError {
	if message == "" {
		message = "Bad request"
	}
	return &AppError{
		HTTPCode: http.StatusBadRequest,
		Code:     CodeBadRequest,
		Message:  message,
	}
}

// NewInternalError creates an internal server error
func NewInternalError(message string) *AppError {
	if message == "" {
		message = "Internal server error"
	}
	return &AppError{
		HTTPCode: http.StatusInternalServerError,
		Code:     CodeInternal,
		Message:  message,
	}
}

// IsNotFoundError checks if error is a not found error.
func IsNotFoundError(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == CodeNotFound
	}
	return false
}

// IsValidationError checks if error is a validation error.
func IsValidationError(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == CodeValidation
	}
	return false
}

// IsUnauthorizedError checks if error is an unauthorized error.
func IsUnauthorizedError(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == CodeUnauthorized
	}
	return false
}
