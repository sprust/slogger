package httpserver

import (
	"log/slog"
	"net/http"
)

type ErrorResponse struct {
	Status  int
	Message string
}

type ErrorMapper func(err error) (*ErrorResponse, bool)

// WriteMappedError resolves err through module error mappers; unmapped errors are logged
// with full internal context and answered as a generic 500 Server Error.
func WriteMappedError(w http.ResponseWriter, err error, mappers ...ErrorMapper) {
	if err == nil {
		return
	}

	for _, mapper := range mappers {
		if mapper == nil {
			continue
		}

		if mapped, ok := mapper(err); ok && mapped != nil {
			WriteError(w, mapped.Status, mapped.Message)

			return
		}
	}

	slog.Error("unhandled HTTP error", "error", err)
	WriteError(w, http.StatusInternalServerError, "Server Error")
}
