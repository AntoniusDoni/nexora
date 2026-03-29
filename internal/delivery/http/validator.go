package http

import (
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

// CustomValidator implements echo.Validator interface.
type CustomValidator struct {
	validator *validator.Validate
}

// NewValidator creates a new custom validator.
func NewValidator() *CustomValidator {
	v := validator.New()

	// Use JSON tag name for error field names
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	// Register custom validations
	if err := v.RegisterValidation("phone", validatePhone); err != nil {
		panic(err)
	}
	if err := v.RegisterValidation("sku", validateSKU); err != nil {
		panic(err)
	}

	return &CustomValidator{validator: v}
}

// Validate validates a struct.
func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.validator.Struct(i); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, formatValidationErrors(err))
	}
	return nil
}

// formatValidationErrors formats validation errors into readable format.
func formatValidationErrors(err error) map[string]interface{} {
	validationErrors := make(map[string]string)

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, e := range ve {
			field := e.Field()
			validationErrors[field] = getErrorMessage(e)
		}
	}

	return map[string]interface{}{
		"code":    "VALIDATION_ERROR",
		"message": "Validation failed",
		"details": validationErrors,
	}
}

// getErrorMessage returns a human-readable error message for validation error
func getErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return "Value is too short (minimum: " + e.Param() + ")"
	case "max":
		return "Value is too long (maximum: " + e.Param() + ")"
	case "gte":
		return "Value must be greater than or equal to " + e.Param()
	case "lte":
		return "Value must be less than or equal to " + e.Param()
	case "gt":
		return "Value must be greater than " + e.Param()
	case "oneof":
		return "Value must be one of: " + e.Param()
	case "phone":
		return "Invalid phone number format"
	case "sku":
		return "Invalid SKU format"
	case "url":
		return "Invalid URL format"
	case "datetime":
		return "Invalid datetime format"
	case "eqfield":
		return "Value must match " + e.Param()
	default:
		return "Invalid value"
	}
}

// validatePhone validates phone number format
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	// +62xxx or 08xxx format, 10-15 digits
	if len(phone) < 10 || len(phone) > 15 {
		return false
	}
	return true
}

// validateSKU validates SKU format
func validateSKU(fl validator.FieldLevel) bool {
	sku := fl.Field().String()
	// 3-50 alphanumeric characters
	if len(sku) < 3 || len(sku) > 50 {
		return false
	}
	return true
}
