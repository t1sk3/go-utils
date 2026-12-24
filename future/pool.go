package future

import "sync"

// Pool runs functions on goroutines of their own while letting only a fixed number of
// them work at once. It is how to start many tasks without overwhelming whatever they
// use, such as a database or a remote API:
//
//	pool := future.NewPool(8)
//	for _, url := range urls {
//		pages = append(pages, pool.Go(func() (Page, error) { return fetch(url) }))
//	}
//	results, err := future.All(ctx, pages...)
//
// Go never blocks. A task beyond the limit waits on a goroutine of its own, which is
// cheap, so the limit is on work in progress and not on how many tasks can be queued. A
// Pool is safe for concurrent use and must be created with NewPool.
type Pool struct {
	slots chan struct{}
	tasks sync.WaitGroup
}

// NewPool returns a Pool that lets n functions run at once. It panics if n is not
// positive.
func NewPool(n int) *Pool {
	if n <= 0 {
		panic("future: NewPool requires a positive limit")
	}
	return &Pool{slots: make(chan struct{}, n)}
}

// Go runs f once one of the Pool's slots is free and returns a Future of its result
// straight away. As with the Go function, a panic in f becomes a *PanicError. Go panics
// if f is nil.
func (p *Pool) Go[T any](f func() (T, error)) *Future[T] {
	if f == nil {
		panic("future: Pool.Go requires a non-nil function")
	}
	p.tasks.Add(1)
	// The task counts as finished only after its Future has completed, so that every
	// Future is done by the time Wait returns.
	return start(func() (T, error) {
		p.slots <- struct{}{}
		defer func() { <-p.slots }()
		return f()
	}, p.tasks.Done)
}

// Wait blocks until every function passed to Go so far has returned and its Future has
// completed. It must not be called from inside one of them, and, as with
// sync.WaitGroup, a call to Go must not race with a Wait that might return: start the
// functions, then wait.
func (p *Pool) Wait() {
	p.tasks.Wait()
}
