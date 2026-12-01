package config

import (
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Serv      Server      `yaml:"server"`
	Algorithm string      `yaml:"algorithm"`
	HealthCh  HealthCheck `yaml:"health_check"`
	Backends  []Backend   `yaml:"backends"`
}

type Server struct {
	Address string        `yaml:"addr" env:"SERVER_ADDR"`
	Timeout time.Duration `yaml:"timeout" env:"SERVER_TIMEOUT"`
}

type HealthCheck struct {
	Interval time.Duration `yaml:"interval" env:"HEALTHCHECK_INTERVAL"`
	Timeout  time.Duration `yaml:"timeout" env:"HEALTHCHECK_TIMEOUT"`
	Path     string        `yaml:"path" env:"HEALTHCHECK_PATH"`
}

type Backend struct {
	URL string `yaml:"url"`
}

func NewConfig() (*Config, error) {
	path := fetchConfigPath()
	if path == "" {
		return nil, errors.New("config path is empty")
	}

	cfg := &Config{}

	err := cleanenv.ReadConfig(path, cfg)
	if err != nil {
		return nil, err
	}

	err = cfg.validate()
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func fetchConfigPath() string {
	var path string

	flag.StringVar(&path, "config-path", "", "")
	flag.Parse()

	if path == "" {
		return os.Getenv("CONFIG_PATH")
	}

	return path
}

func (c *Config) validate() error {
	var errs []error

	if c.Serv.Address == "" {
		errs = append(errs, errors.New("server.addr is required"))
	}

	if c.Serv.Timeout <= 0 {
		errs = append(errs, errors.New("server.timeout must be greater than zero"))
	}

	switch c.Algorithm {
	case "round_robin":
	default:
		errs = append(errs, errors.New("unsupported algorithm"))
	}

	if c.HealthCh.Interval <= 0 {
		errs = append(errs, errors.New("health_check.interval must be greater than zero"))
	}

	if c.HealthCh.Timeout <= 0 {
		errs = append(errs, errors.New("health_check.timeout must be greater than zero"))
	}

	if c.HealthCh.Path == "" {
		errs = append(errs, errors.New("health_check.path is required"))
	}

	if len(c.Backends) == 0 {
		errs = append(errs, errors.New("backends must not be empty"))
	}

	for i, backend := range c.Backends {
		u, err := url.ParseRequestURI(backend.URL)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			errs = append(errs, fmt.Errorf("backends[%d].url is invalid", i))
		}
	}

	return errors.Join(errs...)
}
