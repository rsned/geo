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
	"maps"
	"math"
	"slices"
)

// ValueLexicon maps distinct comparable values to sequentially numbered 32-bit
// integer identifiers starting from 0. It automatically eliminates duplicates
// and allows compact references to values via uint32 IDs.
//
// The zero value of ValueLexicon is empty and ready to use.
//
// Note that for floating-point types (or structs containing floats), Go's ==
// treats -0.0 and +0.0 as equal, while NaN values are never equal to themselves
// and will each receive a distinct ID. Use CustomValueLexicon if NaN
// canonicalization or another custom equivalence relation is required.
//
// ValueLexicon is safe for concurrent reads (Size, Value) when no goroutine is
// mutating it (Add, Clear), but concurrent mutations require external
// synchronization.
//
// Example usage:
//
//	var lex s2.ValueLexicon[string]
//	catID := lex.Add("cat")
//	lex.Add("cat")   // returns catID
//	lex.Value(catID) // returns "cat"
type ValueLexicon[T comparable] struct {
	values []T
	idMap  map[T]uint32
}

// NewValueLexicon returns a new empty ValueLexicon.
func NewValueLexicon[T comparable]() *ValueLexicon[T] {
	return &ValueLexicon[T]{
		idMap: make(map[T]uint32),
	}
}

// Clear removes all values from the lexicon while retaining allocated storage.
func (l *ValueLexicon[T]) Clear() {
	clear(l.values)
	l.values = l.values[:0]
	clear(l.idMap)
}

// Add adds v to the lexicon if it is not already present and returns its
// integer ID. IDs are assigned sequentially starting from 0.
func (l *ValueLexicon[T]) Add(v T) uint32 {
	// Fast path for consecutive duplicate insertions.
	if n := len(l.values); n > 0 && l.values[n-1] == v {
		return uint32(n - 1)
	}
	if l.idMap == nil {
		l.idMap = make(map[T]uint32)
	}
	if id, ok := l.idMap[v]; ok {
		return id
	}
	if uint64(len(l.values)) > math.MaxUint32 {
		panic("s2: ValueLexicon exceeded maximum uint32 capacity")
	}
	id := uint32(len(l.values))
	l.values = append(l.values, v)
	l.idMap[v] = id
	return id
}

// Size returns the number of distinct values in the lexicon.
func (l *ValueLexicon[T]) Size() int {
	return len(l.values)
}

// Value returns the value with the given ID.
// It panics if id >= uint32(l.Size()).
func (l *ValueLexicon[T]) Value(id uint32) T {
	return l.values[id]
}

// Clone returns an independent shallow copy of the lexicon.
func (l *ValueLexicon[T]) Clone() *ValueLexicon[T] {
	return &ValueLexicon[T]{
		values: slices.Clone(l.values),
		idMap:  maps.Clone(l.idMap),
	}
}

// CustomValueLexicon maps distinct values of any type T to sequentially
// numbered 32-bit integer identifiers starting from 0, using caller-supplied
// hash and equality functions.
//
// This supports non-comparable types (such as slices) as well as custom
// equivalence relations (such as NaN-canonical float keys or custom Point
// hashing).
//
// Unlike ValueLexicon, the zero value of CustomValueLexicon is not usable;
// instances must be created via NewCustomValueLexicon.
//
// CustomValueLexicon is safe for concurrent reads (Size, Value) when no
// goroutine is mutating it (Add, Clear), but concurrent mutations require
// external synchronization.
type CustomValueLexicon[T any] struct {
	hash    func(T) uint64
	equal   func(T, T) bool
	values  []T
	buckets map[uint64][]uint32
}

// NewCustomValueLexicon returns a new empty CustomValueLexicon using the given
// hash and equality functions. Both hash and equal must be non-nil and
// consistent: if equal(a, b) is true, then hash(a) must equal hash(b).
func NewCustomValueLexicon[T any](hash func(T) uint64, equal func(T, T) bool) *CustomValueLexicon[T] {
	if hash == nil || equal == nil {
		panic("s2: NewCustomValueLexicon requires non-nil hash and equal functions")
	}
	return &CustomValueLexicon[T]{
		hash:    hash,
		equal:   equal,
		buckets: make(map[uint64][]uint32),
	}
}

// Clear removes all values from the lexicon while retaining allocated storage.
func (l *CustomValueLexicon[T]) Clear() {
	clear(l.values)
	l.values = l.values[:0]
	clear(l.buckets)
}

// Add adds v to the lexicon if no equal value is already present and returns
// its integer ID. IDs are assigned sequentially starting from 0.
func (l *CustomValueLexicon[T]) Add(v T) uint32 {
	if l.hash == nil || l.equal == nil {
		panic("s2: CustomValueLexicon not initialized via NewCustomValueLexicon")
	}
	// Fast path for consecutive duplicate insertions.
	if n := len(l.values); n > 0 && l.equal(l.values[n-1], v) {
		return uint32(n - 1)
	}
	if l.buckets == nil {
		l.buckets = make(map[uint64][]uint32)
	}
	h := l.hash(v)
	for _, id := range l.buckets[h] {
		if l.equal(l.values[id], v) {
			return id
		}
	}
	if uint64(len(l.values)) > math.MaxUint32 {
		panic("s2: ValueLexicon exceeded maximum uint32 capacity")
	}
	id := uint32(len(l.values))
	l.values = append(l.values, v)
	l.buckets[h] = append(l.buckets[h], id)
	return id
}

// Size returns the number of distinct values in the lexicon.
func (l *CustomValueLexicon[T]) Size() int {
	return len(l.values)
}

// Value returns the value with the given ID.
// It panics if id >= uint32(l.Size()).
func (l *CustomValueLexicon[T]) Value(id uint32) T {
	return l.values[id]
}

// Clone returns an independent shallow copy of the lexicon.
func (l *CustomValueLexicon[T]) Clone() *CustomValueLexicon[T] {
	if l.hash == nil || l.equal == nil {
		panic("s2: CustomValueLexicon not initialized via NewCustomValueLexicon")
	}
	buckets := make(map[uint64][]uint32, len(l.buckets))
	for h, ids := range l.buckets {
		buckets[h] = slices.Clone(ids)
	}
	return &CustomValueLexicon[T]{
		hash:    l.hash,
		equal:   l.equal,
		values:  slices.Clone(l.values),
		buckets: buckets,
	}
}
