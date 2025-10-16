package errors

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func ValidateFieldError(err validator.FieldError) ValidationError {
	switch err.ActualTag() {
	case "required":
		return ValidationError{
			Field:   strings.ToLower(err.Field()),
			Message: fmt.Sprintf("%s field is required", strings.ToLower(err.Field())),
		}

	case "email":
		return ValidationError{
			Field:   strings.ToLower(err.Field()),
			Message: fmt.Sprintf("%s must be a valid email address", strings.ToLower(err.Field())),
		}
	case "min", "max":
		return ValidationError{
			Field:   strings.ToLower(err.Field()),
			Message: fmt.Sprintf("%s must be between %s and %s", strings.ToLower(err.Field()), err.Param(), err.Param()),
		}
	case "gte":
		return ValidationError{
			Field:   strings.ToLower(err.Field()),
			Message: fmt.Sprintf("%s must be greater than or equal to %s", strings.ToLower(err.Field()), err.Param()),
		}
	case "lte":
		return ValidationError{
			Field:   strings.ToLower(err.Field()),
			Message: fmt.Sprintf("%s must be less than or equal to %s", strings.ToLower(err.Field()), err.Param()),
		}
	case "lt": // The date validation for "less than"
		return ValidationError{
			Field:   strings.ToLower(err.Field()),
			Message: fmt.Sprintf("%s must be in the past", strings.ToLower(err.Field())),
		}
	default:
		return ValidationError{
			Field:   strings.ToLower(err.Field()),
			Message: fmt.Sprintf("Validation failed on the '%s' tag", err.ActualTag()),
		}
	}
}

func ValidationErrors(err error) []ValidationError {
	var resp []ValidationError

	if fieldErrors, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range fieldErrors {
			resp = append(resp, ValidateFieldError(fieldErr))
		}
	}
	return resp
}
