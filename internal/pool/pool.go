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
	servers map[int]*Server
	order   []int
}

type Server struct {
	mu     sync.RWMutex
	url    url.URL
	status ServerStatus
}

type ServerInfo struct {
	ID     int
	Url    url.URL
	Status ServerStatus
}

func NewPool(urls []url.URL) (*Pool, error) {
	if len(urls) == 0 {
		return nil, fmt.Errorf("pool.NewPool: %w", errs.ErrEmptyUrls)
	}
	s := make(map[int]*Server, len(urls))
	o := make([]int, 0, len(urls))
	for i, u := range urls {
		s[i] = &Server{
			url:    *u.Clone(),
			status: ServerStatusRegistered,
		}
		o = append(o, i)
	}
	return &Pool{
		servers: s,
		order:   o,
	}, nil
}

func (p *Pool) GetAllServers() []ServerInfo {
	servers := []ServerInfo{}

	for _, id := range p.order {
		s := p.servers[id]
		s.mu.RLock()
		servers = append(servers, ServerInfo{
			ID:     id,
			Url:    *s.url.Clone(),
			Status: s.status,
		})
		s.mu.RUnlock()
	}
	return servers
}

func (p *Pool) GetHealthyServers() []ServerInfo {
	servers := []ServerInfo{}

	for _, id := range p.order {
		s := p.servers[id]
		info, ok := s.info(id)
		if !ok {
			continue
		}
		servers = append(servers, info)
	}
	return servers
}

func (p *Pool) SetStatus(id int, status ServerStatus) error {
	s, ok := p.servers[id]
	if !ok {
		return fmt.Errorf("pool.SetStatus: %w", errs.ErrUnknownServerID)
	}
	s.mu.Lock()
	s.status = status
	s.mu.Unlock()
	return nil
}

func (s *Server) info(id int) (ServerInfo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.status != ServerStatusOk &&
		s.status != ServerStatusRegistered {
		return ServerInfo{}, false
	}

	return ServerInfo{
		ID:     id,
		Url:    *s.url.Clone(),
		Status: s.status,
	}, true
}
