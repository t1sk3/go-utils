package stream

import (
	"iter"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/t1sk3/go-utils/types/pair"
)

func TestMapMethodChangesType(t *testing.T) {
	got := Range(1, 4).Map(strconv.Itoa).Map(func(s string) string { return s + "!" }).ToSlice()
	if want := []string{"1!", "2!", "3!"}; !slices.Equal(got, want) {
		t.Errorf("Map chain = %v, want %v", got, want)
	}
	// Same-type calls keep working without any change at the call site.
	if got := Of(1, 2).Map(func(i int) int { return i * 10 }).ToSlice(); !slices.Equal(got, []int{10, 20}) {
		t.Errorf("same-type Map = %v", got)
	}
	// Map keeps the known size, like the Map function.
	if got := Range(0, 5).Map(strconv.Itoa).size; got != 5 {
		t.Errorf("size after Map = %d, want 5", got)
	}
}

func TestParallelMapMethodChangesType(t *testing.T) {
	got := Range(0, 50).Parallel(4).
		Map(strconv.Itoa).
		Filter(func(s string) bool { return len(s) == 1 }).
		Map(func(s string) int { n, _ := strconv.Atoi(s); return n * n }).
		ToSlice()
	want := []int{0, 1, 4, 9, 16, 25, 36, 49, 64, 81}
	if !slices.Equal(got, want) {
		t.Errorf("parallel Map chain = %v, want %v", got, want)
	}
}

func TestStreamMethodResults(t *testing.T) {
	s := Of(3, 1, 4, 1, 5, 9, 2, 6)
	if got := s.DistinctBy(func(i int) int { return i % 3 }).ToSlice(); !slices.Equal(got, []int{3, 1, 5}) {
		t.Errorf("DistinctBy = %v", got)
	}
	if got := s.Fold("", func(acc string, i int) string { return acc + strconv.Itoa(i) }); got != "31415926" {
		t.Errorf("Fold = %q", got)
	}
	if got := s.Limit(4).Scan(0, func(a, b int) int { return a + b }).ToSlice(); !slices.Equal(got, []int{3, 4, 8, 9}) {
		t.Errorf("Scan = %v", got)
	}
	if got := s.CountBy(IsEven[int]); !maps.Equal(got, map[bool]int{false: 5, true: 3}) {
		t.Errorf("CountBy = %v", got)
	}
	if got := s.FlatMap(func(i int) Stream[int] { return Range(0, i) }).Limit(5).ToSlice(); !slices.Equal(got, []int{0, 1, 2, 0, 0}) {
		t.Errorf("FlatMap = %v", got)
	}
	if got := s.Collect(Counting[int]()); got != 8 {
		t.Errorf("Collect(Counting) = %d", got)
	}
}

func TestStreamMethodsWorkOnInfiniteStreams(t *testing.T) {
	naturals := Iterate(1, func(i int) int { return i + 1 })
	if got := naturals.Scan(0, func(a, b int) int { return a + b }).Limit(4).ToSlice(); !slices.Equal(got, []int{1, 3, 6, 10}) {
		t.Errorf("Scan = %v", got)
	}
	if got := naturals.Map(strconv.Itoa).Limit(3).ToSlice(); !slices.Equal(got, []string{"1", "2", "3"}) {
		t.Errorf("Map = %v", got)
	}
	if got := naturals.MapConcurrent(4, func(i int) int { return -i }).Limit(3).ToSlice(); !slices.Equal(got, []int{-1, -2, -3}) {
		t.Errorf("MapConcurrent = %v", got)
	}
}

func TestStreamMethodsRejectNilFunctions(t *testing.T) {
	s := Of(1, 2)
	inc := func(i int) int { return i + 1 }
	for name, f := range map[string]func(){
		"Map":              func() { s.Map[int](nil) },
		"FlatMap":          func() { s.FlatMap[int](nil) },
		"DistinctBy":       func() { s.DistinctBy[int](nil) },
		"Fold":             func() { s.Fold(0, nil) },
		"Scan":             func() { s.Scan(0, nil) },
		"GroupBy":          func() { s.GroupBy[int](nil) },
		"CountBy":          func() { s.CountBy[int](nil) },
		"ToMap key":        func() { s.ToMap[int](nil, inc) },
		"ToMap value":      func() { s.ToMap(inc, (func(int) int)(nil)) },
		"ToMapMerge merge": func() { s.ToMapMerge(inc, inc, nil) },
		"Collect":          func() { s.Collect(Collector[int, int]{}) },
		"MapConcurrent":    func() { s.MapConcurrent[int](1, nil) },
		"MapConcurrent n":  func() { s.MapConcurrent(0, inc) },
		"Parallel Map":     func() { s.Parallel(1).Map[string](nil) },
	} {
		t.Run(name, func(t *testing.T) { mustPanic(t, f) })
	}
}

func TestSliceAndPairMethodsInferTheirTypes(t *testing.T) {
	// S and P are inferred as exactly []T and pair.Pair[...], so the results have the
	// same types the former functions returned and fit where those are expected.
	var chunks Stream[[]int] = Range(0, 5).Chunk(2)
	var windows Stream[[]int] = Range(0, 4).Window(2)
	var indexed Stream[pair.Pair[int, string]] = Of("a", "b").Enumerate()
	var zipped Stream[pair.Pair[int, string]] = Of(1, 2).Zip(Of("x", "y"))
	if got := chunks.Count() + windows.Count() + indexed.Count() + zipped.Count(); got != 3+3+2+2 {
		t.Errorf("counts = %d", got)
	}
	// ToSeq2 takes a Stream[pair.Pair[K, V]], so this only compiles if P was inferred.
	if got := maps.Collect(ToSeq2(Of("a", "b").Enumerate())); !maps.Equal(got, map[int]string{0: "a", 1: "b"}) {
		t.Errorf("ToSeq2(Enumerate) = %v", got)
	}
	// Explicit type arguments are accepted too.
	if got := Range(0, 4).Chunk[[]int](3).Count(); got != 2 {
		t.Errorf("Chunk[[]int] count = %d", got)
	}
}

func TestSliceAndPairMethodsChain(t *testing.T) {
	// Each call on the result needs a new instantiation, Stream[[][]int] and so on,
	// which is what the direct form Stream[[]T] could not declare.
	got := Range(0, 5).Window(2).Window(2).Map(func(w [][]int) int { return w[1][1] }).ToSlice()
	if want := []int{2, 3, 4}; !slices.Equal(got, want) {
		t.Errorf("Window.Window.Map = %v, want %v", got, want)
	}
	sums := Range(0, 7).Chunk(3).Map(func(c []int) int { return Sum(FromSlice(c)) }).ToSlice()
	if want := []int{3, 12, 6}; !slices.Equal(sums, want) {
		t.Errorf("Chunk.Map = %v, want %v", sums, want)
	}
	labels := Of("a", "b").Enumerate().Zip(Of(true, false)).Map(func(p pair.Pair[pair.Pair[int, string], bool]) string {
		return strconv.Itoa(p.First.First) + p.First.Second + strconv.FormatBool(p.Second)
	}).ToSlice()
	if want := []string{"0atrue", "1bfalse"}; !slices.Equal(labels, want) {
		t.Errorf("Enumerate.Zip.Map = %v, want %v", labels, want)
	}
}

// These operations size a buffer from the stream's size or the caller's n, which say
// how many elements may come, not how many will. A huge value must not turn into a huge
// allocation.
func TestBuffersAreNotSizedFromHints(t *testing.T) {
	three := FromSeq(iter.Seq[int](func(yield func(int) bool) { _ = yield(1) && yield(2) && yield(3) }))
	huge := Range(0, math.MaxInt)
	cases := map[string]func(){
		"Distinct then Limit":   func() { Distinct(huge).Limit(3).ToSlice() },
		"DistinctBy then Limit": func() { huge.DistinctBy(Identity[int]).Limit(3).ToSlice() },
		"Chunk larger than stream": func() {
			if got := three.Chunk(math.MaxInt).ToSlice(); len(got) != 1 || !slices.Equal(got[0], []int{1, 2, 3}) {
				t.Errorf("Chunk = %v", got)
			}
		},
		"Chunk of a sized stream": func() { huge.Chunk(math.MaxInt).Limit(0).ToSlice() },
		"Window larger than stream": func() {
			if got := three.Window(math.MaxInt).Count(); got != 0 {
				t.Errorf("Window gave %d windows", got)
			}
		},
		"ToMap with few keys": func() {
			m := Range(0, 5_000_000).ToMap(func(v int) int { return v % 3 }, Identity[int])
			if len(m) != 3 {
				t.Errorf("ToMap has %d keys", len(m))
			}
		},
		"ToMapMerge with few keys": func() {
			m := Range(0, 5_000_000).ToMapMerge(func(v int) int { return v % 3 }, Identity[int],
				func(a, b int) int { return a + b })
			if len(m) != 3 {
				t.Errorf("ToMapMerge has %d keys", len(m))
			}
		},
	}
	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			const limit = 4 << 20
			if got := testing.AllocsPerRun(1, run); got > 1000 {
				t.Errorf("%v allocations", got)
			}
			if b := testing.Benchmark(func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					run()
				}
			}).AllocedBytesPerOp(); b > limit {
				t.Errorf("allocated %d bytes per run, want at most %d", b, limit)
			}
		})
	}
}

func TestChunkAndWindowStillCorrectPastPrealloc(t *testing.T) {
	n := maxPrealloc*2 + 5
	src := FromSeq(Range(0, n*2).All())
	chunks := src.Chunk(n).ToSlice()
	if len(chunks) != 2 || len(chunks[0]) != n || chunks[1][0] != n {
		t.Errorf("Chunk(%d) gave %d chunks", n, len(chunks))
	}
	windows := src.Window(n).ToSlice()
	if len(windows) != n+1 || len(windows[0]) != n || windows[n][0] != n {
		t.Errorf("Window(%d) gave %d windows", n, len(windows))
	}
	if got := Distinct(Range(0, n).Map(func(v int) int { return v / 2 })).Count(); got != (n+1)/2 {
		t.Errorf("Distinct kept %d", got)
	}
}

// Zip reads the receiver first, so when the other side is an iterator that ends first,
// exactly one element of the receiver is read and dropped. This pins the documented
// behaviour for both ways of stepping b.
func TestZipReadsFromReceiver(t *testing.T) {
	for name, b := range map[string]Stream[string]{
		"slice":    Of("x", "y"),
		"iterator": FromSeq(slices.Values([]string{"x", "y"})),
	} {
		pulled := 0
		a := Generate(func() int { pulled++; return pulled })
		if got := a.Zip(b).Count(); got != 2 {
			t.Errorf("%s: %d pairs", name, got)
		}
		if want := map[string]int{"slice": 2, "iterator": 3}[name]; pulled != want {
			t.Errorf("%s: read %d elements of the receiver, want %d", name, pulled, want)
		}
	}
}

func TestZip(t *testing.T) {
	want := []pair.Pair[int, string]{pair.Of(1, "a"), pair.Of(2, "b")}
	tests := []struct {
		name string
		got  Stream[pair.Pair[int, string]]
	}{
		{"slice b, a shorter", Of(1, 2).Zip(Of("a", "b", "c"))},
		{"slice b, b shorter", Range(1, 100).Zip(Of("a", "b"))},
		{"lazy b", Of(1, 2, 3).Zip(Of("a", "b").Filter(func(string) bool { return true }))},
		{"infinite a", Iterate(1, func(i int) int { return i + 1 }).Zip(Of("a", "b"))},
	}
	for _, tt := range tests {
		if got := tt.got.ToSlice(); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: Zip = %v, want %v", tt.name, got, want)
		}
	}
	if n := Of(1, 2).Zip(Empty[string]()).Count(); n != 0 {
		t.Errorf("Zip with empty = %d elements", n)
	}
	if got := Of(1, 2, 3).Zip(Of("a", "b")).size; got != 2 {
		t.Errorf("Zip size hint = %d, want 2", got)
	}
}

func TestZip_StopsPullingWhenBothSidesAreDone(t *testing.T) {
	pulledA, pulledB := 0, 0
	a := Range(0, 10).Peek(func(int) { pulledA++ })
	b := Range(0, 10).Peek(func(int) { pulledB++ })
	a.Zip(b).Limit(3).ToSlice()
	if pulledA != 3 || pulledB != 3 {
		t.Errorf("pulled %d from a and %d from b, want 3 and 3", pulledA, pulledB)
	}

	pulledA = 0
	a.Zip(Of(1, 2)).ToSlice()
	if pulledA != 2 {
		t.Errorf("pulled %d from a when zipped with a 2-element slice, want 2", pulledA)
	}
}

func TestEnumerate(t *testing.T) {
	got := Of("a", "b", "c").Skip(1).Enumerate().ToSlice()
	want := []pair.Pair[int, string]{pair.Of(0, "b"), pair.Of(1, "c")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Enumerate = %v, want %v", got, want)
	}
	s := Of(1, 2).Enumerate()
	if first, second := s.ToSlice(), s.ToSlice(); !reflect.DeepEqual(first, second) {
		t.Errorf("Enumerate is not reusable: %v then %v", first, second)
	}
}

func TestSeq2RoundTrip(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	if got := maps.Collect(ToSeq2(FromMap(m))); !maps.Equal(got, m) {
		t.Errorf("FromMap -> ToSeq2 = %v, want %v", got, m)
	}
	if got := maps.Collect(ToSeq2(FromSeq2(maps.All(m)))); !maps.Equal(got, m) {
		t.Errorf("FromSeq2 -> ToSeq2 = %v, want %v", got, m)
	}
	if n := FromMap(m).size; n != 3 {
		t.Errorf("FromMap size hint = %d, want 3", n)
	}
	if n := FromSeq2[int, int](nil).Count(); n != 0 {
		t.Errorf("FromSeq2(nil) has %d elements", n)
	}

	var keys []int
	for i, v := range ToSeq2(Of("x", "y", "z").Enumerate()) {
		if v == "z" {
			break
		}
		keys = append(keys, i)
	}
	if !slices.Equal(keys, []int{0, 1}) {
		t.Errorf("range over ToSeq2 with break = %v", keys)
	}
}

func TestToSet(t *testing.T) {
	s := ToSet(Of(3, 1, 3, 2))
	if got := slices.Sorted(s.All()); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("ToSet = %v", got)
	}
}

func TestChunk(t *testing.T) {
	tests := []struct {
		name string
		got  Stream[[]int]
		want [][]int
	}{
		{"uneven", Range(0, 5).Chunk(2), [][]int{{0, 1}, {2, 3}, {4}}},
		{"even", Range(0, 4).Chunk(2), [][]int{{0, 1}, {2, 3}}},
		{"larger than stream", Of(1, 2).Chunk(10), [][]int{{1, 2}}},
		{"empty", Empty[int]().Chunk(3), [][]int{}},
		{"infinite", Iterate(0, func(i int) int { return i + 1 }).Chunk(2).Limit(2), [][]int{{0, 1}, {2, 3}}},
	}
	for _, tt := range tests {
		if got := tt.got.ToSlice(); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Chunk = %v, want %v", tt.name, got, tt.want)
		}
	}
	if got := Range(0, 5).Chunk(2).size; got != 3 {
		t.Errorf("Chunk size hint = %d, want 3", got)
	}
}

func TestChunkAndWindow_ReturnIndependentSlices(t *testing.T) {
	src := []int{1, 2, 3, 4}
	chunks := FromSlice(src).Chunk(2).ToSlice()
	chunks[0][0] = 99
	chunks[0] = append(chunks[0], 100)
	if src[0] != 1 || chunks[1][0] != 3 {
		t.Errorf("chunks share memory: src=%v chunks=%v", src, chunks)
	}

	windows := FromSlice(src).Window(2).ToSlice()
	windows[0][1] = 99
	if windows[1][0] != 2 || src[1] != 2 {
		t.Errorf("windows share memory: src=%v windows=%v", src, windows)
	}
}

func TestWindow(t *testing.T) {
	tests := []struct {
		name string
		got  Stream[[]int]
		want [][]int
	}{
		{"pairs", Range(0, 4).Window(2), [][]int{{0, 1}, {1, 2}, {2, 3}}},
		{"size 1", Of(5, 6).Window(1), [][]int{{5}, {6}}},
		{"exact", Of(1, 2, 3).Window(3), [][]int{{1, 2, 3}}},
		{"too short", Of(1, 2).Window(3), [][]int{}},
		{"infinite", Iterate(0, func(i int) int { return i + 1 }).Window(3).Limit(2), [][]int{{0, 1, 2}, {1, 2, 3}}},
	}
	for _, tt := range tests {
		if got := tt.got.ToSlice(); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Window = %v, want %v", tt.name, got, tt.want)
		}
	}
	if got := Range(0, 4).Window(2).size; got != 3 {
		t.Errorf("Window size hint = %d, want 3", got)
	}
}

func TestScan(t *testing.T) {
	sum := func(acc, v int) int { return acc + v }
	if got := Of(1, 2, 3).Scan(0, sum).ToSlice(); !slices.Equal(got, []int{1, 3, 6}) {
		t.Errorf("Scan = %v", got)
	}
	if got := Empty[int]().Scan(10, sum).ToSlice(); len(got) != 0 {
		t.Errorf("Scan of empty = %v", got)
	}
	s := Iterate(1, func(i int) int { return i + 1 }).Scan(0, sum).Limit(4)
	if first, second := s.ToSlice(), s.ToSlice(); !slices.Equal(first, []int{1, 3, 6, 10}) || !slices.Equal(first, second) {
		t.Errorf("Scan over infinite stream = %v then %v, want [1 3 6 10] twice", first, second)
	}
}

func TestPartition(t *testing.T) {
	even, odd := Range(0, 6).Partition(func(i int) bool { return i%2 == 0 })
	if !slices.Equal(even, []int{0, 2, 4}) || !slices.Equal(odd, []int{1, 3, 5}) {
		t.Errorf("Partition = %v, %v", even, odd)
	}
	matched, rest := Empty[int]().Partition(func(int) bool { return true })
	if matched == nil || rest == nil {
		t.Errorf("Partition of empty returned nil slices")
	}
}

func TestNewOperations_NilFunctionPanics(t *testing.T) {
	for name, f := range map[string]func(){
		"Scan":      func() { Of(1).Scan[int](0, nil) },
		"Partition": func() { Of(1).Partition(nil) },
		"Chunk(0)":  func() { Of(1).Chunk(0) },
		"Window(0)": func() { Of(1).Window(-1) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s did not panic", name)
				}
			}()
			f()
		}()
	}
}
