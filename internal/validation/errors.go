package validation

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

func FormatErrors(err error) map[string]string {
	errors := make(map[string]string)

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return errors
	}

	for _, fieldErr := range validationErrors {
		field := strings.ToLower(fieldErr.Field())

		switch fieldErr.Tag() {
		case "required":
			errors[field] = "this field is required"

		case "email":
			errors[field] = "must be a valid email"

		case "min":
			errors[field] = "must be at least " + fieldErr.Param() + " characters"

		case "max":
			errors[field] = "must not exceed " + fieldErr.Param() + " characters"
		}
	}

	return errors
}
