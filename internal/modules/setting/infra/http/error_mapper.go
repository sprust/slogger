package settingHttp

import (
	"errors"
	"net/http"

	settingErrors "slogger/internal/modules/setting/internal/errors"
	"slogger/pkg/foundation/httpserver"
)

func mapError(err error) (*httpserver.ErrorResponse, bool) {
	var settingErr settingErrors.Error
	if !errors.As(err, &settingErr) {
		return nil, false
	}

	if settingErr.IsUnknownKey() {
		return &httpserver.ErrorResponse{
			Status:  http.StatusNotFound,
			Message: settingErr.Error(),
		}, true
	}

	if settingErr.IsOutOfRange() {
		return &httpserver.ErrorResponse{
			Status:  http.StatusUnprocessableEntity,
			Message: settingErr.Error(),
		}, true
	}

	return nil, false
}
