package urlHttpHelper

import (
	"errors"
	"fmt"
	"net/http"

	"slogger/pkg/foundation/httpserver"
)

type UrlParamError struct {
	param  string
	value  string
	reason string
}

func NewUrlParamError(param string, value string, reason string) *UrlParamError {
	return &UrlParamError{
		param:  param,
		value:  value,
		reason: reason,
	}
}

func (e *UrlParamError) Param() string {
	return e.param
}

func (e *UrlParamError) Value() string {
	return e.value
}

func (e *UrlParamError) Reason() string {
	return e.reason
}

func (e *UrlParamError) Error() string {
	return fmt.Sprintf("invalid url param %q (%q): %s", e.param, e.value, e.reason)
}

func MapError(err error) (*httpserver.ErrorResponse, bool) {
	var paramErr *UrlParamError
	if !errors.As(err, &paramErr) {
		return nil, false
	}

	return &httpserver.ErrorResponse{
		Status:  http.StatusNotFound,
		Message: "Not Found",
	}, true
}
