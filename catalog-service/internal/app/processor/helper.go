package processor

import (
	"context"
	"sync"
)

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
