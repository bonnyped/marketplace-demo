package processor

import (
	"context"
	"io"
	"sync"
	"time"
)

type (
	CloserFunc        func() error
	CloserContextFunc = func(ctx context.Context) error
)

func (f CloserFunc) Close() error {
	return f()
}

func NewCloserContextFunc(
	f CloserContextFunc,
	ctx context.Context, timeout time.Duration,
) CloserFunc {
	return func() error {
		if timeout > 0 {
			var cancel context.CancelFunc

			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()

			return f(ctx)
		}

		return f(ctx)
	}
}

func WatchForShutdown(ctx context.Context, wg *sync.WaitGroup, closer io.Closer) {
	wg.Go(func() {
		<-ctx.Done()
		_ = closer.Close()
	})
}

func Wrap(ctx context.Context, wg *sync.WaitGroup, cb func(context.Context)) {
	if wg != nil {
		wg.Go(func() {
			if err := ctx.Err(); err != nil {
				return
			}
			cb(ctx)
		})
	} else {
		go func() {
			if err := ctx.Err(); err != nil {
				return
			}
			cb(ctx)
		}()
	}
}
