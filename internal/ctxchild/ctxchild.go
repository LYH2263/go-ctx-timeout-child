package ctxchild

import (
	"context"
	"time"
)

func Run(parent context.Context, work func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(parent, time.Hour)
	defer cancel()
	return work(ctx)
}
