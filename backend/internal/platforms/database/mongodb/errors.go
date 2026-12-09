package mongodb

import (
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	ErrNotFound     = errors.New("mongodb: document not found")
	ErrDuplicateKey = errors.New("mongodb: duplicate key")
	ErrTimeout      = errors.New("mongodb: operation timed out")
	ErrConnection   = errors.New("mongodb: connection error")
	ErrClosed       = errors.New("mongodb: client is closed")
)

func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound) || errors.Is(err, mongo.ErrNoDocuments)
}

func IsDuplicateKey(err error) bool {
	return errors.Is(err, ErrDuplicateKey) || mongo.IsDuplicateKeyError(err)
}

func IsTimeout(err error) bool {
	return errors.Is(err, ErrTimeout) || mongo.IsTimeout(err)
}

func IsConnection(err error) bool {
	return errors.Is(err, ErrConnection) || mongo.IsNetworkError(err)
}

func Translate(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, mongo.ErrNoDocuments):
		return fmt.Errorf("%w: %w", ErrNotFound, err)
	case mongo.IsDuplicateKeyError(err):
		return fmt.Errorf("%w: %w", ErrDuplicateKey, err)
	case mongo.IsTimeout(err):
		return fmt.Errorf("%w: %w", ErrTimeout, err)
	case mongo.IsNetworkError(err):
		return fmt.Errorf("%w: %w", ErrConnection, err)
	default:
		return err
	}
}
