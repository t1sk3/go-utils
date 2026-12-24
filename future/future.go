// Package future provides Future, the typed result of work running on another goroutine.
//
// It is a small counterpart of Java's CompletableFuture. It saves the channel, struct and
// error plumbing of getting one value back from a goroutine:
//
//	user := future.Go(func() (User, error) { return fetchUser(ctx, id) })
//	orders := future.Go(func() ([]Order, error) { return fetchOrders(ctx, id) })
//
//	u, err := user.Get(ctx)
//	...
//	o, err := orders.Get(ctx)
//
// A Future can be read any number of times, from any goroutine. Then chains a second
// step that may change the type, All waits for every future and fails fast, and Any
// returns the first success:
//
//	total := future.Go(fetchCart).Then(priceCart)
//	pages, err := future.All(ctx, future.Go(fetchA), future.Go(fetchB))
//	fastest, err := future.Any(ctx, future.Go(fromMirror1), future.Go(fromMirror2))
//
// Recover and OrElse replace a failure, AllSettled waits for every future and keeps
// each outcome as a result.Result, and IsDone and TryGet look without waiting. GoCtx is
// Go for a function that takes a context. Promise is a Future completed by hand, from
// a callback for example, and Pool runs functions with a limit on how many work at
// once.
//
// A panic in the function becomes a *PanicError, whose Stack field holds the trace,
// instead of crashing the program.
//
// Canceling the context passed to Get stops the wait, not the work. To cancel the work,
// have its function observe a context of its own, as above.
package future

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"

	"github.com/t1sk3/go-utils/types/result"
)

// ErrNoFutures is returned by Any when it is called without any futures.
var ErrNoFutures = errors.New("future: Any called with no futures")

// PanicError is the error of a Future whose function panicked. Without it, the panic
// would crash the program from a goroutine the caller has no way to guard.
type PanicError struct {
	// Value is the value passed to panic.
	Value any
	// Stack is the stack trace of the goroutine at the time of the panic.
	Stack []byte
}

// Error describes the panic value. It leaves out the stack trace, because error
// strings tend to end up in logs and responses where source paths do not belong; read
// Stack to log it deliberately.
func (e *PanicError) Error() string {
	return fmt.Sprintf("future: function panicked: %v", e.Value)
}

// Unwrap returns the panic value if it is an error, so errors.Is and errors.As see it.
func (e *PanicError) Unwrap() error {
	err, _ := e.Value.(error)
	return err
}

// Future is a value that a goroutine is computing. It is safe for concurrent use, and
// its result can be read any number of times. Create one with Go, Completed or Failed:
// the zero value never completes, so Get on it waits until its context ends.
type Future[T any] struct {
	done  chan struct{}
	value T
	err   error
}

// Go runs f on a new goroutine and returns a Future of its result. If f panics, the
// Future completes with a *PanicError, as it does if f calls runtime.Goexit. Go panics
// if f is nil.
func Go[T any](f func() (T, error)) *Future[T] {
	if f == nil {
		panic("future: Go requires a non-nil function")
	}
	return start(f, nil)
}

// start runs f on a new goroutine and returns a Future of its result. If after is not
// nil, it is called once the Future has completed.
func start[T any](f func() (T, error), after func()) *Future[T] {
	fut := &Future[T]{done: make(chan struct{})}
	go func() {
		if after != nil {
			defer after()
		}
		defer close(fut.done)
		completed := false
		defer func() {
			if !completed {
				fut.err = failure(recover())
			}
		}()
		fut.value, fut.err = f()
		completed = true
	}()
	return fut
}

// Completed returns a Future that already holds value.
func Completed[T any](value T) *Future[T] {
	fut := &Future[T]{done: make(chan struct{}), value: value}
	close(fut.done)
	return fut
}

// Failed returns a Future that already holds err. Failed(nil) holds the zero value
// and no error, like Completed.
func Failed[T any](err error) *Future[T] {
	fut := &Future[T]{done: make(chan struct{}), err: err}
	close(fut.done)
	return fut
}

// Then returns a Future of fn applied to the result of f, run on a new goroutine once f
// completes. If f fails, fn does not run and the returned Future holds the same error.
// The result may have a different type:
//
//	orders := future.Go(fetchUser).Then(fetchOrders)
//
// A panic in fn becomes a *PanicError, as with Go. Then panics if fn is nil.
func (f *Future[T]) Then[R any](fn func(T) (R, error)) *Future[R] {
	if fn == nil {
		panic("future: Then requires a non-nil function")
	}
	return Go(func() (R, error) {
		<-f.done
		if f.err != nil {
			var zero R
			return zero, f.err
		}
		return fn(f.value)
	})
}

// Get waits for the result. If ctx ends first, it returns the zero value of T and the
// context's error. A result that is already available is returned even if ctx has ended.
func (f *Future[T]) Get(ctx context.Context) (T, error) {
	select {
	case <-f.done:
		return f.value, f.err
	default:
	}
	select {
	case <-f.done:
		return f.value, f.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}

// Done returns a channel that is closed when the result is available, for use in a
// select statement.
func (f *Future[T]) Done() <-chan struct{} {
	return f.done
}

// All waits for every future and returns their values in the order given. It returns
// as soon as any future fails or ctx ends, with that error, and the other futures keep
// running. An outcome that is already available is returned even if ctx has ended.
// With no futures, it returns an empty slice. All panics if a future is nil.
func All[T any](ctx context.Context, futures ...*Future[T]) ([]T, error) {
	checkFutures(futures, "All")
	// Results that are already available win over a context that has ended, as in Get.
	if values, err, ok := allReady(futures); ok {
		return values, err
	}
	failed := make(chan error, 1)
	finished := make(chan struct{})
	defer close(finished)
	remaining := make(chan struct{}, len(futures))
	for _, fut := range futures {
		go func() {
			select {
			case <-fut.done:
				if fut.err != nil {
					select {
					case failed <- fut.err:
					default:
					}
				}
				remaining <- struct{}{}
			case <-finished:
			}
		}()
	}
	for range futures {
		select {
		case err := <-failed:
			return nil, err
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-remaining:
		}
	}
	// The last future to finish may have failed just as its signal arrived.
	select {
	case err := <-failed:
		return nil, err
	default:
	}
	values, err, _ := allReady(futures)
	return values, err
}

// allReady returns the outcome of All without waiting, and false if some future that
// matters is still running. A failed future settles the outcome whatever the others
// are doing; the first one in argument order is reported.
func allReady[T any](futures []*Future[T]) (values []T, err error, ok bool) {
	pending := false
	for _, fut := range futures {
		select {
		case <-fut.done:
			if fut.err != nil {
				return nil, fut.err, true
			}
		default:
			pending = true
		}
	}
	if pending {
		return nil, nil, false
	}
	values = make([]T, len(futures))
	for i, fut := range futures {
		values[i] = fut.value
	}
	return values, nil, true
}

// checkFutures panics on the caller's goroutine for a nil Future. Without it, the nil
// would be dereferenced on a goroutine the caller cannot guard, crashing the program.
func checkFutures[T any](futures []*Future[T], op string) {
	for i, fut := range futures {
		if fut == nil {
			panic(fmt.Sprintf("future: %s called with a nil Future at index %d", op, i))
		}
	}
}

// Any returns the value of the first future to succeed, and the other futures keep
// running. If every future fails, it returns all their errors joined, in the order
// given. If ctx ends first, it returns the context's error, unless the outcome is
// already available. With no futures, it returns ErrNoFutures. Any panics if a future is nil.
func Any[T any](ctx context.Context, futures ...*Future[T]) (T, error) {
	var zero T
	if len(futures) == 0 {
		return zero, ErrNoFutures
	}
	checkFutures(futures, "Any")
	// An outcome that is already available wins over a context that has ended, as in
	// Get: the first value, or the errors if every future has failed.
	ready := make([]error, len(futures))
	allFailed := true
	for i, fut := range futures {
		select {
		case <-fut.done:
			if fut.err == nil {
				return fut.value, nil
			}
			ready[i] = fut.err
		default:
			allFailed = false
		}
	}
	if allFailed {
		return zero, errors.Join(ready...)
	}
	finished := make(chan struct{})
	defer close(finished)
	type outcome struct {
		index int
		value T
		err   error
	}
	outcomes := make(chan outcome, len(futures))
	for i, fut := range futures {
		go func() {
			select {
			case <-fut.done:
				outcomes <- outcome{i, fut.value, fut.err}
			case <-finished:
			}
		}()
	}
	errs := make([]error, len(futures))
	for range futures {
		select {
		case o := <-outcomes:
			if o.err == nil {
				return o.value, nil
			}
			errs[o.index] = o.err
		case <-ctx.Done():
			return zero, ctx.Err()
		}
	}
	return zero, errors.Join(errs...)
}

// failure builds the error of a goroutine that did not complete. The recovered value
// is nil only if the function called runtime.Goexit, as t.FailNow does.
func failure(recovered any) error {
	if recovered == nil {
		recovered = "runtime.Goexit called"
	}
	return &PanicError{Value: recovered, Stack: debug.Stack()}
}

// GoCtx runs f on a new goroutine with ctx and returns a Future of its result. It is Go
// for a function that takes a context, which is what lets the work itself be cancelled:
//
//	user := future.GoCtx(ctx, func(ctx context.Context) (User, error) { return fetchUser(ctx, id) })
//
// If ctx has already ended, f does not run and the Future holds the context's error.
// Otherwise the Future completes when f returns, so f must watch ctx for cancelling to
// have any effect. GoCtx panics if f is nil.
func GoCtx[T any](ctx context.Context, f func(context.Context) (T, error)) *Future[T] {
	if f == nil {
		panic("future: GoCtx requires a non-nil function")
	}
	if err := ctx.Err(); err != nil {
		return Failed[T](err)
	}
	return Go(func() (T, error) { return f(ctx) })
}

// IsDone reports whether the result is available, without waiting.
func (f *Future[T]) IsDone() bool {
	select {
	case <-f.done:
		return true
	default:
		return false
	}
}

// TryGet returns the result if it is available, without waiting. The boolean is false
// while the Future is still running.
func (f *Future[T]) TryGet() (result.Result[T], bool) {
	if !f.IsDone() {
		return result.Result[T]{}, false
	}
	return result.Of(f.value, f.err), true
}

// Recover returns a Future that holds the value of f, or, if f fails, the result of fn
// applied to its error. fn runs on a new goroutine once f has failed, and can return a
// substitute value or another error:
//
//	page := future.Go(fetchLive).Recover(func(error) (Page, error) { return loadCached() })
//
// A panic in fn becomes a *PanicError, as with Go. Recover panics if fn is nil.
func (f *Future[T]) Recover(fn func(error) (T, error)) *Future[T] {
	if fn == nil {
		panic("future: Recover requires a non-nil function")
	}
	return Go(func() (T, error) {
		<-f.done
		if f.err != nil {
			return fn(f.err)
		}
		return f.value, nil
	})
}

// OrElse returns a Future that holds the value of f, or fallback if f fails.
func (f *Future[T]) OrElse(fallback T) *Future[T] {
	return f.Recover(func(error) (T, error) { return fallback, nil })
}

// AllSettled waits for every future and returns each outcome, in the order given,
// whether it succeeded or failed. Unlike All it does not stop at the first failure, so
// use it when each result matters on its own. The error is only ever the context's: if
// ctx ends before every future has finished, AllSettled returns it and no results,
// unless they were all available already. AllSettled panics if a future is nil.
func AllSettled[T any](ctx context.Context, futures ...*Future[T]) ([]result.Result[T], error) {
	checkFutures(futures, "AllSettled")
	results := make([]result.Result[T], len(futures))
	// Every future has to finish, so waiting for them one after another takes no longer
	// than waiting for them all at once.
	for i, fut := range futures {
		if !fut.IsDone() {
			select {
			case <-fut.done:
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		results[i] = result.Of(fut.value, fut.err)
	}
	return results, nil
}
