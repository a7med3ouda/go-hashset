package sets_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"

	sets "github.com/a7med3ouda/go-hashset"
)

func ExampleNew() {
	s := sets.New("red", "blue", "red")
	fmt.Println(s.Len())
	fmt.Println(s.Contains("blue"))
	// Output:
	// 2
	// true
}

func ExampleCollect() {
	s := sets.Collect(slices.Values([]int{1, 2, 2, 3}))
	fmt.Println(sets.Sorted(s))
	// Output: [1 2 3]
}

func ExampleSet_Add() {
	s := sets.New(1, 2)
	added := s.Add(2, 3, 3, 4)
	fmt.Println(added, sets.Sorted(s))
	// Output: 2 [1 2 3 4]
}

func ExampleSet_Union() {
	a := sets.New(1, 2, 3)
	b := sets.New(3, 4)
	fmt.Println(sets.Sorted(a.Union(b)))
	// Output: [1 2 3 4]
}

func ExampleSet_Intersect() {
	a := sets.New(1, 2, 3)
	b := sets.New(2, 3, 4)
	fmt.Println(sets.Sorted(a.Intersect(b)))
	// Output: [2 3]
}

func ExampleSet_Overlaps() {
	required := sets.New("admin", "owner")
	fmt.Println(sets.New("viewer", "owner").Overlaps(required))
	fmt.Println(sets.New("viewer").Overlaps(required))
	// Output:
	// true
	// false
}

func ExampleSet_Difference() {
	a := sets.New(1, 2, 3)
	b := sets.New(2, 4)
	fmt.Println(sets.Sorted(a.Difference(b)))
	// Output: [1 3]
}

func ExampleSet_SymmetricDifference() {
	a := sets.New(1, 2, 3)
	b := sets.New(3, 4)
	fmt.Println(sets.Sorted(a.SymmetricDifference(b)))
	// Output: [1 2 4]
}

func ExampleSet_Retain() {
	s := sets.New(1, 2, 3, 4)
	removed := s.Retain(sets.New(2, 4, 6))
	fmt.Println(removed, sets.Sorted(s))
	// Output: 2 [2 4]
}

func ExampleSet_ContainsAny() {
	granted := sets.New("read", "write")
	fmt.Println(granted.ContainsAny("admin", "write"))
	fmt.Println(granted.ContainsAll("read", "write"))
	fmt.Println(granted.ContainsAll("read", "admin"))
	// Output:
	// true
	// true
	// false
}

func ExampleSet_Toggle() {
	s := sets.New(1, 2, 3)
	added, removed := s.Toggle(sets.New(3, 4))
	fmt.Println(added, removed, sets.Sorted(s))
	// Output: 1 1 [1 2 4]
}

func ExampleSet_Find() {
	s := sets.New(1, 2, 3, 4)
	v, ok := s.Find(func(n int) bool { return n > 3 })
	fmt.Println(v, ok)
	// Output: 4 true
}

func ExampleSet_RetainFunc() {
	s := sets.New(1, 2, 3, 4)
	removed := s.RetainFunc(func(n int) bool { return n%2 == 0 })
	fmt.Println(removed, sets.Sorted(s))
	// Output: 2 [2 4]
}

func ExampleSortedFunc() {
	type person struct{ age int }
	s := sets.New(person{32}, person{21}, person{27})
	got := sets.SortedFunc(s, func(a, b person) int {
		return cmp.Compare(a.age, b.age)
	})
	fmt.Println(got)
	// Output: [{21} {27} {32}]
}

func ExampleSet_MarshalJSON() {
	data, err := json.Marshal(sets.New(10, 2, 1))
	fmt.Println(string(data), err)
	// Output: [1,10,2] <nil>
}

func ExampleSet_String() {
	fmt.Println(sets.New(10, 2, 1))
	// Output: {1, 10, 2}
}
