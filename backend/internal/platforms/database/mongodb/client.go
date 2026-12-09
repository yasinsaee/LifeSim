package mongodb

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

type Client struct {
	cfg       Config
	logger    *slog.Logger
	raw       *mongo.Client
	db        *mongo.Database
	closed    atomic.Bool
	closeOnce sync.Once
	closeErr  error
}

func New(ctx context.Context, cfg Config, opts ...Option) (*Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	s := &settings{logger: slog.Default()}
	for _, opt := range opts {
		opt(s)
	}
	logger := s.logger.With(slog.String("component", "mongodb"))

	clientOpts, err := buildClientOptions(cfg, logger)
	if err != nil {
		return nil, err
	}
	for _, hook := range s.hooks {
		hook(clientOpts)
	}

	raw, err := mongo.Connect(clientOpts)
	if err != nil {
		return nil, fmt.Errorf("mongodb: connect %s: %w", cfg.RedactedURI(), err)
	}

	c := &Client{
		cfg:    cfg,
		logger: logger,
		raw:    raw,
		db:     raw.Database(cfg.Database),
	}

	if err := c.pingWithRetry(ctx); err != nil {
		// Release the driver's background goroutines; the startup context may
		// already be cancelled, so use a fresh short one.
		dctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = raw.Disconnect(dctx)
		return nil, err
	}

	logger.Info("connected to mongodb",
		slog.String("uri", cfg.RedactedURI()),
		slog.String("database", cfg.Database),
	)
	return c, nil
}

func (c *Client) Database() *mongo.Database { return c.db }

func (c *Client) DatabaseNamed(name string) *mongo.Database { return c.raw.Database(name) }

func (c *Client) Collection(name string, opts ...options.Lister[options.CollectionOptions]) *mongo.Collection {
	return c.db.Collection(name, opts...)
}

func (c *Client) Native() *mongo.Client { return c.raw }

func (c *Client) Config() Config { return c.cfg }

func (c *Client) Close(ctx context.Context) error {
	c.closeOnce.Do(func() {
		c.closed.Store(true)
		if err := c.raw.Disconnect(ctx); err != nil {
			c.closeErr = fmt.Errorf("mongodb: disconnect: %w", err)
			return
		}
		c.logger.Info("mongodb connection closed")
	})
	return c.closeErr
}

func (c *Client) pingWithRetry(ctx context.Context) error {
	backoff := c.cfg.ConnectRetryBackoff
	attempts := c.cfg.ConnectRetries + 1

	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		pctx, cancel := context.WithTimeout(ctx, c.cfg.ServerSelectionTimeout+c.cfg.ConnectTimeout)
		lastErr = c.raw.Ping(pctx, readpref.Primary())
		cancel()
		if lastErr == nil {
			return nil
		}

		if attempt == attempts || ctx.Err() != nil {
			break
		}
		c.logger.Warn("mongodb not reachable, retrying",
			slog.Int("attempt", attempt),
			slog.Int("max_attempts", attempts),
			slog.Duration("retry_in", backoff),
			slog.String("error", lastErr.Error()),
		)

		select {
		case <-ctx.Done():
			return fmt.Errorf("mongodb: connect %s: %w", c.cfg.RedactedURI(), errors.Join(ctx.Err(), lastErr))
		case <-time.After(backoff):
		}
		if backoff *= 2; backoff > maxConnectBackoff {
			backoff = maxConnectBackoff
		}
	}
	return fmt.Errorf("mongodb: connect %s after %d attempt(s): %w", c.cfg.RedactedURI(), attempts, lastErr)
}

func buildClientOptions(cfg Config, logger *slog.Logger) (*options.ClientOptions, error) {
	o := options.Client().
		ApplyURI(cfg.URI).
		SetAppName(cfg.AppName).
		SetConnectTimeout(cfg.ConnectTimeout).
		SetServerSelectionTimeout(cfg.ServerSelectionTimeout).
		SetMaxPoolSize(cfg.MaxPoolSize).
		SetMinPoolSize(cfg.MinPoolSize).
		SetMaxConnIdleTime(cfg.MaxConnIdleTime).
		SetRetryWrites(!cfg.DisableRetryWrites).
		SetRetryReads(!cfg.DisableRetryReads).
		SetMonitor(newCommandMonitor(logger, cfg.SlowQueryThreshold))

	if cfg.OperationTimeout > 0 {
		o.SetTimeout(cfg.OperationTimeout)
	}
	if len(cfg.Compressors) > 0 {
		o.SetCompressors(cfg.Compressors)
	}

	rp, err := readPreference(cfg.ReadPreference)
	if err != nil {
		return nil, err
	}
	o.SetReadPreference(rp)

	if cfg.WriteConcern == WriteConcernMajority {
		o.SetWriteConcern(writeconcern.Majority())
	}

	if err := o.Validate(); err != nil {
		return nil, fmt.Errorf("mongodb: invalid client options: %w", err)
	}
	return o, nil
}

func readPreference(mode string) (*readpref.ReadPref, error) {
	switch mode {
	case "", ReadPrefPrimary:
		return readpref.Primary(), nil
	case ReadPrefPrimaryPreferred:
		return readpref.PrimaryPreferred(), nil
	case ReadPrefSecondary:
		return readpref.Secondary(), nil
	case ReadPrefSecondaryPreferred:
		return readpref.SecondaryPreferred(), nil
	case ReadPrefNearest:
		return readpref.Nearest(), nil
	default:
		return nil, fmt.Errorf("mongodb: unsupported read preference %q", mode)
	}
}
