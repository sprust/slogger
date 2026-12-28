package router

import (
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"

	"slogger/pkg/foundation/httpserver"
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
			if tag != "" && tag != "-" {
				if name, _, _ := strings.Cut(tag, ","); name != "" {
					return name
				}
			}

			if pathTag := fld.Tag.Get("path"); pathTag != "" {
				return pathTag
			}

			return fld.Name
		})

		validateInst = v
	})

	return validateInst
}

// DecodeRequest decodes JSON body fields, URL path parameters (`path:"..."`), and validates
// dst with go-playground/validator/v10.
//
// Invalid path parameters return *httpserver.HTTPError(404). Oversized bodies return 413.
// Invalid JSON or failed validation returns 422 in Laravel's error format.
func DecodeRequest(r *http.Request, dst any) error {
	val := reflect.ValueOf(dst)
	if val.Kind() != reflect.Pointer || val.IsNil() || val.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("DecodeRequest destination must be a non-nil pointer to struct")
	}

	structVal := val.Elem()
	structType := structVal.Type()

	if structType.NumField() == 0 {
		return nil
	}

	if hasJSONFields(structType) {
		if err := decodeJSONBody(r, dst); err != nil {
			return err
		}
	}

	if err := decodePathParams(r, structVal); err != nil {
		return err
	}

	return validateStruct(dst)
}

func hasJSONFields(t reflect.Type) bool {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		if field.Tag.Get("path") != "" {
			continue
		}

		if field.Tag.Get("json") == "-" {
			continue
		}

		return true
	}

	return false
}

func decodeJSONBody(r *http.Request, dst any) error {
	if r.Body == nil {
		return nil
	}

	limitedBody := http.MaxBytesReader(nil, r.Body, MaxBodyBytes)
	decoder := json.NewDecoder(limitedBody)

	if err := decoder.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return httpserver.NewHTTPError(http.StatusRequestEntityTooLarge, "Request body too large")
		}

		if errors.Is(err, io.EOF) {
			// Empty JSON body: let validator report missing required fields with 422.
			return nil
		}

		return httpserver.NewValidationError("Invalid JSON payload", map[string][]string{
			"body": {"The request body must be valid JSON."},
		})
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return httpserver.NewValidationError("Invalid JSON payload", map[string][]string{
			"body": {"The request body must contain a single JSON value."},
		})
	}

	return nil
}

func decodePathParams(r *http.Request, structVal reflect.Value) error {
	structType := structVal.Type()

	for i := 0; i < structType.NumField(); i++ {
		field := structType.Field(i)
		if !field.IsExported() {
			continue
		}

		pathName := field.Tag.Get("path")
		if pathName == "" {
			continue
		}

		raw := chi.URLParam(r, pathName)
		if raw == "" {
			return httpserver.NewHTTPError(http.StatusNotFound, "Not Found")
		}

		if err := setPathField(structVal.Field(i), raw); err != nil {
			return httpserver.NewHTTPError(http.StatusNotFound, "Not Found")
		}
	}

	return nil
}

func setPathField(fieldVal reflect.Value, raw string) error {
	if fieldVal.CanAddr() {
		if unmarshaler, ok := fieldVal.Addr().Interface().(encoding.TextUnmarshaler); ok {
			return unmarshaler.UnmarshalText([]byte(raw))
		}
	}

	switch fieldVal.Kind() {
	case reflect.String:
		fieldVal.SetString(raw)

		return nil
	case reflect.Int, reflect.Int64:
		parsed, err := strconv.ParseInt(raw, 10, int(fieldVal.Type().Bits()))
		if err != nil {
			return err
		}

		fieldVal.SetInt(parsed)

		return nil
	default:
		return fmt.Errorf("unsupported path parameter field type: %s", fieldVal.Type())
	}
}

func validateStruct(dst any) error {
	err := getValidator().Struct(dst)

	if err == nil {
		return nil
	}

	var validationErrs validator.ValidationErrors
	if !errors.As(err, &validationErrs) {
		return httpserver.NewValidationError("The given data was invalid.", nil)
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

	return httpserver.NewValidationError(firstMessage, fieldErrors)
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
