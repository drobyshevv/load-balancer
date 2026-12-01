package proxy

import (
	"context"
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/drobyshevv/load-balancer/internal/balancer"
	errs "github.com/drobyshevv/load-balancer/internal/errors"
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
		switch {
		case errors.Is(err, errs.ErrAllServersUnavailable):
			http.Error(w, http.StatusText(http.StatusServiceUnavailable), http.StatusServiceUnavailable)
		default:
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
		return
	}

	ctx := context.WithValue(r.Context(), targetKey{}, next)

	r = r.WithContext(ctx)

	p.reverse.ServeHTTP(w, r)
	// ...
}
