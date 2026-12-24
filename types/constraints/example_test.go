package constraints_test

import (
	"fmt"
	"time"

	"github.com/t1sk3/go-utils/types/constraints"
)

// Clamp works for every real number type, including named ones such as time.Duration,
// because the constraints use ~.
func Clamp[T constraints.Number](v, lo, hi T) T { return max(lo, min(v, hi)) }

// Abs needs both unary minus and <. Number allows unsigned integers, which have no
// negative values, and SignedNumber allows complex numbers, which cannot be compared,
// so Abs combines Signed and Float.
func Abs[T constraints.Signed | constraints.Float](v T) T {
	if v < 0 {
		return -v
	}
	return v
}

func Example() {
	fmt.Println(Clamp(15, 0, 10))
	fmt.Println(Clamp(-0.5, 0, 1))
	fmt.Println(Clamp(90*time.Second, time.Second, time.Minute))
	fmt.Println(Abs(-3), Abs(-2.5))
	// Output:
	// 10
	// 0
	// 1m0s
	// 3 2.5
}
