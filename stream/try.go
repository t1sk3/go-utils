package stream

import (
	"context"
	"sync"
)

// TryMapConcurrent applies mapper to the elements on at most n goroutines at once and
// returns the results in source order. It is the counterpart of MapConcurrent for work
// that can fail or be cancelled, such as I/O:
//
//	pages, err := urls.TryMapConcurrent(ctx, 8, fetch)
//
// mapper receives a context derived from ctx. The first call to return an error
// cancels that context for the other calls, stops reading the source, and
// TryMapConcurrent returns that error with a nil slice; errors that follow it,
// typically from calls that saw the cancellation, are dropped. If ctx ends before an
// error occurs, TryMapConcurrent returns ctx's error instead, and if it has already
// ended, mapper is never called. Elements that start after the context is cancelled
// are skipped. The source may be infinite: reading stops at the first error.
//
// TryMapConcurrent returns only after every call it started has finished, so mapper
// should watch its context; a call that ignores it delays the return. A panic or
// runtime.Goexit in mapper or the source cancels the context and is raised again on
// the calling goroutine once the other calls have finished, as for ParallelStream; it
// takes precedence over an error.
//
// With no elements, it returns an empty, non-nil slice. TryMapConcurrent panics if
// mapper is nil or n is not positive. For a mapper that runs lazily on the consuming
// goroutine and keeps every outcome, use TryMap.
func (s Stream[T]) TryMapConcurrent[R any](ctx context.Context, n int, mapper func(context.Context, T) (R, error)) ([]R, error) {
	if n <= 0 {
		panic("stream: TryMapConcurrent requires a positive number of goroutines")
	}
	checkFunc(mapper == nil, "TryMapConcurrent")
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	parent := ctx
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	// fail records the first error and cancels ctx. An error that comes after parent
	// ended is reported as parent's error, so the caller sees why the run stopped.
	var (
		once     sync.Once
		firstErr error
	)
	fail := func(err error) {
		once.Do(func() {
			if perr := parent.Err(); perr != nil {
				err = perr
			}
			firstErr = err
			cancel()
		})
	}

	src := s.All()
	tasks := func(yield func(func() (tryResult[R], bool)) bool) {
		completed := false
		defer func() {
			if !completed {
				cancel() // the source panicked or called runtime.Goexit
			}
		}()
		for v := range src {
			if ctx.Err() != nil {
				fail(ctx.Err())
				completed = true
				return
			}
			task := func() (tryResult[R], bool) {
				if err := ctx.Err(); err != nil {
					fail(err) // started after the cancellation: skip the work
					return tryResult[R]{err: err}, true
				}
				completed := false
				defer func() {
					if !completed {
						cancel() // mapper panicked or called runtime.Goexit
					}
				}()
				r, err := mapper(ctx, v)
				completed = true
				if err != nil {
					fail(err)
				}
				return tryResult[R]{value: r, err: err}, true
			}
			// Check again after yield, which may have waited for a free goroutine, so
			// that no further element is read once a call has failed.
			if !yield(task) || ctx.Err() != nil {
				if ctx.Err() != nil {
					fail(ctx.Err())
				}
				completed = true
				return
			}
		}
		completed = true
	}

	// Take every result, even after an error, instead of stopping at the first failed
	// slot: a panic in a later slot must still reach the caller. This stays bounded,
	// because tasks stops reading the source once ctx is cancelled.
	out := make([]R, 0, sizeHint(s.size))
	failed := false
	runParallel(tasks, n, nil, func(r tryResult[R]) bool {
		if r.err != nil {
			failed = true
		}
		if !failed {
			out = append(out, r.value)
		}
		return true
	})
	// runParallel has waited for every goroutine, so firstErr is safe to read.
	if firstErr != nil {
		return nil, firstErr
	}
	return out, nil
}

type tryResult[R any] struct {
	value R
	err   error
}
