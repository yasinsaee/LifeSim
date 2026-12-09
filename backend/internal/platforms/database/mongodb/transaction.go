package mongodb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readconcern"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

func (c *Client) WithTransaction(
	ctx context.Context,
	fn func(ctx context.Context) error,
	opts ...options.Lister[options.TransactionOptions],
) error {
	if c.closed.Load() {
		return ErrClosed
	}

	session, err := c.raw.StartSession()
	if err != nil {
		return fmt.Errorf("mongodb: start session: %w", Translate(err))
	}
	defer session.EndSession(ctx)

	txOpts := make([]options.Lister[options.TransactionOptions], 0, len(opts)+1)
	txOpts = append(txOpts, options.Transaction().
		SetReadConcern(readconcern.Majority()).
		SetWriteConcern(writeconcern.Majority()))
	txOpts = append(txOpts, opts...)

	_, err = session.WithTransaction(ctx, func(txCtx context.Context) (any, error) {
		return nil, fn(txCtx)
	}, txOpts...)
	return err
}
