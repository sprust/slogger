package mcpHttp

import (
	"errors"
	"net/http"

	mcpErrors "slogger/internal/modules/mcp/internal/errors"
	"slogger/pkg/foundation/httpserver"
)

func mapError(err error) (*httpserver.ErrorResponse, bool) {
	var mcpErr mcpErrors.Error
	if !errors.As(err, &mcpErr) {
		return nil, false
	}

	if mcpErr.IsNotFound() {
		return &httpserver.ErrorResponse{
			Status:  http.StatusNotFound,
			Message: mcpErr.Error(),
		}, true
	}

	return nil, false
}
