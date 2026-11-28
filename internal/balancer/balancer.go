package balancer

import (
	"fmt"
	"net/url"
	"slices"
	"sync/atomic"
)

type Balancer struct {
	pool    []url.URL
	counter atomic.Int32
}

func NewBalancer(pool []url.URL) (*Balancer, error) {
	if len(pool) == 0 {
		return nil, fmt.Errorf("pool is empty")
	}
	// Shallow copy: url.URL.User pointer is shared.
	ownPool := slices.Clone(pool)
	return &Balancer{
		pool: ownPool,
	}, nil
}

func (b *Balancer) Next() *url.URL {
	return &b.pool[(b.counter.Add(1)-1)%int32(len(b.pool))]
}
