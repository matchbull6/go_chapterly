package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type Job func(ctx context.Context) error

func Every(ctx context.Context, name string, interval time.Duration, job Job) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := run(ctx, job); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "job failed", "job", name, "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func run(ctx context.Context, job Job) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("panic: %v", v)
		}
	}()
	return job(ctx)
}
