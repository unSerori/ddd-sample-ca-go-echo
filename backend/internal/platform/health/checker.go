package health

import (
	"context"
	"time"
)

type Checker interface {
	Name() string
	Check(ctx context.Context) error
}

const defaultTimeout = 2 * time.Second

type Target struct {
	Checker Checker
	Timeout time.Duration
}

func (t Target) timeout() time.Duration {
	if t.Timeout <= 0 {
		return defaultTimeout
	}

	return t.Timeout
}

func (t Target) check(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, t.timeout())
	defer cancel()

	return t.Checker.Check(ctx)
}
