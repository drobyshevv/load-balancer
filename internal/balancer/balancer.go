package balancer

import (
	"net/http/httputil"
	"net/url"
)

type Balancer struct {
	pool  []url.URL
	proxy *httputil.ReverseProxy
}

func NewBalancer(pool []url.URL) *Balancer {
	return &Balancer{
		pool: pool,
	}
}

func (b *Balancer) Next() *url.URL {
	return &b.pool[0]
}
