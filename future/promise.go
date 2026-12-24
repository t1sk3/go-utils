package future

import "sync"

// Promise is a Future that is completed by hand instead of by a function. It bridges
// code that reports its result some other way, such as a callback or a message from
// another system, to code that waits on a Future:
//
//	p := future.NewPromise[Reply]()
//	client.OnReply(id, func(r Reply) { p.Complete(r) })
//	reply, err := p.Future().Get(ctx)
//
// A Promise is completed once: the first call to Complete or Fail wins and later ones
// do nothing. It is safe for concurrent use and must be created with NewPromise.
type Promise[T any] struct {
	fut  *Future[T]
	once sync.Once
}

// NewPromise returns a Promise that has not been completed.
func NewPromise[T any]() *Promise[T] {
	return &Promise[T]{fut: &Future[T]{done: make(chan struct{})}}
}

// Future returns the Future that p completes. Every call returns the same one.
func (p *Promise[T]) Future() *Future[T] {
	return p.fut
}

// Complete makes the Future hold value. It reports whether this call completed the
// Promise, which is false if it was completed before.
func (p *Promise[T]) Complete(value T) bool {
	return p.settle(value, nil)
}

// Fail makes the Future hold err. It reports whether this call completed the Promise,
// which is false if it was completed before. Fail panics if err is nil.
func (p *Promise[T]) Fail(err error) bool {
	if err == nil {
		panic("future: Fail requires a non-nil error")
	}
	var zero T
	return p.settle(zero, err)
}

func (p *Promise[T]) settle(value T, err error) bool {
	won := false
	p.once.Do(func() {
		p.fut.value, p.fut.err = value, err
		close(p.fut.done)
		won = true
	})
	return won
}
