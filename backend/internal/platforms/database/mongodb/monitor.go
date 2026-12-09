package mongodb

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/event"
)

func newCommandMonitor(logger *slog.Logger, slow time.Duration) *event.CommandMonitor {
	return &event.CommandMonitor{
		Succeeded: func(ctx context.Context, e *event.CommandSucceededEvent) {
			if slow <= 0 || e.Duration < slow {
				return
			}
			logger.LogAttrs(ctx, slog.LevelWarn, "slow mongodb command",
				slog.String("command", e.CommandName),
				slog.Duration("duration", e.Duration),
				slog.Int64("request_id", e.RequestID),
			)
		},
		Failed: func(ctx context.Context, e *event.CommandFailedEvent) {
			logger.LogAttrs(ctx, slog.LevelError, "mongodb command failed",
				slog.String("command", e.CommandName),
				slog.Duration("duration", e.Duration),
				slog.Int64("request_id", e.RequestID),
				slog.String("failure", fmt.Sprint(e.Failure)),
			)
		},
	}
}
