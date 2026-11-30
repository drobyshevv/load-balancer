package pool

import (
	"net/url"
	"testing"

	errs "github.com/drobyshevv/load-balancer/internal/errors"
	"github.com/stretchr/testify/require"
)

var testBackendURLs = []string{
	"http://localhost:8081",
	"http://localhost:8082",
	"http://localhost:8083",
	"http://localhost:8084",
	"http://localhost:8085",
}

func newTestURLs(t *testing.T) []url.URL {
	t.Helper()

	urls := make([]url.URL, 0, len(testBackendURLs))
	for _, v := range testBackendURLs {
		url, err := url.Parse(v)
		if err != nil {
			t.Fatal(err)
		}
		urls = append(urls, *url)
	}

	return urls
}

func TestNewPool(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)
	require.NotNil(t, pool)
	require.Equal(t, len(urls), len(pool.Servers))

	for i := range pool.Servers {
		s := &pool.Servers[i]
		require.Equal(t, urls[i], *s.url)
	}
}

func TestNewPoolWithEmptyUrls(t *testing.T) {
	urls := []url.URL{}
	_, err := NewPool(urls)
	require.ErrorIs(t, err, errs.ErrEmptyUrls)
}

func TestSetStatus(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)
	require.NotNil(t, pool)

	pool.Servers[1].SetStatus(ServerStatusClosed)
	pool.Servers[2].SetStatus(ServerStatusUnavailable)

	require.Equal(t, pool.Servers[1].status, ServerStatusClosed)
	require.Equal(t, pool.Servers[2].status, ServerStatusUnavailable)

}

func TestGetHealthyServers(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)
	require.NotNil(t, pool)

	pool.Servers[3].SetStatus(ServerStatusClosed)
	pool.Servers[4].SetStatus(ServerStatusUnavailable)

	servers := pool.GetHealthyServers()

	require.Equal(t, len(urls)-2, len(servers))

	for i, s := range servers {
		require.Equal(t, urls[i], s)
	}
}

func TestGetHealthyServersWhenAllUnavailable(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)
	require.NotNil(t, pool)

	for i := range pool.Servers {
		s := &pool.Servers[i]
		s.SetStatus(ServerStatusUnavailable)
	}

	servers := pool.GetHealthyServers()
	require.Equal(t, []url.URL{}, servers)
}

func TestGetHost(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)
	require.NotNil(t, pool)

	for i := range pool.Servers {
		s := &pool.Servers[i]
		require.Equal(t, urls[i].Host, s.url.Host)
	}
}
