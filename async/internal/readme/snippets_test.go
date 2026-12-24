package readme

// This file holds every ```go block of README.md, each in a function whose parameters
// supply the names the snippet uses. TestSnippetsMatchREADME checks that the README
// and this file agree. When you change a snippet, change it in both places.

import (
	"context"
	"unicode/utf8"

	"github.com/t1sk3/go-utils/async/concurrent"
	"github.com/t1sk3/go-utils/async/future"
)

type (
	User  struct{}
	Order struct{}
)

func futureSection(ctx context.Context, id int, fetchUser func(context.Context, int) (User, error),
	fetchOrders func(context.Context, int) ([]Order, error)) error {
	user := future.Go(func() (User, error) { return fetchUser(ctx, id) })
	orders := future.Go(func() ([]Order, error) { return fetchOrders(ctx, id) })

	u, err := user.Get(ctx)
	if err != nil {
		return err
	}
	o, err := orders.Get(ctx)
	_, _ = u, o
	return err
}

func concurrentSection(word string, hits *concurrent.Map[string, int], path string) {
	var lengths concurrent.Map[string, int] // the zero value is ready to use
	n := lengths.ComputeIfAbsent(word, func(w string) int { return utf8.RuneCountInString(w) })
	hits.Merge(path, 1, func(a, b int) int { return a + b })
	_ = n
}

var _ = []any{futureSection, concurrentSection}
