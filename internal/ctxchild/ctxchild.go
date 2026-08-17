package ctxchild

import (
	"context"
	"time"
)

func Run(parent context.Context, work func(context.Context) error) error {
	// derive from parent so cancellation propagates; the timeout still bounds the run
	ctx, cancel := context.WithTimeout(parent, time.Hour)
	defer cancel()
	return work(ctx)
}
