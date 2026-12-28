package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sampleRequest struct {
	Name string `json:"name" validate:"required,min=1,max=10"`
	Ids  *[]int `json:"ids" validate:"omitempty,unique"`
}

func TestDecodeAndValidateSuccess(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"billing","ids":[1,2]}`))
	rec := httptest.NewRecorder()

	var payload sampleRequest
	ok := DecodeAndValidate(rec, req, &payload)

	require.True(t, ok)
	assert.Equal(t, "billing", payload.Name)
	require.NotNil(t, payload.Ids)
	assert.Equal(t, []int{1, 2}, *payload.Ids)
}

func TestDecodeAndValidateRejectsInvalidPayloads(t *testing.T) {
	cases := []struct {
		name           string
		body           string
		expectedStatus int
		expectedField  string
	}{
		{
			name:           "empty name",
			body:           `{"name":""}`,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedField:  "name",
		},
		{
			name:           "duplicate ids",
			body:           `{"name":"ok","ids":[1,1]}`,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedField:  "ids",
		},
		{
			name:           "malformed json",
			body:           `{broken`,
			expectedStatus: http.StatusUnprocessableEntity,
			expectedField:  "body",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()

			var payload sampleRequest
			ok := DecodeAndValidate(rec, req, &payload)

			assert.False(t, ok)
			assert.Equal(t, tc.expectedStatus, rec.Code)

			var body errorEnvelope
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.NotEmpty(t, body.Message)
			assert.Contains(t, body.Errors, tc.expectedField)
		})
	}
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

func TestWriteMappedErrorUsesMapperOrFallback500(t *testing.T) {
	sentinel := errors.New("not found")
	mapper := func(err error) (*ErrorResponse, bool) {
		if errors.Is(err, sentinel) {
			return &ErrorResponse{Status: http.StatusNotFound, Message: "missing"}, true
		}

		return nil, false
	}

	rec := httptest.NewRecorder()
	WriteMappedError(rec, sentinel, mapper)
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"message":"missing"}`, rec.Body.String())

	fallbackRec := httptest.NewRecorder()
	WriteMappedError(fallbackRec, errors.New("db password leaked"), mapper)
	assert.Equal(t, http.StatusInternalServerError, fallbackRec.Code)
	assert.JSONEq(t, `{"message":"Server Error"}`, fallbackRec.Body.String())
}
