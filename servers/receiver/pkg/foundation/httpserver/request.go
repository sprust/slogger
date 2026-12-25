package httpserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

const MaxBodyBytes = 1 << 20 // 1 MiB

var (
	validatorOnce sync.Once
	validateInst  *validator.Validate
)

func getValidator() *validator.Validate {
	validatorOnce.Do(func() {
		v := validator.New(validator.WithRequiredStructEnabled())
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			tag := fld.Tag.Get("json")
			if tag == "" || tag == "-" {
				return fld.Name
			}

			name, _, _ := strings.Cut(tag, ",")
			if name == "" {
				return fld.Name
			}

			return name
		})

		validateInst = v
	})

	return validateInst
}

// DecodeAndValidate reads a JSON body into dst (bounded by MaxBodyBytes) and validates it
// using go-playground/validator/v10. When decoding or validation fails, it writes a 422
// response in Laravel's error format and returns false.
func DecodeAndValidate(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, MaxBodyBytes)

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			WriteError(w, http.StatusRequestEntityTooLarge, "Request body too large")

			return false
		}

		if errors.Is(err, io.EOF) {
			// Empty JSON body: let validator report missing required fields with 422.
			return validateStruct(w, dst)
		}

		WriteValidationError(w, "Invalid JSON payload", map[string][]string{
			"body": {"The request body must be valid JSON."},
		})

		return false
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		WriteValidationError(w, "Invalid JSON payload", map[string][]string{
			"body": {"The request body must contain a single JSON value."},
		})

		return false
	}

	return validateStruct(w, dst)
}

func validateStruct(w http.ResponseWriter, dst any) bool {
	err := getValidator().Struct(dst)

	if err == nil {
		return true
	}

	var validationErrs validator.ValidationErrors
	if !errors.As(err, &validationErrs) {
		WriteValidationError(w, "The given data was invalid.", nil)

		return false
	}

	fieldErrors := make(map[string][]string, len(validationErrs))
	firstMessage := ""

	for _, fieldErr := range validationErrs {
		field := fieldErr.Field()
		msg := formatFieldError(fieldErr)

		if firstMessage == "" {
			firstMessage = msg
		}

		fieldErrors[field] = append(fieldErrors[field], msg)
	}

	WriteValidationError(w, firstMessage, fieldErrors)

	return false
}

func formatFieldError(fieldErr validator.FieldError) string {
	field := fieldErr.Field()

	switch fieldErr.Tag() {
	case "required":
		return fmt.Sprintf("The %s field is required.", field)
	case "min":
		return fmt.Sprintf("The %s field must be at least %s.", field, fieldErr.Param())
	case "max":
		return fmt.Sprintf("The %s field must not be greater than %s.", field, fieldErr.Param())
	case "unique":
		return fmt.Sprintf("The %s field has duplicate values.", field)
	default:
		return fmt.Sprintf("The %s field is invalid.", field)
	}
}
