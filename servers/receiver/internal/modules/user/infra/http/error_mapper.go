package userHttp

import (
	"errors"
	"net/http"

	userErrors "slogger/internal/modules/user/internal/errors"
	"slogger/pkg/foundation/httpserver"
)

func mapError(err error) (*httpserver.ErrorResponse, bool) {
	var userErr userErrors.Error
	if !errors.As(err, &userErr) {
		return nil, false
	}

	if userErr.IsNotFound() {
		return &httpserver.ErrorResponse{
			Status:  http.StatusNotFound,
			Message: userErr.Error(),
		}, true
	}

	if userErr.IsAlreadyExists() {
		return &httpserver.ErrorResponse{
			Status:  http.StatusUnprocessableEntity,
			Message: userErr.Error(),
		}, true
	}

	return nil, false
}
