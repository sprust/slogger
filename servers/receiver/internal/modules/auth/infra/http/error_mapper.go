package authHttp

import (
	"errors"
	"net/http"

	authErrors "slogger/internal/modules/auth/internal/errors"
	"slogger/pkg/foundation/httpserver"
)

func mapError(err error) (*httpserver.ErrorResponse, bool) {
	var authErr authErrors.Error
	if !errors.As(err, &authErr) {
		return nil, false
	}

	if authErr.IsAuthenticationFailed() {
		return &httpserver.ErrorResponse{
			Status:  http.StatusUnauthorized,
			Message: authErr.Error(),
		}, true
	}

	return nil, false
}
