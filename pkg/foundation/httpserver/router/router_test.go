package router

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"slogger/pkg/foundation/httpserver"
	"slogger/pkg/foundation/httpserver/resource"
)

type sampleEnum string

func (e *sampleEnum) UnmarshalText(text []byte) error {
	if string(text) != "alpha" && string(text) != "beta" {
		return fmt.Errorf("invalid enum %q", string(text))
	}

	*e = sampleEnum(text)

	return nil
}

type sampleBodyRequest struct {
	Name string `json:"name" validate:"required,min=1,max=10"`
	Ids  *[]int `json:"ids" validate:"omitempty,unique"`
}

type samplePathAndBodyRequest struct {
	Id   int        `path:"id" json:"-"`
	Key  sampleEnum `path:"key" json:"-"`
	Name string     `json:"name" validate:"required,min=1,max=20"`
}

type sampleResource struct {
	resource.Base

	Id   int    `json:"id"`
	Key  string `json:"key,omitempty"`
	Name string `json:"name"`
}

type sampleErrorEnvelope struct {
	Message string              `json:"message"`
	Errors  map[string][]string `json:"errors"`
}

func TestDecodeRequestBodyValidation(t *testing.T) {
	t.Run("valid payload", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"billing","ids":[1,2]}`))

		var payload sampleBodyRequest
		err := DecodeRequest(req, &payload)

		require.NoError(t, err)
		assert.Equal(t, "billing", payload.Name)
		require.NotNil(t, payload.Ids)
		assert.Equal(t, []int{1, 2}, *payload.Ids)
	})

	t.Run("invalid payloads return 422", func(t *testing.T) {
		cases := []struct {
			name          string
			body          string
			expectedField string
		}{
			{name: "empty name", body: `{"name":""}`, expectedField: "name"},
			{name: "duplicate ids", body: `{"name":"ok","ids":[1,1]}`, expectedField: "ids"},
			{name: "malformed json", body: `{broken`, expectedField: "body"},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
				rec := httptest.NewRecorder()

				var payload sampleBodyRequest
				err := DecodeRequest(req, &payload)
				require.Error(t, err)

				httpserver.WriteMappedError(rec, err)
				assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)

				var body sampleErrorEnvelope
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
				assert.NotEmpty(t, body.Message)
				assert.Contains(t, body.Errors, tc.expectedField)
			})
		}
	})
}

func TestRouteWithJSONAndResponseAdapters(t *testing.T) {
	sentinel := errors.New("conflict")
	mapErr := func(err error) (*httpserver.ErrorResponse, bool) {
		if errors.Is(err, sentinel) {
			return &httpserver.ErrorResponse{Status: http.StatusConflict, Message: "Conflict"}, true
		}

		return nil, false
	}

	r := chi.NewRouter()
	Route(r, "/items", mapErr, func(rt *Router) {
		rt.Get("/", JSON(func(_ context.Context, _ *EmptyRequest) (*resource.Collection[*sampleResource], error) {
			return resource.NewCollection([]*sampleResource{{Id: 1, Name: "one"}}), nil
		}))

		rt.Patch("/{id}/{key}", JSON(func(_ context.Context, req *samplePathAndBodyRequest) (*sampleResource, error) {
			return &sampleResource{Id: req.Id, Key: string(req.Key), Name: req.Name}, nil
		}))

		rt.Delete("/{id}", JSON(func(_ context.Context, _ *EmptyRequest) (resource.Resource, error) {
			return nil, nil
		}))

		rt.Post("/typed-nil", JSON(func(_ context.Context, _ *EmptyRequest) (*sampleResource, error) {
			return nil, nil
		}))

		rt.Post("/logout", Response(func(_ context.Context, _ *EmptyRequest) (httpserver.Responder, error) {
			return httpserver.NoContent(), nil
		}))

		rt.Post("/conflict", JSON(func(_ context.Context, _ *EmptyRequest) (*sampleResource, error) {
			return nil, sentinel
		}))
	})

	t.Run("GET list with EmptyRequest", func(t *testing.T) {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/items/", nil))

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `{"data":[{"id":1,"name":"one"}]}`, rec.Body.String())
	})

	t.Run("PATCH decodes path int, TextUnmarshaler enum, and JSON body without JSON overwriting path", func(t *testing.T) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPatch, "/items/42/alpha", strings.NewReader(`{"id":999,"key":"beta","name":"updated"}`))
		r.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `{"data":{"id":42,"key":"alpha","name":"updated"}}`, rec.Body.String())
	})

	t.Run("invalid path param returns 404", func(t *testing.T) {
		recBadInt := httptest.NewRecorder()
		r.ServeHTTP(recBadInt, httptest.NewRequest(http.MethodPatch, "/items/abc/alpha", strings.NewReader(`{"name":"ok"}`)))
		assert.Equal(t, http.StatusNotFound, recBadInt.Code)

		recBadEnum := httptest.NewRecorder()
		r.ServeHTTP(recBadEnum, httptest.NewRequest(http.MethodPatch, "/items/42/unknown", strings.NewReader(`{"name":"ok"}`)))
		assert.Equal(t, http.StatusNotFound, recBadEnum.Code)
	})

	t.Run("nil resource and typed nil resource write 200 empty", func(t *testing.T) {
		recNil := httptest.NewRecorder()
		r.ServeHTTP(recNil, httptest.NewRequest(http.MethodDelete, "/items/1", nil))
		assert.Equal(t, http.StatusOK, recNil.Code)
		assert.Empty(t, recNil.Body.String())

		recTypedNil := httptest.NewRecorder()
		r.ServeHTTP(recTypedNil, httptest.NewRequest(http.MethodPost, "/items/typed-nil", nil))
		assert.Equal(t, http.StatusOK, recTypedNil.Code)
		assert.Empty(t, recTypedNil.Body.String())
	})

	t.Run("Response adapter writes custom status", func(t *testing.T) {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/items/logout", nil))
		assert.Equal(t, http.StatusNoContent, rec.Code)
		assert.Empty(t, rec.Body.String())
	})

	t.Run("module error mapper applies automatically", func(t *testing.T) {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/items/conflict", nil))
		assert.Equal(t, http.StatusConflict, rec.Code)
		assert.JSONEq(t, `{"message":"Conflict"}`, rec.Body.String())
	})
}
