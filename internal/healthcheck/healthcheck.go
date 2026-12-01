package healthcheck

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/drobyshevv/load-balancer/internal/config"
	errs "github.com/drobyshevv/load-balancer/internal/errors"
	"github.com/drobyshevv/load-balancer/internal/pool"
)

type Pool interface {
	GetAllServers() []pool.ServerInfo
	SetStatus(id int, status pool.ServerStatus) error
}

type Healthcheck struct {
	log    *slog.Logger
	cfg    config.HealthCheck
	pool   Pool
	client *http.Client
}

func NewHealthcheck(log *slog.Logger, cfg config.HealthCheck, pool Pool) (*Healthcheck, error) {
	if log == nil {
		return nil, errs.ErrNilLogger
	}

	log = log.With(slog.String("op", "healthcheck"))

	return &Healthcheck{
		log:    log,
		cfg:    cfg,
		pool:   pool,
		client: &http.Client{},
	}, nil
}

func (h *Healthcheck) Run(ctx context.Context) error {
	ticker := time.NewTicker(h.cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			err := h.check(ctx)
			if err != nil {
				return err
			}
		}
	}
}

func (h *Healthcheck) check(ctx context.Context) error {
	servers := h.pool.GetAllServers()
	if len(servers) == 0 {
		return errs.ErrEmptyUrls
	}

	for _, s := range servers {
		checkCtx, cancel := context.WithTimeout(ctx, h.cfg.Timeout)
		req, err := http.NewRequestWithContext(checkCtx, http.MethodGet, s.Url.String()+h.cfg.Path, nil)
		if err != nil {
			cancel()
			continue
		}

		resp, err := h.client.Do(req)
		if err != nil {
			h.log.Error("failed HTTP request", "err", err)
			if err := h.pool.SetStatus(s.ID, pool.ServerStatusUnavailable); err != nil {
				h.log.Warn("failed set status", "server_id", s.ID, "status", s.Status, "err", err)
			}
			cancel()
			continue
		}

		resp.Body.Close()
		cancel()

		if resp.StatusCode != http.StatusOK {
			h.log.Info("server is unavailable", "server_id", s.ID)
			if err := h.pool.SetStatus(s.ID, pool.ServerStatusUnavailable); err != nil {
				h.log.Warn("failed set status", "server_id", s.ID, "status", s.Status, "err", err)
			}
		} else if s.Status != pool.ServerStatusOk {
			if err := h.pool.SetStatus(s.ID, pool.ServerStatusOk); err != nil {
				h.log.Warn("failed set status", "server_id", s.ID, "status", s.Status, "err", err)
			}
		}
	}
	return nil
}
