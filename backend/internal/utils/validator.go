package utils

import (
	"fmt"
	"regexp"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var (
	isoCurrencyRegex = regexp.MustCompile(`^[A-Z]{3}$`)
	numericPinRegex  = regexp.MustCompile(`^\d{6}$`)
)

func InitCustomValidators() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		_ = v.RegisterValidation("iso_currency", func(fl validator.FieldLevel) bool {
			return isoCurrencyRegex.MatchString(fl.Field().String())
		})

		_ = v.RegisterValidation("auth_pin", func(fl validator.FieldLevel) bool {
			return numericPinRegex.MatchString(fl.Field().String())
		})
	}
}

func FormatValidationError(err error) string {
	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, fe := range ve {
			switch fe.Tag() {
			case "required":
				return fmt.Sprintf("Field %s is required", fe.Field())
			case "len":
				return fmt.Sprintf("Field %s must be %s characters long", fe.Field(), fe.Param())
			case "numeric":
				return fmt.Sprintf("Field %s must contain digits only", fe.Field())
			case "email":
				return "Invalid email format"
			case "min":
				return fmt.Sprintf("Field %s must be at least %s characters", fe.Field(), fe.Param())
			case "max":
				return fmt.Sprintf("Field %s must be at most %s characters", fe.Field(), fe.Param())
			case "gte":
				return fmt.Sprintf("Field %s must be greater than or equal to %s", fe.Field(), fe.Param())
			case "lte":
				return fmt.Sprintf("Field %s must be less than or equal to %s", fe.Field(), fe.Param())
			case "iso_currency":
				return fmt.Sprintf("Field %s must be a 3-letter uppercase ISO 4217 code (e.g., IDR, USD, EUR)", fe.Field())
			case "auth_pin":
				return fmt.Sprintf("Authorization PIN in %s must be exactly 6 digits", fe.Field())
			}
		}
	}
	return err.Error()
}
