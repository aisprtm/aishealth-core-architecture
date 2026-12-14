package utils

import (
	"errors"
	"testing"

	"github.com/go-playground/validator/v10"
)

type TestStruct struct {
	Name string `validate:"required"`
	Age  int    `validate:"min=18"`
}

func TestFormatValidationError(t *testing.T) {
	validate := validator.New()

	t.Run("returns clean message for required field", func(t *testing.T) {
		obj := TestStruct{Age: 20}
		err := validate.Struct(obj)

		msg := FormatValidationError(err)
		expected := "Field Name is required"

		if msg != expected {
			t.Errorf("expected '%s', got '%s'", expected, msg)
		}
	})

	t.Run("returns clean message for min constraint", func(t *testing.T) {
		obj := TestStruct{Name: "John", Age: 10}
		err := validate.Struct(obj)

		msg := FormatValidationError(err)
		expected := "Field Age must be at least 18 characters"

		if msg != expected {
			t.Errorf("expected '%s', got '%s'", expected, msg)
		}
	})

	t.Run("returns raw error string for non-validation errors", func(t *testing.T) {
		err := errors.New("database error")
		msg := FormatValidationError(err)

		if msg != "database error" {
			t.Errorf("expected 'database error', got '%s'", msg)
		}
	})
}
