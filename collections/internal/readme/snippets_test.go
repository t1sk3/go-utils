package readme

// This file holds every ```go block of README.md, each in a function whose parameters
// supply the names the snippet uses. TestSnippetsMatchREADME checks that the README
// and this file agree. When you change a snippet, change it in both places.

import (
	"time"

	"github.com/t1sk3/go-utils/collections/deque"
	"github.com/t1sk3/go-utils/collections/linked"
	"github.com/t1sk3/go-utils/collections/pq"
	"github.com/t1sk3/go-utils/collections/set"
	"github.com/t1sk3/go-utils/collections/sorted"
)

type (
	Page struct{}
	Job  struct{}
	Task struct{ Deadline time.Time }
)

func sortedSection(t, now time.Time) {
	prices := sorted.NewMap[time.Time, float64](time.Time.Compare)
	prices.Put(t, 9.99)
	latest := prices.Floor(now) // the most recent price at or before now
	_ = latest
}

func linkedSection(key string, load func(string) Page, limit int) Page {
	cache := linked.NewMap[string, Page]()
	if page, ok := cache.Get(key).Value(); ok {
		cache.MoveToBack(key) // most recently used
		return page
	}
	cache.Put(key, load(key))
	if cache.Len() > limit {
		cache.PopFirst() // least recently used
	}
	return Page{}
}

func dequeSection(a, b Job) {
	var q deque.Deque[Job] // the zero value is ready to use
	q.PushBack(a, b)
	next, ok := q.PopFront().Value() // FIFO; use PopBack for a stack
	_, _ = next, ok
}

func pqSection(t1, t2 Task) {
	tasks := pq.New(func(a, b Task) int { return a.Deadline.Compare(b.Deadline) })
	tasks.Push(t1, t2)
	next, ok := tasks.Pop().Value() // the earliest deadline
	_, _ = next, ok
}

func setSection(required, granted set.Set[string]) {
	var seen set.Set[string] // the zero value is ready to use
	seen.Add("a", "b")
	missing := required.Difference(granted)
	_ = missing
}

var _ = []any{sortedSection, linkedSection, dequeSection, pqSection, setSection}
