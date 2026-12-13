// Package sets provides a generic, map-backed set in the style of Go's
// standard-library maps and slices packages.
//
// A Set is a map type, so Go already provides much of its API:
//
//	len(s)                       number of elements (also s.Len())
//	clear(s)                     remove all elements
//	for v := range s { ... }     iterate in arbitrary order
//	slices.Collect(s.All())      collect the values into a slice
//	slices.Sorted(s.All())       collect and sort ordered values
//	sets.Sorted(s)               the same, as a convenience function
//	sets.SortedFunc(s, compare)  sort values of any comparable type
//	sets.Set[string]{"a": {}}   construct a set literal
//
// Create sets with New, Collect, or make. A nil Set can be read, ranged over,
// queried, and have values deleted from it. Operations that need to insert a
// value panic on a nil Set, just like writes to a nil map. Methods that mutate
// a set report the number of values added or removed; callers may ignore the
// result. Iteration order is unspecified and is not stable between iterations.
//
// Set follows Go map-key equality; it does not define a separate mathematical
// equality relation. In particular, a floating-point NaN is not equal to
// itself. A NaN key therefore cannot be found by key-based lookup or deletion,
// and adding a NaN can create another map entry. Operations involving
// non-reflexive keys may consequently differ from the usual mathematical set
// laws. Pop and DeleteFunc can remove such entries because they inspect values
// yielded by map iteration rather than relying only on key lookup.
//
// A type that satisfies comparable can still panic at run time when its
// equality operation reaches an interface value whose dynamic type is not
// comparable. This can happen with interface types and with comparable
// structs or arrays containing interface fields.
//
// Callbacks invoked while traversing a set must not modify that set. Set is
// not safe for concurrent use. Use a different representation when you need
// insertion order, custom equality semantics for non-reflexive values, or
// concurrent access.
//
// The package requires Go 1.24 or later.
package sets

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// Set is an unordered collection of unique values.
//
// Set is backed directly by a Go map. Its zero value (nil) is readable and
// behaves as an empty set, but must be initialized before adding values.
// Values are unique according to Go's map-key equality rules. In particular,
// non-reflexive values such as NaN have special behavior; see the package
// documentation.
//
// Because Set is a map type, the built-in len, clear, delete, and range
// operations work directly on it.
type Set[T comparable] map[T]struct{}

// New returns a non-nil Set containing vs. Values equal under Go map-key
// equality are stored once. Non-reflexive values such as NaN are not equal to
// themselves and can therefore be stored more than once. With no arguments,
// New returns an empty Set ready for writing.
//
// Example:
//
//	s := sets.New("red", "blue", "red")
//	fmt.Println(s.Len()) // 2
func New[T comparable](vs ...T) Set[T] {
	s := make(Set[T], len(vs))
	s.Add(vs...)
	return s
}

// Collect returns a new, non-nil Set containing the values yielded by seq.
// Values equal under Go map-key equality are stored once; non-reflexive values
// such as NaN can be stored more than once. The sequence is consumed before
// Collect returns.
//
// Example:
//
//	s := sets.Collect(slices.Values([]int{1, 2, 2, 3}))
//	fmt.Println(s.Len()) // 3
func Collect[T comparable](seq iter.Seq[T]) Set[T] {
	s := make(Set[T])
	for v := range seq {
		s[v] = struct{}{}
	}
	return s
}

// Map returns a new Set containing f applied to every value in s. The result
// may contain fewer values than s when f maps different inputs to the same
// output. The returned Set is non-nil, including when s is nil or empty.
//
// The callback must not modify s while it is being traversed.
//
// Example:
//
//	s := sets.New(1, 2, 3, 4)
//	squares := sets.Map(s, func(n int) int { return n * n })
//	fmt.Println(sets.Sorted(squares)) // [1 4 9 16]
func Map[T, U comparable](s Set[T], f func(T) U) Set[U] {
	r := make(Set[U], len(s))
	for v := range s {
		r[f(v)] = struct{}{}
	}
	return r
}

// Sorted returns the values of s in ascending order. T must be an ordered
// type. The result is a slice independent of s; modifying the slice does not
// modify the Set.
//
// Example:
//
//	fmt.Println(sets.Sorted(sets.New(10, 2, 1))) // [1 2 10]
func Sorted[T cmp.Ordered](s Set[T]) []T { return slices.Sorted(s.All()) }

// SortedFunc returns the values of s sorted by compare. compare follows the
// conventions of slices.SortFunc and must define a strict weak ordering.
// Unlike Sorted, SortedFunc works for any comparable T. The returned slice
// is independent of s.
//
// Example:
//
//	type User struct { ID int }
//	s := sets.New(User{3}, User{1}, User{2})
//	got := sets.SortedFunc(s, func(a, b User) int {
//		return cmp.Compare(a.ID, b.ID)
//	})
//	fmt.Println(got) // [{1} {2} {3}]
func SortedFunc[T comparable](s Set[T], compare func(a, b T) int) []T {
	return slices.SortedFunc(s.All(), compare)
}

// Len returns the number of values in s. It is equivalent to the built-in
// len(s) function.
func (s Set[T]) Len() int { return len(s) }

// IsEmpty reports whether s contains no values. A nil Set is empty.
func (s Set[T]) IsEmpty() bool { return len(s) == 0 }

// Add inserts vs into s and returns the number of values that were not
// already present. Repeated values that compare equal as Go map keys are
// counted once. Non-reflexive values such as NaN are not equal to themselves
// and can each create a new map entry.
//
// Add panics if s is nil and at least one value is supplied. Calling Add with
// no values on a nil Set is a no-op.
//
// Example:
//
//	s := sets.New(1, 2)
//	added := s.Add(2, 3, 3, 4)
//	fmt.Println(added, sets.Sorted(s)) // 2 [1 2 3 4]
func (s Set[T]) Add(vs ...T) int {
	n := len(s)
	for _, v := range vs {
		s[v] = struct{}{}
	}
	return len(s) - n
}

// AddSeq inserts the values yielded by seq into s and returns the number of
// values added. Repeated values that compare equal as Go map keys are counted
// once. Non-reflexive values such as NaN are not equal to themselves and can
// each create a new map entry.
//
// AddSeq consumes seq into a temporary Set before modifying s. This makes it
// safe to pass s.All(), including when s contains non-reflexive keys such as
// NaN. The temporary Set requires additional memory proportional to the
// number of distinct values yielded by seq. To avoid that allocation, use Add
// for individual values or range over a distinct source and call Add for each
// value; do not mutate s while ranging over s itself.
//
// AddSeq panics if s is nil and seq yields at least one value. An empty
// sequence is a no-op on a nil Set.
//
// Example:
//
//	s := sets.New(1, 2)
//	added := s.AddSeq(slices.Values([]int{2, 3, 3, 4}))
//	fmt.Println(added, sets.Sorted(s)) // 2 [1 2 3 4]
func (s Set[T]) AddSeq(seq iter.Seq[T]) int {
	// Stage the input: inserting while ranging over s.All() can add new NaN
	// keys that the map iterator may itself visit.
	values := make(Set[T])
	for v := range seq {
		values[v] = struct{}{}
	}
	n := len(s)
	maps.Copy(s, values)
	return len(s) - n
}

// Delete removes vs from s and returns the number of values that were
// present. Repeated values are counted only once. Deleting from a nil Set is
// safe and has no effect.
//
// Delete uses Go's key-based map deletion. It cannot remove non-reflexive
// values such as NaN; use DeleteFunc when those values must be removed.
//
// Example:
//
//	s := sets.New(1, 2, 3)
//	removed := s.Delete(2, 9)
//	fmt.Println(removed, sets.Sorted(s)) // 1 [1 3]
func (s Set[T]) Delete(vs ...T) int {
	n := len(s)
	for _, v := range vs {
		delete(s, v)
	}
	return n - len(s)
}

// DeleteSeq removes the values yielded by seq from s and returns the number
// of values removed. Repeated values in seq are counted only once. Deleting
// from a nil Set is safe and has no effect.
//
// Like Delete, DeleteSeq uses key-based deletion and cannot remove
// non-reflexive values such as NaN. Use DeleteFunc when those values must be
// removed.
//
// Example:
//
//	s := sets.New(1, 2, 3)
//	removed := s.DeleteSeq(slices.Values([]int{2, 2, 9}))
//	fmt.Println(removed, sets.Sorted(s)) // 1 [1 3]
func (s Set[T]) DeleteSeq(seq iter.Seq[T]) int {
	n := len(s)
	for v := range seq {
		delete(s, v)
	}
	return n - len(s)
}

// DeleteFunc removes every value for which del returns true and reports the
// number of values removed. del is called exactly once for each value that
// was in s when iteration began, unless it panics. Unlike Delete and
// DeleteSeq, DeleteFunc can remove non-reflexive keys such as NaN.
//
// Ordinary values are deleted in place without allocating. If a selected
// value is non-reflexive, the map is rebuilt to remove it. The callback must
// not modify s while it is being traversed.
//
// Example:
//
//	s := sets.New(1, 2, 3, 4)
//	removed := s.DeleteFunc(func(n int) bool { return n%2 == 0 })
//	fmt.Println(removed, sets.Sorted(s)) // 2 [1 3]
func (s Set[T]) DeleteFunc(del func(T) bool) int {
	n := len(s)
	var keptNaN []T // non-reflexive values that stay
	selected := false
	for v := range s {
		//lint:ignore SA4000 v != v detects NaN-like keys on purpose
		if v != v { // cannot be deleted by key
			if del(v) {
				selected = true
			} else {
				keptNaN = append(keptNaN, v)
			}
		} else if del(v) {
			delete(s, v)
		}
	}
	if selected {
		rest := make([]T, 0, len(s))
		for v := range s {
			//lint:ignore SA4000 v == v filters out NaN-like keys on purpose
			if v == v {
				rest = append(rest, v)
			}
		}
		clear(s)
		for _, v := range rest {
			s[v] = struct{}{}
		}
		for _, v := range keptNaN {
			s[v] = struct{}{}
		}
	}
	return n - len(s)
}

// RetainFunc removes every value for which keep returns false and reports the
// number of values removed. It is the in-place counterpart of Filter.
// keep is called exactly once for each value that was in s when iteration
// began, unless it panics. The callback must not modify s while it is being
// traversed. RetainFunc can remove non-reflexive values such as NaN.
//
// Example:
//
//	s := sets.New(1, 2, 3, 4)
//	removed := s.RetainFunc(func(n int) bool { return n%2 == 0 })
//	fmt.Println(removed, sets.Sorted(s)) // 2 [2 4]
func (s Set[T]) RetainFunc(keep func(T) bool) int {
	return s.DeleteFunc(func(v T) bool { return !keep(v) })
}

// Pop removes and returns an arbitrary value from s. The second result is
// false when s is empty; in that case the returned value is the zero value of
// T. Pop can remove non-reflexive keys such as NaN.
//
// Removing an ordinary key is done in place. Removing a non-reflexive key
// requires rebuilding the map. Repeatedly calling Pop to drain a large Set
// can be slower than ranging over the Set and deleting each value directly.
//
// Example:
//
//	s := sets.New("red", "blue")
//	v, ok := s.Pop()
//	if ok {
//		fmt.Println(v, s.Len()) // one arbitrary color, then 1
//	}
func (s Set[T]) Pop() (v T, ok bool) {
	for v = range s {
		if _, found := s[v]; found {
			delete(s, v)
		} else {
			// A key that is not equal to itself (for example, NaN) cannot be
			// deleted by key. Rebuild the map while omitting one such entry.
			remaining := make(Set[T], len(s)-1)
			removed := false
			for candidate := range s {
				if _, found := s[candidate]; !found && !removed {
					v = candidate
					removed = true
					continue
				}
				remaining[candidate] = struct{}{}
			}
			clear(s)
			maps.Copy(s, remaining)
		}
		return v, true
	}
	return v, false
}

// Peek returns an arbitrary value from s without removing it. The second
// result is false when s is empty; in that case the returned value is the
// zero value of T.
//
// Example:
//
//	s := sets.New("red", "blue")
//	v, ok := s.Peek()
//	fmt.Println(ok, s.Contains(v), s.Len()) // true true 2
func (s Set[T]) Peek() (v T, ok bool) {
	for v = range s {
		return v, true
	}
	return v, false
}

// Find returns an arbitrary value for which f returns true. It reports false
// when no value matches; in that case the returned value is the zero value of
// T. The callback is evaluated in arbitrary iteration order and iteration
// stops as soon as a match is found.
//
// The callback must not modify s while it is being traversed.
//
// Example:
//
//	s := sets.New(1, 2, 3, 4)
//	v, ok := s.Find(func(n int) bool { return n > 2 })
//	if ok {
//		fmt.Println(v > 2) // true; the particular matching value is arbitrary
//	}
func (s Set[T]) Find(f func(T) bool) (v T, ok bool) {
	for v = range s {
		if f(v) {
			return v, true
		}
	}
	var zero T
	return zero, false
}

// Contains reports whether v is present in s. Membership uses Go map-key
// equality, so a non-reflexive value such as NaN is not found, even if an
// equivalent-looking NaN key is present.
//
// Example:
//
//	s := sets.New("read", "write")
//	fmt.Println(s.Contains("read"), s.Contains("admin")) // true false
func (s Set[T]) Contains(v T) bool {
	_, ok := s[v]
	return ok
}

// ContainsFunc reports whether at least one value in s satisfies f. It
// returns false for an empty Set. Iteration stops at the first match.
//
// The callback must not modify s while it is being traversed.
//
// Example:
//
//	s := sets.New(1, 3, 5, 8)
//	fmt.Println(s.ContainsFunc(func(n int) bool { return n%2 == 0 })) // true
func (s Set[T]) ContainsFunc(f func(T) bool) bool {
	for v := range s {
		if f(v) {
			return true
		}
	}
	return false
}

// ContainsAll reports whether every value in vs is present in s. It returns
// true when vs is empty. Membership follows Go map-key equality.
//
// Example:
//
//	s := sets.New("read", "write")
//	fmt.Println(s.ContainsAll("read", "write"), s.ContainsAll("read", "admin"))
//	// Output: true false
func (s Set[T]) ContainsAll(vs ...T) bool {
	for _, v := range vs {
		if !s.Contains(v) {
			return false
		}
	}
	return true
}

// ContainsAny reports whether at least one value in vs is present in s. It
// returns false when vs is empty. Membership follows Go map-key equality.
//
// Example:
//
//	s := sets.New("read", "write")
//	fmt.Println(s.ContainsAny("admin", "write")) // true
func (s Set[T]) ContainsAny(vs ...T) bool {
	for _, v := range vs {
		if s.Contains(v) {
			return true
		}
	}
	return false
}

// ContainsAllSeq reports whether every value yielded by seq is present in s.
// It returns true when seq yields no values. The sequence is consumed only
// until the first missing value is found.
//
// Example:
//
//	s := sets.New(1, 2, 3)
//	fmt.Println(s.ContainsAllSeq(slices.Values([]int{1, 2}))) // true
func (s Set[T]) ContainsAllSeq(seq iter.Seq[T]) bool {
	for v := range seq {
		if !s.Contains(v) {
			return false
		}
	}
	return true
}

// ContainsAnySeq reports whether at least one value yielded by seq is present
// in s. It returns false when seq yields no values. The sequence is consumed
// only until the first match is found.
//
// Example:
//
//	s := sets.New(1, 2, 3)
//	fmt.Println(s.ContainsAnySeq(slices.Values([]int{8, 2}))) // true
func (s Set[T]) ContainsAnySeq(seq iter.Seq[T]) bool {
	for v := range seq {
		if s.Contains(v) {
			return true
		}
	}
	return false
}

// EveryFunc reports whether every value in s satisfies f. It returns true for
// an empty Set. Iteration stops at the first value for which f returns false.
//
// The callback must not modify s while it is being traversed.
//
// Example:
//
//	s := sets.New(2, 4, 6)
//	fmt.Println(s.EveryFunc(func(n int) bool { return n%2 == 0 })) // true
func (s Set[T]) EveryFunc(f func(T) bool) bool {
	for v := range s {
		if !f(v) {
			return false
		}
	}
	return true
}

// CountFunc returns the number of values in s for which f returns true. The
// callback is called once for each value in s.
//
// The callback must not modify s while it is being traversed.
//
// Example:
//
//	s := sets.New(1, 2, 3, 4)
//	fmt.Println(s.CountFunc(func(n int) bool { return n%2 == 0 })) // 2
func (s Set[T]) CountFunc(f func(T) bool) int {
	n := 0
	for v := range s {
		if f(v) {
			n++
		}
	}
	return n
}

// All returns an iterator over the values in s. Values are yielded in
// unspecified order. The iterator observes the underlying map; callers should
// not modify s while iterating except for the usual Go map iteration
// operations that are explicitly permitted, such as deleting the current
// entry.
//
// Example:
//
//	s := sets.New("a", "b")
//	for v := range s.All() {
//		fmt.Println(v) // order is unspecified
//	}
func (s Set[T]) All() iter.Seq[T] {
	return maps.Keys(s)
}

// Clone returns a shallow copy of s. The returned map has independent
// membership: adding or deleting values in either Set does not affect the
// other. If s is nil, Clone returns nil.
//
// Example:
//
//	a := sets.New(1, 2)
//	b := a.Clone()
//	b.Add(3)
//	fmt.Println(a.Contains(3), b.Contains(3)) // false true
func (s Set[T]) Clone() Set[T] {
	return maps.Clone(s)
}

// Equal reports whether s and t have the same entries according to Go map
// equality. A nil Set and an empty Set are equal. As with Go maps, sets
// containing non-reflexive keys such as NaN may not compare equal to
// themselves or to copies of themselves.
//
// Example:
//
//	fmt.Println(sets.New(1, 2).Equal(sets.New(2, 1))) // true
func (s Set[T]) Equal(t Set[T]) bool {
	return maps.Equal(s, t)
}

// SubsetOf reports whether every value in s is present in t. An empty Set is
// a subset of every Set. Membership follows Go map-key equality, so ordinary
// mathematical subset laws do not necessarily hold for non-reflexive keys
// such as NaN.
//
// Example:
//
//	fmt.Println(sets.New(1, 2).SubsetOf(sets.New(1, 2, 3))) // true
func (s Set[T]) SubsetOf(t Set[T]) bool {
	if len(s) > len(t) {
		return false
	}
	for v := range s {
		if !t.Contains(v) {
			return false
		}
	}
	return true
}

// ProperSubsetOf reports whether s is a subset of t and t contains at least
// one additional value. A Set is not a proper subset of itself. The result
// uses Go map-key equality; see the package documentation for non-reflexive
// keys.
//
// Example:
//
//	fmt.Println(sets.New(1, 2).ProperSubsetOf(sets.New(1, 2, 3))) // true
func (s Set[T]) ProperSubsetOf(t Set[T]) bool {
	return len(s) < len(t) && s.SubsetOf(t)
}

// SupersetOf reports whether s contains every value in t. It is the inverse
// relation of t.SubsetOf(s). Membership follows Go map-key equality.
//
// Example:
//
//	fmt.Println(sets.New(1, 2, 3).SupersetOf(sets.New(1, 2))) // true
func (s Set[T]) SupersetOf(t Set[T]) bool {
	return t.SubsetOf(s)
}

// ProperSupersetOf reports whether s is a superset of t and contains at least
// one additional value. A Set is not a proper superset of itself.
//
// Example:
//
//	fmt.Println(sets.New(1, 2, 3).ProperSupersetOf(sets.New(1, 2))) // true
func (s Set[T]) ProperSupersetOf(t Set[T]) bool {
	return t.ProperSubsetOf(s)
}

// Overlaps reports whether s and t have at least one value in common. It
// iterates over the smaller Set and performs membership lookups in the
// larger one. Membership follows Go map-key equality.
//
// Example:
//
//	fmt.Println(sets.New(1, 2).Overlaps(sets.New(2, 3))) // true
func (s Set[T]) Overlaps(t Set[T]) bool {
	if len(s) > len(t) {
		s, t = t, s
	}
	for v := range s {
		if t.Contains(v) {
			return true
		}
	}
	return false
}

// Disjoint reports whether s and t have no values in common. It is equivalent
// to !s.Overlaps(t), and returns true if either Set is empty.
//
// Example:
//
//	fmt.Println(sets.New(1, 2).Disjoint(sets.New(3, 4))) // true
func (s Set[T]) Disjoint(t Set[T]) bool { return !s.Overlaps(t) }

// Union returns a new Set containing every value in s and in each Set in
// others. The inputs are not modified. With no arguments, Union returns a
// copy of s. The result is non-nil, even when all inputs are nil or empty.
//
// Membership and duplicate handling follow Go map-key equality; see the
// package documentation for non-reflexive keys such as NaN.
//
// Example:
//
//	a := sets.New(1, 2, 3)
//	b := sets.New(3, 4)
//	fmt.Println(sets.Sorted(a.Union(b))) // [1 2 3 4]
func (s Set[T]) Union(others ...Set[T]) Set[T] {
	n := len(s)
	for _, o := range others {
		n += len(o)
	}
	r := make(Set[T], n)
	maps.Copy(r, s)
	for _, o := range others {
		maps.Copy(r, o)
	}
	return r
}

// Intersect returns a new Set containing values from s that are present in
// every Set in others. The inputs are not modified. With no arguments,
// Intersect returns a copy of s. The result is non-nil.
//
// Membership follows Go map-key equality. In particular, a non-reflexive
// value such as NaN is not found in another Set by key lookup.
//
// Example:
//
//	a := sets.New(1, 2, 3)
//	b := sets.New(2, 3, 4)
//	fmt.Println(sets.Sorted(a.Intersect(b))) // [2 3]
func (s Set[T]) Intersect(others ...Set[T]) Set[T] {
	r := make(Set[T], len(s))
	for v := range s {
		if inAll(v, others) {
			r[v] = struct{}{}
		}
	}
	return r
}

// IntersectCount returns the number of values in s that are also present in
// t. It does not allocate a result Set and iterates over the smaller input.
//
// For ordinary reflexive keys, if n := s.IntersectCount(t), then:
//
//	|s ∪ t|  = len(s) + len(t) - n
//	|s \\ t|  = len(s) - n
//	|s △ t|  = len(s) + len(t) - 2*n
//
// These identities do not necessarily hold when a Set contains non-reflexive
// keys such as NaN.
//
// Example:
//
//	a, b := sets.New(1, 2, 3), sets.New(2, 3, 4)
//	fmt.Println(a.IntersectCount(b)) // 2
func (s Set[T]) IntersectCount(t Set[T]) int {
	if len(s) > len(t) {
		s, t = t, s
	}
	n := 0
	for v := range s {
		if t.Contains(v) {
			n++
		}
	}
	return n
}

// Difference returns a new Set containing values in s that are absent from
// every Set in others. The inputs are not modified. With no arguments,
// Difference returns a copy of s. The result is non-nil.
//
// Membership follows Go map-key equality. A non-reflexive value such as NaN
// cannot be found in another Set by key lookup.
//
// Example:
//
//	a := sets.New(1, 2, 3)
//	b := sets.New(2, 4)
//	fmt.Println(sets.Sorted(a.Difference(b))) // [1 3]
func (s Set[T]) Difference(others ...Set[T]) Set[T] {
	r := make(Set[T], len(s))
	for v := range s {
		if !inAny(v, others) {
			r[v] = struct{}{}
		}
	}
	return r
}

// SymmetricDifference returns a new Set containing values that are in exactly
// one of s and t. Neither input is modified. The result is non-nil.
//
// Membership follows Go map-key equality; non-reflexive keys such as NaN
// cannot be matched across the inputs by key lookup.
//
// Example:
//
//	a, b := sets.New(1, 2, 3), sets.New(3, 4)
//	fmt.Println(sets.Sorted(a.SymmetricDifference(b))) // [1 2 4]
func (s Set[T]) SymmetricDifference(t Set[T]) Set[T] {
	r := make(Set[T], len(s)+len(t))
	for v := range s {
		if !t.Contains(v) {
			r[v] = struct{}{}
		}
	}
	for v := range t {
		if !s.Contains(v) {
			r[v] = struct{}{}
		}
	}
	return r
}

// Filter returns a new Set containing the values in s for which keep returns
// true. The original Set is not modified. The callback must not modify s while
// it is being traversed. The result is non-nil, even when no values are kept.
//
// Example:
//
//	s := sets.New(1, 2, 3, 4)
//	even := s.Filter(func(n int) bool { return n%2 == 0 })
//	fmt.Println(sets.Sorted(even)) // [2 4]
func (s Set[T]) Filter(keep func(T) bool) Set[T] {
	r := make(Set[T], len(s))
	for v := range s {
		if keep(v) {
			r[v] = struct{}{}
		}
	}
	return r
}

// Partition divides s into two new Sets according to f. Values for which f
// returns true are placed in yes; all other values are placed in no. Both
// results are non-nil, the input is not modified, and f is called exactly once
// per value. The callback must not modify s while it is being traversed.
//
// Example:
//
//	s := sets.New(1, 2, 3, 4)
//	even, odd := s.Partition(func(n int) bool { return n%2 == 0 })
//	fmt.Println(sets.Sorted(even), sets.Sorted(odd)) // [2 4] [1 3]
func (s Set[T]) Partition(f func(T) bool) (yes, no Set[T]) {
	yes, no = make(Set[T]), make(Set[T])
	for v := range s {
		if f(v) {
			yes[v] = struct{}{}
		} else {
			no[v] = struct{}{}
		}
	}
	return yes, no
}

// Merge inserts every value from others into s (an in-place union) and
// returns the number of values added. The input Sets are not modified unless
// one of them aliases s. Merging an ordinary Set into itself is a no-op.
//
// Go map keys that are not equal to themselves, such as NaN, are distinct map
// entries. Merging s into itself therefore adds another entry for each such
// key. Merge panics if s is nil and an insertion is required; merging only
// empty Sets into a nil Set is a no-op.
//
// Example:
//
//	s := sets.New(1, 2)
//	added := s.Merge(sets.New(2, 3), sets.New(4))
//	fmt.Println(added, sets.Sorted(s)) // 2 [1 2 3 4]
func (s Set[T]) Merge(others ...Set[T]) int {
	n := len(s)
	for _, o := range others {
		// Only self-aliasing needs a snapshot: maps.Copy from a map into
		// itself would otherwise insert new NaN keys while ranging over that
		// same map.
		if sameMap(s, o) && hasNonReflexiveKey(o) {
			o = maps.Clone(o)
		}
		maps.Copy(s, o)
	}
	return len(s) - n
}

// Subtract removes every value from s that is found in any Set in others and
// returns the number of values removed. This is an in-place difference. The
// other Sets are not modified. Subtracting s from itself removes its ordinary
// reflexive keys.
//
// Like Delete, Subtract uses key-based deletion and cannot remove
// non-reflexive keys such as NaN. Deleting from a nil Set is safe.
//
// Example:
//
//	s := sets.New(1, 2, 3)
//	removed := s.Subtract(sets.New(2, 4))
//	fmt.Println(removed, sets.Sorted(s)) // 1 [1 3]
func (s Set[T]) Subtract(others ...Set[T]) int {
	n := len(s)
	for _, o := range others {
		for v := range o {
			delete(s, v)
		}
	}
	return n - len(s)
}

// Retain removes from s every value that is not present in all Sets in
// others and returns the number of values removed. This is an in-place
// intersection. With no arguments, Retain leaves s unchanged. The other Sets
// are not modified. Unlike key-based deletion, Retain can remove non-reflexive
// keys such as NaN when at least one comparison Set is supplied.
//
// Example:
//
//	s := sets.New(1, 2, 3, 4)
//	removed := s.Retain(sets.New(2, 3, 4), sets.New(1, 3, 4))
//	fmt.Println(removed, sets.Sorted(s)) // 2 [3 4]
func (s Set[T]) Retain(others ...Set[T]) int {
	if len(others) == 0 {
		return 0
	}
	return s.DeleteFunc(func(v T) bool { return !inAll(v, others) })
}

// RetainSeq removes from s every value that is not yielded by seq and returns
// the number of values removed. This is an in-place intersection with the
// values of seq; duplicate sequence values have no additional effect.
//
// RetainSeq consumes seq into a temporary Set before modifying s, so seq may
// safely be s.All(). The temporary Set requires memory proportional to the
// number of distinct values yielded. Because it uses Retain, it can remove
// non-reflexive keys such as NaN.
//
// Example:
//
//	s := sets.New(1, 2, 3, 4)
//	removed := s.RetainSeq(slices.Values([]int{2, 4, 4, 6}))
//	fmt.Println(removed, sets.Sorted(s)) // 2 [2 4]
func (s Set[T]) RetainSeq(seq iter.Seq[T]) int {
	return s.Retain(Collect(seq))
}

// Toggle flips the membership of every value in t within s (an in-place
// symmetric difference). Values found in s are removed; values not found in s
// are added. Toggle returns the number of values added and removed, in that
// order. The input t is not modified unless it aliases s.
//
// Membership uses Go map-key equality. A non-reflexive key such as NaN cannot
// be found by lookup, so toggling such a key adds another map entry. Toggling
// a Set containing NaN into itself therefore adds another entry for each NaN
// while removing its ordinary reflexive keys.
//
// Example:
//
//	s := sets.New(1, 2, 3)
//	added, removed := s.Toggle(sets.New(3, 4))
//	fmt.Println(added, removed, sets.Sorted(s)) // 1 1 [1 2 4]
func (s Set[T]) Toggle(t Set[T]) (added, removed int) {
	// Snapshot only when t is s itself, so Toggle(s) cannot insert non-reflexive
	// keys into the map it is currently ranging over.
	if sameMap(s, t) && hasNonReflexiveKey(t) {
		t = maps.Clone(t)
	}
	for v := range t {
		if _, ok := s[v]; ok {
			delete(s, v)
			removed++
		} else {
			s[v] = struct{}{}
			added++
		}
	}
	return added, removed
}

// sameMap reports whether a and b are the same underlying map.
func sameMap[T comparable](a, b Set[T]) bool {
	return reflect.ValueOf(a).UnsafePointer() == reflect.ValueOf(b).UnsafePointer()
}

// hasNonReflexiveKey reports whether any key is unequal to itself (for
// example, a floating-point NaN). Such keys cannot be found by map lookup.
func hasNonReflexiveKey[T comparable](s Set[T]) bool {
	for v := range s {
		//lint:ignore SA4000 v != v detects NaN-like keys on purpose
		if v != v {
			return true
		}
	}
	return false
}

func inAll[T comparable](v T, sets []Set[T]) bool {
	for _, o := range sets {
		if !o.Contains(v) {
			return false
		}
	}
	return true
}

func inAny[T comparable](v T, sets []Set[T]) bool {
	for _, o := range sets {
		if o.Contains(v) {
			return true
		}
	}
	return false
}

// MarshalJSON implements json.Marshaler. It encodes s as a JSON array whose
// elements are sorted by their encoded JSON bytes. This ordering is
// deterministic for elements with stable JSON encodings, but it is not
// necessarily their natural order (for example, the JSON encoding of 10 sorts
// before the encoding of 2).
//
// Element values are first encoded without HTML escaping. The outer JSON
// encoder's HTML-escaping setting is then applied to the complete result, so
// json.Marshal escapes HTML-sensitive characters by default and
// Encoder.SetEscapeHTML(false) disables that escaping. A custom
// json.Marshaler may itself produce nondeterministic output.
//
// A nil Set is encoded as null; a non-nil empty Set is encoded as []. Values
// that encoding/json cannot encode (such as NaN floating-point values) cause
// an error.
//
// Example:
//
//	b, err := json.Marshal(sets.New(10, 2, 1))
//	fmt.Println(string(b), err) // [1,10,2] <nil>
func (s Set[T]) MarshalJSON() ([]byte, error) {
	if s == nil {
		return []byte("null"), nil
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // the outer encoder applies its own setting
	ends := make([]int, 0, len(s))
	for v := range s {
		if err := enc.Encode(v); err != nil {
			return nil, err
		}
		buf.Truncate(buf.Len() - 1) // drop the newline Encode appends
		ends = append(ends, buf.Len())
	}
	data := buf.Bytes()
	raws := make([][]byte, len(ends))
	start := 0
	for i, end := range ends {
		raws[i] = data[start:end]
		start = end
	}
	slices.SortFunc(raws, bytes.Compare)

	out := make([]byte, 0, len(data)+len(raws)+1)
	out = append(out, '[')
	for i, b := range raws {
		if i > 0 {
			out = append(out, ',')
		}
		out = append(out, b...)
	}
	return append(out, ']'), nil
}

// UnmarshalJSON implements json.Unmarshaler. It decodes a JSON array and
// replaces the contents of *s with the decoded values. Duplicate values are
// collapsed according to Go map-key equality. JSON null sets *s to nil; an
// empty JSON array sets *s to a non-nil empty Set.
//
// If decoding fails, or if a decoded value has a dynamic type that cannot be
// used as a map key (possible when T is an interface type), UnmarshalJSON
// returns an error and leaves the receiver unchanged.
//
// Example:
//
//	var s sets.Set[int]
//	err := json.Unmarshal([]byte(`[1,2,2]`), &s)
//	fmt.Println(sets.Sorted(s), err) // [1 2] <nil>
func (s *Set[T]) UnmarshalJSON(data []byte) error {
	var vs []T
	if err := json.Unmarshal(data, &vs); err != nil {
		return err
	}
	if vs == nil {
		*s = nil
		return nil
	}

	next := make(Set[T], len(vs))
	for i, v := range vs {
		rv := reflect.ValueOf(v)
		if rv.IsValid() && !rv.Comparable() {
			return fmt.Errorf("sets: JSON element %d has incomparable dynamic value of type %T", i, v)
		}
		next[v] = struct{}{}
	}
	*s = next
	return nil
}

// String returns a human-readable representation of s, with values formatted
// using fmt.Sprint and sorted by their formatted text. For example, the values
// 1, 10, and 2 are rendered as {1, 10, 2}.
//
// String is intended for debugging and display, not serialization. Different
// values may have the same formatted representation, and custom formatting
// methods may produce output that is not deterministic. A nil Set is rendered
// as {}.
//
// Example:
//
//	fmt.Println(sets.New(10, 2, 1)) // {1, 10, 2}
func (s Set[T]) String() string {
	parts := make([]string, 0, len(s))
	for v := range s {
		parts = append(parts, fmt.Sprint(v))
	}
	slices.Sort(parts)
	return "{" + strings.Join(parts, ", ") + "}"
}
