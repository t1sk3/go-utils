package stream

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

func double(_ context.Context, i int) (int, error) { return i * 2, nil }

func TestTryMapConcurrentKeepsOrder(t *testing.T) {
	before := runtime.NumGoroutine()
	got, err := Range(0, 200).TryMapConcurrent(context.Background(), 8, func(_ context.Context, i int) (int, error) {
		time.Sleep(time.Duration(rand.IntN(200)) * time.Microsecond)
		return i * 2, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := Range(0, 200).Map(func(i int) int { return i * 2 }).ToSlice()
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	waitForGoroutines(t, before)
}

func TestTryMapConcurrentBoundsConcurrency(t *testing.T) {
	for _, n := range []int{1, 3, 8} {
		var running, peak atomic.Int32
		_, err := Range(0, 100).TryMapConcurrent(context.Background(), n, func(_ context.Context, i int) (int, error) {
			now := running.Add(1)
			for {
				p := peak.Load()
				if now <= p || peak.CompareAndSwap(p, now) {
					break
				}
			}
			time.Sleep(200 * time.Microsecond)
			running.Add(-1)
			return i, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if p := peak.Load(); p > int32(n) || p < int32(n) {
			t.Errorf("n=%d: peak concurrency %d, want exactly %d", n, p, n)
		}
	}
}

func TestTryMapConcurrentEmpty(t *testing.T) {
	got, err := Empty[int]().TryMapConcurrent(context.Background(), 4, double)
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("got %#v, %v; want an empty non-nil slice and no error", got, err)
	}
	got, err = Generate(func() int { return 1 }).Limit(0).TryMapConcurrent(context.Background(), 4, double)
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("Limit(0): got %#v, %v", got, err)
	}
}

// The first error to happen is returned, even when an element earlier in the source
// fails later, and the other calls see their context cancelled.
func TestTryMapConcurrentFirstError(t *testing.T) {
	before := runtime.NumGoroutine()
	var sawCancel, waiting atomic.Int32
	got, err := Range(0, 8).TryMapConcurrent(context.Background(), 8, func(ctx context.Context, i int) (int, error) {
		if i == 5 {
			for waiting.Load() < 7 { // fail only once every other call is running
				runtime.Gosched()
			}
			return 0, errBoom
		}
		waiting.Add(1)
		<-ctx.Done() // every other element waits until the failure cancels it
		sawCancel.Add(1)
		return 0, fmt.Errorf("element %d: %w", i, ctx.Err())
	})
	if !errors.Is(err, errBoom) || err != errBoom {
		t.Fatalf("err = %v, want errBoom itself", err)
	}
	if got != nil {
		t.Fatalf("got %v, want nil", got)
	}
	if sawCancel.Load() != 7 {
		t.Errorf("%d calls saw the cancellation, want 7", sawCancel.Load())
	}
	waitForGoroutines(t, before)
}

func TestTryMapConcurrentCancelledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var calls, reads atomic.Int32
	src := Range(0, 10).Peek(func(int) { reads.Add(1) })
	got, err := src.TryMapConcurrent(ctx, 4, func(_ context.Context, i int) (int, error) {
		calls.Add(1)
		return i, nil
	})
	if err != context.Canceled || got != nil {
		t.Fatalf("got %v, %v; want nil, context.Canceled", got, err)
	}
	if calls.Load() != 0 || reads.Load() != 0 {
		t.Errorf("mapper called %d times and source read %d times, want 0", calls.Load(), reads.Load())
	}
	// An already-ended context wins over an empty source.
	if _, err := Empty[int]().TryMapConcurrent(ctx, 4, double); err != context.Canceled {
		t.Errorf("empty source: err = %v, want context.Canceled", err)
	}
}

// When the caller's context ends first, its error is returned, even though the calls
// report the cancellation in their own words.
func TestTryMapConcurrentCancelledDuringWork(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	var started atomic.Int32
	got, err := RangeFrom(0).TryMapConcurrent(ctx, 4, func(ctx context.Context, i int) (int, error) {
		if started.Add(1) == 4 {
			cancel()
		}
		<-ctx.Done()
		return 0, fmt.Errorf("fetch %d: %w", i, ctx.Err())
	})
	if err != context.Canceled || got != nil {
		t.Fatalf("got %v, %v; want nil, context.Canceled", got, err)
	}
	waitForGoroutines(t, before)

	// A deadline is reported as such, also when the calls ignore the context.
	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err = RangeFrom(0).TryMapConcurrent(ctx, 2, func(_ context.Context, i int) (int, error) {
		time.Sleep(time.Millisecond)
		return i, nil
	})
	if err != context.DeadlineExceeded {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	waitForGoroutines(t, before)
}

// An error stops reading an infinite source, within a bound set by n.
func TestTryMapConcurrentInfiniteSourceWithError(t *testing.T) {
	before := runtime.NumGoroutine()
	const n, failAt = 4, 50
	var reads atomic.Int64
	src := RangeFrom(0).Peek(func(int) { reads.Add(1) })
	_, err := src.TryMapConcurrent(context.Background(), n, func(_ context.Context, i int) (int, error) {
		if i == failAt {
			return 0, errBoom
		}
		return i, nil
	})
	if err != errBoom {
		t.Fatalf("err = %v, want errBoom", err)
	}
	// Up to n elements may be in flight, and up to n more queued for their result.
	if r := reads.Load(); r > failAt+2*n+1 {
		t.Errorf("read %d elements, want at most %d", r, failAt+2*n+1)
	}
	waitForGoroutines(t, before)
}

// A call that ignores its context delays the return: nothing outlives the call.
func TestTryMapConcurrentWaitsForStartedCalls(t *testing.T) {
	var started, finished atomic.Int32
	_, err := Range(0, 8).TryMapConcurrent(context.Background(), 8, func(_ context.Context, i int) (int, error) {
		started.Add(1)
		defer finished.Add(1)
		if i == 0 {
			return 0, errBoom
		}
		time.Sleep(20 * time.Millisecond)
		return i, nil
	})
	if err != errBoom {
		t.Fatalf("err = %v, want errBoom", err)
	}
	if s, f := started.Load(), finished.Load(); s != f {
		t.Fatalf("returned with %d of %d calls still running", s-f, s)
	}
}

func TestTryMapConcurrentPanics(t *testing.T) {
	before := runtime.NumGoroutine()

	// A panic in mapper comes back on the caller with its value, after the context
	// has cancelled the calls still running.
	var cancelled, waiting atomic.Int32
	v := mustPanic(t, func() {
		Range(0, 8).TryMapConcurrent(context.Background(), 8, func(ctx context.Context, i int) (int, error) {
			if i == 3 {
				for waiting.Load() < 7 {
					runtime.Gosched()
				}
				panic("mapper exploded")
			}
			waiting.Add(1)
			<-ctx.Done()
			cancelled.Add(1)
			return 0, ctx.Err()
		})
	})
	if v != "mapper exploded" {
		t.Errorf("panic value = %v", v)
	}
	if cancelled.Load() != 7 {
		t.Errorf("%d calls saw the cancellation, want 7", cancelled.Load())
	}
	waitForGoroutines(t, before)

	// A panic in the source does the same.
	var reads atomic.Int32
	src := Generate(func() int {
		if reads.Add(1) == 5 {
			panic("source exploded")
		}
		return 1
	})
	v = mustPanic(t, func() {
		src.TryMapConcurrent(context.Background(), 4, func(ctx context.Context, i int) (int, error) {
			<-ctx.Done()
			return 0, ctx.Err()
		})
	})
	if v != "source exploded" {
		t.Errorf("panic value = %v", v)
	}
	waitForGoroutines(t, before)
}

// A panic reaches the caller even when an error happened first and in an earlier slot.
func TestTryMapConcurrentPanicAfterError(t *testing.T) {
	before := runtime.NumGoroutine()
	running, failed := make(chan struct{}), make(chan struct{})
	v := mustPanic(t, func() {
		Range(0, 4).TryMapConcurrent(context.Background(), 4, func(ctx context.Context, i int) (int, error) {
			switch i {
			case 0:
				<-running // element 2 is past the point where it could be skipped
				defer close(failed)
				return 0, errBoom
			case 2:
				close(running)
				<-failed
				panic("late panic")
			}
			<-ctx.Done()
			return 0, ctx.Err()
		})
	})
	if v != "late panic" {
		t.Errorf("panic value = %v, want the late panic", v)
	}
	waitForGoroutines(t, before)
}

func TestTryMapConcurrentGoexit(t *testing.T) {
	before := runtime.NumGoroutine()
	v := mustPanic(t, func() {
		Range(0, 4).TryMapConcurrent(context.Background(), 4, func(ctx context.Context, i int) (int, error) {
			if i == 1 {
				runtime.Goexit()
			}
			<-ctx.Done()
			return 0, ctx.Err()
		})
	})
	if s, ok := v.(string); !ok || !strings.Contains(s, "runtime.Goexit") {
		t.Errorf("panic value = %v, want a message about runtime.Goexit", v)
	}
	waitForGoroutines(t, before)
}

func TestTryMapConcurrentArguments(t *testing.T) {
	ctx := context.Background()
	mustPanic(t, func() { Of(1).TryMapConcurrent[int](ctx, 2, nil) })
	mustPanic(t, func() { Of(1).TryMapConcurrent(ctx, 0, double) })
	mustPanic(t, func() { Of(1).TryMapConcurrent(ctx, -1, double) })
	// The checks run before the context is looked at.
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	mustPanic(t, func() { Of(1).TryMapConcurrent[int](cancelled, 2, nil) })
}

// The stream can be consumed again: each call reads the source afresh.
func TestTryMapConcurrentReusesStream(t *testing.T) {
	s := Range(1, 4)
	for range 2 {
		got, err := s.TryMapConcurrent(context.Background(), 2, double)
		if err != nil || !slices.Equal(got, []int{2, 4, 6}) {
			t.Fatalf("got %v, %v", got, err)
		}
	}
}
