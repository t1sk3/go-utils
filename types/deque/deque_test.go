package deque

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestZeroValue(t *testing.T) {
	var d Deque[int]
	if !d.IsEmpty() || d.Len() != 0 {
		t.Fatalf("zero value is not empty: %v", &d)
	}
	for name, got := range map[string]bool{
		"PopFront": d.PopFront().IsEmpty(),
		"PopBack":  d.PopBack().IsEmpty(),
		"Front":    d.Front().IsEmpty(),
		"Back":     d.Back().IsEmpty(),
	} {
		if !got {
			t.Errorf("%s on an empty Deque returned a value", name)
		}
	}
	d.PushFront(1)
	if got := d.Back().MustGet(); got != 1 {
		t.Errorf("Back after PushFront on the zero value = %d, want 1", got)
	}
}

func TestPushFrontOrder(t *testing.T) {
	d := Of(3)
	d.PushFront(2, 1)
	if got := slices.Collect(d.All()); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("got %v, want [1 2 3]", got)
	}
}

func TestQueueAndStack(t *testing.T) {
	queue := Of(1, 2, 3)
	if got := queue.PopFront().MustGet(); got != 1 {
		t.Errorf("PopFront = %d, want 1", got)
	}
	stack := Of(1, 2, 3)
	if got := stack.PopBack().MustGet(); got != 3 {
		t.Errorf("PopBack = %d, want 3", got)
	}
}

// TestAgainstSlice runs random operations against a slice with the same contents,
// which exercises growth while the values wrap around the end of the buffer.
func TestAgainstSlice(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	var d Deque[int]
	var model []int
	for i := range 20_000 {
		switch rng.IntN(6) {
		case 0, 1:
			d.PushBack(i)
			model = append(model, i)
		case 2:
			d.PushFront(i)
			model = slices.Insert(model, 0, i)
		case 3:
			got, ok := d.PopFront().Value()
			if ok != (len(model) > 0) {
				t.Fatalf("PopFront ok = %v with %d values", ok, len(model))
			}
			if ok {
				if got != model[0] {
					t.Fatalf("PopFront = %d, want %d", got, model[0])
				}
				model = model[1:]
			}
		case 4:
			got, ok := d.PopBack().Value()
			if ok != (len(model) > 0) {
				t.Fatalf("PopBack ok = %v with %d values", ok, len(model))
			}
			if ok {
				if got != model[len(model)-1] {
					t.Fatalf("PopBack = %d, want %d", got, model[len(model)-1])
				}
				model = model[:len(model)-1]
			}
		case 5:
			d.PushBack(i, i+1, i+2)
			model = append(model, i, i+1, i+2)
		}
		if d.Len() != len(model) {
			t.Fatalf("Len = %d, want %d", d.Len(), len(model))
		}
	}
	if got := slices.Collect(d.All()); !slices.Equal(got, model) {
		t.Errorf("All differs from the model")
	}
	backward := slices.Collect(d.Backward())
	slices.Reverse(backward)
	if !slices.Equal(backward, model) {
		t.Errorf("Backward differs from the model")
	}
	for i, want := range model {
		if got := d.At(i); got != want {
			t.Fatalf("At(%d) = %d, want %d", i, got, want)
		}
	}
}

func TestAtOutOfRange(t *testing.T) {
	d := Of(1)
	for _, i := range []int{-1, 1} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("At(%d) did not panic", i)
				}
			}()
			d.At(i)
		}()
	}
}

func TestPopClearsSlot(t *testing.T) {
	v := 1
	d := Of(&v, &v)
	d.PopFront()
	d.PopBack()
	for i, p := range d.buf {
		if p != nil {
			t.Errorf("slot %d still refers to a removed value", i)
		}
	}
}

func TestClear(t *testing.T) {
	d := Of(1, 2, 3)
	capacity := len(d.buf)
	d.Clear()
	if !d.IsEmpty() || len(d.buf) != capacity {
		t.Errorf("after Clear: len %d, capacity %d, want 0, %d", d.Len(), len(d.buf), capacity)
	}
	d.PushBack(4)
	if got := d.Front().MustGet(); got != 4 {
		t.Errorf("Front after Clear = %d, want 4", got)
	}
}

func TestCloneIsIndependent(t *testing.T) {
	d := Of(1, 2)
	d.PopFront() // Leave the head away from the start of the buffer.
	d.PushBack(3)
	c := d.Clone()
	c.PushBack(4)
	d.PopBack()
	if got := fmt.Sprint(d, c); got != "Deque[2] Deque[2 3 4]" {
		t.Errorf("got %s", got)
	}
}

func TestIteratorsStopEarly(t *testing.T) {
	d := Of(1, 2, 3)
	for name, seq := range map[string]func(func(int) bool){"All": d.All(), "Backward": d.Backward()} {
		calls := 0
		for range seq {
			calls++
			break
		}
		if calls != 1 {
			t.Errorf("%s made %d calls after break", name, calls)
		}
	}
}

func TestCollect(t *testing.T) {
	d := Collect(slices.Values([]string{"a", "b"}))
	if got := d.String(); got != "Deque[a b]" {
		t.Errorf("got %s", got)
	}
}

func BenchmarkQueue(b *testing.B) {
	var d Deque[int]
	d.PushBack(make([]int, 1024)...)
	for b.Loop() {
		d.PushBack(1)
		d.PopFront()
	}
}

func TestBufferShrinksAfterBurst(t *testing.T) {
	for name, pop := range map[string]func(*Deque[int]){
		"PopFront": func(d *Deque[int]) { d.PopFront() },
		"PopBack":  func(d *Deque[int]) { d.PopBack() },
	} {
		t.Run(name, func(t *testing.T) {
			var d Deque[int]
			for i := range 10_000 {
				d.PushBack(i)
			}
			peak := len(d.buf)
			for d.Len() > 3 {
				pop(&d)
			}
			if len(d.buf) != minCapacity {
				t.Errorf("buffer holds %d slots for %d values, down from %d", len(d.buf), d.Len(), peak)
			}
			want := []int{0, 1, 2}
			if name == "PopFront" {
				want = []int{9997, 9998, 9999}
			}
			if got := slices.Collect(d.All()); !slices.Equal(got, want) {
				t.Errorf("values after shrinking = %v, want %v", got, want)
			}
		})
	}
}

// Pushing and popping around a resize boundary must not resize on every call.
func TestNoResizeThrashing(t *testing.T) {
	var d Deque[int]
	for i := range 65 {
		d.PushBack(i)
	}
	resizes, last := 0, len(d.buf)
	for range 1000 {
		d.PopBack()
		d.PushBack(0)
		if len(d.buf) != last {
			resizes, last = resizes+1, len(d.buf)
		}
	}
	if resizes != 0 {
		t.Errorf("%d resizes while the length moved between 64 and 65", resizes)
	}
}

func TestSet(t *testing.T) {
	d := Of(1, 2, 3)
	d.PopFront()
	d.PushBack(4) // 2 3 4, not starting at the buffer's first slot
	d.Set(0, 20)
	d.Set(2, 40)
	if got := slices.Collect(d.All()); !slices.Equal(got, []int{20, 3, 40}) {
		t.Errorf("after Set: %v", got)
	}
	for _, i := range []int{-1, 3} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Set(%d) did not panic", i)
				}
			}()
			d.Set(i, 0)
		}()
	}
}

func TestRotate(t *testing.T) {
	// Each layout puts the same values 0..n-1 in the Deque with the buffer in a
	// different state: starting at slot 0, wrapped around the end, and completely full.
	layouts := map[string]func(n int) *Deque[int]{
		"plain": func(n int) *Deque[int] {
			d := &Deque[int]{}
			for i := range n {
				d.PushBack(i)
			}
			return d
		},
		"wrapped": func(n int) *Deque[int] {
			d := &Deque[int]{}
			for i := n - 1; i >= 0; i-- {
				d.PushFront(i)
			}
			return d
		},
		// Built directly, so the buffer is full and wrapped whatever the growth policy.
		"full": func(n int) *Deque[int] {
			d := &Deque[int]{buf: make([]int, n), n: n, head: n / 2}
			for i := range n {
				d.buf[(n/2+i)%n] = i
			}
			if n > 0 && d.n != len(d.buf) {
				panic("not full")
			}
			return d
		},
	}
	for name, build := range layouts {
		for _, n := range []int{0, 1, 2, 5, 8, 9} {
			for by := -2*n - 1; by <= 2*n+1; by++ {
				d := build(n)
				d.Rotate(by)
				want := make([]int, n)
				for i := range n {
					want[i] = ((i+by)%n + n) % n
				}
				if got := slices.Collect(d.All()); !slices.Equal(got, want) {
					t.Fatalf("%s: Rotate(%d) of %d values = %v, want %v", name, by, n, got, want)
				}
				// Slots outside the values must not keep copies that pin memory.
				used := map[int]bool{}
				for i := range d.n {
					used[d.index(i)] = true
				}
				for i, v := range d.buf {
					if !used[i] && v != 0 {
						t.Fatalf("%s: Rotate(%d) of %d values left %d in unused slot %d", name, by, n, v, i)
					}
				}
			}
		}
	}
}

func TestJSON(t *testing.T) {
	d := Of(1, 2, 3)
	d.PopFront()
	d.PushBack(4)
	data, err := json.Marshal(d)
	if err != nil || string(data) != "[2,3,4]" {
		t.Fatalf("Marshal = %s, %v", data, err)
	}
	if data, _ := json.Marshal(&Deque[int]{}); string(data) != "[]" {
		t.Errorf("Marshal of an empty Deque = %s", data)
	}
	var back Deque[int]
	back.PushBack(9)
	if err := json.Unmarshal(data, &back); err != nil || !slices.Equal(slices.Collect(back.All()), []int{2, 3, 4}) {
		t.Errorf("Unmarshal = %v, %v", &back, err)
	}
	if err := json.Unmarshal([]byte(`{"a":1}`), &back); err == nil {
		t.Errorf("Unmarshal of an object did not fail")
	}
	// A struct passed by value still encodes its Deque, rather than as {}.
	type job struct{ Queue Deque[int] }
	var j job
	j.Queue.PushBack(1, 2)
	if data, err := json.Marshal(j); err != nil || string(data) != `{"Queue":[1,2]}` {
		t.Errorf("Marshal of a struct by value = %s, %v", data, err)
	}
	var wrapped struct{ Queue Deque[string] }
	if err := json.Unmarshal([]byte(`{"Queue":["x","y"]}`), &wrapped); err != nil || wrapped.Queue.Back().OrElse("") != "y" {
		t.Errorf("Unmarshal into a struct field = %v, %v", &wrapped.Queue, err)
	}
}
