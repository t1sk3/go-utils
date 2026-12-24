// Package deque provides Deque, a double-ended queue backed by a growable ring buffer.
//
// A Deque works as a FIFO queue (PushBack and PopFront) or a LIFO stack (PushBack and
// PopBack). Adding or removing at either end takes amortized constant time. The buffer
// doubles when it is full and halves when only a quarter of it is in use, so memory
// follows the number of values in both directions. It is the counterpart of Java's
// ArrayDeque.
//
// At and Set read and replace a value by position, Rotate turns the Deque, and a Deque
// encodes to and from JSON as an array from front to back.
//
// The zero value is an empty Deque ready to use. A Deque must not be copied after
// first use, and it is not safe for concurrent use without external locking.
package deque

import (
	"encoding/json"
	"fmt"
	"iter"
	"strings"

	"github.com/t1sk3/go-utils/types/optional"
)

const minCapacity = 8

// Deque is a double-ended queue. See the package documentation.
type Deque[T any] struct {
	buf  []T
	head int
	n    int
}

// Of returns a Deque holding the given values, with the first value at the front.
func Of[T any](values ...T) *Deque[T] {
	d := &Deque[T]{}
	d.PushBack(values...)
	return d
}

// Collect returns a Deque holding the values of seq, with the first value at the front.
func Collect[T any](seq iter.Seq[T]) *Deque[T] {
	d := &Deque[T]{}
	for v := range seq {
		d.PushBack(v)
	}
	return d
}

// PushBack adds the given values to the back, in order.
func (d *Deque[T]) PushBack(values ...T) {
	d.reserve(len(values))
	for _, v := range values {
		d.buf[d.index(d.n)] = v
		d.n++
	}
}

// PushFront adds the given values to the front, one at a time, so the last value ends
// up at the very front.
func (d *Deque[T]) PushFront(values ...T) {
	d.reserve(len(values))
	for _, v := range values {
		d.head = d.index(len(d.buf) - 1)
		d.buf[d.head] = v
		d.n++
	}
}

// PopFront removes and returns the value at the front, or returns an empty Optional
// if the Deque is empty.
func (d *Deque[T]) PopFront() optional.Optional[T] {
	if d.n == 0 {
		return optional.Empty[T]()
	}
	v := d.buf[d.head]
	var zero T
	d.buf[d.head] = zero // Let the garbage collector reclaim what v refers to.
	d.head = d.index(1)
	d.n--
	d.shrink()
	return optional.Of(v)
}

// PopBack removes and returns the value at the back, or returns an empty Optional if
// the Deque is empty.
func (d *Deque[T]) PopBack() optional.Optional[T] {
	if d.n == 0 {
		return optional.Empty[T]()
	}
	i := d.index(d.n - 1)
	v := d.buf[i]
	var zero T
	d.buf[i] = zero // Let the garbage collector reclaim what v refers to.
	d.n--
	d.shrink()
	return optional.Of(v)
}

// Front returns the value at the front without removing it, or an empty Optional if
// the Deque is empty.
func (d *Deque[T]) Front() optional.Optional[T] {
	if d.n == 0 {
		return optional.Empty[T]()
	}
	return optional.Of(d.buf[d.head])
}

// Back returns the value at the back without removing it, or an empty Optional if the
// Deque is empty.
func (d *Deque[T]) Back() optional.Optional[T] {
	if d.n == 0 {
		return optional.Empty[T]()
	}
	return optional.Of(d.buf[d.index(d.n-1)])
}

// At returns the value i positions from the front. It panics if i is out of range.
func (d *Deque[T]) At(i int) T {
	if i < 0 || i >= d.n {
		panic(fmt.Sprintf("deque: index %d out of range with length %d", i, d.n))
	}
	return d.buf[d.index(i)]
}

// Set replaces the value i positions from the front. It panics if i is out of range.
func (d *Deque[T]) Set(i int, v T) {
	if i < 0 || i >= d.n {
		panic(fmt.Sprintf("deque: index %d out of range with length %d", i, d.n))
	}
	d.buf[d.index(i)] = v
}

// Rotate moves the first n values to the back, one at a time, so the value at position
// n becomes the front. A negative n moves the last -n values to the front instead. n
// may exceed the length, in which case it wraps around. It moves the shorter side, so
// it takes O(min(k, Len-k)) time for an effective rotation by k, and constant time when
// the buffer is full.
func (d *Deque[T]) Rotate(n int) {
	if d.n < 2 {
		return
	}
	n %= d.n
	if n < 0 {
		n += d.n
	}
	if n == 0 {
		return
	}
	if d.n == len(d.buf) {
		// A full buffer has no gap, so the front can simply move.
		d.head = d.index(n)
		return
	}
	// Move whichever end is shorter across the gap.
	var zero T
	if n <= d.n-n {
		for range n {
			back := d.index(d.n)
			d.buf[back] = d.buf[d.head]
			d.buf[d.head] = zero
			d.head = d.index(1)
		}
	} else {
		for range d.n - n {
			back := d.index(d.n - 1)
			d.head = d.index(len(d.buf) - 1)
			d.buf[d.head] = d.buf[back]
			d.buf[back] = zero
		}
	}
}

// Len returns the number of values in d.
func (d *Deque[T]) Len() int {
	return d.n
}

// IsEmpty reports whether d has no values.
func (d *Deque[T]) IsEmpty() bool {
	return d.n == 0
}

// Clear removes every value from d and keeps its capacity for reuse.
func (d *Deque[T]) Clear() {
	clear(d.buf)
	d.head, d.n = 0, 0
}

// Clone returns a copy of d that does not share storage with it.
func (d *Deque[T]) Clone() *Deque[T] {
	c := &Deque[T]{}
	c.reserve(d.n)
	for v := range d.All() {
		c.PushBack(v)
	}
	return c
}

// All returns an iterator over the values from front to back. d must not be modified
// during iteration.
func (d *Deque[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := range d.n {
			if !yield(d.buf[d.index(i)]) {
				return
			}
		}
	}
}

// Backward returns an iterator over the values from back to front. d must not be
// modified during iteration.
func (d *Deque[T]) Backward() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := d.n - 1; i >= 0; i-- {
			if !yield(d.buf[d.index(i)]) {
				return
			}
		}
	}
}

// String formats the values from front to back, for example "Deque[1 2 3]".
func (d *Deque[T]) String() string {
	var b strings.Builder
	b.WriteString("Deque[")
	for i := range d.n {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprint(&b, d.buf[d.index(i)])
	}
	b.WriteByte(']')
	return b.String()
}

// MarshalJSON encodes d as a JSON array, from front to back. It takes d by value, so a
// struct holding a Deque encodes it even when the struct itself is passed by value.
func (d Deque[T]) MarshalJSON() ([]byte, error) {
	values := make([]T, 0, d.n)
	for i := range d.n {
		values = append(values, d.buf[d.index(i)])
	}
	return json.Marshal(values)
}

// UnmarshalJSON decodes a JSON array into d, replacing its contents. The first element
// becomes the front.
func (d *Deque[T]) UnmarshalJSON(data []byte) error {
	var values []T
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	*d = Deque[T]{}
	d.PushBack(values...)
	return nil
}

// index returns the buffer position i places after the front, wrapping around. It
// requires 0 <= i < len(d.buf), which also rules out an empty buffer.
func (d *Deque[T]) index(i int) int {
	i += d.head
	if i >= len(d.buf) {
		i -= len(d.buf)
	}
	return i
}

// reserve makes room for extra more values, moving the values to the start of a new
// buffer if they do not fit.
func (d *Deque[T]) reserve(extra int) {
	if d.n+extra <= len(d.buf) {
		return
	}
	capacity := max(len(d.buf)*2, minCapacity)
	for capacity < d.n+extra {
		capacity *= 2
	}
	d.resize(capacity)
}

// shrink halves the buffer once only a quarter of it is in use, so a Deque that was
// briefly large does not hold on to that memory. Shrinking at a quarter rather than a
// half leaves room to grow again, which keeps alternating pushes and pops at the
// boundary from resizing every time.
func (d *Deque[T]) shrink() {
	if len(d.buf) > minCapacity && d.n <= len(d.buf)/4 {
		d.resize(len(d.buf) / 2)
	}
}

// resize moves the values to the start of a new buffer of the given capacity, which
// must be at least d.n.
func (d *Deque[T]) resize(capacity int) {
	buf := make([]T, capacity)
	if d.n > 0 {
		end := min(d.head+d.n, len(d.buf))
		copied := copy(buf, d.buf[d.head:end])
		copy(buf[copied:], d.buf[:d.n-copied])
	}
	d.buf, d.head = buf, 0
}
