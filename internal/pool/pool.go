package pool

import (
	"fmt"
	"net/url"
	"sync"

	errs "github.com/drobyshevv/load-balancer/internal/errors"
)

type ServerStatus string

const (
	ServerStatusRegistered  ServerStatus = "registered"
	ServerStatusOk          ServerStatus = "ok"
	ServerStatusUnavailable ServerStatus = "unavailable"
	ServerStatusClosed      ServerStatus = "closed"
)

type Pool struct {
	Servers []Server
}

type Server struct {
	mu     sync.RWMutex
	url    *url.URL
	status ServerStatus
}

func NewPool(urls []url.URL) (*Pool, error) {
	if len(urls) == 0 {
		return nil, fmt.Errorf("pool.NewPool: %w", errs.ErrEmptyUrls)
	}
	s := []Server{}
	for _, u := range urls {
		s = append(s, Server{
			url:    u.Clone(),
			status: ServerStatusRegistered,
		})
	}
	return &Pool{
		Servers: s,
	}, nil
}

func (p *Pool) GetHealthyServers() []url.URL {
	servers := []url.URL{}
	for i := range p.Servers {
		s := &p.Servers[i]
		s.mu.RLock()
		if s.status == ServerStatusOk || s.status == ServerStatusRegistered {
			servers = append(servers, *s.url.Clone())
		}
		s.mu.RUnlock()
	}
	return servers
}

func (s *Server) SetStatus(status ServerStatus) {
	s.mu.Lock()
	s.status = status
	s.mu.Unlock()
}

func (s *Server) GetHost() string {
	return s.url.Host
}
