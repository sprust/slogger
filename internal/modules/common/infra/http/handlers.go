package commonHttp

import (
	"net/http"

	"slogger/internal/modules/common/infra/http/urlHttpHelper"
	"slogger/pkg/foundation/httpserver"
)

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	httpserver.WriteError(w, http.StatusNotFound, "Not Found")
}

func MethodNotAllowedHandler(w http.ResponseWriter, r *http.Request) {
	httpserver.WriteError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
}

func MapError(err error) (*httpserver.ErrorResponse, bool) {
	return urlHttpHelper.MapError(err)
}
