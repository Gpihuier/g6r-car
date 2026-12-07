package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Gpihuier/g6r-car/internal/config"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

type mysqlProbe struct{ err error }

func (p *mysqlProbe) PingContext(context.Context) error { return p.err }

func TestFoundationRoutes(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr(), MaxRetries: -1})
	t.Cleanup(func() { _ = client.Close() })
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	db := &mysqlProbe{}
	origin := "https://desk.example"
	cfg := config.Config{CORSOrigin: origin, JWTSecret: strings.Repeat("a", 32)}
	auth, err := optionalAccess(cfg, client)
	require.NoError(t, err)
	handler := newHandler(db, client, cfg, log, auth)
	call := func(method, path, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("traceparent", "00-11111111111111111111111111111111-2222222222222222-01")
		r.Header.Set("Origin", origin)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	w := call("GET", "/health/ready", "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, origin, w.Header().Get("Access-Control-Allow-Origin"))
	require.Equal(t, "11111111111111111111111111111111", w.Header().Get("X-Trace-ID"))
	db.err = errors.New("database down")
	require.Equal(t, http.StatusServiceUnavailable, call("GET", "/health/ready", "").Code)
	require.Equal(t, http.StatusOK, call("GET", "/health/live", "").Code)
	require.Equal(t, http.StatusNotFound, call("POST", "/api/auth/demo", "").Code)

	raw, err := auth.Tokens.Issue(7, "test", time.Hour)
	require.NoError(t, err)
	require.Equal(t, http.StatusUnauthorized, call("GET", "/api/v1/session", "").Code)
	require.Equal(t, http.StatusOK, call("GET", "/api/v1/session", raw).Code)
	require.Equal(t, http.StatusForbidden, call("GET", "/api/v1/diagnostics", raw).Code)
	require.Equal(t, http.StatusOK, call("DELETE", "/api/v1/session", raw).Code)
	require.Equal(t, http.StatusUnauthorized, call("GET", "/api/v1/session", raw).Code)
	require.Contains(t, call("GET", "/docs/openapi.json", "").Body.String(), "/api/v1/session")

	cfg.JWTSecret = ""
	auth, err = optionalAccess(cfg, client)
	require.NoError(t, err)
	handler = newHandler(db, client, cfg, log, auth)
	require.Equal(t, http.StatusNotFound, call("GET", "/api/v1/session", "").Code)
	require.NotContains(t, call("GET", "/docs/openapi.json", "").Body.String(), "/api/v1/session")
}
