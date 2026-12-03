package proxy

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/drobyshevv/load-balancer/internal/balancer"
	"github.com/drobyshevv/load-balancer/internal/pool"
	"github.com/stretchr/testify/require"
)

func TestServerHTTP(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	urls := []url.URL{}
	u, err := url.Parse(backend.URL)
	require.NoError(t, err)
	urls = append(urls, *u)

	p, err := pool.NewPool(urls)
	require.NoError(t, err)

	p.SetStatus(0, pool.ServerStatusOk)

	b := balancer.NewBalancer(p)

	pr := NewProxy(b)

	recorder := httptest.NewRecorder()

	req := httptest.NewRequest("GET", "http://example.com/foo", nil)

	pr.ServeHTTP(recorder, req)

	require.Equal(t, 200, recorder.Code)
}

func TestServeHTTPWhenAllServersUnavailable(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	urls := []url.URL{}
	u, err := url.Parse(backend.URL)
	require.NoError(t, err)
	urls = append(urls, *u)

	p, err := pool.NewPool(urls)
	require.NoError(t, err)

	p.SetStatus(0, pool.ServerStatusUnavailable)

	b := balancer.NewBalancer(p)

	pr := NewProxy(b)

	recorder := httptest.NewRecorder()

	req := httptest.NewRequest("GET", "http://example.com/foo", nil)

	pr.ServeHTTP(recorder, req)

	require.Equal(t, 503, recorder.Code)
}

func TestServeHTTPWhenBalancerFails(t *testing.T) {
	b := balancer.NewBalancer(nil)

	pr := NewProxy(b)

	recorder := httptest.NewRecorder()

	req := httptest.NewRequest("GET", "http://example.com/foo", nil)

	pr.ServeHTTP(recorder, req)

	require.Equal(t, 500, recorder.Code)
}
