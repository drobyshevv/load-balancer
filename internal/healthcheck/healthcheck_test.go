package healthcheck

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/drobyshevv/load-balancer/internal/config"
	errs "github.com/drobyshevv/load-balancer/internal/errors"
	"github.com/drobyshevv/load-balancer/internal/pool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestPool(t *testing.T, urls []url.URL) *pool.Pool {
	pool, err := pool.NewPool(urls)
	require.NoError(t, err)
	require.NotNil(t, pool)
	return pool
}

func newTestServer(t *testing.T, statusCode int) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/health" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(statusCode)
		},
	))
	t.Cleanup(server.Close)
	return server
}

func newTestURLs(t *testing.T, servers ...*httptest.Server) []url.URL {
	t.Helper()

	urls := make([]url.URL, 0, len(servers))

	for _, server := range servers {
		u, err := url.Parse(server.URL)
		require.NoError(t, err)

		urls = append(urls, *u)
	}

	return urls
}

func newTestConfig() config.HealthCheck {
	return config.HealthCheck{
		Interval: time.Second,
		Timeout:  time.Second,
		Path:     "/health",
	}
}

func TestNewHealthcheck(t *testing.T) {
	log := slog.New(slog.DiscardHandler)

	server := newTestServer(t, 200)
	require.NotNil(t, server)

	urls := newTestURLs(t, server)

	pool := newTestPool(t, urls)
	require.NotNil(t, pool)

	h, err := NewHealthcheck(log, newTestConfig(), pool)
	require.NoError(t, err)
	require.NotNil(t, h)
}

func TestNewHealthcheckWhenLoggerIsNil(t *testing.T) {
	_, err := NewHealthcheck(nil, newTestConfig(), nil)
	require.ErrorIs(t, err, errs.ErrNilLogger)
}

func TestCheck(t *testing.T) {
	log := slog.New(slog.DiscardHandler)

	server1 := newTestServer(t, 200)
	server2 := newTestServer(t, 200)
	server3 := newTestServer(t, 500)
	require.NotNil(t, server1)
	require.NotNil(t, server2)
	require.NotNil(t, server3)

	urls := newTestURLs(t, server1, server2, server3)

	p := newTestPool(t, urls)
	require.NotNil(t, p)

	h, err := NewHealthcheck(log, newTestConfig(), p)
	require.NoError(t, err)
	require.NotNil(t, h)

	h.check(context.Background())

	servers := p.GetAllServers()
	require.Equal(t, servers[0].Url.String(), server1.URL)
	require.Equal(t, servers[1].Url.String(), server2.URL)
	require.Equal(t, servers[2].Url.String(), server3.URL)

	require.Equal(t, pool.ServerStatusOk, servers[0].Status)
	require.Equal(t, pool.ServerStatusOk, servers[1].Status)
	require.Equal(t, pool.ServerStatusUnavailable, servers[2].Status)
}

func TestCheckWhenAllServersUnavailable(t *testing.T) {
	log := slog.New(slog.DiscardHandler)

	server1 := newTestServer(t, 500)
	server2 := newTestServer(t, 500)
	server3 := newTestServer(t, 500)
	require.NotNil(t, server1)
	require.NotNil(t, server2)
	require.NotNil(t, server3)

	urls := newTestURLs(t, server1, server2, server3)

	p := newTestPool(t, urls)
	require.NotNil(t, p)

	h, err := NewHealthcheck(log, newTestConfig(), p)
	require.NoError(t, err)
	require.NotNil(t, h)

	err = h.check(context.Background())
	require.NoError(t, err)

	servers := p.GetAllServers()

	require.Equal(t, servers[0].Url.String(), server1.URL)
	require.Equal(t, servers[1].Url.String(), server2.URL)
	require.Equal(t, servers[2].Url.String(), server3.URL)

	require.Equal(t, pool.ServerStatusUnavailable, servers[0].Status)
	require.Equal(t, pool.ServerStatusUnavailable, servers[1].Status)
	require.Equal(t, pool.ServerStatusUnavailable, servers[2].Status)
}

func TestCheckWhenServerRecovered(t *testing.T) {
	log := slog.New(slog.DiscardHandler)

	server := newTestServer(t, 200)
	require.NotNil(t, server)

	urls := newTestURLs(t, server)

	p := newTestPool(t, urls)
	require.NotNil(t, p)

	h, err := NewHealthcheck(log, newTestConfig(), p)
	require.NoError(t, err)
	require.NotNil(t, h)

	err = p.SetStatus(0, pool.ServerStatusUnavailable)
	require.NoError(t, err)

	err = h.check(context.Background())
	require.NoError(t, err)

	servers := p.GetAllServers()
	require.Len(t, servers, 1)
	assert.Equal(t, pool.ServerStatusOk, servers[0].Status)
}

func TestRunWhenContextCanceled(t *testing.T) {
	log := slog.New(slog.DiscardHandler)

	server := newTestServer(t, 200)
	require.NotNil(t, server)

	urls := newTestURLs(t, server)

	p := newTestPool(t, urls)
	require.NotNil(t, p)

	h, err := NewHealthcheck(log, newTestConfig(), p)
	require.NoError(t, err)
	require.NotNil(t, h)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	errChan := make(chan error, 1)

	go func() {
		errChan <- h.Run(ctx)
	}()

	cancel()
	require.NoError(t, <-errChan)
}
