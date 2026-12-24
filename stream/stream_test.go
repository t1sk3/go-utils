package stream

import (
	"reflect"
	"strconv"
	"testing"
)

func TestFromSliceAndToSlice(t *testing.T) {
	s := FromSlice([]int{1, 2, 3})
	result := s.ToSlice()
	expected := []int{1, 2, 3}
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("FromSlice/ToSlice failed: got %v, want %v", result, expected)
	}
}

func TestFilter(t *testing.T) {
	s := FromSlice([]int{1, 2, 3, 4, 5})
	filtered := s.Filter(func(i int) bool { return i%2 == 0 }).ToSlice()
	expected := []int{2, 4}
	if !reflect.DeepEqual(filtered, expected) {
		t.Errorf("Filter failed: got %v, want %v", filtered, expected)
	}
}

func TestMap(t *testing.T) {
	s := FromSlice([]int{1, 2, 3})
	mapped := s.Map(func(i int) string { return strconv.Itoa(i * 2) }).ToSlice()
	expected := []string{"2", "4", "6"}
	if !reflect.DeepEqual(mapped, expected) {
		t.Errorf("Map failed: got %v, want %v", mapped, expected)
	}
}

func TestForEach(t *testing.T) {
	s := FromSlice([]int{1, 2, 3})
	sum := 0
	s.ForEach(func(i int) { sum += i })
	if sum != 6 {
		t.Errorf("ForEach failed: got sum %d, want 6", sum)
	}
}

func TestFindFirst(t *testing.T) {
	s := FromSlice([]int{10, 20, 30})
	opt := s.FindFirst()
	val, ok := opt.OrZero(), opt.IsPresent()
	if !ok || val != 10 {
		t.Errorf("FindFirst failed: got %v, want 10", val)
	}
	empty := FromSlice([]int{}).FindFirst()
	if empty.IsPresent() {
		t.Errorf("FindFirst on empty slice should be empty")
	}
}

func TestFindLast(t *testing.T) {
	isEven := func(i int) bool { return i%2 == 0 }
	never := func(int) bool { return false }
	tests := []struct {
		name    string
		s       Stream[int]
		want    int
		present bool
	}{
		{"slice", Of(10, 20, 30), 30, true},
		{"single element", Of(42), 42, true},
		{"empty slice", FromSlice([]int{}), 0, false},
		{"zero value stream", Stream[int]{}, 0, false},
		{"lazy pipeline", Of(1, 2, 3, 4, 5).Filter(isEven), 4, true},
		{"empty lazy pipeline", Of(1, 2, 3).Filter(never), 0, false},
		{"last element is the zero value", Of(1, 0).Filter(func(int) bool { return true }), 0, true},
		{"bounded infinite stream", Iterate(1, func(i int) int { return i + 1 }).Limit(3), 3, true},
		{"limited slice", Of(1, 2, 3).Limit(2), 2, true},
		{"skipped past the end", Of(1, 2).Skip(5), 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.s.FindLast()
			if got.IsPresent() != tt.present {
				t.Fatalf("IsPresent = %v, want %v", got.IsPresent(), tt.present)
			}
			if tt.present && got.OrZero() != tt.want {
				t.Errorf("Get = %d, want %d", got.OrZero(), tt.want)
			}
		})
	}
}

func TestFindAny(t *testing.T) {
	s := FromSlice([]int{42})
	opt := s.FindAny()
	val, ok := opt.OrZero(), opt.IsPresent()
	if !ok || val != 42 {
		t.Errorf("FindAny failed: got %v, want 42", val)
	}
}

func TestAllMatch(t *testing.T) {
	s := FromSlice([]int{2, 4, 6})
	if !s.AllMatch(func(i int) bool { return i%2 == 0 }) {
		t.Errorf("AllMatch failed: expected true")
	}
	if s.AllMatch(func(i int) bool { return i > 4 }) {
		t.Errorf("AllMatch failed: expected false")
	}
}

func TestAnyMatch(t *testing.T) {
	s := FromSlice([]int{1, 3, 5, 8})
	if !s.AnyMatch(func(i int) bool { return i%2 == 0 }) {
		t.Errorf("AnyMatch failed: expected true")
	}
	if s.AnyMatch(func(i int) bool { return i > 10 }) {
		t.Errorf("AnyMatch failed: expected false")
	}
}

func TestNoneMatch(t *testing.T) {
	s := FromSlice([]int{1, 3, 5})
	if !s.NoneMatch(func(i int) bool { return i%2 == 0 }) {
		t.Errorf("NoneMatch failed: expected true")
	}
	if s.NoneMatch(func(i int) bool { return i > 2 }) {
		t.Errorf("NoneMatch failed: expected false")
	}
}

func TestDistinct(t *testing.T) {
	s := FromSlice([]int{1, 2, 2, 3, 1, 4})
	distinct := Distinct(s).ToSlice()
	expected := []int{1, 2, 3, 4}
	if !reflect.DeepEqual(distinct, expected) {
		t.Errorf("Distinct failed: got %v, want %v", distinct, expected)
	}
}

func TestSorted(t *testing.T) {
	s := FromSlice([]int{3, 1, 2})
	sorted := s.Sorted(func(a, b int) int { return a - b }).ToSlice()
	expected := []int{1, 2, 3}
	if !reflect.DeepEqual(sorted, expected) {
		t.Errorf("Sorted failed: got %v, want %v", sorted, expected)
	}
}

func TestCount(t *testing.T) {
	s := FromSlice([]int{1, 2, 3, 4})
	if s.Count() != 4 {
		t.Errorf("Count failed: got %d, want 4", s.Count())
	}
}

func TestMin(t *testing.T) {
	s := FromSlice([]int{5, 2, 8, 1})
	min := s.Min(func(a, b int) int { return a - b })
	val, ok := min.OrZero(), min.IsPresent()
	if !ok || val != 1 {
		t.Errorf("Min failed: got %v, want 1", val)
	}
}

func TestMax(t *testing.T) {
	s := FromSlice([]int{5, 2, 8, 1})
	max := s.Max(func(a, b int) int { return a - b })
	val, ok := max.OrZero(), max.IsPresent()
	if !ok || val != 8 {
		t.Errorf("Max failed: got %v, want 8", val)
	}
}

func TestLimit(t *testing.T) {
	s := FromSlice([]int{1, 2, 3, 4, 5})
	limited := s.Limit(3).ToSlice()
	expected := []int{1, 2, 3}
	if !reflect.DeepEqual(limited, expected) {
		t.Errorf("Limit failed: got %v, want %v", limited, expected)
	}
}

func TestSkip(t *testing.T) {
	s := FromSlice([]int{1, 2, 3, 4, 5})
	skipped := s.Skip(2).ToSlice()
	expected := []int{3, 4, 5}
	if !reflect.DeepEqual(skipped, expected) {
		t.Errorf("Skip failed: got %v, want %v", skipped, expected)
	}
}

func TestReduce(t *testing.T) {
	s := FromSlice([]int{1, 2, 3, 4})
	reduced := s.Reduce(func(a, b int) int { return a + b })
	val, ok := reduced.OrZero(), reduced.IsPresent()
	if !ok || val != 10 {
		t.Errorf("Reduce failed: got %v, want 10", val)
	}
}

func TestEmptyReduce(t *testing.T) {
	s := FromSlice([]int{})
	reduced := s.Reduce(func(a, b int) int { return a + b })
	if reduced.IsPresent() {
		t.Errorf("Reduce on empty slice should be empty")
	}
}

func TestFilterMapReduce(t *testing.T) {
	s := FromSlice([]int{1, 2, 3, 4, 5, 6})
	result := s.
		Filter(func(i int) bool { return i%2 == 0 }).
		Map(func(i int) int { return i * 10 }).
		Reduce(func(a, b int) int { return a + b })
	if result.OrZero() != 120 {
		t.Errorf("Combined Filter, Map, Reduce failed: got %d, want 120", result.OrZero())
	}
}
