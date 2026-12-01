package balancer

import (
	"net/url"
	"sync"
	"testing"

	errs "github.com/drobyshevv/load-balancer/internal/errors"
	"github.com/drobyshevv/load-balancer/internal/pool"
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

func newTestPool(t *testing.T) *pool.Pool {
	t.Helper()

	urls := newTestURLs(t)

	p, err := pool.NewPool(urls)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func newTestBalancer(t *testing.T, pool *pool.Pool) *Balancer {
	t.Helper()

	return NewBalancer(pool)
}

func newTestPoolWithURLs(t *testing.T, urls []url.URL) *pool.Pool {
	t.Helper()

	p, err := pool.NewPool(urls)
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func setAllServersHealthy(t *testing.T, p *pool.Pool) {
	t.Helper()

	for _, s := range p.GetAllServers() {
		err := p.SetStatus(s.ID, pool.ServerStatusOk)
		require.NoError(t, err)
	}
}

func TestNext(t *testing.T) {
	p := newTestPool(t)
	b := newTestBalancer(t, p)
	require.NotNil(t, b)

	setAllServersHealthy(t, p)

	urls := newTestURLs(t)

	tests := []struct {
		name string
		want url.URL
	}{
		{"first call", urls[0]},
		{"second call", urls[1]},
		{"third call", urls[2]},
		{"fourth call", urls[3]},
		{"fifth call", urls[4]},
		{"sixth call", urls[0]},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, err := b.Next()
			if assert.NoError(t, err) {
				require.NotNil(t, url)
				require.Equal(t, tt.want, *url)
			}
		})
	}

}

func TestNextAloneServer(t *testing.T) {
	url1, err := url.Parse(testBackendURLs[0])
	require.NoError(t, err)

	urls := []url.URL{}
	urls = append(urls, *url1)

	p := newTestPoolWithURLs(t, urls)
	b := newTestBalancer(t, p)

	setAllServersHealthy(t, p)

	for range 5 {
		url, err := b.Next()
		require.NoError(t, err)
		require.Equal(t, url1, url)
	}
}

func TestNextWhenPoolIsNil(t *testing.T) {
	p := newTestPool(t)
	b := newTestBalancer(t, p)
	require.NotNil(t, b)

	b.pool = nil

	_, err := b.Next()
	require.ErrorIs(t, err, errs.ErrNilPool)
}

func TestNextConcurrent(t *testing.T) {
	p := newTestPool(t)
	require.NotNil(t, p)
	b := newTestBalancer(t, p)
	require.NotNil(t, b)

	setAllServersHealthy(t, p)

	wg := sync.WaitGroup{}
	count := make(chan *url.URL, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			url, err := b.Next()
			require.NoError(t, err)
			require.NotNil(t, url)
			count <- url
		}()
	}

	wg.Wait()
	close(count)

	require.Equal(t, 100, len(count))

	ht := make(map[url.URL]int)

	for c := range count {
		ht[*c]++
	}

	require.Len(t, ht, 5)

	for _, calls := range ht {
		require.Contains(t, []int{19, 20, 21}, calls)
	}
}
