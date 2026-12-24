package preferencesapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kaptree/kapoj/apps/server/internal/config"
	"github.com/kaptree/kapoj/apps/server/internal/router"
	"github.com/kaptree/kapoj/apps/server/internal/storage"
	"github.com/kaptree/kapoj/apps/server/internal/testutil"
)

type noopQueue struct{}

func (noopQueue) Enqueue(context.Context, int64) error { return nil }

type fx struct {
	t *testing.T
	h http.Handler
}

func newFx(t *testing.T) *fx {
	t.Helper()
	g := testutil.PG(t)
	mr := miniredis.RunT(t)
	store, err := storage.NewLocal(t.TempDir())
	require.NoError(t, err)
	h := router.New(router.Deps{
		DB: g, Redis: redis.NewClient(&redis.Options{Addr: mr.Addr()}), Storage: store,
		Config: &config.Config{
			JWTSecret: strings.Repeat("s", 32), AccessTokenTTL: 15 * time.Minute,
			RefreshTokenTTL: time.Hour, SubmitCooldown: time.Second,
		},
		Enqueuer: noopQueue{},
	})
	return &fx{t: t, h: h}
}

func (f *fx) do(method, path, token string, body any) (*httptest.ResponseRecorder, map[string]any) {
	var buf bytes.Buffer
	if body != nil {
		require.NoError(f.t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.h.ServeHTTP(w, req)
	var resp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	return w, resp
}

func (f *fx) register(name string) string {
	f.t.Helper()
	w, _ := f.do(http.MethodPost, "/api/auth/register", "", map[string]string{
		"username": name, "email": name + "@example.com", "password": "correct-horse",
	})
	require.Equal(f.t, http.StatusCreated, w.Code, w.Body.String())
	w, resp := f.do(http.MethodPost, "/api/auth/login", "", map[string]string{
		"account": name, "password": "correct-horse",
	})
	require.Equal(f.t, http.StatusOK, w.Code)
	return resp["data"].(map[string]any)["accessToken"].(string)
}

func dataOf(t *testing.T, resp map[string]any) map[string]any {
	t.Helper()
	data, ok := resp["data"].(map[string]any)
	require.True(t, ok, "expected data object, got %T", resp["data"])
	return data
}

func TestPreferencesRequireAuth(t *testing.T) {
	f := newFx(t)
	w, _ := f.do(http.MethodGet, "/api/users/me/preferences", "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestPreferencesGetDefaultsAndPut(t *testing.T) {
	f := newFx(t)
	tok := f.register("pref_api")

	w, resp := f.do(http.MethodGet, "/api/users/me/preferences", tok, nil)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	initial := dataOf(t, resp)
	assert.Equal(t, "dark", initial["theme"])
	assert.Equal(t, "cpp", initial["defaultLanguage"])
	assert.Empty(t, initial["codeTemplates"])

	w, resp = f.do(http.MethodPut, "/api/users/me/preferences", tok, map[string]any{
		"theme":           "light",
		"defaultLanguage": "python3",
		"codeTemplates": map[string]string{
			"python3": "print('hi')\n",
			"cpp":     "",
		},
	})
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	saved := dataOf(t, resp)
	assert.Equal(t, "light", saved["theme"])
	assert.Equal(t, "python3", saved["defaultLanguage"])
	assert.Equal(t, map[string]any{"python3": "print('hi')\n"}, saved["codeTemplates"])

	w, resp = f.do(http.MethodGet, "/api/users/me/preferences", tok, nil)
	require.Equal(t, http.StatusOK, w.Code)
	persisted := dataOf(t, resp)
	assert.Equal(t, saved, persisted)
}

func TestPreferencesRejectsInvalidInput(t *testing.T) {
	f := newFx(t)
	tok := f.register("pref_bad")

	w, resp := f.do(http.MethodPut, "/api/users/me/preferences", tok, map[string]any{
		"theme": "sepia", "defaultLanguage": "cpp",
	})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.EqualValues(t, 40001, resp["code"])

	w, resp = f.do(http.MethodPut, "/api/users/me/preferences", tok, map[string]any{
		"theme": "dark", "defaultLanguage": "ruby",
	})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.EqualValues(t, 40001, resp["code"])
}
