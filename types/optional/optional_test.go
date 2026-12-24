package optional

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"testing"
)

func TestOf_Int(t *testing.T) {
	opt := Of(123)
	if !opt.IsPresent() {
		t.Fatalf("expected present")
	}
	if got := opt.OrZero(); got != 123 {
		t.Errorf("Get() = %v, want 123", got)
	}
	if s := fmt.Sprint(opt); s != "Optional[123]" {
		t.Errorf("String() = %q, want %q", s, "Optional[123]")
	}
}

func TestOf_StringZero(t *testing.T) {
	opt := Of("")
	if !opt.IsPresent() {
		t.Fatalf("expected present")
	}
	if got := opt.OrZero(); got != "" {
		t.Errorf("Get() = %q, want empty string", got)
	}
	if s := fmt.Sprint(opt); s != "Optional[]" {
		t.Errorf("String() = %q, want %q", s, "Optional[]")
	}
}

func TestOfNullable_Nil(t *testing.T) {
	var p *int
	opt := OfNullable[int](p)
	if opt.IsPresent() {
		t.Fatalf("expected empty")
	}
	if got := opt.OrZero(); got != 0 {
		t.Errorf("Get() = %v, want 0", got)
	}
	if s := fmt.Sprint(opt); s != "Optional.empty" {
		t.Errorf("String() = %q, want %q", s, "Optional.empty")
	}
}

func TestOfNullable_NonNil(t *testing.T) {
	v := "abc"
	opt := OfNullable(&v)
	if !opt.IsPresent() {
		t.Fatalf("expected present")
	}
	if got := opt.OrZero(); got != "abc" {
		t.Errorf("Get() = %q, want %q", got, "abc")
	}
	if s := fmt.Sprint(opt); s != "Optional[abc]" {
		t.Errorf("String() = %q, want %q", s, "Optional[abc]")
	}
	// The value is copied, so later changes to the variable are not observed.
	v = "def"
	if got := opt.OrZero(); got != "abc" {
		t.Errorf("Get() after change = %q, want %q", got, "abc")
	}
}

func TestEmpty_Int(t *testing.T) {
	opt := Empty[int]()
	if opt.IsPresent() {
		t.Fatalf("expected empty")
	}
	if got := opt.OrZero(); got != 0 {
		t.Errorf("Get() = %v, want 0", got)
	}
	if s := fmt.Sprint(opt); s != "Optional.empty" {
		t.Errorf("String() = %q, want %q", s, "Optional.empty")
	}
}

func TestOfNullable_ZeroValuePresent(t *testing.T) {
	v := 0
	opt := OfNullable(&v)
	if !opt.IsPresent() {
		t.Fatalf("expected present")
	}
	if got := opt.OrZero(); got != 0 {
		t.Errorf("Get() = %v, want 0", got)
	}
	if s := fmt.Sprint(opt); s != "Optional[0]" {
		t.Errorf("String() = %q, want %q", s, "Optional[0]")
	}
}

// Get is deprecated but kept; it behaves exactly like OrZero.
func TestGet(t *testing.T) {
	if got := Of(7).Get(); got != 7 {
		t.Errorf("Of(7).Get() = %d, want 7", got)
	}
	if got := Empty[int]().Get(); got != 0 {
		t.Errorf("Empty().Get() = %d, want 0", got)
	}
	if got := Of("").Get(); got != "" {
		t.Errorf(`Of("").Get() = %q, want ""`, got)
	}
}

func TestZeroValueIsEmpty(t *testing.T) {
	var o Optional[string]
	if o.IsPresent() || !o.IsEmpty() {
		t.Errorf("zero Optional is not empty")
	}
}

func TestOfOk(t *testing.T) {
	m := map[string]int{"a": 1}
	v, ok := m["a"]
	if got := OfOk(v, ok); got.OrZero() != 1 || !got.IsPresent() {
		t.Errorf("OfOk(present) = %v", got)
	}
	v, ok = m["b"]
	if OfOk(v, ok).IsPresent() {
		t.Errorf("OfOk(missing) is present")
	}
}

func TestAccessors(t *testing.T) {
	full, empty := Of(5), Empty[int]()

	if v, ok := full.Value(); v != 5 || !ok {
		t.Errorf("Value() = %v, %v", v, ok)
	}
	if _, ok := empty.Value(); ok {
		t.Errorf("Value() on empty reported ok")
	}
	if full.OrElse(9) != 5 || empty.OrElse(9) != 9 {
		t.Errorf("OrElse wrong")
	}
	called := false
	full.OrElseGet(func() int { called = true; return 0 })
	if called {
		t.Errorf("OrElseGet called supplier for a present value")
	}
	if empty.OrElseGet(func() int { return 7 }) != 7 {
		t.Errorf("OrElseGet wrong")
	}
	if empty.Or(func() Optional[int] { return Of(3) }).OrZero() != 3 || full.Or(Empty[int]).OrZero() != 5 {
		t.Errorf("Or wrong")
	}
	if full.Filter(func(i int) bool { return i > 10 }).IsPresent() || !full.Filter(func(i int) bool { return i == 5 }).IsPresent() {
		t.Errorf("Filter wrong")
	}
	if p := full.Ptr(); p == nil || *p != 5 || empty.Ptr() != nil {
		t.Errorf("Ptr wrong")
	}
}

func TestIfPresent(t *testing.T) {
	var got []string
	Of("x").IfPresent(func(s string) { got = append(got, s) })
	Empty[string]().IfPresent(func(s string) { got = append(got, s) })
	Empty[string]().IfPresentOrElse(func(string) {}, func() { got = append(got, "else") })
	if len(got) != 2 || got[0] != "x" || got[1] != "else" {
		t.Errorf("got %v", got)
	}
}

func TestMustGetPanicsWhenEmpty(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Errorf("MustGet on empty did not panic")
		}
	}()
	Empty[int]().MustGet()
}

func TestMapAndFlatMap(t *testing.T) {
	// The methods can change the type at each step, so calls chain.
	if got := Of(21).Map(func(i int) int { return i * 2 }).Map(strconv.Itoa); got != Of("42") {
		t.Errorf("Map chain = %v", got)
	}
	calls := 0
	if got := Empty[int]().Map(func(i int) string { calls++; return strconv.Itoa(i) }); got.IsPresent() || calls != 0 {
		t.Errorf("Map of empty = %v after %d calls", got, calls)
	}
	parse := func(s string) Optional[int] {
		i, err := strconv.Atoi(s)
		return OfOk(i, err == nil)
	}
	if got := Of("12").FlatMap(parse).Map(func(i int) int { return i + 1 }); got != Of(13) {
		t.Errorf("FlatMap then Map = %v", got)
	}
	if got := Of("x").FlatMap(parse); got.IsPresent() {
		t.Errorf("FlatMap of a failed parse = %v", got)
	}
	if got := Empty[string]().FlatMap(parse); got.IsPresent() {
		t.Errorf("FlatMap of empty = %v", got)
	}
	// Map and FlatMap only call f when a value is present, so a nil f
	// is fine on an empty Optional and panics on a present one.
	if Empty[int]().Map[string](nil).IsPresent() || Empty[int]().FlatMap[string](nil).IsPresent() {
		t.Error("nil f on empty Optional produced a value")
	}
	for name, f := range map[string]func(){
		"Map":     func() { Of(1).Map[string](nil) },
		"FlatMap": func() { Of(1).FlatMap[string](nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s with nil f on a present Optional did not panic", name)
				}
			}()
			f()
		}()
	}
}

func TestJSON(t *testing.T) {
	type doc struct {
		A Optional[int]    `json:"a"`
		B Optional[string] `json:"b,omitzero"`
		C Optional[string] `json:"c,omitzero"`
	}
	out, err := json.Marshal(doc{A: Empty[int](), C: Of("hi")})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != `{"a":null,"c":"hi"}` {
		t.Errorf("Marshal = %s", out)
	}

	var d doc
	if err := json.Unmarshal([]byte(`{"a":0,"b":null,"c":"x"}`), &d); err != nil {
		t.Fatal(err)
	}
	if !d.A.IsPresent() || d.A.OrZero() != 0 || d.B.IsPresent() || d.C.OrZero() != "x" {
		t.Errorf("Unmarshal = %+v", d)
	}
	if err := json.Unmarshal([]byte(`{"a":"nope"}`), &d); err == nil {
		t.Errorf("Unmarshal accepted a mistyped value")
	}
}

func TestFromMap(t *testing.T) {
	m := map[string]int{"a": 1, "zero": 0}
	if got := FromMap(m, "a"); got != Of(1) {
		t.Errorf("present key = %v", got)
	}
	if got := FromMap(m, "zero"); got != Of(0) {
		t.Errorf("zero value = %v", got)
	}
	if got := FromMap(m, "missing"); got.IsPresent() {
		t.Errorf("missing key = %v", got)
	}
	if got := FromMap[string, int](nil, "a"); got.IsPresent() {
		t.Errorf("nil map = %v", got)
	}
}

func TestOrElseErr(t *testing.T) {
	errMissing := errors.New("missing")
	if v, err := Of(1).OrElseErr(errMissing); v != 1 || err != nil {
		t.Errorf("present = %d, %v", v, err)
	}
	if v, err := Empty[int]().OrElseErr(errMissing); v != 0 || !errors.Is(err, errMissing) {
		t.Errorf("empty = %d, %v", v, err)
	}
}

func TestOrZero(t *testing.T) {
	if Of(5).OrZero() != 5 || Empty[int]().OrZero() != 0 || Empty[string]().OrZero() != "" {
		t.Errorf("OrZero does not return the value or the zero value")
	}
}

var sink int

func BenchmarkOfGet(b *testing.B) {
	for i := 0; b.Loop(); i++ {
		o := Of(i)
		if o.IsPresent() {
			sink += o.OrZero()
		}
	}
}
