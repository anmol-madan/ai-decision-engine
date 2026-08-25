package interfaces

import "context"

type IdempotencyChecker interface {
	Check(ctx context.Context, key string) (bool, error)
	Store(ctx context.Context, key string, ttlSeconds int) error
}
