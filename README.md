# go-hashset

A generic, map-backed set for Go, with an API designed to feel at home beside the standard library's `maps`, `slices`, and `iter` packages. Values are considered duplicates according to Go map-key equality; see [Important semantics and limitations](#important-semantics-and-limitations) for the NaN caveat.

- **Generic:** works with any Go type that satisfies `comparable`.
- **Map-backed:** uses Go maps directly, with no wrapper allocation for the set itself.
- **Iterator-friendly:** integrates with Go's `iter.Seq` and the standard `slices` package.
- **Full set operations:** union, intersection, difference, symmetric difference, relations, filtering, partitioning, and in-place variants.
- **Documented edge cases:** nil maps, NaN keys, dynamic interface comparability, JSON, and iteration behavior are described explicitly.

Repository mirrors:

- GitHub: <https://github.com/a7med3ouda/go-hashset>
- Gitea: <https://git.ahmedouda.dev/a7med3ouda/go-hashset>

## Requirements

- Go **1.24 or later**.

## Installation

```bash
go get github.com/a7med3ouda/go-hashset
```

The module path currently uses the GitHub repository as its canonical import path. The Gitea repository can be used as a source mirror; changing the canonical module path to the Gitea host would require changing `go.mod` and ensuring that the Gitea domain serves the appropriate Go module discovery metadata.

## Quick start

```go
package main

import (
    "fmt"
    "slices"

    sets "github.com/a7med3ouda/go-hashset"
)

func main() {
    // Create a set. Duplicate values are ignored.
    permissions := sets.New("read", "write", "read")

    // Add and remove values. Mutators return the number of values changed.
    added := permissions.Add("execute", "write")
    removed := permissions.Delete("write")

    fmt.Println(added, removed) // 1 1
    fmt.Println(permissions.Contains("read")) // true

    // Set iteration order is unspecified. Sort when order matters.
    fmt.Println(slices.Sorted(permissions.All())) // [execute read]

    // Set algebra returns independent sets.
    required := sets.New("read", "execute")
    missing := required.Difference(permissions)
    fmt.Println(slices.Sorted(missing.All())) // []
}
```

## Creating sets

Use `New` for values already available, `Collect` for an iterator, or `make` when you want to populate a set manually. Values equal under Go map-key equality are deduplicated; NaN values are not equal to themselves and can appear more than once.

```go
// From values.
a := sets.New(1, 2, 2, 3)

// From an iterator (Go 1.23+ iterator APIs; this module requires Go 1.24+).
b := sets.Collect(slices.Values([]int{2, 3, 4, 4}))

// With make.
c := make(sets.Set[string])
c.Add("red", "green")

// A map literal also works.
d := sets.Set[string]{"red": {}, "blue": {}}
```

`New` and `Collect` always return non-nil sets, including for empty input.

## Set operations

The package provides both operations that return a new set and in-place operations that modify the receiver.

```go
a := sets.New(1, 2, 3)
b := sets.New(3, 4)

union := a.Union(b)                         // {1, 2, 3, 4}
intersection := a.Intersect(b)              // {3}
difference := a.Difference(b)               // {1, 2}
symmetric := a.SymmetricDifference(b)       // {1, 2, 4}

// In-place counterparts. Each returns a count of values added or removed.
added := a.Merge(b)                         // a becomes {1, 2, 3, 4}; added == 1
removed := a.Subtract(sets.New(2, 4))        // a becomes {1, 3}; removed == 2
a.Retain(sets.New(1, 3, 5))                  // a remains {1, 3}
a.Toggle(sets.New(3, 4))                    // a becomes {1, 4}
```

| Operation            | Returns a new set              | Modifies receiver                      |
| -------------------- | ------------------------------ | -------------------------------------- |
| Union                | `Union(others ...Set[T])`      | `Merge(others ...Set[T])`              |
| Intersection         | `Intersect(others ...Set[T])`  | `Retain(others ...Set[T])`             |
| Difference           | `Difference(others ...Set[T])` | `Subtract(others ...Set[T])`           |
| Symmetric difference | `SymmetricDifference(t)`       | `Toggle(t)`                            |
| Predicate selection  | `Filter(keep)`                 | `RetainFunc(keep)` / `DeleteFunc(del)` |

`IntersectCount` counts shared values without allocating an intersection set.

## Membership and relations

```go
granted := sets.New("read", "write")

fmt.Println(granted.Contains("read"))             // true
fmt.Println(granted.ContainsAll("read", "write")) // true
fmt.Println(granted.ContainsAny("admin", "write")) // true

required := sets.New("read")
fmt.Println(required.SubsetOf(granted))              // true
fmt.Println(granted.SupersetOf(required))            // true
fmt.Println(granted.Overlaps(sets.New("write", "admin"))) // true
fmt.Println(granted.Disjoint(sets.New("admin")))    // true
```

For iterator inputs, use `ContainsAllSeq` and `ContainsAnySeq`.

## Filtering, predicates, and retrieval

```go
numbers := sets.New(1, 2, 3, 4, 5, 6)

// Create a new set containing even values.
even := numbers.Filter(func(n int) bool { return n%2 == 0 })

// Split a set into matching and non-matching values.
small, large := numbers.Partition(func(n int) bool { return n <= 3 })

// Query with predicates.
anyEven := numbers.ContainsFunc(func(n int) bool { return n%2 == 0 })
allPositive := numbers.EveryFunc(func(n int) bool { return n > 0 })
evenCount := numbers.CountFunc(func(n int) bool { return n%2 == 0 })

// Find returns an arbitrary matching value.
firstEven, found := numbers.Find(func(n int) bool { return n%2 == 0 })

// Peek reads an arbitrary value; Pop reads and removes one.
value, hasValue := numbers.Peek()
popped, didPop := numbers.Pop()

_, _, _, _, _, _, _, _, _ = even, small, large, anyEven, allPositive, evenCount, firstEven, found, value
_, _, _ = hasValue, popped, didPop
```

The terms `firstEven` and `value` above do not imply ordering: set iteration is arbitrary. `Find`, `Peek`, and `Pop` return an arbitrary qualifying or contained value.

## Iteration and sorting

`Set` is a map type, so ordinary Go map operations work:

```go
s := sets.New(3, 1, 2)

fmt.Println(len(s)) // 3

for value := range s {
    fmt.Println(value) // order is unspecified
}

clear(s) // remove every value
```

The `All` method exposes an `iter.Seq[T]` for standard-library iterator workflows:

```go
s := sets.New(3, 1, 2)

values := slices.Collect(s.All())
ordered := slices.Sorted(s.All())

// Convenience functions from this package:
orderedAgain := sets.Sorted(s)
custom := sets.SortedFunc(s, func(a, b int) int {
    return cmp.Compare(a, b)
})

_, _, _ = values, ordered, orderedAgain
_ = custom
```

Sorting requires either an ordered element type (`Sorted`) or a comparator (`SortedFunc`). Sorting returns a slice and does not change the set.

## Transforming sets

```go
numbers := sets.New(1, 2, 3)

// Map transforms every value. Colliding results are deduplicated.
squares := sets.Map(numbers, func(n int) int { return n * n })

// Clone creates an independent shallow copy.
copyOfNumbers := numbers.Clone()

_, _ = squares, copyOfNumbers
```

## Nil sets

A nil `Set` behaves like a nil map:

```go
var s sets.Set[int]

fmt.Println(s.Len())       // 0
fmt.Println(s.IsEmpty())   // true
fmt.Println(s.Contains(1)) // false
fmt.Println(s.Equal(sets.New[int]())) // true

s.Delete(1) // safe; no effect
clear(s)    // built-in map operation; safe on nil

// s.Add(1) // panics: inserting into a nil map
```

Read-only operations and deletion are safe on a nil set. An operation that needs to insert into a nil set panics. Initialize it with `New`, `Collect`, or `make` before writing.

Operations that return a new set (`Union`, `Intersect`, `Difference`, `SymmetricDifference`, `Filter`, `Partition`, and `Map`) return non-nil maps even when the result is empty. `Clone` preserves nil: cloning a nil set returns nil.

## Important semantics and limitations

### Unspecified iteration order

A `Set` is backed by a Go map. Iteration order is unspecified and may change between iterations. Do not use `Peek`, `Pop`, or `Find` when you require a particular order. Use `Sorted` or `SortedFunc` when a deterministic ordering is needed and your comparator provides one.

### Go map-key equality and NaN

Membership follows Go's map-key rules, not a custom mathematical equality relation. Floating-point NaN is not equal to itself, so a NaN key cannot be found using `Contains`, `Delete`, or ordinary key-based operations. Adding NaN repeatedly can create multiple map entries.

`Pop` and `DeleteFunc` can remove non-reflexive entries because they inspect iterated values. Some set-algebra identities do not hold for sets containing NaN. For example, a set containing NaN may not be equal to itself. This is a property of Go map-key equality, not a special equality implementation in this package.

### Comparable types and interface values

The type parameter must satisfy Go's `comparable` constraint. Nevertheless, a value can still panic during a map operation if equality reaches an interface value whose dynamic type is not comparable. This can occur with `Set[any]` and with comparable structs or arrays containing interface fields. Ensure values inserted into a set are dynamically comparable.

### Callbacks

Callbacks passed to `Map`, `Filter`, `Partition`, `DeleteFunc`, `RetainFunc`, `ContainsFunc`, `EveryFunc`, `CountFunc`, and `Find` should not modify the set being traversed. Mutating the map during traversal can lead to surprising results and is not supported by this package's callback contracts.

### Concurrency

`Set` is not safe for concurrent read/write access. Synchronize access externally or use a different data structure when concurrent mutation is required.

### String and JSON formatting

`String` is intended for human-readable debugging output. It formats values with `fmt.Sprint` and sorts the resulting strings, but different values can have identical formatted text and custom formatting methods may be nondeterministic. Do not use `String` as a serialization format.

`MarshalJSON` encodes a set as a JSON array. Elements are sorted by their encoded JSON bytes, not by their natural value order. The output is stable when each element has a stable JSON encoding. A nil set encodes as `null`; a non-nil empty set encodes as `[]`. Values unsupported by `encoding/json`, such as NaN floating-point values, cause a marshal error.

`UnmarshalJSON` replaces the receiver. A JSON `null` produces a nil set; an empty JSON array produces a non-nil empty set. If decoding or map-key validation fails, the receiver is left unchanged.

## API reference

### Package functions

| Function                                              | Description                                    |
| ----------------------------------------------------- | ---------------------------------------------- |
| `New[T](vs ...T) Set[T]`                              | Create a set from values.                      |
| `Collect[T](seq iter.Seq[T]) Set[T]`                  | Create a set from an iterator.                 |
| `Map[T, U](s Set[T], f func(T) U) Set[U]`             | Transform values into a new set.               |
| `Sorted[T](s Set[T]) []T`                             | Return ordered values for `cmp.Ordered` types. |
| `SortedFunc[T](s Set[T], compare func(T, T) int) []T` | Return values sorted by a comparator.          |

### Set methods

| Category                 | Methods                                                                                      |
| ------------------------ | -------------------------------------------------------------------------------------------- |
| Size and state           | `Len`, `IsEmpty`                                                                             |
| Add and remove           | `Add`, `AddSeq`, `Delete`, `DeleteSeq`, `DeleteFunc`, `RetainFunc`                           |
| Retrieve                 | `Pop`, `Peek`, `Find`                                                                        |
| Membership               | `Contains`, `ContainsFunc`, `ContainsAll`, `ContainsAny`, `ContainsAllSeq`, `ContainsAnySeq` |
| Predicates and iteration | `EveryFunc`, `CountFunc`, `All`                                                              |
| Copy and comparison      | `Clone`, `Equal`                                                                             |
| Relations                | `SubsetOf`, `ProperSubsetOf`, `SupersetOf`, `ProperSupersetOf`, `Overlaps`, `Disjoint`       |
| Set algebra              | `Union`, `Intersect`, `IntersectCount`, `Difference`, `SymmetricDifference`                  |
| In-place algebra         | `Merge`, `Subtract`, `Retain`, `RetainSeq`, `Toggle`                                         |
| Selection                | `Filter`, `Partition`                                                                        |
| Formatting and encoding  | `String`, `MarshalJSON`, `UnmarshalJSON`                                                     |

See the [Go package documentation](https://pkg.go.dev/github.com/a7med3ouda/go-hashset) for complete signatures and examples.

## Testing

Run the test suite with:

```bash
go test ./...
go vet ./...
go test -race ./...
```

The repository's benchmarks can be run with:

```bash
go test -bench=. -benchmem ./...
```

## License

This project is licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Ahmed Ouda
