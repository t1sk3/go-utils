package linked_test

import (
	"encoding/json"
	"fmt"

	"github.com/t1sk3/go-utils/collections/linked"
)

func Example() {
	m := linked.NewMap[string, int]()
	m.Put("first", 1)
	m.Put("second", 2)
	m.Put("first", 10) // an existing key keeps its position

	for k, v := range m.All() {
		fmt.Println(k, v)
	}
	// Output:
	// first 10
	// second 2
}

// A Map used as an LRU cache: reads move entries to the back, and the entry at the
// front is the one to evict.
func ExampleMap_MoveToBack() {
	const limit = 2
	cache := linked.NewMap[string, int]()
	get := func(key string) {
		if cache.MoveToBack(key) {
			return
		}
		cache.Put(key, len(key))
		if cache.Len() > limit {
			fmt.Println("evicted", cache.PopFirst().MustGet().First)
		}
	}

	get("a")
	get("b")
	get("a")
	get("c")
	fmt.Println(cache)
	// Output:
	// evicted b
	// Map[a:1 c:1]
}

func ExampleNewSet() {
	fmt.Println(linked.NewSet("b", "a", "b"))
	// Output: Set[b a]
}

func ExampleLRU() {
	cache := linked.NewLRU[string, int](2).OnEvict(func(key string, _ int) {
		fmt.Println("evicted", key)
	})
	cache.Put("a", 1)
	cache.Put("b", 2)
	cache.Get("a")    // a is now the most recently used
	cache.Put("c", 3) // so b goes
	for k, v := range cache.All() {
		fmt.Println(k, v)
	}
	// Output:
	// evicted b
	// a 1
	// c 3
}

// The keys keep their order through JSON, which a built-in map would sort.
func ExampleMap_MarshalJSON() {
	m := linked.NewMap[string, int]()
	m.Put("zebra", 1)
	m.Put("apple", 2)
	data, err := json.Marshal(m)
	fmt.Println(string(data), err)
	// Output: {"zebra":1,"apple":2} <nil>
}
