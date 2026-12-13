package sets_test

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"testing"

	sets "github.com/a7med3ouda/go-hashset"
)

func sorted[T cmp.Ordered](s sets.Set[T]) []T { return slices.Sorted(s.All()) }

func check(t *testing.T, name string, got sets.Set[int], want ...int) {
	t.Helper()
	if got == nil {
		t.Errorf("%s: got nil set, want %v", name, want)
		return
	}
	slices.Sort(want)
	if g := sorted(got); !slices.Equal(g, want) {
		t.Errorf("%s: got %v, want %v", name, g, want)
	}
}

func panics(f func()) (p bool) {
	defer func() { p = recover() != nil }()
	f()
	return false
}

func TestNewAndCollect(t *testing.T) {
	check(t, "New", sets.New(3, 1, 3, 2), 1, 2, 3)
	check(t, "New()", sets.New[int]())
	check(t, "Collect", sets.Collect(slices.Values([]int{5, 5, 6})), 5, 6)
	check(t, "Collect(empty)", sets.Collect(slices.Values([]int(nil))))
}

func TestNilSet(t *testing.T) {
	var s sets.Set[int]
	if s.Len() != 0 || len(s) != 0 || s.Contains(1) {
		t.Error("nil set should be empty")
	}
	if s.Clone() != nil {
		t.Error("Clone of nil should be nil")
	}
	if !s.Equal(sets.New[int]()) {
		t.Error("nil and empty should be equal")
	}
	if s.Overlaps(sets.New(1)) {
		t.Error("nil set should not overlap")
	}
	if !s.SubsetOf(sets.New(1)) || !s.SubsetOf(s) {
		t.Error("nil set is a subset of everything")
	}
	if s.Union() == nil || s.Intersect() == nil || s.Difference() == nil {
		t.Error("algebra results must be non-nil")
	}
	if _, ok := s.Pop(); ok {
		t.Error("Pop on nil set should report false")
	}
	if !s.EveryFunc(func(int) bool { return false }) {
		t.Error("EveryFunc on empty set should be true")
	}
	if s.ContainsFunc(func(int) bool { return true }) {
		t.Error("ContainsFunc on empty set should be false")
	}
	for range s.All() {
		t.Error("nil set should yield nothing")
	}
	if !panics(func() { s.Add(1) }) {
		t.Error("Add on nil set should panic like a nil map")
	}
}

func TestNilWritesThatAreSafe(t *testing.T) {
	var s sets.Set[int]
	if s.Delete(1) != 0 || s.DeleteFunc(func(int) bool { return true }) != 0 ||
		s.Subtract(sets.New(1)) != 0 || s.Retain(sets.New(1)) != 0 ||
		s.Merge() != 0 || s.Add() != 0 {
		t.Error("deleting from or no-op writing to a nil set should be a no-op")
	}
	if !panics(func() { s.Merge(sets.New(1)) }) {
		t.Error("Merge of a non-empty set into nil should panic")
	}
}

func TestMutatorsReportCounts(t *testing.T) {
	s := sets.New(1, 2)
	if n := s.Add(2, 3, 3, 4); n != 2 {
		t.Errorf("Add = %d, want 2", n)
	}
	if n := s.Delete(1, 9); n != 1 {
		t.Errorf("Delete = %d, want 1", n)
	}
	if n := s.DeleteFunc(func(v int) bool { return v%2 == 0 }); n != 2 {
		t.Errorf("DeleteFunc = %d, want 2", n)
	}
	check(t, "after deletes", s, 3)
	if n := s.AddSeq(slices.Values([]int{3, 5, 5})); n != 1 {
		t.Errorf("AddSeq = %d, want 1", n)
	}
	check(t, "after AddSeq", s, 3, 5)
}

func TestPop(t *testing.T) {
	s := sets.New(1, 2, 3)
	var got []int
	for {
		v, ok := s.Pop()
		if !ok {
			break
		}
		got = append(got, v)
	}
	slices.Sort(got)
	if !slices.Equal(got, []int{1, 2, 3}) || len(s) != 0 {
		t.Errorf("popped %v, remaining %d", got, len(s))
	}
	if v, ok := s.Pop(); ok || v != 0 {
		t.Errorf("Pop on empty = %v, %v", v, ok)
	}
}

func TestRelations(t *testing.T) {
	empty := sets.New[int]()
	a, b := sets.New(1, 2), sets.New(1, 2, 3)

	cases := []struct {
		name string
		got  bool
		want bool
	}{
		{"a⊆b", a.SubsetOf(b), true},
		{"b⊆a", b.SubsetOf(a), false},
		{"a⊆a", a.SubsetOf(a), true},
		{"a⊂a", a.ProperSubsetOf(a), false},
		{"a⊂b", a.ProperSubsetOf(b), true},
		{"b⊂a", b.ProperSubsetOf(a), false},
		{"b⊇a", b.SupersetOf(a), true},
		{"a⊇b", a.SupersetOf(b), false},
		{"b⊃b", b.ProperSupersetOf(b), false},
		{"b⊃a", b.ProperSupersetOf(a), true},
		{"∅⊆a", empty.SubsetOf(a), true},
		{"∅⊂a", empty.ProperSubsetOf(a), true},
		{"∅⊂∅", empty.ProperSubsetOf(empty), false},
		{"a∩b≠∅", a.Overlaps(b), true},
		{"b∩a≠∅", b.Overlaps(a), true},
		{"a∩{9}≠∅", a.Overlaps(sets.New(9)), false},
		{"∅∩∅≠∅", empty.Overlaps(empty), false},
		{"a==a'", a.Equal(sets.New(2, 1)), true},
		{"a==b", a.Equal(b), false},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestAlgebra(t *testing.T) {
	a, b, c := sets.New(1, 2, 3), sets.New(3, 4), sets.New(3, 5)

	check(t, "Union(b,c)", a.Union(b, c), 1, 2, 3, 4, 5)
	check(t, "Union()", a.Union(), 1, 2, 3)
	check(t, "Intersect(b)", a.Intersect(b), 3)
	check(t, "Intersect(b,c)", a.Intersect(b, c), 3)
	check(t, "Intersect()", a.Intersect(), 1, 2, 3)
	check(t, "Intersect({9})", a.Intersect(sets.New(9)))
	check(t, "Difference(b)", a.Difference(b), 1, 2)
	check(t, "Difference(b,c)", a.Difference(b, c), 1, 2)
	check(t, "Difference()", a.Difference(), 1, 2, 3)
	check(t, "SymmetricDifference", a.SymmetricDifference(b), 1, 2, 4)
	check(t, "SymmetricDifference reversed", b.SymmetricDifference(a), 1, 2, 4)
	check(t, "Filter", a.Filter(func(v int) bool { return v != 2 }), 1, 3)

	if n := a.IntersectCount(b); n != 1 {
		t.Errorf("IntersectCount = %d, want 1", n)
	}
	if n := b.IntersectCount(a); n != 1 {
		t.Errorf("IntersectCount reversed = %d, want 1", n)
	}

	// Results must not alias the inputs, and inputs must be unchanged.
	a.Union().Add(99)
	a.Intersect().Add(99)
	a.Clone().Add(99)
	check(t, "a unchanged", a, 1, 2, 3)
	check(t, "b unchanged", b, 3, 4)
	check(t, "c unchanged", c, 3, 5)
}

func TestCloneIndependence(t *testing.T) {
	a := sets.New(1, 2)
	b := a.Clone()
	b.Add(3)
	a.Delete(1)
	check(t, "a", a, 2)
	check(t, "b", b, 1, 2, 3)
}

func TestInPlace(t *testing.T) {
	s := sets.New(1, 2, 3, 4)
	if n := s.Merge(sets.New(4, 5), sets.New(6)); n != 2 {
		t.Errorf("Merge = %d, want 2", n)
	}
	check(t, "after Merge", s, 1, 2, 3, 4, 5, 6)

	if n := s.Subtract(sets.New(1, 2), sets.New(9)); n != 2 {
		t.Errorf("Subtract = %d, want 2", n)
	}
	check(t, "after Subtract", s, 3, 4, 5, 6)

	if n := s.Retain(sets.New(3, 4, 5), sets.New(4, 5, 7)); n != 2 {
		t.Errorf("Retain = %d, want 2", n)
	}
	check(t, "after Retain", s, 4, 5)

	if n := s.Retain(); n != 0 {
		t.Errorf("Retain() = %d, want 0", n)
	}
	if n := s.Merge(s); n != 0 {
		t.Errorf("Merge(self) = %d, want 0", n)
	}
	check(t, "after self-ops", s, 4, 5)
	if n := s.Subtract(s); n != 2 {
		t.Errorf("Subtract(self) = %d, want 2", n)
	}
	check(t, "after Subtract(self)", s)
}

func TestFuncs(t *testing.T) {
	even := func(v int) bool { return v%2 == 0 }
	if !sets.New(2, 4).EveryFunc(even) || sets.New(2, 3).EveryFunc(even) {
		t.Error("EveryFunc wrong")
	}
	if !sets.New(1, 2).ContainsFunc(even) || sets.New(1, 3).ContainsFunc(even) {
		t.Error("ContainsFunc wrong")
	}
}

func TestExtras(t *testing.T) {
	var nilSet sets.Set[int]
	s := sets.New(1, 2, 3, 4)
	even := func(v int) bool { return v%2 == 0 }

	if !nilSet.IsEmpty() || s.IsEmpty() {
		t.Error("IsEmpty wrong")
	}
	if !s.Disjoint(sets.New(9)) || s.Disjoint(sets.New(4, 9)) || !s.Disjoint(nilSet) {
		t.Error("Disjoint wrong")
	}
	if v, ok := s.Peek(); !ok || !s.Contains(v) || len(s) != 4 {
		t.Error("Peek must return a member and not remove it")
	}
	if _, ok := nilSet.Peek(); ok {
		t.Error("Peek on empty should report false")
	}
	if s.CountFunc(even) != 2 {
		t.Error("CountFunc wrong")
	}
	yes, no := s.Partition(even)
	check(t, "yes", yes, 2, 4)
	check(t, "no", no, 1, 3)
	check(t, "s unchanged", s, 1, 2, 3, 4)

	x := s.Clone()
	if n := x.RetainSeq(slices.Values([]int{2, 3, 3, 9})); n != 2 {
		t.Errorf("RetainSeq = %d, want 2", n)
	}
	check(t, "RetainSeq", x, 2, 3)

	check(t, "Map", sets.Map(s, func(v int) int { return v % 2 }), 0, 1)
	if got := sets.Sorted(sets.New("b", "a")); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Sorted = %v", got)
	}
}

func TestJSON(t *testing.T) {
	marshal := func(v any) string {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if got := marshal(sets.New("a")); got != `["a"]` {
		t.Errorf("marshal = %s", got)
	}
	if got := marshal(sets.Set[string](nil)); got != `null` {
		t.Errorf("marshal nil = %s", got)
	}
	if got := marshal(sets.New[string]()); got != `[]` {
		t.Errorf("marshal empty = %s", got)
	}

	var s sets.Set[int]
	if err := json.Unmarshal([]byte(`[3,1,3]`), &s); err != nil {
		t.Fatal(err)
	}
	check(t, "unmarshal", s, 1, 3)

	if err := json.Unmarshal([]byte(`[]`), &s); err != nil || s == nil || len(s) != 0 {
		t.Errorf("unmarshal [] = %v, %v", s, err)
	}
	if err := json.Unmarshal([]byte(`null`), &s); err != nil || s != nil {
		t.Errorf("unmarshal null = %v, %v", s, err)
	}
	if err := json.Unmarshal([]byte(`["x"]`), &s); err == nil {
		t.Error("expected type error")
	}

	type payload struct {
		Perms sets.Set[string] `json:"perms"`
	}
	in := payload{Perms: sets.New("read")}
	var out payload
	if err := json.Unmarshal([]byte(marshal(in)), &out); err != nil {
		t.Fatal(err)
	}
	if !out.Perms.Equal(in.Perms) {
		t.Errorf("round trip = %v", out.Perms)
	}
}

func TestContainsAllAny(t *testing.T) {
	s := sets.New(1, 2, 3)
	var nilSet sets.Set[int]
	cases := []struct {
		name string
		got  bool
		want bool
	}{
		{"All()", s.ContainsAll(), true},
		{"All(1,2)", s.ContainsAll(1, 2), true},
		{"All(1,9)", s.ContainsAll(1, 9), false},
		{"Any()", s.ContainsAny(), false},
		{"Any(9,2)", s.ContainsAny(9, 2), true},
		{"Any(8,9)", s.ContainsAny(8, 9), false},
		{"nil All()", nilSet.ContainsAll(), true},
		{"nil All(1)", nilSet.ContainsAll(1), false},
		{"nil Any(1)", nilSet.ContainsAny(1), false},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestToggle(t *testing.T) {
	s, u := sets.New(1, 2, 3), sets.New(3, 4)
	want := s.SymmetricDifference(u)

	added, removed := s.Toggle(u)
	if added != 1 || removed != 1 {
		t.Errorf("Toggle = %d, %d, want 1, 1", added, removed)
	}
	check(t, "after Toggle", s, 1, 2, 4)
	if !s.Equal(want) {
		t.Errorf("Toggle result %v differs from SymmetricDifference %v", sorted(s), sorted(want))
	}
	check(t, "operand unchanged", u, 3, 4)

	s.Toggle(u) // toggling twice restores the original
	check(t, "after second Toggle", s, 1, 2, 3)

	if a, r := s.Toggle(sets.New[int]()); a != 0 || r != 0 {
		t.Errorf("Toggle(empty) = %d, %d", a, r)
	}
	if a, r := s.Toggle(s); a != 0 || r != 3 {
		t.Errorf("Toggle(self) = %d, %d, want 0, 3", a, r)
	}
	check(t, "after Toggle(self)", s)
}

func TestJSONIsDeterministic(t *testing.T) {
	b, err := json.Marshal(sets.New(10, 2, 1))
	if err != nil || string(b) != `[1,10,2]` { // ordered by encoded form
		t.Fatalf("got %s, %v", b, err)
	}
	big := sets.New[string]()
	for i := range 200 {
		big.Add(fmt.Sprintf("perm-%d", i))
	}
	first, _ := json.Marshal(big)
	for range 50 {
		if again, _ := json.Marshal(big); string(again) != string(first) {
			t.Fatal("output differs between runs")
		}
	}
}

// TestIdentities checks algebraic laws and the equivalence of in-place and
// copying operations on many random sets, with a fixed seed.
func TestIdentities(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	gen := func() sets.Set[int] {
		s := sets.New[int]()
		for range rng.Intn(12) {
			s.Add(rng.Intn(15))
		}
		return s
	}
	eq := func(name string, x, y sets.Set[int]) {
		t.Helper()
		if !x.Equal(y) {
			t.Fatalf("%s: %v != %v", name, sorted(x), sorted(y))
		}
	}
	same := func(name string, x, y any) {
		t.Helper()
		if x != y {
			t.Fatalf("%s: %v != %v", name, x, y)
		}
	}

	for range 500 {
		a, b, c := gen(), gen(), gen()
		n := a.IntersectCount(b)

		// sizes
		same("|a∪b|", len(a.Union(b)), len(a)+len(b)-n)
		same("|a\\b|", len(a.Difference(b)), len(a)-n)
		same("|a△b|", len(a.SymmetricDifference(b)), len(a)+len(b)-2*n)
		same("|a∩b|", len(a.Intersect(b)), n)
		same("overlaps", a.Overlaps(b), n > 0)
		same("disjoint", a.Disjoint(b), n == 0)
		same("subset", a.SubsetOf(b), a.Intersect(b).Equal(a))
		same("subset/diff", a.SubsetOf(b), len(a.Difference(b)) == 0)
		same("proper", a.ProperSubsetOf(b), a.SubsetOf(b) && !a.Equal(b))

		// laws
		eq("∩ commutes", a.Intersect(b), b.Intersect(a))
		eq("△ = (a\\b)∪(b\\a)", a.SymmetricDifference(b), a.Difference(b).Union(b.Difference(a)))
		eq("distributive", a.Intersect(b.Union(c)), a.Intersect(b).Union(a.Intersect(c)))
		eq("De Morgan", a.Difference(b.Union(c)), a.Difference(b).Intersect(a.Difference(c)))

		// variadic forms equal chained forms
		eq("Union(b,c)", a.Union(b, c), a.Union(b).Union(c))
		eq("Intersect(b,c)", a.Intersect(b, c), a.Intersect(b).Intersect(c))
		eq("Difference(b,c)", a.Difference(b, c), a.Difference(b).Difference(c))

		// in-place forms equal copying forms, and counts are right
		x := a.Clone()
		same("Merge count", x.Merge(b), len(a.Union(b))-len(a))
		eq("Merge", x, a.Union(b))
		x = a.Clone()
		same("Subtract count", x.Subtract(b), len(a)-len(a.Difference(b)))
		eq("Subtract", x, a.Difference(b))
		x = a.Clone()
		same("Retain count", x.Retain(b), len(a)-n)
		eq("Retain", x, a.Intersect(b))
		x = a.Clone()
		added, removed := x.Toggle(b)
		same("Toggle added", added, len(b)-n)
		same("Toggle removed", removed, n)
		eq("Toggle", x, a.SymmetricDifference(b))

		// value-list helpers agree with the set relations
		bs := slices.Collect(b.All())
		same("ContainsAll", a.ContainsAll(bs...), b.SubsetOf(a))
		same("ContainsAny", a.ContainsAny(bs...), a.Overlaps(b))

		// Partition and RetainSeq agree with Filter and Retain
		small := func(v int) bool { return v < 7 }
		yes, no := a.Partition(small)
		eq("Partition yes", yes, a.Filter(small))
		eq("Partition yes∪no", yes.Union(no), a)
		same("Partition disjoint", yes.Disjoint(no), true)
		same("CountFunc", a.CountFunc(small), len(yes))
		x = a.Clone()
		same("RetainSeq count", x.RetainSeq(b.All()), len(a)-n)
		eq("RetainSeq", x, a.Intersect(b))
	}
}

func TestMarshalJSONPropagatesElementErrors(t *testing.T) {
	s := sets.New(math.NaN()) // encoding/json rejects NaN
	if _, err := json.Marshal(s); err == nil {
		t.Error("expected an error for an unencodable element")
	}
}

func TestSequenceHelpers(t *testing.T) {
	s := sets.New(1, 2, 3)
	values := slices.Values([]int{2, 3, 4})
	if !s.ContainsAllSeq(slices.Values([]int{1, 2})) {
		t.Error("ContainsAllSeq should find all values")
	}
	if s.ContainsAllSeq(values) {
		t.Error("ContainsAllSeq should fail for a missing value")
	}
	if !s.ContainsAnySeq(values) {
		t.Error("ContainsAnySeq should find an overlapping value")
	}
	if s.ContainsAnySeq(slices.Values([]int{8, 9})) {
		t.Error("ContainsAnySeq should fail without overlap")
	}
	if !s.ContainsAllSeq(slices.Values([]int{})) || s.ContainsAnySeq(slices.Values([]int{})) {
		t.Error("sequence membership identities are wrong for an empty sequence")
	}
	if n := s.DeleteSeq(slices.Values([]int{2, 2, 9, 3})); n != 2 {
		t.Errorf("DeleteSeq = %d, want 2", n)
	}
	check(t, "after DeleteSeq", s, 1)
}

func TestPopNonReflexiveKeys(t *testing.T) {
	s := sets.New(math.NaN(), math.NaN())
	for range 2 {
		v, ok := s.Pop()
		if !ok || !math.IsNaN(v) {
			t.Fatalf("Pop = %v, %v; want a NaN and true", v, ok)
		}
	}
	if len(s) != 0 {
		t.Fatalf("Pop left %d NaN entries", len(s))
	}
}

func TestUnmarshalJSONRejectsIncomparableInterfaceValues(t *testing.T) {
	s := sets.Set[any]{"keep": {}}
	if err := json.Unmarshal([]byte(`[1, {"x": 2}]`), &s); err == nil {
		t.Fatal("expected an error for an incomparable JSON object")
	}
	if len(s) != 1 || !s.Contains("keep") {
		t.Fatalf("failed UnmarshalJSON changed the receiver: %#v", s)
	}
	if err := json.Unmarshal([]byte(`[1, "two", null]`), &s); err != nil {
		t.Fatalf("comparable interface values should decode: %v", err)
	}
	if !s.Contains(1.0) || !s.Contains("two") || !s.Contains(nil) || len(s) != 3 {
		t.Fatalf("unexpected decoded interface set: %#v", s)
	}
}

// benchSet returns a set of 0..n-1, built once outside the timed loops.
func benchSet(n int) sets.Set[int] {
	s := sets.New[int]()
	for i := range n {
		s.Add(i)
	}
	return s
}

func BenchmarkPopDrain(b *testing.B) {
	tmpl := benchSet(1000)
	for b.Loop() {
		s := tmpl.Clone()
		for {
			if _, ok := s.Pop(); !ok {
				break
			}
		}
	}
}

func BenchmarkRangeDeleteDrain(b *testing.B) {
	tmpl := benchSet(1000)
	for b.Loop() {
		s := tmpl.Clone()
		for v := range s {
			delete(s, v)
		}
	}
}

func BenchmarkRetain(b *testing.B) {
	tmpl := benchSet(1000)
	other := sets.New[int]()
	for i := 0; i < 1000; i += 2 {
		other.Add(i)
	}
	for b.Loop() {
		s := tmpl.Clone()
		s.Retain(other)
	}
}

func TestDeleteAndDeleteSeqCannotRemoveNonReflexiveKeys(t *testing.T) {
	nan := math.NaN()
	s := sets.New(1.0, nan)

	if n := s.Delete(nan); n != 0 || len(s) != 2 {
		t.Fatalf("Delete(NaN) = %d, len %d; want 0, 2", n, len(s))
	}
	if n := s.DeleteSeq(slices.Values([]float64{nan, nan})); n != 0 || len(s) != 2 {
		t.Fatalf("DeleteSeq(NaN) = %d, len %d; want 0, 2", n, len(s))
	}
	if n := s.DeleteFunc(math.IsNaN); n != 1 || len(s) != 1 || !s.Contains(1) {
		t.Fatalf("DeleteFunc(NaN) = %d, result %#v; want 1, {1}", n, s)
	}
}

func TestDeleteFuncRecognizesNonReflexiveStructKeys(t *testing.T) {
	type key struct {
		ID    int
		Value float64
	}
	nanKey := key{ID: 1, Value: math.NaN()}
	ordinaryKey := key{ID: 2, Value: 42}
	s := sets.New(nanKey, ordinaryKey)

	if s.Contains(nanKey) {
		t.Fatal("a struct key containing NaN should not be found by key lookup")
	}
	if n := s.DeleteFunc(func(v key) bool { return v.ID == 1 }); n != 1 {
		t.Fatalf("DeleteFunc removed %d keys, want 1", n)
	}
	if len(s) != 1 || !s.Contains(ordinaryKey) {
		t.Fatalf("DeleteFunc result = %#v, want only the ordinary key", s)
	}
}

func TestDeleteFuncRemovesSelectedNonReflexiveKeys(t *testing.T) {
	positiveNaN := math.Float64frombits(0x7ff8000000000001)
	negativeNaN := math.Float64frombits(0xfff8000000000001)
	s := sets.New(positiveNaN, negativeNaN, 1.0)

	if removed := s.DeleteFunc(math.Signbit); removed != 1 {
		t.Fatalf("DeleteFunc removed %d values, want 1", removed)
	}
	if len(s) != 2 {
		t.Fatalf("len after DeleteFunc = %d, want 2", len(s))
	}
	foundPositiveNaN := false
	for v := range s {
		if math.IsNaN(v) {
			if math.Signbit(v) {
				t.Fatal("DeleteFunc retained the negative NaN")
			}
			foundPositiveNaN = true
		}
	}
	if !foundPositiveNaN || !s.Contains(1) {
		t.Fatal("DeleteFunc did not retain the expected values")
	}
}

func TestDeleteFuncNoMatchAndKeptNaN(t *testing.T) {
	s := sets.New(1.0, 2.0, math.NaN())
	if n := s.DeleteFunc(func(float64) bool { return false }); n != 0 || len(s) != 3 {
		t.Fatalf("no-match DeleteFunc = %d, len %d", n, len(s))
	}
	if n := s.DeleteFunc(func(v float64) bool { return v == 1 }); n != 1 || len(s) != 2 {
		t.Fatalf("DeleteFunc = %d, len %d", n, len(s))
	}
	hasNaN := false
	for v := range s {
		hasNaN = hasNaN || math.IsNaN(v)
	}
	if !hasNaN || !s.Contains(2) {
		t.Fatal("DeleteFunc lost a kept value")
	}
}

func TestDeleteFuncCallsPredicateOncePerValue(t *testing.T) {
	s := sets.New(1.0, 2.0, 3.0, math.NaN(), math.NaN())
	calls := 0
	s.DeleteFunc(func(v float64) bool {
		calls++
		return math.IsNaN(v)
	})
	if calls != 5 {
		t.Fatalf("predicate called %d times, want 5", calls)
	}
	if len(s) != 3 {
		t.Fatalf("len = %d, want 3", len(s))
	}
}

func TestAddSeqCanReadFromReceiver(t *testing.T) {
	s := sets.New(1, 2, math.NaN(), math.NaN())
	wantAdded := 2 // each NaN is a distinct Go map key
	if got := s.AddSeq(s.All()); got != wantAdded {
		t.Fatalf("AddSeq(s.All()) = %d, want %d", got, wantAdded)
	}
	if len(s) != 6 {
		t.Fatalf("len after AddSeq(s.All()) = %d, want 6", len(s))
	}
}

func TestMergeSelfWithNonReflexiveKeys(t *testing.T) {
	s := sets.New(1, math.NaN(), math.NaN())
	if got := s.Merge(s); got != 2 {
		t.Fatalf("Merge(self) = %d, want 2 (one added per NaN)", got)
	}
	if len(s) != 5 {
		t.Fatalf("len after Merge(self) = %d, want 5", len(s))
	}
}

func TestToggleSelfWithNonReflexiveKeys(t *testing.T) {
	s := sets.New(1, math.NaN(), math.NaN())
	added, removed := s.Toggle(s)
	if added != 2 || removed != 1 {
		t.Fatalf("Toggle(self) = %d added, %d removed; want 2, 1", added, removed)
	}
	if len(s) != 4 {
		t.Fatalf("len after Toggle(self) = %d, want 4", len(s))
	}
}

func TestMergeToggleWithOtherNaNSet(t *testing.T) {
	other := sets.New(1.0, math.NaN())
	s := sets.New(1.0)
	if n := s.Merge(other); n != 1 || len(s) != 2 {
		t.Fatalf("Merge = %d, len %d", n, len(s))
	}
	added, removed := s.Toggle(other)
	if added != 1 || removed != 1 {
		t.Fatalf("Toggle = %d, %d; want 1, 1", added, removed)
	}
	if len(other) != 2 {
		t.Fatal("operand changed")
	}
}

func TestRetainRemovesNonReflexiveKeysNotInOtherSet(t *testing.T) {
	s := sets.New(1, math.NaN())
	if removed := s.Retain(sets.New(1.0)); removed != 1 {
		t.Fatalf("Retain removed %d values, want 1", removed)
	}
	if len(s) != 1 || !s.Contains(1) {
		t.Fatalf("Retain result = %#v, want {1}", s)
	}
}

func TestMarshalJSONHonorsEscapeHTMLSetting(t *testing.T) {
	s := sets.New("<a>&")
	b, err := json.Marshal(s)
	if err != nil || string(b) != `["\u003ca\u003e\u0026"]` {
		t.Fatalf("Marshal = %s, %v", b, err)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); got != "[\"<a>&\"]\n" {
		t.Fatalf("Encode = %q", got)
	}
}

func TestSortedFunc(t *testing.T) {
	type p struct{ n int }
	s := sets.New(p{3}, p{1}, p{2})
	got := sets.SortedFunc(s, func(a, b p) int { return cmp.Compare(a.n, b.n) })
	if want := []p{{1}, {2}, {3}}; !slices.Equal(got, want) {
		t.Fatalf("SortedFunc = %v, want %v", got, want)
	}
}

func TestPopMixedOrdinaryAndNaN(t *testing.T) {
	for range 50 { // map iteration order is random
		s := sets.New(1.0, math.NaN())
		nans, ones := 0, 0
		for range 2 {
			v, ok := s.Pop()
			if !ok {
				t.Fatal("Pop reported empty too early")
			}
			if math.IsNaN(v) {
				nans++
			} else if v == 1 {
				ones++
			}
		}
		if nans != 1 || ones != 1 || len(s) != 0 {
			t.Fatalf("nans=%d ones=%d left=%d", nans, ones, len(s))
		}
	}
}

func TestNaNKeyRulesAreDocumentedBehavior(t *testing.T) {
	s := sets.New(1.0, math.NaN())
	if s.Equal(s) || s.Equal(s.Clone()) || s.SubsetOf(s) {
		t.Error("a set containing NaN is not equal to or a subset of itself")
	}
	if n := s.Subtract(sets.New(1.0, math.NaN())); n != 1 || len(s) != 1 {
		t.Errorf("Subtract = %d, len %d; want 1, 1 (NaN cannot be found by key)", n, len(s))
	}
	if n := s.Retain(); n != 0 {
		t.Errorf("Retain() = %d, want 0", n)
	}
}
func TestStringFindRetainFunc(t *testing.T) {
	var nilSet sets.Set[int]
	if got := sets.New(10, 2, 1).String(); got != "{1, 10, 2}" {
		t.Errorf("String = %s", got)
	}
	if nilSet.String() != "{}" || fmt.Sprint(sets.New("b", "a")) != "{a, b}" {
		t.Error("String wrong for nil set or via fmt")
	}

	s := sets.New(1, 2, 3, 4)
	if v, ok := s.Find(func(v int) bool { return v > 3 }); !ok || v != 4 {
		t.Errorf("Find = %v, %v", v, ok)
	}
	if v, ok := s.Find(func(int) bool { return false }); ok || v != 0 {
		t.Errorf("Find miss = %v, %v", v, ok)
	}
	if n := s.RetainFunc(func(v int) bool { return v%2 == 0 }); n != 2 {
		t.Errorf("RetainFunc = %d, want 2", n)
	}
	check(t, "after RetainFunc", s, 2, 4)

	f := sets.New(1.0, math.NaN())
	if n := f.RetainFunc(func(v float64) bool { return v == v }); n != 1 || len(f) != 1 {
		t.Errorf("RetainFunc NaN = %d, len %d", n, len(f))
	}
}
