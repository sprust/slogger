package serviceHttp

import (
	"errors"
	"net/http"

	serviceErrors "slogger/internal/modules/service/internal/errors"
	"slogger/pkg/foundation/httpserver"
)

func mapError(err error) (*httpserver.ErrorResponse, bool) {
	var serviceErr serviceErrors.Error
	if !errors.As(err, &serviceErr) {
		return nil, false
	}

	if serviceErr.IsNotFound() {
		return &httpserver.ErrorResponse{
			Status:  http.StatusNotFound,
			Message: serviceErr.Error(),
		}, true
	}

	if serviceErr.IsAlreadyExists() || serviceErr.IsSortMismatch() {
		return &httpserver.ErrorResponse{
			Status:  http.StatusUnprocessableEntity,
			Message: serviceErr.Error(),
		}, true
	}

	return nil, false
}
