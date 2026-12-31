// Copyright 2026 Google Inc. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package s2

import (
	"hash/fnv"
	"math"
	"slices"
	"testing"

	"github.com/golang/geo/r3"
)

func TestValueLexiconDuplicateValues(t *testing.T) {
	lex := NewValueLexicon[int64]()
	tests := []struct {
		val  int64
		want uint32
	}{
		{5, 0},
		{0, 1},
		{0, 1},
		{-3, 2},
		{5, 0},
		{0, 1},
		{math.MaxInt64, 3},
		{math.MinInt64, 4},
		{math.MaxInt64, 3},
		{math.MinInt64, 4},
	}
	for _, tc := range tests {
		if got := lex.Add(tc.val); got != tc.want {
			t.Errorf("Add(%d) = %d, want %d", tc.val, got, tc.want)
		}
	}
	if got := lex.Size(); got != 5 {
		t.Errorf("Size() = %d, want 5", got)
	}
	wantValues := []int64{5, 0, -3, math.MaxInt64, math.MinInt64}
	for id, want := range wantValues {
		if got := lex.Value(uint32(id)); got != want {
			t.Errorf("Value(%d) = %d, want %d", id, got, want)
		}
	}
}

func TestValueLexiconStringsAndZeroValue(t *testing.T) {
	// Zero value must be directly usable without calling NewValueLexicon.
	var lex ValueLexicon[string]
	if lex.Size() != 0 {
		t.Errorf("zero-value Size() = %d, want 0", lex.Size())
	}
	// Clear on zero value should be a safe no-op.
	lex.Clear()

	if got := lex.Add("cat"); got != 0 {
		t.Errorf("Add(\"cat\") = %d, want 0", got)
	}
	if got := lex.Add("cat"); got != 0 {
		t.Errorf("Add(\"cat\") duplicate = %d, want 0", got)
	}
	if got := lex.Add("dog"); got != 1 {
		t.Errorf("Add(\"dog\") = %d, want 1", got)
	}
	if got := lex.Add(""); got != 2 {
		t.Errorf("Add(\"\") = %d, want 2", got)
	}
	if got := lex.Add("cat"); got != 0 {
		t.Errorf("Add(\"cat\") non-consecutive = %d, want 0", got)
	}
	if got := lex.Size(); got != 3 {
		t.Errorf("Size() = %d, want 3", got)
	}
	if got := lex.Value(0); got != "cat" {
		t.Errorf("Value(0) = %q, want %q", got, "cat")
	}
	if got := lex.Value(1); got != "dog" {
		t.Errorf("Value(1) = %q, want %q", got, "dog")
	}
	if got := lex.Value(2); got != "" {
		t.Errorf("Value(2) = %q, want %q", got, "")
	}
}

func TestValueLexiconClear(t *testing.T) {
	lex := NewValueLexicon[int64]()
	if got := lex.Add(1); got != 0 {
		t.Errorf("Add(1) = %d, want 0", got)
	}
	if got := lex.Add(2); got != 1 {
		t.Errorf("Add(2) = %d, want 1", got)
	}
	if got := lex.Add(1); got != 0 {
		t.Errorf("Add(1) = %d, want 0", got)
	}

	lex.Clear()
	if got := lex.Size(); got != 0 {
		t.Errorf("Size() after Clear = %d, want 0", got)
	}
	if got := lex.Add(2); got != 0 {
		t.Errorf("Add(2) after Clear = %d, want 0", got)
	}
	if got := lex.Add(1); got != 1 {
		t.Errorf("Add(1) after Clear = %d, want 1", got)
	}
	if got := lex.Add(2); got != 0 {
		t.Errorf("Add(2) duplicate after Clear = %d, want 0", got)
	}
}

func TestValueLexiconFloatEquality(t *testing.T) {
	negZero := math.Copysign(0, -1)

	// Test float64 -0.0 vs +0.0 directly.
	var fLex ValueLexicon[float64]
	if got := fLex.Add(0.0); got != 0 {
		t.Errorf("Add(+0.0) = %d, want 0", got)
	}
	if got := fLex.Add(negZero); got != 0 {
		t.Errorf("Add(-0.0) = %d, want 0", got)
	}
	if got := fLex.Add(1.5); got != 1 {
		t.Errorf("Add(1.5) = %d, want 1", got)
	}
	// Non-consecutive -0.0 hits the map lookup rather than the last-value fast path.
	if got := fLex.Add(negZero); got != 0 {
		t.Errorf("Add(-0.0) non-consecutive = %d, want 0", got)
	}
	if got := fLex.Size(); got != 2 {
		t.Errorf("Size() = %d, want 2", got)
	}
	if math.Float64bits(fLex.Value(0)) != math.Float64bits(0.0) {
		t.Errorf("Value(0) bits = %x, want +0.0 bits (%x)", math.Float64bits(fLex.Value(0)), math.Float64bits(0.0))
	}

	// Test Point with +0.0 and -0.0 components (mirroring C++ ValueLexicon.FloatEquality).
	var pLex ValueLexicon[Point]
	a := Point{r3.Vector{X: 1, Y: 0.0, Z: 0.0}}
	b := Point{r3.Vector{X: 1, Y: negZero, Z: 0.0}}
	c := Point{r3.Vector{X: 1, Y: 0.0, Z: negZero}}
	if math.Float64bits(a.Y) == math.Float64bits(b.Y) {
		t.Fatalf("expected distinct bit patterns for +0.0 and -0.0")
	}
	if got := pLex.Add(a); got != 0 {
		t.Errorf("Add(a) = %d, want 0", got)
	}
	if got := pLex.Add(b); got != 0 {
		t.Errorf("Add(b) = %d, want 0", got)
	}
	if got := pLex.Add(c); got != 0 {
		t.Errorf("Add(c) = %d, want 0", got)
	}
	if got := pLex.Size(); got != 1 {
		t.Errorf("Size() = %d, want 1", got)
	}
	got := pLex.Value(0)
	if math.Float64bits(got.X) != math.Float64bits(a.X) ||
		math.Float64bits(got.Y) != math.Float64bits(a.Y) ||
		math.Float64bits(got.Z) != math.Float64bits(a.Z) {
		t.Errorf("Value(0) did not preserve original bit representation of a")
	}
}

func TestValueLexiconClone(t *testing.T) {
	// Cloning an empty zero-value lexicon works and is independent.
	var empty ValueLexicon[int64]
	emptyClone := empty.Clone()
	if got := emptyClone.Add(42); got != 0 {
		t.Errorf("emptyClone.Add(42) = %d, want 0", got)
	}
	if empty.Size() != 0 {
		t.Errorf("empty.Size() = %d after mutating clone, want 0", empty.Size())
	}

	orig := NewValueLexicon[int64]()
	if got := orig.Add(5); got != 0 {
		t.Fatalf("orig.Add(5) = %d, want 0", got)
	}
	clone := orig.Clone()

	// Mutate both independently.
	if got := orig.Add(99); got != 1 {
		t.Errorf("orig.Add(99) = %d, want 1", got)
	}
	if got := clone.Add(10); got != 1 {
		t.Errorf("clone.Add(10) = %d, want 1", got)
	}
	if got := clone.Add(5); got != 0 {
		t.Errorf("clone.Add(5) = %d, want 0", got)
	}
	if orig.Size() != 2 || clone.Size() != 2 {
		t.Errorf("sizes = (%d, %d), want (2, 2)", orig.Size(), clone.Size())
	}
	if orig.Value(0) != 5 || orig.Value(1) != 99 {
		t.Errorf("orig values = [%d, %d], want [5, 99]", orig.Value(0), orig.Value(1))
	}
	if clone.Value(0) != 5 || clone.Value(1) != 10 {
		t.Errorf("clone values = [%d, %d], want [5, 10]", clone.Value(0), clone.Value(1))
	}

	orig.Clear()
	if clone.Size() != 2 || clone.Value(0) != 5 || clone.Value(1) != 10 {
		t.Errorf("clone affected by orig.Clear()")
	}
}

func hashPoint(p Point) uint64 {
	// Normalize -0.0 to +0.0 so equal Points always hash identically.
	canon := func(x float64) uint64 {
		if x == 0 {
			return 0
		}
		return math.Float64bits(x)
	}
	var h uint64 = 14695981039346656037
	for _, v := range []uint64{canon(p.X), canon(p.Y), canon(p.Z)} {
		h ^= v
		h *= 1099511628211
	}
	return h
}

func TestCustomValueLexiconPointAndFloatEquality(t *testing.T) {
	negZero := math.Copysign(0, -1)
	lex := NewCustomValueLexicon(hashPoint, func(a, b Point) bool { return a == b })

	a := Point{r3.Vector{X: 1, Y: 0.0, Z: 0.0}}
	b := Point{r3.Vector{X: 1, Y: negZero, Z: 0.0}}
	c := Point{r3.Vector{X: 1, Y: 0.0, Z: negZero}}
	d := Point{r3.Vector{X: 0, Y: 1.0, Z: 0.0}}

	if got := lex.Add(a); got != 0 {
		t.Errorf("Add(a) = %d, want 0", got)
	}
	if got := lex.Add(b); got != 0 {
		t.Errorf("Add(b) = %d, want 0", got)
	}
	if got := lex.Add(d); got != 1 {
		t.Errorf("Add(d) = %d, want 1", got)
	}
	// Non-consecutive equal point with -0.0 exercises bucket lookup.
	if got := lex.Add(c); got != 0 {
		t.Errorf("Add(c) = %d, want 0", got)
	}
	if got := lex.Size(); got != 2 {
		t.Errorf("Size() = %d, want 2", got)
	}
	got := lex.Value(0)
	if math.Float64bits(got.Y) != math.Float64bits(a.Y) || math.Float64bits(got.Z) != math.Float64bits(a.Z) {
		t.Errorf("Value(0) did not preserve original bit representation")
	}
}

func TestCustomValueLexiconSlicesAndNaNSafeFloats(t *testing.T) {
	// Non-comparable type: []int.
	hashInts := func(s []int) uint64 {
		h := fnv.New64a()
		var buf [8]byte
		for _, v := range s {
			u := uint64(v)
			for i := range 8 {
				buf[i] = byte(u >> (8 * i))
			}
			_, _ = h.Write(buf[:])
		}
		return h.Sum64()
	}
	sliceLex := NewCustomValueLexicon(hashInts, slices.Equal[[]int])
	if got := sliceLex.Add([]int{1, 2, 3}); got != 0 {
		t.Errorf("Add([1,2,3]) = %d, want 0", got)
	}
	if got := sliceLex.Add([]int{4, 5}); got != 1 {
		t.Errorf("Add([4,5]) = %d, want 1", got)
	}
	if got := sliceLex.Add([]int{1, 2, 3}); got != 0 {
		t.Errorf("Add([1,2,3]) duplicate = %d, want 0", got)
	}
	if got := sliceLex.Add(nil); got != 2 {
		t.Errorf("Add(nil) = %d, want 2", got)
	}
	if got := sliceLex.Add([]int{}); got != 2 {
		t.Errorf("Add([]) = %d, want 2 (equal to nil under slices.Equal)", got)
	}
	if sliceLex.Size() != 3 {
		t.Errorf("sliceLex.Size() = %d, want 3", sliceLex.Size())
	}

	// NaN-safe float64 lexicon where all NaNs are equivalent and -0.0 == +0.0.
	nanHash := func(x float64) uint64 {
		if math.IsNaN(x) {
			return 0x7ff8000000000001
		}
		if x == 0 {
			return 0
		}
		return math.Float64bits(x)
	}
	nanEqual := func(a, b float64) bool {
		if math.IsNaN(a) && math.IsNaN(b) {
			return true
		}
		return a == b
	}
	nanLex := NewCustomValueLexicon(nanHash, nanEqual)
	if got := nanLex.Add(math.NaN()); got != 0 {
		t.Errorf("Add(NaN) = %d, want 0", got)
	}
	if got := nanLex.Add(1.0); got != 1 {
		t.Errorf("Add(1.0) = %d, want 1", got)
	}
	if got := nanLex.Add(math.NaN()); got != 0 {
		t.Errorf("Add(NaN) non-consecutive = %d, want 0", got)
	}
	if got := nanLex.Add(math.Copysign(0, -1)); got != 2 {
		t.Errorf("Add(-0.0) = %d, want 2", got)
	}
	if got := nanLex.Add(0.0); got != 2 {
		t.Errorf("Add(+0.0) = %d, want 2", got)
	}
	if nanLex.Size() != 3 {
		t.Errorf("nanLex.Size() = %d, want 3", nanLex.Size())
	}
}

func TestCustomValueLexiconHashCollisionsAndClone(t *testing.T) {
	// Constant hash forces every distinct value into a single bucket.
	constHash := func(int) uint64 { return 7 }
	eq := func(a, b int) bool { return a == b }
	lex := NewCustomValueLexicon(constHash, eq)

	const n = 200
	for i := range n {
		if got := lex.Add(i); got != uint32(i) {
			t.Fatalf("Add(%d) = %d, want %d", i, got, i)
		}
	}
	// Re-add in reverse order to ensure bucket scan finds every ID.
	for i := n - 1; i >= 0; i-- {
		if got := lex.Add(i); got != uint32(i) {
			t.Fatalf("Add(%d) duplicate = %d, want %d", i, got, i)
		}
	}
	if lex.Size() != n {
		t.Fatalf("Size() = %d, want %d", lex.Size(), n)
	}

	// Clone must deep-copy colliding bucket slices so mutations remain independent.
	clone := lex.Clone()
	if got := lex.Add(1000); got != n {
		t.Errorf("lex.Add(1000) = %d, want %d", got, n)
	}
	if got := clone.Add(2000); got != n {
		t.Errorf("clone.Add(2000) = %d, want %d", got, n)
	}
	if lex.Value(n) != 1000 {
		t.Errorf("lex.Value(%d) = %d, want 1000", n, lex.Value(n))
	}
	if clone.Value(n) != 2000 {
		t.Errorf("clone.Value(%d) = %d, want 2000", n, clone.Value(n))
	}
	if got := lex.Add(2000); got != n+1 {
		t.Errorf("lex.Add(2000) = %d, want %d (clone leaked into orig bucket)", got, n+1)
	}
	if got := clone.Add(1000); got != n+1 {
		t.Errorf("clone.Add(1000) = %d, want %d (orig leaked into clone bucket)", got, n+1)
	}

	// Clear and reuse.
	lex.Clear()
	if lex.Size() != 0 {
		t.Errorf("Size() after Clear = %d, want 0", lex.Size())
	}
	if got := lex.Add(55); got != 0 {
		t.Errorf("Add(55) after Clear = %d, want 0", got)
	}
	if clone.Size() != n+2 {
		t.Errorf("clone.Size() = %d after orig.Clear(), want %d", clone.Size(), n+2)
	}
}

func TestNewCustomValueLexiconNilPanics(t *testing.T) {
	assertPanics := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", name)
			}
		}()
		fn()
	}
	assertPanicsWith := func(name, want string, fn func()) {
		t.Helper()
		defer func() {
			r := recover()
			if r == nil {
				t.Errorf("%s did not panic", name)
				return
			}
			if got, ok := r.(string); !ok || got != want {
				t.Errorf("%s panicked with %v, want %q", name, r, want)
			}
		}()
		fn()
	}
	assertPanicsWith("nil hash", "s2: NewCustomValueLexicon requires non-nil hash and equal functions", func() {
		NewCustomValueLexicon[int](nil, func(a, b int) bool { return a == b })
	})
	assertPanicsWith("nil equal", "s2: NewCustomValueLexicon requires non-nil hash and equal functions", func() {
		NewCustomValueLexicon[int](func(int) uint64 { return 0 }, nil)
	})
	var zeroCustom CustomValueLexicon[int]
	assertPanicsWith("zero-value CustomValueLexicon.Add", "s2: CustomValueLexicon not initialized via NewCustomValueLexicon", func() {
		zeroCustom.Add(1)
	})
	if zeroCustom.buckets != nil {
		t.Errorf("zero-value CustomValueLexicon.Add mutated buckets before panicking")
	}
	assertPanicsWith("zero-value CustomValueLexicon.Clone", "s2: CustomValueLexicon not initialized via NewCustomValueLexicon", func() {
		zeroCustom.Clone()
	})
	assertPanics("ValueLexicon.Value out of bounds on empty", func() {
		var lex ValueLexicon[int]
		_ = lex.Value(0)
	})
	assertPanics("ValueLexicon.Value out of bounds", func() {
		lex := NewValueLexicon[int]()
		lex.Add(10)
		_ = lex.Value(1)
	})
	assertPanics("CustomValueLexicon.Value out of bounds on empty", func() {
		lex := NewCustomValueLexicon(func(x int) uint64 { return uint64(x) }, func(a, b int) bool { return a == b })
		_ = lex.Value(0)
	})
	assertPanics("CustomValueLexicon.Value out of bounds", func() {
		lex := NewCustomValueLexicon(func(x int) uint64 { return uint64(x) }, func(a, b int) bool { return a == b })
		lex.Add(10)
		_ = lex.Value(1)
	})
}

func BenchmarkValueLexiconAddInt64(b *testing.B) {
	const n = 10000
	for b.Loop() {
		lex := NewValueLexicon[int64]()
		for i := range int64(n) {
			lex.Add(i)
		}
	}
}

func BenchmarkValueLexiconAddPointPairs(b *testing.B) {
	const n = 10000
	for b.Loop() {
		lex := NewValueLexicon[Point]()
		for i := range n {
			p := Point{r3.Vector{X: float64(i), Y: 0, Z: 0}}
			lex.Add(p)
			lex.Add(p)
		}
	}
}
