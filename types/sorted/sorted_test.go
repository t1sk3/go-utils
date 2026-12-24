package sorted

import (
	"cmp"
	"fmt"
	"iter"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/t1sk3/go-utils/types/optional"
	"github.com/t1sk3/go-utils/types/pair"
)

// checkInvariants verifies the AVL balance and height of every node, the key order
// and the recorded size.
func checkInvariants[V any](t *testing.T, m *Map[int, V]) {
	t.Helper()
	count := 0
	var walk func(n *node[int, V], low, high *int) int8
	walk = func(n *node[int, V], low, high *int) int8 {
		if n == nil {
			return 0
		}
		count++
		if (low != nil && n.key <= *low) || (high != nil && n.key >= *high) {
			t.Fatalf("key %d is out of order", n.key)
		}
		l, r := walk(n.left, low, &n.key), walk(n.right, &n.key, high)
		if d := l - r; d < -1 || d > 1 {
			t.Fatalf("node %d is unbalanced: left %d, right %d", n.key, l, r)
		}
		if h := max(l, r) + 1; n.height != h {
			t.Fatalf("node %d has height %d, want %d", n.key, n.height, h)
		}
		if c := n.left.countOf() + n.right.countOf() + 1; n.count != c {
			t.Fatalf("node %d has count %d, want %d", n.key, n.count, c)
		}
		return n.height
	}
	walk(m.root, nil, nil)
	if count != m.size {
		t.Fatalf("size is %d but the tree holds %d nodes", m.size, count)
	}
}

func optKey(e optional.Optional[pair.Pair[int, string]]) string {
	if p, ok := e.Value(); ok {
		return fmt.Sprint(p.First)
	}
	return "none"
}

func TestConstructorsRequireComparator(t *testing.T) {
	for name, f := range map[string]func(){
		"NewMap": func() { NewMap[int, int](nil) },
		"NewSet": func() { NewSet[int](nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s(nil) did not panic", name)
				}
			}()
			f()
		}()
	}
}

func TestAgainstModel(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	m := NewOrderedMap[int, int]()
	model := map[int]int{}
	for i := range 20_000 {
		k := rng.IntN(500)
		switch rng.IntN(3) {
		case 0, 1:
			m.Put(k, i)
			model[k] = i
		case 2:
			got, ok := m.Remove(k).Value()
			want, wantOK := model[k]
			if ok != wantOK || got != want {
				t.Fatalf("Remove(%d) = %d, %v, want %d, %v", k, got, ok, want, wantOK)
			}
			delete(model, k)
		}
		if i%500 == 0 {
			checkInvariants(t, m)
		}
		if got, want := m.Get(k), optional.OfOk(model[k], hasKey(model, k)); got != want {
			t.Fatalf("Get(%d) = %v, want %v", k, got, want)
		}
	}
	checkInvariants(t, m)
	if got := maps.Collect(m.All()); !maps.Equal(got, model) {
		t.Error("All differs from the model")
	}
	keys := slices.Sorted(maps.Keys(model))
	if got := slices.Collect(m.Keys()); !slices.Equal(got, keys) {
		t.Error("Keys are not sorted")
	}
}

func hasKey(m map[int]int, k int) bool {
	_, ok := m[k]
	return ok
}

// TestSequentialKeys covers the case that makes an unbalanced tree degrade to a list.
func TestSequentialKeys(t *testing.T) {
	m := NewOrderedMap[int, struct{}]()
	for i := range 1 << 14 {
		m.Put(i, struct{}{})
	}
	checkInvariants(t, m)
	if h := m.root.height; h > 20 {
		t.Errorf("height %d for %d sequential keys", h, m.Len())
	}
	for i := range 1 << 14 {
		if got := m.PopFirst().MustGet().First; got != i {
			t.Fatalf("PopFirst = %d, want %d", got, i)
		}
		if i%1000 == 0 {
			checkInvariants(t, m)
		}
	}
	if !m.IsEmpty() {
		t.Errorf("Len = %d after removing every key", m.Len())
	}
}

func TestNavigation(t *testing.T) {
	m := NewOrderedMap[int, string]()
	for _, k := range []int{20, 10, 30} {
		m.Put(k, fmt.Sprint(k))
	}
	tests := []struct {
		key                           int
		floor, ceiling, lower, higher string
	}{
		{5, "none", "10", "none", "10"},
		{10, "10", "10", "none", "20"},
		{15, "10", "20", "10", "20"},
		{20, "20", "20", "10", "30"},
		{30, "30", "30", "20", "none"},
		{35, "30", "none", "30", "none"},
	}
	for _, tt := range tests {
		got := []string{optKey(m.Floor(tt.key)), optKey(m.Ceiling(tt.key)), optKey(m.Lower(tt.key)), optKey(m.Higher(tt.key))}
		want := []string{tt.floor, tt.ceiling, tt.lower, tt.higher}
		if !slices.Equal(got, want) {
			t.Errorf("key %d: got %v, want %v", tt.key, got, want)
		}
	}
	if optKey(m.First()) != "10" || optKey(m.Last()) != "30" {
		t.Errorf("First = %v, Last = %v", m.First(), m.Last())
	}
}

func TestEmptyMap(t *testing.T) {
	m := NewOrderedMap[int, string]()
	for name, got := range map[string]optional.Optional[pair.Pair[int, string]]{
		"First": m.First(), "Last": m.Last(), "PopFirst": m.PopFirst(), "PopLast": m.PopLast(),
		"Floor": m.Floor(1), "Ceiling": m.Ceiling(1), "Lower": m.Lower(1), "Higher": m.Higher(1),
	} {
		if got.IsPresent() {
			t.Errorf("%s on an empty Map = %v", name, got)
		}
	}
	if m.Remove(1).IsPresent() || m.Has(1) || m.Get(1).IsPresent() {
		t.Error("an empty Map reports a key")
	}
	for range m.All() {
		t.Error("All yielded a value")
	}
	if got := m.String(); got != "Map[]" {
		t.Errorf("String = %q", got)
	}
}

func TestRange(t *testing.T) {
	m := NewOrderedMap[int, int]()
	for i := 0; i < 100; i += 10 {
		m.Put(i, i)
	}
	tests := []struct {
		from, to int
		want     []int
	}{
		{20, 50, []int{20, 30, 40}},
		{25, 50, []int{30, 40}},
		{-5, 15, []int{0, 10}},
		{85, 500, []int{90}},
		{50, 50, nil},
		{60, 20, nil},
		{1000, 2000, nil},
	}
	for _, tt := range tests {
		var got []int
		for k := range m.Range(tt.from, tt.to) {
			got = append(got, k)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("Range(%d, %d) = %v, want %v", tt.from, tt.to, got, tt.want)
		}
	}
}

func TestIteratorsStopEarly(t *testing.T) {
	m := NewOrderedMap[int, int]()
	for i := range 50 {
		m.Put(i, i)
	}
	first := func(seq func(func(int, int) bool)) (int, int) {
		calls, key := 0, -1
		for k := range seq {
			calls++
			key = k
			break
		}
		return calls, key
	}
	if calls, k := first(m.All()); calls != 1 || k != 0 {
		t.Errorf("All: %d calls, key %d", calls, k)
	}
	if calls, k := first(m.Backward()); calls != 1 || k != 49 {
		t.Errorf("Backward: %d calls, key %d", calls, k)
	}
	if calls, k := first(m.Range(10, 20)); calls != 1 || k != 10 {
		t.Errorf("Range: %d calls, key %d", calls, k)
	}
	for range m.Keys() {
		break
	}
	for range m.Values() {
		break
	}
}

func TestPutReplaces(t *testing.T) {
	m := NewOrderedMap[string, int]()
	m.Put("a", 1)
	m.Put("a", 2)
	if m.Len() != 1 || m.Get("a").MustGet() != 2 {
		t.Errorf("got %v", m)
	}
}

func TestCustomComparatorAndString(t *testing.T) {
	m := NewMap[string, int](func(a, b string) int { return cmp.Compare(b, a) })
	m.Put("a", 1)
	m.Put("b", 2)
	if got := m.String(); got != "Map[b:2 a:1]" {
		t.Errorf("String = %q", got)
	}
	var values []int
	for v := range m.Values() {
		values = append(values, v)
	}
	if !slices.Equal(values, []int{2, 1}) {
		t.Errorf("Values = %v", values)
	}
}

func TestMapCloneIsIndependent(t *testing.T) {
	m := NewOrderedMap[string, int]()
	m.Put("a", 1)
	c := m.Clone()
	c.Put("b", 2)
	m.Put("a", 9)
	if got := fmt.Sprint(m, c); got != "Map[a:9] Map[a:1 b:2]" {
		t.Errorf("got %s", got)
	}
}

func TestMapClearAndPopLast(t *testing.T) {
	m := NewOrderedMap[int, int]()
	m.Put(1, 1)
	m.Put(2, 2)
	if got := m.PopLast().MustGet().First; got != 2 {
		t.Errorf("PopLast = %d", got)
	}
	m.Clear()
	if !m.IsEmpty() || m.First().IsPresent() {
		t.Error("not empty after Clear")
	}
}

func TestSet(t *testing.T) {
	s := NewOrderedSet(30, 10, 20, 10)
	if s.Len() != 3 || !s.Has(10) || s.Has(15) || s.IsEmpty() {
		t.Errorf("got %v", s)
	}
	if got := s.String(); got != "Set[10 20 30]" {
		t.Errorf("String = %q", got)
	}
	if got := slices.Collect(s.Backward()); !slices.Equal(got, []int{30, 20, 10}) {
		t.Errorf("Backward = %v", got)
	}
	if got := slices.Collect(s.Range(15, 30)); !slices.Equal(got, []int{20}) {
		t.Errorf("Range = %v", got)
	}
	got := []int{s.First().MustGet(), s.Last().MustGet(), s.Floor(15).MustGet(), s.Ceiling(15).MustGet(), s.Lower(10).OrElse(-1), s.Higher(30).OrElse(-1)}
	if want := []int{10, 30, 10, 20, -1, -1}; !slices.Equal(got, want) {
		t.Errorf("navigation = %v, want %v", got, want)
	}

	c := s.Clone()
	c.Remove(10, 99)
	if s.Len() != 3 || c.Len() != 2 {
		t.Errorf("Clone shares storage: %v, %v", s, c)
	}
	if got := c.PopFirst().MustGet(); got != 20 {
		t.Errorf("PopFirst = %d", got)
	}
	if got := c.PopLast().MustGet(); got != 30 {
		t.Errorf("PopLast = %d", got)
	}
	if c.PopFirst().IsPresent() {
		t.Error("PopFirst on an empty Set returned a value")
	}
	s.Clear()
	if !s.IsEmpty() {
		t.Error("not empty after Clear")
	}
}

func TestSetAddKeepsExistingEqualValue(t *testing.T) {
	type user struct {
		id   int
		name string
	}
	s := NewSet(func(a, b user) int { return cmp.Compare(a.id, b.id) }, user{1, "old"})
	s.Add(user{1, "new"})
	if got := s.First().MustGet().name; got != "old" || s.Len() != 1 {
		t.Errorf("got %q with %d values", got, s.Len())
	}
}

func BenchmarkPut(b *testing.B) {
	rng := rand.New(rand.NewPCG(1, 2))
	m := NewOrderedMap[int, int]()
	for b.Loop() {
		m.Put(rng.IntN(1<<20), 0)
	}
}

func BenchmarkGet(b *testing.B) {
	rng := rand.New(rand.NewPCG(1, 2))
	m := NewOrderedMap[int, int]()
	for range 1 << 16 {
		m.Put(rng.IntN(1<<20), 0)
	}
	for b.Loop() {
		m.Get(rng.IntN(1 << 20))
	}
}

func TestPutReturnsPrevious(t *testing.T) {
	m := NewOrderedMap[int, string]()
	for i := range 50 {
		if old := m.Put(i, "first"); old.IsPresent() {
			t.Fatalf("Put of new key %d returned %v", i, old)
		}
	}
	for i := range 50 {
		if old, ok := m.Put(i, "").Value(); !ok || old != "first" {
			t.Fatalf("Put of existing key %d returned %q, %v", i, old, ok)
		}
		if old, ok := m.Put(i, "x").Value(); !ok || old != "" {
			t.Fatalf("Put over a zero value at %d returned %q, %v", i, old, ok)
		}
	}
	if m.Len() != 50 {
		t.Errorf("Len() = %d after replacing values", m.Len())
	}
}

// Add and Remove report how many values they changed, as set.Set's do.
func TestSetAddRemoveCounts(t *testing.T) {
	s := NewOrderedSet[int]()
	if n := s.Add(3, 1, 3); n != 2 {
		t.Errorf("Add(3, 1, 3) = %d, want 2", n)
	}
	if n := s.Add(1, 2); n != 1 {
		t.Errorf("Add(1, 2) = %d, want 1", n)
	}
	if n := s.Remove(3, 9, 3); n != 1 {
		t.Errorf("Remove(3, 9, 3) = %d, want 1", n)
	}
	if n := s.Remove(); n != 0 {
		t.Errorf("Remove() = %d, want 0", n)
	}
	if got := s.String(); got != "Set[1 2]" {
		t.Errorf("s = %s, want Set[1 2]", got)
	}
}

func TestBoundedRanges(t *testing.T) {
	m := NewOrderedMap[int, string]()
	s := NewOrderedSet[int]()
	for i := 10; i <= 90; i += 10 {
		m.Put(i, "")
		s.Add(i)
	}
	all := []int{10, 20, 30, 40, 50, 60, 70, 80, 90}
	down := func(lo, hi int) []int { // the keys in [lo, hi], descending
		var out []int
		for i := len(all) - 1; i >= 0; i-- {
			if all[i] >= lo && all[i] <= hi {
				out = append(out, all[i])
			}
		}
		return out
	}
	up := func(lo, hi int) []int {
		out := down(lo, hi)
		slices.Reverse(out)
		return out
	}
	mapKeys := func(seq iter.Seq2[int, string]) []int {
		var out []int
		for k := range seq {
			out = append(out, k)
		}
		return out
	}
	for _, from := range []int{0, 10, 35, 50, 90, 95} {
		for _, to := range []int{0, 10, 35, 50, 90, 95} {
			tests := []struct {
				name     string
				got, set []int
				want     []int
			}{
				{"RangeClosed", mapKeys(m.RangeClosed(from, to)), slices.Collect(s.RangeClosed(from, to)), up(from, to)},
				{"Range", mapKeys(m.Range(from, to)), slices.Collect(s.Range(from, to)), up(from, to-1)},
				{"BackwardRange", mapKeys(m.BackwardRange(from, to)), slices.Collect(s.BackwardRange(from, to)), down(to+1, from)},
			}
			for _, tt := range tests {
				if !slices.Equal(tt.got, tt.want) || !slices.Equal(tt.set, tt.want) {
					t.Errorf("%s(%d, %d) = %v (Map), %v (Set), want %v", tt.name, from, to, tt.got, tt.set, tt.want)
				}
			}
		}
		for name, tt := range map[string]struct{ got, set, want []int }{
			"From":         {mapKeys(m.From(from)), slices.Collect(s.From(from)), up(from, 100)},
			"Until":        {mapKeys(m.Until(from)), slices.Collect(s.Until(from)), up(0, from-1)},
			"BackwardFrom": {mapKeys(m.BackwardFrom(from)), slices.Collect(s.BackwardFrom(from)), down(0, from)},
		} {
			if !slices.Equal(tt.got, tt.want) || !slices.Equal(tt.set, tt.want) {
				t.Errorf("%s(%d) = %v (Map), %v (Set), want %v", name, from, tt.got, tt.set, tt.want)
			}
		}
	}
	// Stopping early at every position, in both directions.
	for stop := range len(all) {
		n := 0
		for range m.From(0) {
			if n++; n > stop {
				break
			}
		}
		for range s.BackwardFrom(100) {
			if n++; n > 2*stop+1 {
				break
			}
		}
		if n != 2*stop+2 {
			t.Errorf("stopping after %d entries visited %d", stop+1, n)
		}
	}
}

func TestRankAndAt(t *testing.T) {
	m := NewOrderedMap[int, int]()
	s := NewOrderedSet[int]()
	rng := rand.New(rand.NewPCG(1, 2))
	present := map[int]bool{}
	for range 400 {
		k := rng.IntN(200) * 2 // even keys, so that odd probes fall between them
		if rng.IntN(3) == 0 {
			m.Remove(k)
			s.Remove(k)
			delete(present, k)
		} else {
			m.Put(k, k)
			s.Add(k)
			present[k] = true
		}
	}
	checkInvariants(t, m)
	keys := slices.Sorted(maps.Keys(present))
	for i, k := range keys {
		if e, ok := m.At(i).Value(); !ok || e.First != k {
			t.Fatalf("At(%d) = %v, %v, want %d", i, e, ok, k)
		}
		if v, ok := s.At(i).Value(); !ok || v != k {
			t.Fatalf("Set.At(%d) = %v, %v, want %d", i, v, ok, k)
		}
		if m.Rank(k) != i || s.Rank(k) != i || m.Rank(k+1) != i+1 || m.Rank(k-1) != i {
			t.Fatalf("Rank around key %d at position %d = %d, %d, %d", k, i, m.Rank(k-1), m.Rank(k), m.Rank(k+1))
		}
	}
	if m.At(-1).IsPresent() || m.At(len(keys)).IsPresent() || s.At(len(keys)).IsPresent() {
		t.Errorf("At outside the range returned an entry")
	}
	if m.Rank(-5) != 0 || m.Rank(1000) != len(keys) {
		t.Errorf("Rank outside the keys = %d, %d", m.Rank(-5), m.Rank(1000))
	}
	empty := NewOrderedMap[int, int]()
	if empty.Rank(1) != 0 || empty.At(0).IsPresent() {
		t.Errorf("Rank or At of an empty Map is wrong")
	}
	c := m.Clone()
	if e, ok := c.At(len(keys) / 2).Value(); !ok || e.First != keys[len(keys)/2] {
		t.Errorf("At on a clone = %v, %v", e, ok)
	}
}

// checkCounts verifies that every node's count is the size of its subtree.
func checkCounts[K, V any](t *testing.T, n *node[K, V]) int {
	t.Helper()
	if n == nil {
		return 0
	}
	got := checkCounts(t, n.left) + checkCounts(t, n.right) + 1
	if n.count != got {
		t.Fatalf("node %v has count %d, but its subtree holds %d", n.key, n.count, got)
	}
	return got
}

// TestOrderStatisticsModel runs random changes against a sorted slice and checks the
// subtree counts, Rank, At and every bounded range after each one.
func TestOrderStatisticsModel(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	m := NewOrderedMap[int, int]()
	var model []int // sorted keys
	collect := func(seq func(func(int, int) bool)) []int {
		var out []int
		for k := range seq {
			out = append(out, k)
		}
		return out
	}
	filter := func(keep func(int) bool, backward bool) []int {
		var out []int
		for _, k := range model {
			if keep(k) {
				out = append(out, k)
			}
		}
		if backward {
			slices.Reverse(out)
		}
		return out
	}
	for step := range 3000 {
		k := r.IntN(60)
		switch op := r.IntN(10); {
		case op < 5:
			m.Put(k, k)
			if i, found := slices.BinarySearch(model, k); !found {
				model = slices.Insert(model, i, k)
			}
		case op < 7:
			m.Remove(k)
			if i, found := slices.BinarySearch(model, k); found {
				model = slices.Delete(model, i, i+1)
			}
		case op == 7 && len(model) > 0:
			m.PopFirst()
			model = model[1:]
		case op == 8 && len(model) > 0:
			m.PopLast()
			model = model[:len(model)-1]
		case op == 9:
			m = m.Clone()
		}
		checkCounts(t, m.root)

		for i := -1; i <= len(model); i++ {
			e, ok := m.At(i).Value()
			if want := i >= 0 && i < len(model); ok != want || (ok && e.First != model[i]) {
				t.Fatalf("step %d: At(%d) = %v, %v with keys %v", step, i, e, ok, model)
			}
		}
		lo, hi := r.IntN(64)-2, r.IntN(64)-2
		if got, want := m.Rank(lo), len(filter(func(k int) bool { return k < lo }, false)); got != want {
			t.Fatalf("step %d: Rank(%d) = %d, want %d", step, lo, got, want)
		}
		ranges := []struct {
			name string
			got  []int
			want []int
		}{
			{"Range", collect(m.Range(lo, hi)), filter(func(k int) bool { return lo <= k && k < hi }, false)},
			{"RangeClosed", collect(m.RangeClosed(lo, hi)), filter(func(k int) bool { return lo <= k && k <= hi }, false)},
			{"From", collect(m.From(lo)), filter(func(k int) bool { return k >= lo }, false)},
			{"Until", collect(m.Until(hi)), filter(func(k int) bool { return k < hi }, false)},
			{"BackwardFrom", collect(m.BackwardFrom(lo)), filter(func(k int) bool { return k <= lo }, true)},
			{"BackwardRange", collect(m.BackwardRange(hi, lo)), filter(func(k int) bool { return lo < k && k <= hi }, true)},
		}
		for _, c := range ranges {
			if !slices.Equal(c.got, c.want) {
				t.Fatalf("step %d: %s with %d, %d = %v, want %v (keys %v)", step, c.name, lo, hi, c.got, c.want, model)
			}
		}
	}
}

// Each bounded iterator stops as soon as the loop breaks.
func TestBoundedRangesStopEarly(t *testing.T) {
	m := NewOrderedMap[int, int]()
	for i := range 100 {
		m.Put(i, i)
	}
	seqs := map[string]func(func(int, int) bool){
		"RangeClosed": m.RangeClosed(10, 90), "From": m.From(10), "Until": m.Until(90),
		"BackwardFrom": m.BackwardFrom(90), "BackwardRange": m.BackwardRange(90, 10),
	}
	for name, seq := range seqs {
		n := 0
		for range seq {
			n++
			if n == 3 {
				break
			}
		}
		if n != 3 {
			t.Errorf("%s yielded %d values before stopping", name, n)
		}
	}
}
