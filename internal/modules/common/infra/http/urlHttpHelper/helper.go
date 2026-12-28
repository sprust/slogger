package urlHttpHelper

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// IntParam returns a chi URL parameter segment constrained to positive digits, e.g. "{id:[0-9]+}".
func IntParam(name string) string {
	return fmt.Sprintf("{%s:[0-9]+}", name)
}

// IntPath returns a chi URL path segment constrained to positive digits, e.g. "/{id:[0-9]+}".
func IntPath(name string) string {
	return "/" + IntParam(name)
}

// EnumParam returns a chi URL parameter segment constrained to an allow-list of string values,
// e.g. "{key:traces_lifetime_hours|logs_nginx_keep_days}".
func EnumParam[T ~string](name string, values []T) string {
	if len(values) == 0 {
		return fmt.Sprintf("{%s:^$}", name)
	}

	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, regexp.QuoteMeta(string(value)))
	}

	return fmt.Sprintf("{%s:%s}", name, strings.Join(parts, "|"))
}

// EnumPath returns a chi URL path segment constrained to an allow-list of string values.
func EnumPath[T ~string](name string, values []T) string {
	return "/" + EnumParam(name, values)
}

// ParseIntParam reads a chi URL parameter and parses it as a positive integer (> 0).
func ParseIntParam(r *http.Request, name string) (int, error) {
	raw := chi.URLParam(r, name)
	value, err := strconv.Atoi(raw)

	if err != nil || value <= 0 {
		return 0, NewUrlParamError(name, raw, "must be a positive integer")
	}

	return value, nil
}

// ParseEnumParam reads a chi URL parameter and validates it through the enum parser.
func ParseEnumParam[T ~string](
	r *http.Request,
	name string,
	parse func(string) (T, bool),
) (T, error) {
	var zero T

	raw := chi.URLParam(r, name)
	value, ok := parse(raw)

	if !ok {
		return zero, NewUrlParamError(name, raw, "unknown enum value")
	}

	return value, nil
}
