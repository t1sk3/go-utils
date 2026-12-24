package readme

// This file holds every ```go block of README.md, each in a function whose parameters
// supply the names the snippet uses. TestSnippetsMatchREADME checks that the README
// and this file agree. When you change a snippet, change it in both places.

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"runtime"
	"time"
)

import "github.com/t1sk3/go-utils/stream"

import "github.com/t1sk3/go-utils/types/optional"

import "github.com/t1sk3/go-utils/types/set"

import "github.com/t1sk3/go-utils/types/vector"

import "github.com/t1sk3/go-utils/future"

import "github.com/t1sk3/go-utils/concurrent"

import "github.com/t1sk3/go-utils/types/deque"

import "github.com/t1sk3/go-utils/types/pq"

import "github.com/t1sk3/go-utils/types/sorted"

import "github.com/t1sk3/go-utils/types/linked"

// The types and functions the snippets assume.

type User struct {
	name, team, id string
	age            int
	active, admin  bool
	email          optional.Optional[string]
}

func (u User) Name() string                     { return u.name }
func (u User) Team() string                     { return u.team }
func (u User) ID() string                       { return u.id }
func (u User) Age() int                         { return u.age }
func (u User) IsActive() bool                   { return u.active }
func (u User) IsAdmin() bool                    { return u.admin }
func (u User) Email() optional.Optional[string] { return u.email }

type Order struct{ total float64 }

func (o Order) Total() float64 { return o.total }

type (
	Row      struct{}
	Image    struct{}
	Page     struct{}
	Cart     struct{}
	Template struct{}
	Job      struct{}
	Task     struct{ Deadline time.Time }
)

type store interface{ InsertMany([]Row) error }

var ErrNotFound = errors.New("not found")

func greet(User) {}

func streamIntro(users []User) {
	adults := stream.FromSlice(users).
		Filter(func(u User) bool { return u.Age() >= 18 }).
		Sorted(func(a, b User) int { return cmp.Compare(a.Name(), b.Name()) }).
		Limit(10).
		ToSlice()
	_ = adults
}

func streamInfinite() {
	powers := stream.Iterate(1, func(i int) int { return i * 2 }).Limit(10).ToSlice() // [1 2 4 ... 512]
	_ = powers
}

func streamMethods(users []User) {
	names := stream.FromSlice(users).Filter(User.IsActive).Map(User.Name).ToSlice()
	byTeam := stream.FromSlice(users).GroupBy(User.Team)
	lengths := stream.Of("go", "rust").Fold(0, func(n int, w string) int { return n + len(w) })
	_, _, _ = names, byTeam, lengths
}

func streamFunctions(orders []Order) {
	total := stream.Sum(stream.FromSlice(orders).Map(Order.Total))
	csv := stream.Join(stream.Distinct(stream.Of("a", "b", "a")), ",") // "a,b"
	_, _ = total, csv
}

func streamSeq(m map[string]int) {
	for k := range stream.Sort(stream.FromSeq(maps.Keys(m))).All() {
		fmt.Println(k)
	}
}

func streamSeq2(names stream.Stream[string], ids stream.Stream[string], users stream.Stream[User]) {
	for i, name := range stream.ToSeq2(names.Enumerate()) {
		fmt.Println(i, name)
	}
	byID := maps.Collect(stream.ToSeq2(ids.Zip(users)))
	_ = byID
}

func streamBatches(rows stream.Stream[Row], db store, prices stream.Stream[float64], mean func([]float64) float64, changes stream.Stream[int]) {
	for batch := range rows.Chunk(500).All() {
		db.InsertMany(batch)
	}
	avg := prices.Window(7).Map(mean) // 7-day moving average
	balance := changes.Scan(0, func(t, c int) int { return t + c })
	_, _ = avg, balance
}

func streamCollectors(users stream.Stream[User]) {
	averageAge := users.Collect(stream.GroupingBy(User.Team, stream.Averaging(User.Age)))
	activeByTeam := users.Collect(stream.GroupingBy(User.Team,
		stream.Filtering(User.IsActive, stream.Counting[User]())))
	_, _ = averageAge, activeByTeam
}

func streamPredicates(ages []int, names []string) {
	evens := stream.Range(0, 10).Filter(stream.IsEven)                 // 0 2 4 6 8
	odds := stream.Range(0, 10).Filter(stream.Not(stream.IsEven[int])) // 1 3 5 7 9
	teens := stream.FromSlice(ages).Filter(stream.Between(13, 19))
	named := stream.FromSlice(names).Filter(stream.Not(stream.IsZero[string]))
	_, _, _, _ = evens, odds, teens, named
}

func streamParallel(urls stream.Stream[string], fetch func(string) Page, images []Image, resize func(Image) Image, isValid func(Image) bool) {
	pages := urls.MapConcurrent(8, fetch).ToSlice()
	ok := stream.FromSlice(images).Parallel(runtime.GOMAXPROCS(0)).
		Map(resize).
		Filter(isValid).
		Sequential().
		Count()
	_, _ = pages, ok
}

func streamComparators(users []User) {
	byAge := stream.Comparing(User.Age)
	byName := stream.Comparing(User.Name)
	oldestFirst := stream.FromSlice(users).Sorted(stream.ThenComparing(stream.Reversed(byAge), byName)) // oldest first, then by name
	_ = oldestFirst
}

func optionalIntro(findUser func(int) optional.Optional[User], id int, settings map[string]int) {
	port := optional.OfOk(os.LookupEnv("PORT")).OrElse("8080")

	if u, ok := findUser(id).Value(); ok {
		greet(u)
	}

	name := findUser(id).Map(User.Name).OrElse("anonymous")
	email := findUser(id).FlatMap(User.Email) // when User.Email returns an Optional

	u, err := findUser(id).OrElseErr(ErrNotFound)
	timeout := optional.FromMap(settings, "timeout").OrElse(30)
	_, _, _, _, _, _ = port, name, email, u, err, timeout
}

func optionalSQL(db *sql.DB, id int) {
	var email optional.Optional[string]
	db.QueryRow("SELECT email FROM users WHERE id = $1", id).Scan(&email)
	db.Exec("UPDATE users SET email = $1 WHERE id = $2", email.SQL(), id)
}

func setIntro(users []User, required, granted set.Set[string]) {
	var seen set.Set[string] // the zero value is ready to use
	seen.Add("a", "b")

	admins := stream.ToSet(stream.FromSlice(users).Filter(User.IsAdmin).Map(User.ID))
	missing := required.Difference(granted)
	_, _ = admins, missing
}

func vectorIntro(vel vector.Vec2[float64], dt float64, a, b, c vector.Vec3[float64], query vector.VecN[float64]) {
	pos := vector.Of2(1.0, 2.0) // Vec2[float64]{X: 1, Y: 2}
	pos = pos.Add(vel.Scale(dt))
	normal := a.Sub(b).Cross(c.Sub(b)).Normalize() // Vec3
	features := vector.Of(0.2, 0.7, 0.1, 0.9)      // VecN[float64], any dimension
	similarity := math.Cos(features.AngleTo(query))
	_, _, _ = pos, normal, similarity
}

func futureIntro(ctx context.Context, id int, fetchUser func(context.Context, int) (User, error), fetchOrders func(context.Context, int) ([]Order, error)) error {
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

func futureCombinators(ctx context.Context, fetchCart func() (Cart, error), priceCart func(Cart) (float64, error),
	fetchA, fetchB, fromMirror1, fromMirror2 func() (Page, error)) error {
	total := future.Go(fetchCart).Then(priceCart)
	pages, err := future.All(ctx, future.Go(fetchA), future.Go(fetchB))
	if err != nil {
		return err
	}
	fastest, err := future.Any(ctx, future.Go(fromMirror1), future.Go(fromMirror2))
	_, _, _ = total, pages, fastest
	return err
}

func concurrentIntro(name string, parse func(string) *Template, hits *concurrent.Map[string, int], path string) {
	var cache concurrent.Map[string, *Template] // the zero value is ready to use

	tmpl := cache.ComputeIfAbsent(name, parse) // parse runs once per missing key
	hits.Merge(path, 1, func(a, b int) int { return a + b })
	_ = tmpl
}

func dequeIntro(a, b Job) {
	var q deque.Deque[Job] // the zero value is ready to use
	q.PushBack(a, b)
	next, ok := q.PopFront().Value() // FIFO; use PopBack for a stack
	_, _ = next, ok
}

func pqIntro(t1, t2 Task) {
	tasks := pq.New(func(a, b Task) int { return a.Deadline.Compare(b.Deadline) })
	tasks.Push(t1, t2)
	next, ok := tasks.Pop().Value() // the earliest deadline
	_, _ = next, ok
}

func sortedIntro(t, now, start, end time.Time) {
	prices := sorted.NewMap[time.Time, float64](time.Time.Compare)
	prices.Put(t, 9.99)
	latest := prices.Floor(now) // the most recent price at or before now
	for at, price := range prices.Range(start, end) {
		fmt.Println(at, price)
	}
	_ = latest
}

func linkedIntro(key string, load func(string) Page, limit int) Page {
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

// The snippet functions are never called; this keeps the unused checks of vet and
// staticcheck quiet about them.
var _ = []any{
	streamIntro, streamInfinite, streamMethods, streamFunctions, streamSeq, streamSeq2,
	streamBatches, streamCollectors, streamPredicates, streamParallel, streamComparators,
	optionalIntro, optionalSQL, setIntro, vectorIntro, futureIntro, futureCombinators,
	concurrentIntro, dequeIntro, pqIntro, sortedIntro, linkedIntro,
}
