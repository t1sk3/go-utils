package stream

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestSummarize(t *testing.T) {
	got := Summarize(Of(3, 1, 2, 6))
	want := Summary[int]{Count: 4, Sum: 12, Min: 1, Max: 6, Average: 3}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestSummarizeEmpty(t *testing.T) {
	if got := Summarize(Empty[int]()); got != (Summary[int]{}) {
		t.Errorf("got %+v", got)
	}
}

func TestSummarizeOneElementFromSeq(t *testing.T) {
	got := Summarize(FromSeq(slices.Values([]float64{-2.5})))
	want := Summary[float64]{Count: 1, Sum: -2.5, Min: -2.5, Max: -2.5, Average: -2.5}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestSummarizeAverageDoesNotWrap(t *testing.T) {
	got := Summarize(Of[uint8](200, 200))
	if got.Average != 200 {
		t.Errorf("Average = %v, want 200", got.Average)
	}
	if got.Sum != 144 {
		t.Errorf("Sum = %d, want the wrapped value 144", got.Sum)
	}
}

func TestSummarizeMatchesMinAndMaxWithNaN(t *testing.T) {
	values := []float64{1, math.NaN(), 2}
	got := Summarize(FromSlice(values))
	if !math.IsNaN(got.Min) || !math.IsNaN(Min(FromSlice(values)).MustGet()) {
		t.Errorf("Min = %v, want NaN to match the Min function", got.Min)
	}
	if got.Max != 2 || Max(FromSlice(values)).MustGet() != 2 {
		t.Errorf("Max = %v, want 2 to match the Max function", got.Max)
	}
}

func TestIdentity(t *testing.T) {
	got := Of("a", "bb").ToMap(Identity, func(s string) int { return len(s) })
	if want := map[string]int{"a": 1, "bb": 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDistinctKeepsEveryNaN(t *testing.T) {
	got := Distinct(Of(math.NaN(), math.NaN(), 1, 1)).ToSlice()
	if len(got) != 3 || !math.IsNaN(got[0]) || !math.IsNaN(got[1]) || got[2] != 1 {
		t.Errorf("Distinct = %v", got)
	}
}
