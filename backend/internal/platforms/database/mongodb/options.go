package mongodb

import (
	"log/slog"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Option func(*settings)

type settings struct {
	logger *slog.Logger
	hooks  []func(*options.ClientOptions)
}

func WithLogger(l *slog.Logger) Option {
	return func(s *settings) {
		if l != nil {
			s.logger = l
		}
	}
}

func WithClientOptions(fn func(*options.ClientOptions)) Option {
	return func(s *settings) {
		if fn != nil {
			s.hooks = append(s.hooks, fn)
		}
	}
}
