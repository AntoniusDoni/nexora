package http

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/your-org/nexora/internal/pkg/errs"
)

// ErrorResponse represents the error response structure.
type ErrorResponse struct {
	Success bool        `json:"success"`
	Error   ErrorDetail `json:"error"`
}

// ErrorDetail contains error details.
type ErrorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// CustomHTTPErrorHandler handles all errors in a centralized way.
func CustomHTTPErrorHandler(err error, c echo.Context) {
	if c.Response().Committed {
		return
	}

	var (
		code    = http.StatusInternalServerError
		errCode = errs.CodeInternal
		message = "An unexpected error occurred"
		details map[string]string
	)

	var appErr *errs.AppError
	var echoErr *echo.HTTPError

	switch {
	case errors.As(err, &appErr):
		code = appErr.HTTPCode
		errCode = appErr.Code
		message = appErr.Message
		details = appErr.Details

	case errors.As(err, &echoErr):
		code = echoErr.Code
		errCode = "HTTP_ERROR"
		if msg, ok := echoErr.Message.(string); ok {
			message = msg
		} else {
			message = http.StatusText(code)
		}

	default:
		// Log unexpected errors
		c.Logger().Error(err)
	}

	response := ErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    errCode,
			Message: message,
			Details: details,
		},
	}

	if err := c.JSON(code, response); err != nil {
		c.Logger().Error(err)
	}
}
