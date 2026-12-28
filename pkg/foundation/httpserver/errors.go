package httpserver

import (
	"errors"
	"log/slog"
	"net/http"
	"sync"
)

type ErrorResponse struct {
	Status  int
	Message string
	Errors  map[string][]string
}

// HTTPError represents an explicit HTTP error returned directly from a handler or decoder.
type HTTPError struct {
	Status  int
	Message string
	Errors  map[string][]string
}

func (e *HTTPError) Error() string {
	return e.Message
}

func NewHTTPError(status int, message string) *HTTPError {
	return &HTTPError{
		Status:  status,
		Message: message,
	}
}

func NewValidationError(message string, fieldErrors map[string][]string) *HTTPError {
	if message == "" {
		message = "The given data was invalid."
	}

	return &HTTPError{
		Status:  http.StatusUnprocessableEntity,
		Message: message,
		Errors:  fieldErrors,
	}
}

type ErrorMapper func(err error) (*ErrorResponse, bool)

var (
	globalErrorMappersMu sync.RWMutex
	globalErrorMappers   []ErrorMapper
)

// SetGlobalErrorMappers configures fallback error mappers checked by WriteMappedError
// whenever module-specific mappers do not match an error.
func SetGlobalErrorMappers(mappers ...ErrorMapper) {
	globalErrorMappersMu.Lock()
	defer globalErrorMappersMu.Unlock()

	copied := make([]ErrorMapper, 0, len(mappers))
	for _, mapper := range mappers {
		if mapper != nil {
			copied = append(copied, mapper)
		}
	}

	globalErrorMappers = copied
}

// WriteMappedError resolves err as an explicit *HTTPError, then through module error mappers,
// then global error mappers; unmapped errors are logged with full internal context and answered
// as a generic 500 Server Error.
func WriteMappedError(w http.ResponseWriter, err error, mappers ...ErrorMapper) {
	if err == nil {
		return
	}

	var httpErr *HTTPError
	if errors.As(err, &httpErr) && httpErr != nil {
		writeErrorResponse(w, &ErrorResponse{
			Status:  httpErr.Status,
			Message: httpErr.Message,
			Errors:  httpErr.Errors,
		})

		return
	}

	if writeFirstMapped(w, err, mappers) {
		return
	}

	globalErrorMappersMu.RLock()
	globals := globalErrorMappers
	globalErrorMappersMu.RUnlock()

	if writeFirstMapped(w, err, globals) {
		return
	}

	slog.Error("unhandled HTTP error", "error", err)
	WriteError(w, http.StatusInternalServerError, "Server Error")
}

func writeFirstMapped(w http.ResponseWriter, err error, mappers []ErrorMapper) bool {
	for _, mapper := range mappers {
		if mapper == nil {
			continue
		}

		if mapped, ok := mapper(err); ok && mapped != nil {
			writeErrorResponse(w, mapped)

			return true
		}
	}

	return false
}

func writeErrorResponse(w http.ResponseWriter, resp *ErrorResponse) {
	if resp.Status == http.StatusUnprocessableEntity || len(resp.Errors) > 0 {
		status := resp.Status
		if status == 0 {
			status = http.StatusUnprocessableEntity
		}

		message := resp.Message
		if message == "" {
			message = "The given data was invalid."
		}

		writeJSON(w, status, errorEnvelope{
			Message: message,
			Errors:  resp.Errors,
		})

		return
	}

	WriteError(w, resp.Status, resp.Message)
}
