package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/drobyshevv/load-balancer/internal/balancer"
	"github.com/drobyshevv/load-balancer/internal/config"
	errs "github.com/drobyshevv/load-balancer/internal/errors"
	"github.com/drobyshevv/load-balancer/internal/healthcheck"
	"github.com/drobyshevv/load-balancer/internal/pool"
	"github.com/drobyshevv/load-balancer/internal/proxy"
)

type App struct {
	server        *http.Server
	healthchecker *healthcheck.Healthcheck
}

func NewApp(log *slog.Logger, cfg *config.Config) (*App, error) {
	urls, err := parseUrls(cfg.Backends)
	if err != nil {
		return nil, fmt.Errorf("app.NewApp: %w", err)
	}

	p, err := pool.NewPool(urls)
	if err != nil {
		return nil, fmt.Errorf("app.NewApp: %w", err)
	}
	if p == nil {
		return nil, fmt.Errorf("app.NewApp: %w", errs.ErrNilPool)
	}

	b := balancer.NewBalancer(p)
	if b == nil {
		return nil, fmt.Errorf("app.NewApp: %w", errs.ErrNilBalancer)
	}

	h, err := healthcheck.NewHealthcheck(log, cfg.HealthCh, p)
	if err != nil {
		return nil, fmt.Errorf("app.NewApp: %w", err)
	}

	prx := proxy.NewProxy(b)

	server := http.Server{
		Handler:  prx,
		Addr:     cfg.Serv.Address,
		ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelDebug),
	}

	return &App{
		server:        &server,
		healthchecker: h,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	wg := sync.WaitGroup{}

	errHealthCh := make(chan error, 1)

	wg.Add(1)
	go func() {
		defer wg.Done()
		errHealthCh <- a.healthchecker.Run(runCtx)
	}()

	errServerCh := make(chan error, 1)

	wg.Add(1)
	go func() {
		defer wg.Done()
		errServerCh <- a.server.ListenAndServe()
	}()

	var err []error
	select {
	case <-ctx.Done():
	case errH := <-errHealthCh:
		err = append(err, errH)
	case errS := <-errServerCh:
		if !errors.Is(errS, http.ErrServerClosed) {
			err = append(err, errS)
		}
	}
	cancel()
	err = append(err, a.stop())
	wg.Wait()
	return errors.Join(err...)
}

func (a *App) stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	if err := a.server.Shutdown(ctx); err != nil {
		return errors.Join(err, a.server.Close())
	}
	return nil
}

func parseUrls(backends []config.Backend) ([]url.URL, error) {
	urls := []url.URL{}
	for _, b := range backends {
		url, err := url.Parse(b.URL)
		if err != nil {
			return nil, err
		}
		urls = append(urls, *url)
	}
	return urls, nil
}
