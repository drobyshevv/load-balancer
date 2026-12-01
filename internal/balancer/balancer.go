package balancer

import (
	"fmt"
	"net/url"
	"sync/atomic"

	errs "github.com/drobyshevv/load-balancer/internal/errors"
	"github.com/drobyshevv/load-balancer/internal/pool"
)

type Pool interface {
	GetHealthyServers() []pool.ServerInfo
	SetStatus(id int, status pool.ServerStatus) error
}

type Balancer struct {
	counter atomic.Int32
	pool    Pool
}

func NewBalancer(pool Pool) *Balancer {
	return &Balancer{
		counter: atomic.Int32{},
		pool:    pool,
	}
}

func (b *Balancer) Next() (*url.URL, error) {
	if b.pool == nil {
		return nil, fmt.Errorf("balancer.Next: %w", errs.ErrNilPool)
	}
	servers := b.pool.GetHealthyServers()
	if len(servers) == 0 {
		return nil, fmt.Errorf("balancer.Next: %w", errs.ErrAllServersUnavailable)
	}

	return servers[(b.counter.Add(1)-1)%int32(len(servers))].Url.Clone(), nil
}
