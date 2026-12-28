package urlHttpHelper

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sampleKey string

const (
	sampleKeyAlpha sampleKey = "alpha"
	sampleKeyBeta  sampleKey = "beta.v1"
)

func parseSampleKey(raw string) (sampleKey, bool) {
	switch sampleKey(raw) {
	case sampleKeyAlpha:
		return sampleKeyAlpha, true
	case sampleKeyBeta:
		return sampleKeyBeta, true
	default:
		return "", false
	}
}

func requestWithChiParam(name string, value string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add(name, value)

	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
}

func TestPatterns(t *testing.T) {
	assert.Equal(t, "{id:[0-9]+}", IntParam("id"))
	assert.Equal(t, "/{id:[0-9]+}", IntPath("id"))
	assert.Equal(t, `{key:alpha|beta\.v1}`, EnumParam("key", []sampleKey{sampleKeyAlpha, sampleKeyBeta}))
	assert.Equal(t, `/{key:alpha|beta\.v1}`, EnumPath("key", []sampleKey{sampleKeyAlpha, sampleKeyBeta}))
}

func TestParseIntParam(t *testing.T) {
	t.Run("valid positive integer", func(t *testing.T) {
		id, err := ParseIntParam(requestWithChiParam("id", "42"), "id")
		require.NoError(t, err)
		assert.Equal(t, 42, id)
	})

	t.Run("zero, negative, or non-numeric returns UrlParamError", func(t *testing.T) {
		for _, raw := range []string{"", "0", "-5", "abc"} {
			_, err := ParseIntParam(requestWithChiParam("id", raw), "id")
			require.Error(t, err)

			var paramErr *UrlParamError
			require.True(t, errors.As(err, &paramErr))
			assert.Equal(t, "id", paramErr.Param())
			assert.Equal(t, raw, paramErr.Value())

			mapped, ok := MapError(err)
			require.True(t, ok)
			assert.Equal(t, http.StatusNotFound, mapped.Status)
			assert.Equal(t, "Not Found", mapped.Message)
		}
	})
}

func TestParseEnumParam(t *testing.T) {
	t.Run("valid enum value", func(t *testing.T) {
		key, err := ParseEnumParam(requestWithChiParam("key", "beta.v1"), "key", parseSampleKey)
		require.NoError(t, err)
		assert.Equal(t, sampleKeyBeta, key)
	})

	t.Run("unknown enum value returns UrlParamError", func(t *testing.T) {
		_, err := ParseEnumParam(requestWithChiParam("key", "gamma"), "key", parseSampleKey)
		require.Error(t, err)

		var paramErr *UrlParamError
		require.True(t, errors.As(err, &paramErr))
		assert.Equal(t, "key", paramErr.Param())
		assert.Equal(t, "gamma", paramErr.Value())

		mapped, ok := MapError(err)
		require.True(t, ok)
		assert.Equal(t, http.StatusNotFound, mapped.Status)
	})
}
