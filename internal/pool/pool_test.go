package pool

import (
	"net/url"
	"testing"

	errs "github.com/drobyshevv/load-balancer/internal/errors"
	"github.com/stretchr/testify/assert"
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
	require.Equal(t, len(urls), len(pool.servers))

	servers := pool.GetAllServers()

	require.Len(t, servers, len(urls))

	for i, server := range servers {
		require.Equal(t, i, server.ID)
		require.Equal(t, urls[i], server.Url)
		require.Equal(t, ServerStatusRegistered, server.Status)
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

	err = pool.SetStatus(0, ServerStatusClosed)
	require.NoError(t, err)

	err = pool.SetStatus(1, ServerStatusUnavailable)
	require.NoError(t, err)

	servers := pool.GetAllServers()

	require.Equal(t, ServerStatusClosed, servers[0].Status)
	require.Equal(t, ServerStatusUnavailable, servers[1].Status)
}

func TestSetStatusUnknownID(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)
	require.NotNil(t, pool)

	err = pool.SetStatus(999, ServerStatusUnavailable)
	require.ErrorIs(t, err, errs.ErrUnknownServerID)
}

func TestGetAllServers(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)
	require.NotNil(t, pool)

	servers := pool.GetAllServers()

	for i, s := range servers {
		require.Equal(t, i, s.ID)
		require.Equal(t, urls[i], s.Url)
		require.Equal(t, ServerStatusRegistered, s.Status)
	}

}

func TestGetHealthyServers(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)
	require.NotNil(t, pool)

	pool.SetStatus(0, ServerStatusClosed)
	pool.SetStatus(4, ServerStatusUnavailable)

	servers := pool.GetHealthyServers()

	require.Equal(t, len(urls)-2, len(servers))

	for i, s := range servers {
		require.Equal(t, i+1, s.ID)
		require.Contains(t, []ServerStatus{ServerStatusOk, ServerStatusRegistered}, s.Status)
	}

}

func TestGetHealthyServersWhenAllUnavailable(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)
	require.NotNil(t, pool)

	servers := pool.GetAllServers()

	for _, s := range servers {
		pool.SetStatus(s.ID, ServerStatusUnavailable)
	}

	healthy := pool.GetHealthyServers()

	require.Equal(t, []ServerInfo{}, healthy)
}

func TestGetAllServersReturnsCopies(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)

	servers := pool.GetAllServers()
	require.Len(t, servers, len(urls))

	servers[0].Status = ServerStatusClosed
	servers[0].Url.Host = "modified.example.com"

	actual := pool.GetAllServers()

	assert.Equal(t, ServerStatusRegistered, actual[0].Status)
	assert.Equal(t, urls[0].Host, actual[0].Url.Host)
}

func TestGetHealthyServersReturnsCopies(t *testing.T) {
	urls := newTestURLs(t)

	pool, err := NewPool(urls)
	require.NoError(t, err)

	servers := pool.GetHealthyServers()
	require.Len(t, servers, len(urls))

	servers[0].Status = ServerStatusClosed
	servers[0].Url.Host = "modified.example.com"

	actual := pool.GetHealthyServers()

	assert.Len(t, actual, len(urls))
	assert.Equal(t, ServerStatusRegistered, actual[0].Status)
	assert.Equal(t, urls[0].Host, actual[0].Url.Host)
}
