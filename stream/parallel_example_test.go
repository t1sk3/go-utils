package stream_test

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/t1sk3/go-utils/stream"
)

func ExampleStream_MapConcurrent() {
	urls := stream.Of("a.example", "b.example", "c.example")
	fetch := func(url string) string { return strings.ToUpper(url) } // Stands in for a slow call.

	// Results come back in source order, however long each call takes.
	fmt.Println(urls.MapConcurrent(2, fetch).ToSlice())
	// Output: [A.EXAMPLE B.EXAMPLE C.EXAMPLE]
}

func ExampleStream_Parallel() {
	squares := stream.Range(0, 6).
		Parallel(3).
		Filter(stream.IsEven[int]).
		Map(func(i int) int { return i * i }).
		Sequential()
	fmt.Println(stream.Sum(squares))
	// Output: 20
}

func ExampleParallelStream_Map() {
	labels := stream.Of(1, 2, 3).
		Parallel(2).
		Map(func(i int) string { return fmt.Sprintf("#%d", i) }).
		ToSlice()
	fmt.Println(labels)
	// Output: [#1 #2 #3]
}

func ExampleStream_TryMapConcurrent() {
	// fetch stands in for an HTTP request that honours its context.
	fetch := func(ctx context.Context, url string) (int, error) {
		if strings.Contains(url, "missing") {
			return 0, errors.New("404 " + url)
		}
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		return len(url), nil
	}
	ctx := context.Background()

	sizes, err := stream.Of("a.example/x", "b.example/yy").TryMapConcurrent(ctx, 4, fetch)
	fmt.Println(sizes, err)

	sizes, err = stream.Of("a.example/x", "b.example/missing").TryMapConcurrent(ctx, 4, fetch)
	fmt.Println(sizes == nil, err)
	// Output:
	// [11 12] <nil>
	// true 404 b.example/missing
}
