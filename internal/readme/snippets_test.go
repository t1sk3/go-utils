package readme

// This file holds every ```go block of README.md, each in a function whose parameters
// supply the names the snippet uses. TestSnippetsMatchREADME checks that the README
// and this file agree. When you change a snippet, change it in both places.

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/t1sk3/go-utils/concurrent"
	"github.com/t1sk3/go-utils/future"
	"github.com/t1sk3/go-utils/types/bimap"
	"github.com/t1sk3/go-utils/types/constraints"
	"github.com/t1sk3/go-utils/types/deque"
	"github.com/t1sk3/go-utils/types/linked"
	"github.com/t1sk3/go-utils/types/multimap"
	"github.com/t1sk3/go-utils/types/optional"
	"github.com/t1sk3/go-utils/types/pair"
	"github.com/t1sk3/go-utils/types/pq"
	"github.com/t1sk3/go-utils/types/result"
	"github.com/t1sk3/go-utils/types/ring"
	"github.com/t1sk3/go-utils/types/set"
	"github.com/t1sk3/go-utils/types/sorted"
	"github.com/t1sk3/go-utils/types/vector"
)

import "github.com/t1sk3/go-utils/stream"

// The types and functions the snippets assume.

type User struct{ name string }

func (u User) Name() string { return u.name }

type (
	Order struct{}
	Row   struct{}
	Image struct{}
	Page  struct{}
	Job   struct{}
	Task  struct{ Deadline time.Time }
)

type store interface{ InsertMany([]Row) error }

var ErrNotFound = errors.New("not found")

// Getting started.

func gettingStarted(lines []string) {
	// The ten most common words of more than three letters.
	counts := stream.FromSlice(lines).
		FlatMap(func(line string) stream.Stream[string] { return stream.FromSlice(strings.Fields(line)) }).
		Map(strings.ToLower).
		Filter(func(w string) bool { return len(w) > 3 }).
		CountBy(stream.Identity)
	top := stream.FromMap(counts).
		Sorted(stream.Reversed(stream.Comparing(func(e pair.Pair[string, int]) int { return e.Second }))).
		Limit(10).
		ToSlice()
	_ = top
}

// One function per package section, in README order.

func streamSection(ctx context.Context, rows stream.Stream[Row], db store, images []Image, resize func(Image) Image,
	urls []string, fetch func(context.Context, string) (Page, error)) error {
	for batch := range rows.Chunk(500).All() {
		if err := db.InsertMany(batch); err != nil {
			return err
		}
	}
	thumbnails := stream.FromSlice(images).MapConcurrent(8, resize).ToSlice()
	pages, err := stream.FromSlice(urls).TryMapConcurrent(ctx, 8, fetch) // fetch(ctx, url) (Page, error)
	_, _ = thumbnails, pages
	return err
}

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

func optionalSection(findUser func(int) optional.Optional[User], id int) {
	port := optional.OfOk(os.LookupEnv("PORT")).OrElse("8080")
	name := findUser(id).Map(User.Name).OrElse("anonymous")
	u, err := findUser(id).OrElseErr(ErrNotFound)
	_, _, _, _ = port, name, u, err
}

func resultSection(inputs []string, path string, parsePort func([]byte) (int, error)) {
	outcomes := make([]result.Result[int], len(inputs))
	for i, s := range inputs {
		outcomes[i] = result.Of(strconv.Atoi(s))
	}
	port := result.Of(os.ReadFile(path)).FlatMap(parsePort).OrElse(8080)
	_, _ = outcomes, port
}

func setSection(required, granted set.Set[string]) {
	var seen set.Set[string] // the zero value is ready to use
	seen.Add("a", "b")
	missing := required.Difference(granted)
	_ = missing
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

func pairSection() {
	name, age := pair.Of("Ada", 36).Unpack()
	_, _ = name, age
}

func ringSection(line string) {
	recent := ring.New[string](100)
	recent.Push(line)         // the 101st line pushes out the first
	lines := recent.ToSlice() // oldest to newest
	_ = lines
}

func multimapSection(a, b Page) {
	var byTag multimap.Multimap[string, Page]
	byTag.Put("go", a, b)
	goPages := byTag.Get("go") // [a b], in the order they were added
	_ = goPages
}

func bimapSection() {
	var codes bimap.BiMap[string, int]
	codes.Put("NL", 31)
	country := codes.GetKey(31).OrElse("") // "NL"
	_ = country
}

func vectorSection(vel vector.Vec2[float64], dt float64, a, b, c vector.Vec3[float64]) {
	pos := vector.Of2(1.0, 2.0) // Vec2[float64]{X: 1, Y: 2}
	pos = pos.Add(vel.Scale(dt))
	normal := a.Sub(b).Cross(c.Sub(b)).Normalize() // Vec3
	_, _ = pos, normal
}

func Clamp[T constraints.Number](v, lo, hi T) T { return max(lo, min(v, hi)) }

// The snippet functions are never called; this keeps the unused checks of vet and
// staticcheck quiet about them.
var _ = []any{
	gettingStarted, streamSection, futureSection, concurrentSection, optionalSection,
	resultSection, setSection, dequeSection, pqSection, sortedSection, linkedSection, pairSection,
	ringSection, multimapSection, bimapSection, vectorSection, Clamp[int],
}
