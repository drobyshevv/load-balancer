package proxy

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/drobyshevv/load-balancer/internal/balancer"
)

type targetKey struct{}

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
			target := r.In.Context().Value(targetKey{}).(*url.URL)

			r.SetURL(target)
			r.SetXForwarded()
		},
	}

	return p
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	next, err := p.balancer.Next()
	if err != nil {
		fmt.Println(err)
		return
	}

	ctx := context.WithValue(r.Context(), targetKey{}, next)

	r = r.WithContext(ctx)

	p.reverse.ServeHTTP(w, r)
	// ...
}
