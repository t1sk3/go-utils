package stream

import (
	"context"
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// waitForGoroutines fails the test if the goroutine count stays above before.
func waitForGoroutines(t *testing.T, before int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("%d goroutines running, started with %d", runtime.NumGoroutine(), before)
		}
		time.Sleep(time.Millisecond)
	}
}

// mustPanic returns the value that f panics with.
func mustPanic(t *testing.T, f func()) (value any) {
	t.Helper()
	defer func() {
		value = recover()
		if value == nil {
			t.Error("the function did not panic")
		}
	}()
	f()
	return nil
}

func TestParallelKeepsOrder(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	delays := make([]time.Duration, 200)
	for i := range delays {
		delays[i] = time.Duration(rng.IntN(500)) * time.Microsecond
	}
	got := Range(0, 200).MapConcurrent(16, func(i int) int {
		time.Sleep(delays[i])
		return i * 2
	}).ToSlice()
	want := Range(0, 200).Map(func(i int) int { return i * 2 }).ToSlice()
	if !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestParallelRunsConcurrently(t *testing.T) {
	// Each call waits for the others, so this only finishes if n calls overlap.
	const n = 4
	var arrived sync.WaitGroup
	arrived.Add(n)
	released := make(chan struct{})
	go func() {
		arrived.Wait()
		close(released)
	}()
	got := Range(0, n).MapConcurrent(n, func(i int) int {
		arrived.Done()
		select {
		case <-released:
		case <-time.After(10 * time.Second):
			panic("the calls did not overlap")
		}
		return i
	}).ToSlice()
	if !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Errorf("got %v", got)
	}
}

func TestParallelLimitsConcurrency(t *testing.T) {
	for _, n := range []int{1, 2, 7} {
		var running, peak atomic.Int64
		Range(0, 100).MapConcurrent(n, func(i int) int {
			current := running.Add(1)
			defer running.Add(-1)
			for {
				old := peak.Load()
				if current <= old || peak.CompareAndSwap(old, current) {
					break
				}
			}
			time.Sleep(100 * time.Microsecond)
			return i
		}).Count()
		if got := peak.Load(); got > int64(n) {
			t.Errorf("n = %d: %d calls ran at once", n, got)
		}
	}
}

func TestParallelStages(t *testing.T) {
	var peeked atomic.Int64
	got := Range(0, 10).Parallel(3).
		Filter(IsEven[int]).
		Map(func(i int) int { return i + 1 }).
		Peek(func(int) { peeked.Add(1) }).Map(
		func(i int) string { return fmt.Sprint(i) },
	).ToSlice()
	if want := []string{"1", "3", "5", "7", "9"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := peeked.Load(); got != 5 {
		t.Errorf("Peek ran %d times, want 5", got)
	}
}

func TestParallelFilterSkipsLaterStages(t *testing.T) {
	var mapped atomic.Int64
	got := Range(0, 10).Parallel(2).
		Filter(func(i int) bool { return i < 2 }).
		Map(func(i int) int { mapped.Add(1); return i }).
		ToSlice()
	if !slices.Equal(got, []int{0, 1}) || mapped.Load() != 2 {
		t.Errorf("got %v after %d mapper calls", got, mapped.Load())
	}
}

func TestParallelForEach(t *testing.T) {
	var sum atomic.Int64
	Range(0, 100).Parallel(8).ForEach(func(i int) { sum.Add(int64(i)) })
	if got := sum.Load(); got != 4950 {
		t.Errorf("sum = %d, want 4950", got)
	}
}

func TestParallelSourceRunsOnOneGoroutine(t *testing.T) {
	// The race detector fails this if the supplier runs on more than one goroutine.
	next := 0
	got := Generate(func() int { next++; return next }).Parallel(8).Sequential().Limit(100).ToSlice()
	if want := Range(1, 101).ToSlice(); !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestParallelInfiniteSourceStops(t *testing.T) {
	before := runtime.NumGoroutine()
	var calls atomic.Int64
	const n = 4
	got := Iterate(0, func(i int) int { return i + 1 }).MapConcurrent(n, func(i int) int {
		calls.Add(1)
		return i
	}).Limit(10).ToSlice()
	if want := Range(0, 10).ToSlice(); !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
	if c := calls.Load(); c > 10+n+2 {
		t.Errorf("%d mapper calls for 10 results", c)
	}
	waitForGoroutines(t, before)
}

func TestParallelBoundsReadAhead(t *testing.T) {
	const n = 3
	var read atomic.Int64
	source := Generate(func() int { return int(read.Add(1)) })
	consumed := int64(0)
	for range source.Parallel(n).Sequential().Limit(20).All() {
		consumed++
		time.Sleep(time.Millisecond) // Give the reader time to get as far ahead as it can.
		if ahead := read.Load() - consumed; ahead > n+2 {
			t.Fatalf("read %d elements past the %d consumed", ahead, consumed)
		}
	}
}

func TestParallelStopsWithoutLeaks(t *testing.T) {
	before := runtime.NumGoroutine()
	s := Range(0, 1000).MapConcurrent(8, func(i int) int { return i })
	if got := s.FindFirst().MustGet(); got != 0 {
		t.Errorf("FindFirst = %d", got)
	}
	for range s.All() {
		break
	}
	waitForGoroutines(t, before)
}

func TestParallelWaitsForRunningCalls(t *testing.T) {
	var running atomic.Int64
	Iterate(0, func(i int) int { return i + 1 }).MapConcurrent(4, func(i int) int {
		running.Add(1)
		defer running.Add(-1)
		time.Sleep(5 * time.Millisecond)
		return i
	}).FindFirst()
	if got := running.Load(); got != 0 {
		t.Errorf("%d calls still running after the terminal operation returned", got)
	}
}

func TestParallelIsReusable(t *testing.T) {
	s := Of(1, 2, 3).MapConcurrent(2, func(i int) int { return i * i })
	for range 3 {
		if got := s.ToSlice(); !slices.Equal(got, []int{1, 4, 9}) {
			t.Errorf("got %v", got)
		}
	}
}

func TestParallelStagePanic(t *testing.T) {
	before := runtime.NumGoroutine()
	var got []int
	value := mustPanic(t, func() {
		Range(0, 100).MapConcurrent(4, func(i int) int {
			if i == 5 {
				panic("boom")
			}
			return i
		}).ForEach(func(i int) { got = append(got, i) })
	})
	if value != "boom" {
		t.Errorf("panic value = %v", value)
	}
	if want := []int{0, 1, 2, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("elements before the panic = %v, want %v", got, want)
	}
	waitForGoroutines(t, before)
}

func TestParallelSourcePanic(t *testing.T) {
	before := runtime.NumGoroutine()
	source := FromSeq(func(yield func(int) bool) {
		if yield(1) && yield(2) {
			panic("source failed")
		}
	})
	var got []int
	value := mustPanic(t, func() {
		for v := range source.Parallel(4).Sequential().All() {
			got = append(got, v)
		}
	})
	if value != "source failed" {
		t.Errorf("panic value = %v", value)
	}
	if !slices.Equal(got, []int{1, 2}) {
		t.Errorf("elements before the panic = %v", got)
	}
	waitForGoroutines(t, before)
}

func TestParallelConsumerPanic(t *testing.T) {
	before := runtime.NumGoroutine()
	value := mustPanic(t, func() {
		Range(0, 100).MapConcurrent(4, func(i int) int { return i }).ForEach(func(int) { panic("consumer failed") })
	})
	if value != "consumer failed" {
		t.Errorf("panic value = %v", value)
	}
	waitForGoroutines(t, before)
}

func TestParallelGoexit(t *testing.T) {
	before := runtime.NumGoroutine()
	stage := mustPanic(t, func() {
		Of(1).MapConcurrent(2, func(i int) int {
			runtime.Goexit()
			return i
		}).Count()
	})
	source := mustPanic(t, func() {
		FromSeq(func(func(int) bool) { runtime.Goexit() }).Parallel(2).ToSlice()
	})
	for name, value := range map[string]any{"stage": stage, "source": source} {
		if value == nil {
			t.Errorf("%s: Goexit was not reported", name)
		}
	}
	waitForGoroutines(t, before)
}

func TestParallelEmptyAndZeroValue(t *testing.T) {
	if got := Empty[int]().Parallel(2).ToSlice(); got == nil || len(got) != 0 {
		t.Errorf("empty source = %#v", got)
	}
	var zero ParallelStream[int]
	if got := zero.Filter(IsEven[int]).Map(func(i int) int { return i }).Sequential().Count(); got != 0 {
		t.Errorf("zero value gave %d elements", got)
	}
	if got := zero.Map(func(i int) string { return "" }).ToSlice(); len(got) != 0 {
		t.Errorf("ParallelMap of the zero value = %v", got)
	}
}

func TestParallelSizeHint(t *testing.T) {
	s := Of(1, 2, 3).Parallel(2)
	if got := s.Map(func(i int) int { return i }).Sequential().size; got != 3 {
		t.Errorf("size after Map = %d, want 3", got)
	}
	if got := s.Filter(IsEven[int]).Sequential().size; got != -1 {
		t.Errorf("size after Filter = %d, want -1", got)
	}
}

func TestParallelRejectsBadArguments(t *testing.T) {
	inc := func(i int) int { return i + 1 }
	p := Of(1).Parallel(1)
	for name, f := range map[string]func(){
		"zero n":             func() { Of(1).Parallel(0) },
		"negative n":         func() { Of(1).Parallel(-1) },
		"MapConcurrent n":    func() { Of(1).MapConcurrent(0, inc) },
		"MapConcurrent func": func() { Of(1).MapConcurrent[int](1, nil) },
		"Filter":             func() { p.Filter(nil) },
		"Map":                func() { p.Map[int](nil) },
		"Peek":               func() { p.Peek(nil) },
		"ForEach":            func() { p.ForEach(nil) },
	} {
		t.Run(name, func(t *testing.T) { mustPanic(t, f) })
	}
}

// spin stands in for CPU-bound work of about the given number of iterations.
func spin(i, iterations int) int {
	for range iterations {
		i = i*31 + 7
	}
	return i
}

func benchmarkMap(b *testing.B, iterations int) {
	values := Range(0, 1000)
	mapper := func(i int) int { return spin(i, iterations) }
	b.Run("sequential", func(b *testing.B) {
		for b.Loop() {
			values.Map(mapper).Count()
		}
	})
	b.Run("parallel", func(b *testing.B) {
		n := runtime.GOMAXPROCS(0)
		for b.Loop() {
			values.MapConcurrent(n, mapper).Count()
		}
	})
}

func BenchmarkMap1Iteration(b *testing.B)     { benchmarkMap(b, 1) }
func BenchmarkMap1kIterations(b *testing.B)   { benchmarkMap(b, 1_000) }
func BenchmarkMap3kIterations(b *testing.B)   { benchmarkMap(b, 3_000) }
func BenchmarkMap10kIterations(b *testing.B)  { benchmarkMap(b, 10_000) }
func BenchmarkMap100kIterations(b *testing.B) { benchmarkMap(b, 100_000) }

func TestParallelWithContext(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	var started atomic.Int32
	got := Iterate(0, func(i int) int { return i + 1 }).Parallel(4).WithContext(ctx).
		Map(func(i int) int {
			if started.Add(1) == 20 {
				cancel()
			}
			return i
		}).ToSlice()
	// An infinite source ended, with a gapless prefix of it as the result.
	if len(got) < 20 || len(got) > 40 {
		t.Errorf("%d elements came out, want about the 20 that had started", len(got))
	}
	for i, v := range got {
		if v != i {
			t.Fatalf("element %d is %d: the result is not a prefix of the source", i, v)
		}
	}
	if n := int(started.Load()); n > len(got)+8 {
		t.Errorf("%d stage calls started for %d results", n, len(got))
	}
	waitForGoroutines(t, before)

	// A context that has already ended lets nothing through.
	ran := false
	if n := Range(0, 100).Parallel(4).WithContext(ctx).Peek(func(int) { ran = true }).Sequential().Count(); n != 0 || ran {
		t.Errorf("an ended context let %d elements through, ran = %v", n, ran)
	}
	// A context that stays alive changes nothing.
	alive := Range(0, 200).Parallel(4).WithContext(context.Background()).Map(func(i int) int { return i * 2 }).Filter(IsPositive).ToSlice()
	if len(alive) != 199 || alive[0] != 2 || alive[198] != 398 {
		t.Errorf("a live context changed the result: %d elements", len(alive))
	}
	waitForGoroutines(t, before)
}

// The context ends while every slot is taken, so the reader is waiting to start a task
// whose result the consumer is already waiting for.
func TestParallelContextEndsWhileWaitingForSlot(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 50 {
		ctx, cancel := context.WithCancel(context.Background())
		release := make(chan struct{})
		var once sync.Once
		done := make(chan []int, 1)
		go func() {
			done <- Range(0, 100).Parallel(2).WithContext(ctx).Map(func(i int) int {
				once.Do(func() {
					cancel()
					time.AfterFunc(time.Millisecond, func() { close(release) })
				})
				<-release
				return i
			}).ToSlice()
		}()
		select {
		case got := <-done:
			for i, v := range got {
				if v != i {
					t.Fatalf("element %d is %d", i, v)
				}
			}
			if len(got) > 4 {
				t.Fatalf("%d elements came out after the context ended", len(got))
			}
		case <-time.After(10 * time.Second):
			t.Fatal("the stream did not end after its context did")
		}
	}
	waitForGoroutines(t, before)
}

func TestParallelUnordered(t *testing.T) {
	before := runtime.NumGoroutine()
	got := Range(0, 500).Parallel(8).Unordered().Map(func(i int) int { return i * 2 }).Filter(func(v int) bool { return v%4 == 0 }).ToSlice()
	slices.Sort(got)
	if len(got) != 250 || got[0] != 0 || got[249] != 996 {
		t.Errorf("Unordered gave %d elements, want every one exactly once", len(got))
	}

	// A slow first element does not hold back the others.
	release := make(chan struct{})
	first := Range(0, 4).Parallel(4).Unordered().Map(func(i int) int {
		if i == 0 {
			<-release
		}
		return i
	}).Sequential().Peek(func(v int) {
		if v != 0 {
			select {
			case <-release:
			default:
				close(release)
			}
		}
	}).ToSlice()
	if len(first) != 4 || first[0] == 0 {
		t.Errorf("results came out as %v, want the slow element after a faster one", first)
	}

	// At most n stage calls run at once.
	var running, peak atomic.Int32
	Range(0, 200).Parallel(3).Unordered().ForEach(func(int) {
		n := running.Add(1)
		for {
			if old := peak.Load(); n <= old || peak.CompareAndSwap(old, n) {
				break
			}
		}
		runtime.Gosched()
		running.Add(-1)
	})
	if peak.Load() > 3 {
		t.Errorf("%d stage calls ran at once, want at most 3", peak.Load())
	}

	if got := Iterate(0, func(i int) int { return i + 1 }).Parallel(4).Unordered().Map(Identity[int]).Sequential().Limit(10).Count(); got != 10 {
		t.Errorf("Unordered over an infinite source then Limit = %d", got)
	}
	if got := Empty[int]().Parallel(2).Unordered().ToSlice(); len(got) != 0 {
		t.Errorf("Unordered of an empty stream = %v", got)
	}
	waitForGoroutines(t, before)
}

func TestParallelUnorderedPanicsAndContext(t *testing.T) {
	before := runtime.NumGoroutine()
	if v := mustPanic(t, func() {
		Range(0, 100).Parallel(4).Unordered().Map(func(i int) int {
			if i == 50 {
				panic("stage failed")
			}
			return i
		}).ToSlice()
	}); v != "stage failed" {
		t.Errorf("stage panic value = %v", v)
	}
	if v := mustPanic(t, func() {
		FromSeq(func(yield func(int) bool) {
			yield(1)
			panic("source failed")
		}).Parallel(2).Unordered().ToSlice()
	}); v != "source failed" {
		t.Errorf("source panic value = %v", v)
	}
	if v := mustPanic(t, func() {
		Of(1).Parallel(2).Unordered().Map(func(i int) int { runtime.Goexit(); return i }).ToSlice()
	}); v == nil {
		t.Errorf("Goexit in a stage was not reported")
	}
	if v := mustPanic(t, func() {
		Range(0, 100).Parallel(4).Unordered().Sequential().ForEach(func(int) { panic("consumer failed") })
	}); v != "consumer failed" {
		t.Errorf("consumer panic value = %v", v)
	}
	// A source that panics after the consumer has stopped must not block.
	Iterate(0, func(i int) int {
		if i > 5 {
			panic("late")
		}
		return i + 1
	}).Parallel(2).Unordered().Sequential().FindFirst()

	ctx, cancel := context.WithCancel(context.Background())
	var started atomic.Int32
	got := Iterate(0, func(i int) int { return i + 1 }).Parallel(4).Unordered().WithContext(ctx).Map(func(i int) int {
		if started.Add(1) == 20 {
			cancel()
		}
		return i
	}).ToSlice()
	if len(got) < 16 || len(got) > 40 {
		t.Errorf("%d elements came out of an unordered stream cut short at 20", len(got))
	}
	if n := Range(0, 100).Parallel(4).WithContext(ctx).Unordered().Sequential().Count(); n != 0 {
		t.Errorf("an ended context let %d elements through an unordered stream", n)
	}
	waitForGoroutines(t, before)
}

// The context ends while every slot of an unordered stream is taken.
func TestParallelUnorderedContextEndsWhileWaitingForSlot(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	var once sync.Once
	got := Range(0, 100).Parallel(2).Unordered().WithContext(ctx).Map(func(i int) int {
		once.Do(func() {
			cancel()
			time.AfterFunc(5*time.Millisecond, func() { close(release) })
		})
		<-release
		return i
	}).ToSlice()
	if len(got) > 4 {
		t.Errorf("%d elements came out after the context ended", len(got))
	}
	waitForGoroutines(t, before)
}

// Neither an early break nor a context that ends mid-run may leave goroutines behind,
// ordered or unordered: the stream returns only after everything it started is done.
func TestParallelLeavesNoGoroutines(t *testing.T) {
	before := runtime.NumGoroutine()
	for _, unordered := range []bool{false, true} {
		for _, stop := range []string{"break", "cancel"} {
			ctx, cancel := context.WithCancel(context.Background())
			p := Iterate(0, func(i int) int { return i + 1 }).Parallel(4).WithContext(ctx)
			if unordered {
				p = p.Unordered()
			}
			got := 0
			for range p.Map(func(i int) int { time.Sleep(time.Millisecond); return i }).Sequential().All() {
				if got++; got == 20 {
					if stop == "break" {
						break
					}
					cancel()
				}
			}
			cancel()
			if got < 20 {
				t.Errorf("unordered=%v, %s: only %d results", unordered, stop, got)
			}
		}
	}
	// Goroutines that have finished may take a moment to be accounted for.
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("%d goroutines before, %d after", before, n)
	}
}
