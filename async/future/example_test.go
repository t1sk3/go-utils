package future_test

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/t1sk3/go-utils/async/future"
)

func Example() {
	ctx := context.Background()
	name := future.Go(func() (string, error) { return "alice", nil })
	shout := name.Then(func(s string) (string, error) { return strings.ToUpper(s), nil })

	got, err := shout.Get(ctx)
	fmt.Println(got, err)
	// Output: ALICE <nil>
}

func ExampleAll() {
	square := func(i int) *future.Future[int] {
		return future.Go(func() (int, error) { return i * i, nil })
	}
	values, err := future.All(context.Background(), square(1), square(2), square(3))
	fmt.Println(values, err)
	// Output: [1 4 9] <nil>
}

func ExampleAny() {
	ctx := context.Background()
	mirror := func(name string, ok bool) *future.Future[string] {
		return future.Go(func() (string, error) {
			if !ok {
				return "", errors.New(name + " is down")
			}
			return "data from " + name, nil
		})
	}

	// The first success wins; failures are ignored while another may still succeed.
	fmt.Println(future.Any(ctx, mirror("eu", false), mirror("us", true)))

	// When every future fails, the errors come back joined, in the order given.
	_, err := future.Any(ctx, mirror("eu", false), mirror("us", false))
	fmt.Println(err)
	// Output:
	// data from us <nil>
	// eu is down
	// us is down
}
