package commonHttp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"slogger/internal/modules/common/infra/http/urlHttpHelper"
	"slogger/pkg/foundation/httpserver"
)

func TestRouterFallbackHandlers(t *testing.T) {
	notFoundRec := httptest.NewRecorder()
	NotFoundHandler(notFoundRec, httptest.NewRequest(http.MethodGet, "/missing", nil))
	assert.Equal(t, http.StatusNotFound, notFoundRec.Code)
	assert.Equal(t, "application/json", notFoundRec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"message":"Not Found"}`, notFoundRec.Body.String())

	methodRec := httptest.NewRecorder()
	MethodNotAllowedHandler(methodRec, httptest.NewRequest(http.MethodPut, "/items", nil))
	assert.Equal(t, http.StatusMethodNotAllowed, methodRec.Code)
	assert.Equal(t, "application/json", methodRec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"message":"Method Not Allowed"}`, methodRec.Body.String())
}

func TestGlobalErrorMapperHandlesUrlParamError(t *testing.T) {
	httpserver.SetGlobalErrorMappers(MapError)
	t.Cleanup(func() {
		httpserver.SetGlobalErrorMappers()
	})

	rec := httptest.NewRecorder()
	httpserver.WriteMappedError(rec, urlHttpHelper.NewUrlParamError("id", "0", "must be positive"))

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"message":"Not Found"}`, rec.Body.String())
}
