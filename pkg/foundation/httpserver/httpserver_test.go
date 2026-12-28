package httpserver

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"slogger/pkg/foundation/httpserver/resource"
)

type sampleResource struct {
	resource.Base

	Id   int    `json:"id"`
	Name string `json:"name"`
}

type sampleResponder struct {
	body string
}

func (s *sampleResponder) WriteHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte(s.body))
}

func TestRecovererReturnsSafe500(t *testing.T) {
	handler := Recoverer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("secret internal boom")
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/boom", nil)

	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(t, `{"message":"Server Error"}`, rec.Body.String())
}

func TestWriteMappedErrorUsesHTTPErrorMapperOrFallback500(t *testing.T) {
	sentinel := errors.New("not found")
	mapper := func(err error) (*ErrorResponse, bool) {
		if errors.Is(err, sentinel) {
			return &ErrorResponse{Status: http.StatusNotFound, Message: "missing"}, true
		}

		return nil, false
	}

	httpErrRec := httptest.NewRecorder()
	WriteMappedError(httpErrRec, NewValidationError("Bad field", map[string][]string{"name": {"Bad field"}}), mapper)
	assert.Equal(t, http.StatusUnprocessableEntity, httpErrRec.Code)
	assert.JSONEq(t, `{"message":"Bad field","errors":{"name":["Bad field"]}}`, httpErrRec.Body.String())

	rec := httptest.NewRecorder()
	WriteMappedError(rec, sentinel, mapper)
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"message":"missing"}`, rec.Body.String())

	fallbackRec := httptest.NewRecorder()
	WriteMappedError(fallbackRec, errors.New("db password leaked"), mapper)
	assert.Equal(t, http.StatusInternalServerError, fallbackRec.Code)
	assert.JSONEq(t, `{"message":"Server Error"}`, fallbackRec.Body.String())
}

func TestHandleWritesRespondersAndErrors(t *testing.T) {
	sentinel := errors.New("conflict")
	mapper := func(err error) (*ErrorResponse, bool) {
		if errors.Is(err, sentinel) {
			return &ErrorResponse{Status: http.StatusConflict, Message: "Conflict"}, true
		}

		return nil, false
	}

	req := httptest.NewRequest(http.MethodGet, "/items", nil)

	t.Run("writes OK data responder", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Handle(func(_ *http.Request) (Responder, error) {
			return OK(&sampleResource{Id: 1, Name: "alpha"}), nil
		}, mapper)(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
		assert.JSONEq(t, `{"data":{"id":1,"name":"alpha"}}`, rec.Body.String())
	})

	t.Run("writes custom responder", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Handle(func(_ *http.Request) (Responder, error) {
			return &sampleResponder{body: "chunk"}, nil
		})(rec, req)

		assert.Equal(t, http.StatusAccepted, rec.Code)
		assert.Equal(t, "text/plain", rec.Header().Get("Content-Type"))
		assert.Equal(t, "chunk", rec.Body.String())
	})

	t.Run("nil responder falls back to 204", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Handle(func(_ *http.Request) (Responder, error) {
			return nil, nil
		})(rec, req)

		assert.Equal(t, http.StatusNoContent, rec.Code)
		assert.Empty(t, rec.Body.String())
	})

	t.Run("maps returned error", func(t *testing.T) {
		rec := httptest.NewRecorder()
		Handle(func(_ *http.Request) (Responder, error) {
			return nil, sentinel
		}, mapper)(rec, req)

		assert.Equal(t, http.StatusConflict, rec.Code)
		assert.JSONEq(t, `{"message":"Conflict"}`, rec.Body.String())
	})
}
