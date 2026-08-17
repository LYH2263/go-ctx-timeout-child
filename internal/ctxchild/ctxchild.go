package ctxchild

import (
	"context"
	"time"
)

func Run(parent context.Context, work func(context.Context) error) error {
	// BUG: detach from parent
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	return work(ctx)
}
