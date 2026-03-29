package response

import (
	"time"
)

// Meta holds metadata for API responses
type Meta struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

// Pagination holds pagination info in response
type Pagination struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

// Response is the standard API response wrapper
type Response struct {
	Meta Meta        `json:"meta"`
	Data interface{} `json:"data,omitempty"`
}

// ListResponse is the standard API response for paginated list
type ListResponse struct {
	Meta       Meta        `json:"meta"`
	Data       interface{} `json:"data"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

// ErrorDetail holds error details
type ErrorDetail struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

// ErrorResponse is the standard error response
type ErrorResponse struct {
	Meta   Meta          `json:"meta"`
	Errors []ErrorDetail `json:"errors,omitempty"`
}

// NewMeta creates a new Meta with current timestamp
func NewMeta(code int, message string) Meta {
	return Meta{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

// Success creates a success response
func Success(data interface{}, message string) Response {
	if message == "" {
		message = "Success"
	}
	return Response{
		Meta: NewMeta(200, message),
		Data: data,
	}
}

// Created creates a 201 created response
func Created(data interface{}, message string) Response {
	if message == "" {
		message = "Created successfully"
	}
	return Response{
		Meta: NewMeta(201, message),
		Data: data,
	}
}

// List creates a paginated list response
func List(data interface{}, page, perPage int, totalItems int64, message string) ListResponse {
	if message == "" {
		message = "Success"
	}

	totalPages := int(totalItems) / perPage
	if int(totalItems)%perPage > 0 {
		totalPages++
	}

	return ListResponse{
		Meta: NewMeta(200, message),
		Data: data,
		Pagination: &Pagination{
			Page:       page,
			PerPage:    perPage,
			TotalItems: totalItems,
			TotalPages: totalPages,
		},
	}
}

// Error creates an error response
func Error(code int, message string, errors []ErrorDetail) ErrorResponse {
	return ErrorResponse{
		Meta:   NewMeta(code, message),
		Errors: errors,
	}
}

// BadRequest creates a 400 bad request response
func BadRequest(message string, errors []ErrorDetail) ErrorResponse {
	if message == "" {
		message = "Bad request"
	}
	return Error(400, message, errors)
}

// Unauthorized creates a 401 unauthorized response
func Unauthorized(message string) ErrorResponse {
	if message == "" {
		message = "Unauthorized"
	}
	return Error(401, message, nil)
}

// Forbidden creates a 403 forbidden response
func Forbidden(message string) ErrorResponse {
	if message == "" {
		message = "Forbidden"
	}
	return Error(403, message, nil)
}

// NotFound creates a 404 not found response
func NotFound(message string) ErrorResponse {
	if message == "" {
		message = "Resource not found"
	}
	return Error(404, message, nil)
}

// InternalError creates a 500 internal error response
func InternalError(message string) ErrorResponse {
	if message == "" {
		message = "Internal server error"
	}
	return Error(500, message, nil)
}
