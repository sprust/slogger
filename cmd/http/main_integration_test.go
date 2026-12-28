//go:build integration

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authHttp "slogger/internal/modules/auth/infra/http"
	serviceHttp "slogger/internal/modules/service/infra/http"
	toolsHttp "slogger/internal/modules/tools/infra/http"
	userHttp "slogger/internal/modules/user/infra/http"
	userTestFactory "slogger/internal/modules/user/testfactory"
	"slogger/internal/platform/mysql"
	"slogger/internal/platform/mysql/gen/table"
	"slogger/internal/testkit"
)

func newTestRouter(t *testing.T) (*testkit.Env, http.Handler, string) {
	t.Helper()

	env := testkit.New(t)
	tokenFactory := userTestFactory.NewUserTokenFactory(env.Mysql())
	token := tokenFactory.Create(t, userTestFactory.UserTokenOpts{})

	router := newRouter(
		authHttp.NewWithConnection(env.Mysql()),
		serviceHttp.NewWithConnection(env.Mysql()),
		toolsHttp.New(os.Getenv("RABBITMQ_ADMIN_URL")),
		userHttp.NewWithConnection(env.Mysql()),
	)

	return env, router, token
}

func doRequest(
	router http.Handler,
	method string,
	path string,
	token string,
	body string,
) *httptest.ResponseRecorder {
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	return rec
}

func TestServiceAdminHttpAuthAndTokenTouch(t *testing.T) {
	env, router, validToken := newTestRouter(t)

	t.Run("CORS preflight returns 204 without auth and regular requests include allow-origin", func(t *testing.T) {
		preflight := httptest.NewRequest(http.MethodOptions, "/admin-api/services", nil)
		preflight.Header.Set("Origin", "http://localhost:3075")
		preflight.Header.Set("Access-Control-Request-Method", http.MethodPatch)
		preflight.Header.Set("Access-Control-Request-Headers", "Authorization, Content-Type")

		preflightRec := httptest.NewRecorder()
		router.ServeHTTP(preflightRec, preflight)

		assert.Equal(t, http.StatusNoContent, preflightRec.Code)
		assert.Equal(t, "*", preflightRec.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, http.MethodPatch, preflightRec.Header().Get("Access-Control-Allow-Methods"))
		assert.Equal(t, "Authorization, Content-Type", preflightRec.Header().Get("Access-Control-Allow-Headers"))

		rec := doRequest(router, http.MethodGet, "/admin-api/services", validToken, "")
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "*", rec.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("missing or invalid bearer token returns 401", func(t *testing.T) {
		for _, tc := range []struct {
			method string
			path   string
			body   string
			token  string
		}{
			{method: http.MethodGet, path: "/admin-api/services"},
			{method: http.MethodPost, path: "/admin-api/services", body: `{"name":"billing"}`},
			{method: http.MethodPatch, path: "/admin-api/services/positions", body: `{"ids":[1]}`},
			{method: http.MethodGet, path: "/admin-api/services", token: "nonexistent-token"},
		} {
			rec := doRequest(router, tc.method, tc.path, tc.token, tc.body)
			assert.Equal(t, http.StatusUnauthorized, rec.Code)
		}
	})

	t.Run("expired token returns 401", func(t *testing.T) {
		tokenFactory := userTestFactory.NewUserTokenFactory(env.Mysql())
		expiredToken := tokenFactory.Create(t, userTestFactory.UserTokenOpts{
			Now:       testkit.Ptr(time.Now().UTC().Add(-10 * 24 * time.Hour)),
			ExpiresAt: testkit.Ptr(time.Now().UTC().Add(-time.Hour)),
		})

		rec := doRequest(router, http.MethodGet, "/admin-api/services", expiredToken, "")
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("valid token authenticates and pushes expires_at forward", func(t *testing.T) {
		tokenFactory := userTestFactory.NewUserTokenFactory(env.Mysql())
		oldExpiry := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
		token := tokenFactory.Create(t, userTestFactory.UserTokenOpts{
			Now:       testkit.Ptr(time.Now().UTC().Add(-24 * time.Hour)),
			ExpiresAt: &oldExpiry,
		})

		rec := doRequest(router, http.MethodGet, "/admin-api/services", token, "")
		require.Equal(t, http.StatusOK, rec.Code)

		// Verify token expiry was extended beyond oldExpiry (~5 days from now).
		db, err := env.Mysql().DB(context.Background())
		require.NoError(t, err)

		var renewedExpiresAt time.Time
		err = db.QueryRowContext(
			context.Background(),
			"SELECT expires_at FROM user_tokens WHERE expires_at > ? ORDER BY id DESC LIMIT 1",
			oldExpiry.Add(24*time.Hour),
		).Scan(&renewedExpiresAt)
		require.NoError(t, err)
		assert.True(t, renewedExpiresAt.After(oldExpiry.Add(24*time.Hour)))
	})

	_ = validToken
}

func TestServiceAdminHttpCrudAndSort(t *testing.T) {
	env, router, token := newTestRouter(t)

	// Start with a known clean services table only for the sort-all-services invariant test.
	clearServicesTable(t, env.Mysql())

	// Create first service.
	firstName := "Billing API " + testkit.Unique("a")
	createFirst := doRequest(router, http.MethodPost, "/admin-api/services", token, fmt.Sprintf(`{"name":%q}`, firstName))
	require.Equal(t, http.StatusOK, createFirst.Code, createFirst.Body.String())

	var firstResp struct {
		Data struct {
			Id        int    `json:"id"`
			Name      string `json:"name"`
			UniqueKey string `json:"unique_key"`
			ApiToken  string `json:"api_token"`
			Position  int    `json:"position"`
			CreatedAt string `json:"created_at"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(createFirst.Body.Bytes(), &firstResp))
	assert.Positive(t, firstResp.Data.Id)
	assert.Equal(t, firstName, firstResp.Data.Name)
	assert.Len(t, firstResp.Data.ApiToken, 50)
	assert.Equal(t, 1, firstResp.Data.Position)
	_, err := time.Parse("2006-01-02 15:04:05", firstResp.Data.CreatedAt)
	require.NoError(t, err)

	// Duplicate create is rejected with 422.
	dupRec := doRequest(router, http.MethodPost, "/admin-api/services", token, fmt.Sprintf(`{"name":%q}`, firstName))
	assert.Equal(t, http.StatusUnprocessableEntity, dupRec.Code)

	// Empty name is rejected with 422.
	emptyCreate := doRequest(router, http.MethodPost, "/admin-api/services", token, `{"name":""}`)
	assert.Equal(t, http.StatusUnprocessableEntity, emptyCreate.Code)

	// Create second service.
	secondName := "Auth Service " + testkit.Unique("b")
	createSecond := doRequest(router, http.MethodPost, "/admin-api/services", token, fmt.Sprintf(`{"name":%q}`, secondName))
	require.Equal(t, http.StatusOK, createSecond.Code)

	var secondResp struct {
		Data struct {
			Id       int `json:"id"`
			Position int `json:"position"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(createSecond.Body.Bytes(), &secondResp))
	assert.Equal(t, 2, secondResp.Data.Position)

	// List services returns {id, name} without api_token, ordered by position.
	listRec := doRequest(router, http.MethodGet, "/admin-api/services", token, "")
	require.Equal(t, http.StatusOK, listRec.Code)

	var listResp struct {
		Data []map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(listRec.Body.Bytes(), &listResp))
	require.Len(t, listResp.Data, 2)
	assert.Equal(t, float64(firstResp.Data.Id), listResp.Data[0]["id"])
	assert.Equal(t, float64(secondResp.Data.Id), listResp.Data[1]["id"])
	assert.NotContains(t, listResp.Data[0], "api_token")

	// Show returns detail with api_token.
	showRec := doRequest(router, http.MethodGet, fmt.Sprintf("/admin-api/services/%d", firstResp.Data.Id), token, "")
	require.Equal(t, http.StatusOK, showRec.Code)
	assert.Contains(t, showRec.Body.String(), firstResp.Data.ApiToken)

	// Unknown service returns 404.
	notFoundRec := doRequest(router, http.MethodGet, "/admin-api/services/9999999", token, "")
	assert.Equal(t, http.StatusNotFound, notFoundRec.Code)

	// Rename service succeeds and returns updated detail.
	renamed := "Payments " + testkit.Unique("p")
	renameRec := doRequest(router, http.MethodPatch, fmt.Sprintf("/admin-api/services/%d", firstResp.Data.Id), token, fmt.Sprintf(`{"name":%q}`, renamed))
	require.Equal(t, http.StatusOK, renameRec.Code)
	assert.Contains(t, renameRec.Body.String(), renamed)

	// Renaming to duplicate service name is rejected with 422.
	dupRename := doRequest(router, http.MethodPatch, fmt.Sprintf("/admin-api/services/%d", firstResp.Data.Id), token, fmt.Sprintf(`{"name":%q}`, secondName))
	assert.Equal(t, http.StatusUnprocessableEntity, dupRename.Code)

	// Renaming unknown service returns 404.
	missingRename := doRequest(router, http.MethodPatch, "/admin-api/services/9999999", token, `{"name":"x"}`)
	assert.Equal(t, http.StatusNotFound, missingRename.Code)

	// Sorting mismatch / duplicates / missing ids returns 422.
	for _, body := range []string{
		fmt.Sprintf(`{"ids":[%d]}`, firstResp.Data.Id),
		fmt.Sprintf(`{"ids":[%d,%d,999999]}`, firstResp.Data.Id, secondResp.Data.Id),
		fmt.Sprintf(`{"ids":[%d,%d]}`, firstResp.Data.Id, firstResp.Data.Id),
		`{}`,
	} {
		badSort := doRequest(router, http.MethodPatch, "/admin-api/services/positions", token, body)
		assert.Equal(t, http.StatusUnprocessableEntity, badSort.Code, "body=%s", body)
	}

	// Valid sort reverses order and returns 200 with empty body.
	sortRec := doRequest(
		router,
		http.MethodPatch,
		"/admin-api/services/positions",
		token,
		fmt.Sprintf(`{"ids":[%d,%d]}`, secondResp.Data.Id, firstResp.Data.Id),
	)
	require.Equal(t, http.StatusOK, sortRec.Code)
	assert.Empty(t, sortRec.Body.String())

	// Subsequent index reflects the new order.
	listAfterSort := doRequest(router, http.MethodGet, "/admin-api/services", token, "")
	require.Equal(t, http.StatusOK, listAfterSort.Code)

	var sortedResp struct {
		Data []struct {
			Id int `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(listAfterSort.Body.Bytes(), &sortedResp))
	require.Len(t, sortedResp.Data, 2)
	assert.Equal(t, secondResp.Data.Id, sortedResp.Data[0].Id)
	assert.Equal(t, firstResp.Data.Id, sortedResp.Data[1].Id)
}

func clearServicesTable(t *testing.T, conn *mysql.Connection) {
	t.Helper()

	db, err := conn.DB(context.Background())
	require.NoError(t, err)

	_, err = table.Services.DELETE().WHERE(table.Services.ID.GT_EQ(table.Services.ID)).ExecContext(context.Background(), db)
	require.NoError(t, err)
}

func TestAuthAndUserAdminHttp(t *testing.T) {
	_, router, adminToken := newTestRouter(t)

	t.Run("protected auth and user routes reject unauthenticated requests", func(t *testing.T) {
		for _, tc := range []struct {
			method string
			path   string
			body   string
		}{
			{method: http.MethodGet, path: "/admin-api/auth/me"},
			{method: http.MethodPost, path: "/admin-api/auth/logout"},
			{method: http.MethodGet, path: "/admin-api/users"},
			{method: http.MethodPost, path: "/admin-api/users", body: `{"first_name":"Ann","email":"ann@example.test","password":"secret12"}`},
			{method: http.MethodPatch, path: "/admin-api/users/1", body: `{"first_name":"Ann"}`},
		} {
			rec := doRequest(router, tc.method, tc.path, "", tc.body)
			assert.Equal(t, http.StatusUnauthorized, rec.Code, "%s %s", tc.method, tc.path)
		}
	})

	// Create users via admin endpoint and verify email masking + login/me/logout flow.
	email := "sp" + testkit.Unique("u") + "@gmail.com"
	password := "secret12"

	createRec := doRequest(
		router,
		http.MethodPost,
		"/admin-api/users",
		adminToken,
		fmt.Sprintf(`{"first_name":"Ann","last_name":"","email":%q,"password":%q}`, email, password),
	)
	require.Equal(t, http.StatusOK, createRec.Code, createRec.Body.String())

	var createdResp struct {
		Data struct {
			Id        int     `json:"id"`
			FirstName string  `json:"first_name"`
			LastName  *string `json:"last_name"`
			Email     string  `json:"email"`
			CreatedAt string  `json:"created_at"`
			UpdatedAt string  `json:"updated_at"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &createdResp))
	assert.Positive(t, createdResp.Data.Id)
	assert.Equal(t, "Ann", createdResp.Data.FirstName)
	assert.Nil(t, createdResp.Data.LastName)
	assert.Equal(t, "sp****@gmail.com", createdResp.Data.Email)
	assert.NotContains(t, createRec.Body.String(), `"password"`)
	_, err := time.Parse("2006-01-02 15:04:05", createdResp.Data.CreatedAt)
	require.NoError(t, err)
	_, err = time.Parse("2006-01-02 15:04:05", createdResp.Data.UpdatedAt)
	require.NoError(t, err)

	// Short local-part email masks to 1 visible char (matching UserResource::maskEmail).
	shortEmail := "ab@example-" + testkit.Unique("s") + ".test"
	shortRec := doRequest(
		router,
		http.MethodPost,
		"/admin-api/users",
		adminToken,
		fmt.Sprintf(`{"first_name":"Bob","email":%q,"password":%q}`, shortEmail, password),
	)
	require.Equal(t, http.StatusOK, shortRec.Code, shortRec.Body.String())
	assert.Contains(t, shortRec.Body.String(), `"a****@example-`)

	// Duplicate email and invalid payloads are rejected with 422.
	dupRec := doRequest(
		router,
		http.MethodPost,
		"/admin-api/users",
		adminToken,
		fmt.Sprintf(`{"first_name":"Ann","email":%q,"password":%q}`, email, password),
	)
	assert.Equal(t, http.StatusUnprocessableEntity, dupRec.Code)

	for _, body := range []string{
		`{"first_name":"Ann","email":"wrong","password":"secret12"}`,
		`{"first_name":"Ann","email":"ok@example.test","password":"short"}`,
		`{"first_name":"","email":"ok@example.test","password":"secret12"}`,
	} {
		badRec := doRequest(router, http.MethodPost, "/admin-api/users", adminToken, body)
		assert.Equal(t, http.StatusUnprocessableEntity, badRec.Code, "body=%s", body)
	}

	// Update user name succeeds; unknown user returns 404.
	renameRec := doRequest(
		router,
		http.MethodPatch,
		fmt.Sprintf("/admin-api/users/%d", createdResp.Data.Id),
		adminToken,
		`{"first_name":"Anna","last_name":"Smith"}`,
	)
	require.Equal(t, http.StatusOK, renameRec.Code, renameRec.Body.String())
	assert.Contains(t, renameRec.Body.String(), `"first_name":"Anna"`)
	assert.Contains(t, renameRec.Body.String(), `"last_name":"Smith"`)

	missingUserRec := doRequest(router, http.MethodPatch, "/admin-api/users/9999999", adminToken, `{"first_name":"Ghost"}`)
	assert.Equal(t, http.StatusNotFound, missingUserRec.Code)

	// List users contains created user without password field.
	listRec := doRequest(router, http.MethodGet, "/admin-api/users", adminToken, "")
	require.Equal(t, http.StatusOK, listRec.Code)
	assert.Contains(t, listRec.Body.String(), `"Anna"`)
	assert.NotContains(t, listRec.Body.String(), `"password"`)

	// Login validation and wrong credentials.
	badLoginValidation := doRequest(router, http.MethodPost, "/admin-api/auth/login", "", `{"email":"not-an-email","password":"123"}`)
	assert.Equal(t, http.StatusUnprocessableEntity, badLoginValidation.Code)

	wrongPassRec := doRequest(
		router,
		http.MethodPost,
		"/admin-api/auth/login",
		"",
		fmt.Sprintf(`{"email":%q,"password":"wrongpass"}`, email),
	)
	assert.Equal(t, http.StatusUnauthorized, wrongPassRec.Code)
	assert.Contains(t, wrongPassRec.Body.String(), "Authentication failed")

	// Two separate logins create independent sessions with unmasked email and 50-char tokens.
	loginOne := doRequest(
		router,
		http.MethodPost,
		"/admin-api/auth/login",
		"",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, password),
	)
	require.Equal(t, http.StatusOK, loginOne.Code, loginOne.Body.String())

	var loginOneResp struct {
		Data struct {
			Id        int     `json:"id"`
			FirstName string  `json:"first_name"`
			LastName  *string `json:"last_name"`
			Email     string  `json:"email"`
			ApiToken  string  `json:"api_token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(loginOne.Body.Bytes(), &loginOneResp))
	assert.Equal(t, createdResp.Data.Id, loginOneResp.Data.Id)
	assert.Equal(t, "Anna", loginOneResp.Data.FirstName)
	require.NotNil(t, loginOneResp.Data.LastName)
	assert.Equal(t, "Smith", *loginOneResp.Data.LastName)
	assert.Equal(t, email, loginOneResp.Data.Email)
	assert.Len(t, loginOneResp.Data.ApiToken, 50)

	loginTwo := doRequest(
		router,
		http.MethodPost,
		"/admin-api/auth/login",
		"",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, password),
	)
	require.Equal(t, http.StatusOK, loginTwo.Code)
	var loginTwoResp struct {
		Data struct {
			ApiToken string `json:"api_token"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(loginTwo.Body.Bytes(), &loginTwoResp))
	assert.NotEqual(t, loginOneResp.Data.ApiToken, loginTwoResp.Data.ApiToken)

	// /auth/me returns the same bearer token and unmasked email.
	meRec := doRequest(router, http.MethodGet, "/admin-api/auth/me", loginOneResp.Data.ApiToken, "")
	require.Equal(t, http.StatusOK, meRec.Code)
	assert.Contains(t, meRec.Body.String(), loginOneResp.Data.ApiToken)
	assert.Contains(t, meRec.Body.String(), email)

	// /auth/logout returns 204 and revokes only session one, leaving session two active.
	logoutRec := doRequest(router, http.MethodPost, "/admin-api/auth/logout", loginOneResp.Data.ApiToken, "")
	assert.Equal(t, http.StatusNoContent, logoutRec.Code)
	assert.Empty(t, logoutRec.Body.String())

	meAfterLogout := doRequest(router, http.MethodGet, "/admin-api/auth/me", loginOneResp.Data.ApiToken, "")
	assert.Equal(t, http.StatusUnauthorized, meAfterLogout.Code)

	meSessionTwo := doRequest(router, http.MethodGet, "/admin-api/auth/me", loginTwoResp.Data.ApiToken, "")
	assert.Equal(t, http.StatusOK, meSessionTwo.Code)
}

func TestToolsAdminHttp(t *testing.T) {
	_, router, token := newTestRouter(t)

	unauthRec := doRequest(router, http.MethodGet, "/admin-api/tools/links", "", "")
	assert.Equal(t, http.StatusUnauthorized, unauthRec.Code)

	rec := doRequest(router, http.MethodGet, "/admin-api/tools/links", token, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var resp struct {
		Data []struct {
			Name string `json:"name"`
			Url  string `json:"url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Data, 1)
	assert.Equal(t, "RabbitMQ", resp.Data[0].Name)
	assert.Equal(t, "http://localhost:25672", resp.Data[0].Url)
}
