package optional

import (
	"fmt"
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
