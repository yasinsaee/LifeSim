package bootstrap

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/yasinsaee/LifeSim/backend/internal/platforms/database/mongodb"
)

// Environment names.
const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

// Config is the root configuration of the application.
type Config struct {
	Env      string
	LogLevel string
	HTTP     HTTPConfig
	Mongo    mongodb.Config
}

// HTTPConfig configures the HTTP server.
type HTTPConfig struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
	BodyLimit         string // echo format, e.g. "1M"
}

// LoadConfig reads the configuration from environment variables.
//
//	APP_ENV                  development | production (default development)
//	LOG_LEVEL                debug | info | warn | error
//	HTTP_ADDR                default :8080
//	HTTP_READ_HEADER_TIMEOUT / HTTP_READ_TIMEOUT / HTTP_WRITE_TIMEOUT /
//	HTTP_IDLE_TIMEOUT / HTTP_SHUTDOWN_TIMEOUT   (Go durations)
//	HTTP_BODY_LIMIT          default 1M
//
// plus every MONGODB_* variable documented in mongodb.LoadConfigFromEnv.
func LoadConfig() (Config, error) {
	cfg := Config{
		Env:      envString("APP_ENV", EnvDevelopment),
		LogLevel: envString("LOG_LEVEL", ""),
		HTTP: HTTPConfig{
			Addr:              envString("HTTP_ADDR", ":8080"),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
			ShutdownTimeout:   15 * time.Second,
			BodyLimit:         envString("HTTP_BODY_LIMIT", "1M"),
		},
	}

	var errs []error
	for _, d := range []struct {
		dst *time.Duration
		key string
	}{
		{&cfg.HTTP.ReadHeaderTimeout, "HTTP_READ_HEADER_TIMEOUT"},
		{&cfg.HTTP.ReadTimeout, "HTTP_READ_TIMEOUT"},
		{&cfg.HTTP.WriteTimeout, "HTTP_WRITE_TIMEOUT"},
		{&cfg.HTTP.IdleTimeout, "HTTP_IDLE_TIMEOUT"},
		{&cfg.HTTP.ShutdownTimeout, "HTTP_SHUTDOWN_TIMEOUT"},
	} {
		if v, ok := os.LookupEnv(d.key); ok && strings.TrimSpace(v) != "" {
			parsed, err := time.ParseDuration(strings.TrimSpace(v))
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", d.key, err))
				continue
			}
			*d.dst = parsed
		}
	}
	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("invalid http config: %w", err)
	}

	switch cfg.Env {
	case EnvDevelopment, EnvProduction:
	default:
		return Config{}, fmt.Errorf("APP_ENV must be %q or %q, got %q", EnvDevelopment, EnvProduction, cfg.Env)
	}

	mongoCfg, err := mongodb.LoadConfigFromEnv()
	if err != nil {
		return Config{}, err
	}
	cfg.Mongo = mongoCfg

	return cfg, nil
}

func (c Config) IsProduction() bool { return c.Env == EnvProduction }

func envString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}
