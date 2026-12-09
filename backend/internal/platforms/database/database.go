package database

import "context"

type Pinger interface {
	Ping(ctx context.Context) error
}

type Closer interface {
	Close(ctx context.Context) error
}

type Database interface {
	Pinger
	Closer
}
