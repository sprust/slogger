package httpserver

import (
	"log/slog"
	"net/http"
	"sync"
)

type ErrorResponse struct {
	Status  int
	Message string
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

// WriteMappedError resolves err through module error mappers, then global error mappers;
// unmapped errors are logged with full internal context and answered as a generic 500 Server Error.
func WriteMappedError(w http.ResponseWriter, err error, mappers ...ErrorMapper) {
	if err == nil {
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
			WriteError(w, mapped.Status, mapped.Message)

			return true
		}
	}

	return false
}
