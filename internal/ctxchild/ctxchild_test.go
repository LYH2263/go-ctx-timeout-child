package ctxchild

import (
	"context"
	"testing"
	"time"
)

func TestParentCancel(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := Run(parent, func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
			return nil
		}
	})
	if time.Since(start) > 500*time.Millisecond {
		t.Fatal("parent cancel not observed")
	}
	if err == nil {
		t.Fatal("expected error")
	}
}
