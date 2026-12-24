package types_test

import (
	"fmt"

	"github.com/t1sk3/go-utils/types/optional"
	"github.com/t1sk3/go-utils/types/pair"
)

// A library can use the types packages in its API without depending on the rest of
// go-utils, such as stream or concurrent.
func Example() {
	lookup := func(users map[int]string, id int) optional.Optional[pair.Pair[int, string]] {
		return optional.FromMap(users, id).Map(func(name string) pair.Pair[int, string] {
			return pair.Of(id, name)
		})
	}
	users := map[int]string{1: "ada", 2: "grace"}
	fmt.Println(lookup(users, 2))
	fmt.Println(lookup(users, 3))
	// Output:
	// Optional[(2, grace)]
	// Optional.empty
}
