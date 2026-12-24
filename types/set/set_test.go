package set

import (
	"encoding/json"
	"math"
	"slices"
	"testing"
)

func sorted(s Set[int]) []int {
	return slices.Sorted(s.All())
}

func TestZeroValueIsUsable(t *testing.T) {
	var s Set[int]
	if !s.IsEmpty() || s.Len() != 0 || s.Has(1) {
		t.Errorf("zero Set is not empty")
	}
	s.Remove(1)
	s.Clear()
	s.Add(1, 2, 2)
	if s.Len() != 2 || !s.Has(1) || !s.Has(2) {
		t.Errorf("Add on zero Set = %v", s)
	}
}

func TestAddRemoveClear(t *testing.T) {
	s := Of(1, 2, 3)
	s.Remove(2, 9)
	if got := sorted(s); !slices.Equal(got, []int{1, 3}) {
		t.Errorf("after Remove = %v", got)
	}
	s.Clear()
	if !s.IsEmpty() {
		t.Errorf("after Clear = %v", s)
	}
}

func TestCollect(t *testing.T) {
	s := Collect(slices.Values([]int{3, 1, 3, 2}))
	if got := sorted(s); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("Collect = %v", got)
	}
}

func TestCloneDoesNotShareStorage(t *testing.T) {
	a := Of(1)
	b := a.Clone()
	b.Add(2)
	if a.Has(2) {
		t.Errorf("Clone shares storage with the original")
	}
	var zero Set[int]
	c := zero.Clone()
	c.Add(1)
	if zero.Has(1) {
		t.Errorf("Clone of zero Set shares storage")
	}
}

func TestSetAlgebra(t *testing.T) {
	a, b := Of(1, 2, 3), Of(2, 3, 4)
	tests := []struct {
		name string
		got  Set[int]
		want []int
	}{
		{"Union", a.Union(b), []int{1, 2, 3, 4}},
		{"Intersection", a.Intersection(b), []int{2, 3}},
		{"Difference", a.Difference(b), []int{1}},
		{"SymmetricDifference", a.SymmetricDifference(b), []int{1, 4}},
		{"Union with zero", a.Union(Set[int]{}), []int{1, 2, 3}},
		{"Intersection with zero", Set[int]{}.Intersection(a), []int{}},
	}
	for _, tt := range tests {
		if got := sorted(tt.got); !slices.Equal(got, tt.want) {
			t.Errorf("%s = %v, want %v", tt.name, got, tt.want)
		}
	}
	if !slices.Equal(sorted(a), []int{1, 2, 3}) {
		t.Errorf("operations modified their receiver: %v", a)
	}
}

func TestSubsetAndEqual(t *testing.T) {
	a, b := Of(1, 2), Of(1, 2, 3)
	if !a.IsSubsetOf(b) || b.IsSubsetOf(a) {
		t.Errorf("IsSubsetOf wrong")
	}
	if !(Set[int]{}).IsSubsetOf(a) {
		t.Errorf("empty set is not a subset")
	}
	if a.Equal(b) || !a.Equal(Of(2, 1)) || !(Set[int]{}).Equal(Of[int]()) {
		t.Errorf("Equal wrong")
	}
}

func TestString(t *testing.T) {
	if got := Of("b", "c", "a").String(); got != "Set[a b c]" {
		t.Errorf("String() = %q", got)
	}
	if got := (Set[int]{}).String(); got != "Set[]" {
		t.Errorf("String() of empty = %q", got)
	}
}

func TestJSON(t *testing.T) {
	data, err := json.Marshal(Of(1))
	if err != nil || string(data) != "[1]" {
		t.Fatalf("Marshal = %s, %v", data, err)
	}
	if data, _ := json.Marshal(Set[int]{}); string(data) != "[]" {
		t.Errorf("Marshal of zero Set = %s, want []", data)
	}

	var s Set[int]
	if err := json.Unmarshal([]byte("[3, 1, 3]"), &s); err != nil {
		t.Fatal(err)
	}
	if got := sorted(s); !slices.Equal(got, []int{1, 3}) {
		t.Errorf("Unmarshal = %v", got)
	}
	if err := json.Unmarshal([]byte(`{"a":1}`), &s); err == nil {
		t.Errorf("Unmarshal of an object did not fail")
	}

	var wrapped struct{ Tags Set[string] }
	if err := json.Unmarshal([]byte(`{"Tags":["x","y"]}`), &wrapped); err != nil || !wrapped.Tags.Has("y") {
		t.Errorf("Unmarshal into struct field = %v, %v", wrapped.Tags, err)
	}
}

func TestAddAndRemoveCounts(t *testing.T) {
	var s Set[int]
	if got := s.Add(1, 2, 2); got != 2 {
		t.Errorf("Add new values = %d, want 2", got)
	}
	if got := s.Add(2, 3); got != 1 {
		t.Errorf("Add with an existing value = %d, want 1", got)
	}
	if got := s.Add(); got != 0 {
		t.Errorf("Add nothing = %d, want 0", got)
	}
	if got := s.Remove(1, 1, 9); got != 1 {
		t.Errorf("Remove = %d, want 1", got)
	}
	var zero Set[int]
	if got := zero.Remove(1); got != 0 {
		t.Errorf("Remove on the zero value = %d, want 0", got)
	}
}

func TestRemoveIf(t *testing.T) {
	s := Of(1, 2, 3, 4)
	if got := s.RemoveIf(func(v int) bool { return v%2 == 0 }); got != 2 {
		t.Errorf("RemoveIf = %d, want 2", got)
	}
	if got := sorted(s); !slices.Equal(got, []int{1, 3}) {
		t.Errorf("left %v", got)
	}
	var zero Set[int]
	if got := zero.RemoveIf(func(int) bool { return true }); got != 0 {
		t.Errorf("RemoveIf on the zero value = %d, want 0", got)
	}
}

func TestRetainAll(t *testing.T) {
	s := Of(1, 2, 3)
	if got := s.RetainAll(Of(2, 3, 4)); got != 1 {
		t.Errorf("RetainAll = %d, want 1", got)
	}
	if got := sorted(s); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("left %v", got)
	}
	if got := s.RetainAll(Set[int]{}); got != 2 || !s.IsEmpty() {
		t.Errorf("RetainAll of the zero value = %d, left %v", got, s)
	}
}

func TestIsSupersetOf(t *testing.T) {
	s := Of(1, 2, 3)
	if !s.IsSupersetOf(Of(1, 2)) || !s.IsSupersetOf(s) || !s.IsSupersetOf(Set[int]{}) {
		t.Error("expected a superset")
	}
	if s.IsSupersetOf(Of(1, 4)) || (Set[int]{}).IsSupersetOf(s) {
		t.Error("unexpected superset")
	}
}

func TestIsDisjoint(t *testing.T) {
	if !Of(1, 2).IsDisjoint(Of(3, 4, 5)) || !Of(1).IsDisjoint(Set[int]{}) || !(Set[int]{}).IsDisjoint(Set[int]{}) {
		t.Error("expected disjoint sets")
	}
	if Of(1, 2).IsDisjoint(Of(2, 3, 4)) || Of(2, 3, 4).IsDisjoint(Of(1, 2)) {
		t.Error("unexpected disjoint sets")
	}
}

// TestCopySemantics pins down the sharing rules in the package documentation.
func TestCopySemantics(t *testing.T) {
	var zero Set[int]
	zeroCopy := zero
	zeroCopy.Add(1)
	if zero.Len() != 0 {
		t.Error("adding to a copy of the zero value changed the original")
	}

	empty := Of[int]()
	emptyCopy := empty
	emptyCopy.Add(1)
	if !empty.Has(1) {
		t.Error("a copy of an empty Set from Of does not share storage")
	}

	s := Of(1, 2)
	c := s
	c.Remove(1)
	if s.Has(1) {
		t.Error("Remove through a copy was not seen by the original")
	}
	c.Clear()
	if s.Len() != 0 {
		t.Error("Clear through a copy was not seen by the original")
	}

	j := Of(1)
	before := j
	if err := j.UnmarshalJSON([]byte("[7]")); err != nil {
		t.Fatal(err)
	}
	if !before.Has(1) || before.Has(7) {
		t.Errorf("UnmarshalJSON changed an earlier copy: %v", before)
	}

	cl := s.Clone()
	cl.Add(9)
	if s.Has(9) {
		t.Error("Clone shares storage")
	}
}

func TestMarshalJSONIsDeterministic(t *testing.T) {
	s := Of("pear", "apple", "fig", "kiwi", "plum", "lime")
	const want = `["apple","fig","kiwi","lime","pear","plum"]`
	for range 20 {
		data, err := json.Marshal(s)
		if err != nil || string(data) != want {
			t.Fatalf("Marshal = %s, %v, want %s", data, err, want)
		}
	}
	// The order is that of the encoded bytes, not of the numbers.
	if data, _ := json.Marshal(Of(9, 10, 2)); string(data) != "[10,2,9]" {
		t.Errorf("Marshal of numbers = %s", data)
	}
	if _, err := json.Marshal(Of(math.Inf(1))); err == nil {
		t.Errorf("Marshal of a value JSON cannot hold did not fail")
	}
}

func TestRemoveIfRemovesNaN(t *testing.T) {
	var s Set[float64]
	s.Add(math.NaN(), math.NaN(), 1, 2)
	if s.Len() != 4 || s.Has(math.NaN()) || s.Remove(math.NaN()) != 0 {
		t.Fatalf("NaN is not a separate, unfindable value each time: %v", s)
	}
	if got := s.RemoveIf(func(v float64) bool { return v == 1 }); got != 1 || s.Len() != 3 {
		t.Errorf("RemoveIf(== 1) removed %d, leaving %d", got, s.Len())
	}
	if got := s.RemoveIf(math.IsNaN); got != 2 || s.Len() != 1 || !s.Has(2) {
		t.Errorf("RemoveIf(IsNaN) removed %d, leaving %v", got, s)
	}

	// Removing only some of the values that are not equal to themselves keeps the rest.
	type key struct {
		f  float64
		id int
	}
	k := Of(key{math.NaN(), 1}, key{math.NaN(), 2}, key{0, 3})
	if got := k.RemoveIf(func(v key) bool { return v.id == 1 }); got != 1 || k.Len() != 2 {
		t.Errorf("RemoveIf(id == 1) removed %d, leaving %d", got, k.Len())
	}
	for v := range k.All() {
		if v.id == 1 {
			t.Errorf("id 1 is still present")
		}
	}
}

func TestUnhashableValuePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Errorf("no panic for an unhashable value")
		}
	}()
	var s Set[any]
	s.Add([]int{1})
}

func TestAddSeqPopHasToSlice(t *testing.T) {
	var s Set[int]
	if got := s.AddSeq(slices.Values([]int{1, 2, 2, 3})); got != 3 || s.Len() != 3 {
		t.Errorf("AddSeq added %d, leaving %d", got, s.Len())
	}
	if got := s.AddSeq(slices.Values([]int{3, 4})); got != 1 {
		t.Errorf("AddSeq with one new value added %d", got)
	}
	if !s.HasAll(1, 4) || s.HasAll(1, 9) || !s.HasAll() || !s.HasAny(9, 2) || s.HasAny(8, 9) || s.HasAny() {
		t.Errorf("HasAll or HasAny is wrong for %v", s)
	}
	if got := s.ToSlice(); !slices.Equal(slices.Sorted(slices.Values(got)), []int{1, 2, 3, 4}) {
		t.Errorf("ToSlice() = %v", got)
	}
	if got := (Set[int]{}).ToSlice(); got == nil || len(got) != 0 {
		t.Errorf("ToSlice() of an empty Set = %#v", got)
	}

	var popped []int
	for v, ok := s.Pop().Value(); ok; v, ok = s.Pop().Value() {
		popped = append(popped, v)
	}
	slices.Sort(popped)
	if !slices.Equal(popped, []int{1, 2, 3, 4}) || !s.IsEmpty() {
		t.Errorf("Pop() until empty gave %v, leaving %v", popped, s)
	}
	var empty Set[int]
	if empty.Pop().IsPresent() {
		t.Errorf("Pop() of the zero value returned a value")
	}

	// Each NaN is a value of its own, so each Pop takes exactly one of them.
	nan := Of(math.NaN(), math.NaN(), math.NaN())
	for want := 2; want >= 0; want-- {
		if v := nan.Pop().OrElse(0); !math.IsNaN(v) || nan.Len() != want {
			t.Fatalf("Pop() of NaN = %v, leaving %d values, want %d", v, nan.Len(), want)
		}
	}
	mixed := Of(math.NaN(), 1)
	var popped2 []float64
	for v, ok := mixed.Pop().Value(); ok; v, ok = mixed.Pop().Value() {
		popped2 = append(popped2, v)
	}
	if len(popped2) != 2 || !mixed.IsEmpty() {
		t.Errorf("Pop() until empty with a NaN gave %v", popped2)
	}
}

// Pop must keep the storage that copies of the Set share, also when it pops a NaN,
// which delete cannot remove.
func TestPopKeepsSharedStorage(t *testing.T) {
	s := Of(math.NaN(), 1.0)
	c := s
	for range 2 {
		s.Pop()
	}
	if c.Len() != 0 {
		t.Errorf("after popping everything through s, its copy still holds %v", c)
	}
	c.Add(5)
	if !s.Has(5) {
		t.Error("s and its copy no longer share storage after Pop")
	}
}
