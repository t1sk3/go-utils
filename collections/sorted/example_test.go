package sorted_test

import (
	"fmt"
	"time"

	"github.com/t1sk3/go-utils/collections/sorted"
)

func Example() {
	versions := sorted.NewOrderedMap[int, string]()
	versions.Put(10, "first release")
	versions.Put(30, "rewrite")
	versions.Put(20, "bug fixes")

	// Find the release in effect at build 25.
	if e, ok := versions.Floor(25).Value(); ok {
		fmt.Println(e.First, e.Second)
	}

	for build, name := range versions.Range(10, 30) {
		fmt.Println(build, name)
	}
	// Output:
	// 20 bug fixes
	// 10 first release
	// 20 bug fixes
}

func ExampleNewOrderedSet() {
	s := sorted.NewOrderedSet(3, 1, 2, 3)
	fmt.Println(s, s.First().MustGet(), s.Higher(2).MustGet())
	// Output: Set[1 2 3] 1 3
}

// Keys need not satisfy cmp.Ordered. time.Time does not, but its Compare method is a
// comparator, so NewMap orders a price history by time.
func ExampleNewMap() {
	day := func(d int) time.Time { return time.Date(2026, time.January, d, 0, 0, 0, 0, time.UTC) }

	prices := sorted.NewMap[time.Time, float64](time.Time.Compare)
	prices.Put(day(1), 9.99)
	prices.Put(day(10), 12.49)
	prices.Put(day(5), 10.99)

	// The price in effect on the 7th is the latest one set at or before it.
	if e, ok := prices.Floor(day(7)).Value(); ok {
		fmt.Println(e.First.Format(time.DateOnly), e.Second)
	}

	for at, price := range prices.Range(day(1), day(10)) {
		fmt.Println(at.Format(time.DateOnly), price)
	}
	// Output:
	// 2026-01-05 10.99
	// 2026-01-01 9.99
	// 2026-01-05 10.99
}
