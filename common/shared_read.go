package common

import (
	"context"
	"time"

	"golang.org/x/sync/singleflight"
)

// SharedRead joins overlapping reads of the same data. Completed results are not retained.
type SharedRead[T any] struct{ calls singleflight.Group }

func (g *SharedRead[T]) Do(ctx context.Context, key string, read func(context.Context) (T, error)) (T, error) {
	ch := g.calls.DoChan(key, func() (any, error) {
		call, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()
		return read(call)
	})
	var zero T
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case res := <-ch:
		if res.Err != nil || res.Val == nil {
			return zero, res.Err
		}
		return res.Val.(T), nil
	}
}
