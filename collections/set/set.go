// Package set provides Set, an unordered collection of distinct comparable values.
//
// The zero value is an empty Set ready to use:
//
//	var seen set.Set[string]
//	seen.Add("a", "b")
//
// Values are compared the way map keys are. A NaN is not equal to itself, so each one
// added is a separate value that Has does not find and Remove cannot remove; RemoveIf
// and Clear can. If T is an interface type, a value holding something unhashable, such
// as a slice, makes the method panic.
//
// Besides Add, Has and Remove, a Set has the set operations Union, Intersection,
// Difference and SymmetricDifference, the tests IsSubsetOf, IsSupersetOf, IsDisjoint and
// Equal, and iterates with All. Add, Remove, RemoveIf and RetainAll return how many
// values they changed. A Set encodes to JSON as an array in a stable order.
//
// A Set is a value type that, like a map, refers to shared storage: assigning a Set or
// passing it to a function gives a second handle to the same elements, and Add, Remove
// or Clear through either handle is seen by both. Use Clone for an independent copy.
// The exception is the zero value, which has no storage until its first Add: copies of
// an empty zero-value Set do not share, and each allocates its own storage when added
// to. Of and Collect always allocate, so even an empty Set from them shares.
// UnmarshalJSON gives its Set new storage, so earlier copies keep the old contents.
// This is why Add, Remove and the other changing methods have pointer receivers, while
// the queries take a Set by value.
//
// Has, Add and Remove take constant expected time per value; Union, Intersection,
// Difference, Equal and the subset tests take time linear in the sizes involved. A Set
// is not safe for concurrent use without external locking; like a map, it can be read
// from several goroutines at once while nobody changes it.
package set

import (
	"bytes"
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"
)

// Set is an unordered collection of distinct values. See the package documentation.
type Set[T comparable] struct {
	m map[T]struct{}
}

// Of returns a Set holding the given values.
func Of[T comparable](values ...T) Set[T] {
	s := Set[T]{m: make(map[T]struct{}, len(values))}
	for _, v := range values {
		s.m[v] = struct{}{}
	}
	return s
}

// Collect returns a Set holding the values of seq, such as maps.Keys(m) or
// slices.Values(s).
func Collect[T comparable](seq iter.Seq[T]) Set[T] {
	s := Set[T]{m: make(map[T]struct{})}
	for v := range seq {
		s.m[v] = struct{}{}
	}
	return s
}

// Add adds the given values to s and returns how many were not already present.
func (s *Set[T]) Add(values ...T) int {
	if s.m == nil {
		s.m = make(map[T]struct{}, len(values))
	}
	before := len(s.m)
	for _, v := range values {
		s.m[v] = struct{}{}
	}
	return len(s.m) - before
}

// Remove removes the given values from s and returns how many were present. Values
// that are not in s are ignored.
func (s *Set[T]) Remove(values ...T) int {
	before := len(s.m)
	for _, v := range values {
		delete(s.m, v)
	}
	return before - len(s.m)
}

// RemoveIf removes the values that satisfy predicate and returns how many it removed.
func (s *Set[T]) RemoveIf(predicate func(T) bool) int {
	before := len(s.m)
	// delete cannot remove a value that is not equal to itself, such as NaN. Those are
	// counted, and if any should go, the map is rebuilt without them.
	var keptUnequal []T
	removeUnequal := false
	for v := range s.m {
		switch match := predicate(v); {
		case v == v:
			if match {
				delete(s.m, v)
			}
		case match:
			removeUnequal = true
		default:
			keptUnequal = append(keptUnequal, v)
		}
	}
	if removeUnequal {
		rebuilt := make(map[T]struct{}, len(s.m))
		for v := range s.m {
			if v == v {
				rebuilt[v] = struct{}{}
			}
		}
		for _, v := range keptUnequal {
			rebuilt[v] = struct{}{}
		}
		s.m = rebuilt
	}
	return before - len(s.m)
}

// RetainAll removes the values that are not in other and returns how many it removed.
func (s *Set[T]) RetainAll(other Set[T]) int {
	return s.RemoveIf(func(v T) bool {
		_, ok := other.m[v]
		return !ok
	})
}

// Clear removes every value from s.
func (s *Set[T]) Clear() {
	clear(s.m)
}

// Has reports whether v is in s.
func (s Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

// Len returns the number of values in s.
func (s Set[T]) Len() int {
	return len(s.m)
}

// IsEmpty reports whether s has no values.
func (s Set[T]) IsEmpty() bool {
	return len(s.m) == 0
}

// All returns an iterator over the values of s, in no particular order.
func (s Set[T]) All() iter.Seq[T] {
	return maps.Keys(s.m)
}

// Clone returns a copy of s that does not share storage with it.
func (s Set[T]) Clone() Set[T] {
	return Set[T]{m: maps.Clone(s.m)}
}

// Union returns a new Set of the values that are in s, other, or both.
func (s Set[T]) Union(other Set[T]) Set[T] {
	out := Set[T]{m: make(map[T]struct{}, max(len(s.m), len(other.m)))}
	maps.Copy(out.m, s.m)
	maps.Copy(out.m, other.m)
	return out
}

// Intersection returns a new Set of the values that are in both s and other.
func (s Set[T]) Intersection(other Set[T]) Set[T] {
	small, large := s.m, other.m
	if len(small) > len(large) {
		small, large = large, small
	}
	out := Set[T]{m: make(map[T]struct{})}
	for v := range small {
		if _, ok := large[v]; ok {
			out.m[v] = struct{}{}
		}
	}
	return out
}

// Difference returns a new Set of the values that are in s but not in other.
func (s Set[T]) Difference(other Set[T]) Set[T] {
	out := Set[T]{m: make(map[T]struct{})}
	for v := range s.m {
		if _, ok := other.m[v]; !ok {
			out.m[v] = struct{}{}
		}
	}
	return out
}

// SymmetricDifference returns a new Set of the values that are in exactly one of s
// and other.
func (s Set[T]) SymmetricDifference(other Set[T]) Set[T] {
	out := s.Difference(other)
	for v := range other.m {
		if _, ok := s.m[v]; !ok {
			out.m[v] = struct{}{}
		}
	}
	return out
}

// IsSubsetOf reports whether every value of s is also in other.
func (s Set[T]) IsSubsetOf(other Set[T]) bool {
	if len(s.m) > len(other.m) {
		return false
	}
	for v := range s.m {
		if _, ok := other.m[v]; !ok {
			return false
		}
	}
	return true
}

// IsSupersetOf reports whether every value of other is also in s.
func (s Set[T]) IsSupersetOf(other Set[T]) bool {
	return other.IsSubsetOf(s)
}

// IsDisjoint reports whether s and other have no values in common.
func (s Set[T]) IsDisjoint(other Set[T]) bool {
	small, large := s.m, other.m
	if len(small) > len(large) {
		small, large = large, small
	}
	for v := range small {
		if _, ok := large[v]; ok {
			return false
		}
	}
	return true
}

// Equal reports whether s and other hold exactly the same values.
func (s Set[T]) Equal(other Set[T]) bool {
	return len(s.m) == len(other.m) && s.IsSubsetOf(other)
}

// String formats the values in sorted order of their %v representation, so output
// is stable across runs, for example "Set[a b c]".
func (s Set[T]) String() string {
	parts := make([]string, 0, len(s.m))
	for v := range s.m {
		parts = append(parts, fmt.Sprint(v))
	}
	slices.Sort(parts)
	return "Set[" + strings.Join(parts, " ") + "]"
}

// MarshalJSON encodes s as a JSON array. The elements are sorted by their encoded
// form, so the same Set always produces the same bytes, which keeps golden files,
// caches and diffs stable. That order is not numeric: 10 sorts before 9.
func (s Set[T]) MarshalJSON() ([]byte, error) {
	encoded := make([][]byte, 0, len(s.m))
	size := 2
	for v := range s.m {
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		encoded = append(encoded, b)
		size += len(b) + 1
	}
	slices.SortFunc(encoded, bytes.Compare)
	out := make([]byte, 0, size)
	out = append(out, '[')
	for i, b := range encoded {
		if i > 0 {
			out = append(out, ',')
		}
		out = append(out, b...)
	}
	return append(out, ']'), nil
}

// UnmarshalJSON decodes a JSON array into s, replacing its contents. Duplicate
// values in the array are collapsed.
func (s *Set[T]) UnmarshalJSON(data []byte) error {
	var values []T
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	*s = Of(values...)
	return nil
}
