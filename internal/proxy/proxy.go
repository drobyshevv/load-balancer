package proxy

import (
	"net/http"
	"net/http/httputil"

	"github.com/drobyshevv/load-balancer/internal/balancer"
)

type Proxy struct {
	reverse  *httputil.ReverseProxy
	balancer *balancer.Balancer
}

func NewProxy(b *balancer.Balancer) *Proxy {
	p := &Proxy{
		balancer: b,
	}

	p.reverse = &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			target := p.balancer.Next()

			r.SetURL(target)
			r.SetXForwarded()
		},
	}

	return p
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// ...
	p.reverse.ServeHTTP(w, r)
	// ...
}
