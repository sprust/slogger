package testkit

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssertIsolatedAcceptsEnvTesting(t *testing.T) {
	LoadTestingEnv(t)

	require.NoError(t, AssertIsolated())
}

func TestAssertIsolatedRejectsNonTestingDatabase(t *testing.T) {
	LoadTestingEnv(t)
	t.Setenv("MYSQL_HOST", "mysql")

	err := AssertIsolated()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "MYSQL_HOST")
}

func TestPreventStrayHTTPBlocksExternalAndAllowsLocalhost(t *testing.T) {
	PreventStrayHTTP(t)

	_, err := http.Get("https://example.invalid/ping")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "stray HTTP request blocked")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	resp, err := http.Get(server.URL)
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUniqueProducesDistinctValues(t *testing.T) {
	first := Unique("svc")
	second := Unique("svc")

	assert.NotEqual(t, first, second)
	assert.Contains(t, first, "svc-")
}
