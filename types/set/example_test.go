package set_test

import (
	"encoding/json"
	"fmt"

	"github.com/t1sk3/go-utils/types/set"
)

func Example() {
	var seen set.Set[string] // the zero value is ready to use
	for _, word := range []string{"go", "is", "fun", "go", "is"} {
		seen.Add(word)
	}
	fmt.Println(seen.Len(), seen.Has("fun"), seen)
	// Output: 3 true Set[fun go is]
}

func ExampleSet_Difference() {
	required := set.Of("read", "write", "admin")
	granted := set.Of("read", "write")
	fmt.Println(required.Difference(granted))
	// Output: Set[admin]
}

func ExampleSet_MarshalJSON() {
	var doc struct{ Tags set.Set[string] }
	_ = json.Unmarshal([]byte(`{"Tags": ["a", "b", "a"]}`), &doc)
	fmt.Println(doc.Tags)
	// Output: Set[a b]
}

func ExampleSet_RemoveIf() {
	s := set.Of(1, 2, 3, 4)
	removed := s.RemoveIf(func(v int) bool { return v%2 == 0 })
	fmt.Println(removed, s)
	// Output: 2 Set[1 3]
}

// Pop works through a Set that grows while it is processed, here the pages reachable
// from "home".
func ExampleSet_Pop() {
	links := map[string][]string{"home": {"about", "blog"}, "blog": {"post", "home"}, "post": {"about"}}
	seen := set.Of("home")
	todo := set.Of("home")
	for page, ok := todo.Pop().Value(); ok; page, ok = todo.Pop().Value() {
		for _, next := range links[page] {
			if seen.Add(next) == 1 {
				todo.Add(next)
			}
		}
	}
	fmt.Println(seen)
	// Output: Set[about blog home post]
}
