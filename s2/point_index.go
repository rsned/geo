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
	"slices"
	"sort"
)

const (
	// pointIndexMaxBlockSize is the maximum number of entries in a single sorted
	// block before it is split in half.
	pointIndexMaxBlockSize = 128
	pointIndexSplitSize    = pointIndexMaxBlockSize / 2
)

// PointIndexEntry stores an indexed point, its leaf CellID, and its auxiliary data.
type PointIndexEntry[T comparable] struct {
	CellID CellID
	Point  Point
	Data   T
}

type pointBlock[T comparable] struct {
	entries []PointIndexEntry[T]
}

// PointIndex maintains an index of points sorted by leaf CellID. Each point
// stores auxiliary data of type T (such as an integer index or pointer; use
// struct{} when no auxiliary data is needed).
//
// PointIndex supports adding and removing points dynamically, and provides a
// seekable iterator interface for navigating the index. The zero value is an
// empty PointIndex ready for use.
//
// Use PointIndex in conjunction with ClosestPointQuery to find the closest
// indexed points to a target geometry.
type PointIndex[T comparable] struct {
	blocks    []*pointBlock[T]
	numPoints int
}

// NewPointIndex returns an empty PointIndex.
func NewPointIndex[T comparable]() *PointIndex[T] {
	return &PointIndex[T]{}
}

// NumPoints returns the number of points in the index.
func (p *PointIndex[T]) NumPoints() int {
	return p.numPoints
}

// Clear removes all points from the index, invalidating all iterators.
func (p *PointIndex[T]) Clear() {
	p.blocks = nil
	p.numPoints = 0
}

// Add inserts the given point and auxiliary data into the index.
// Duplicate (point, data) pairs are allowed. Invalidates all iterators.
func (p *PointIndex[T]) Add(pt Point, data T) {
	id := cellIDFromPoint(pt)
	entry := PointIndexEntry[T]{CellID: id, Point: pt, Data: data}

	if len(p.blocks) == 0 {
		p.blocks = []*pointBlock[T]{{entries: []PointIndexEntry[T]{entry}}}
		p.numPoints = 1
		return
	}

	// Find the first block whose max CellID >= id, or the last block.
	bi := sort.Search(len(p.blocks), func(i int) bool {
		es := p.blocks[i].entries
		return es[len(es)-1].CellID >= id
	})
	if bi == len(p.blocks) {
		bi = len(p.blocks) - 1
	}

	blk := p.blocks[bi]
	// Insert at upper bound so identical CellIDs keep insertion order.
	ei := sort.Search(len(blk.entries), func(i int) bool {
		return blk.entries[i].CellID > id
	})
	blk.entries = slices.Insert(blk.entries, ei, entry)
	p.numPoints++

	if len(blk.entries) > pointIndexMaxBlockSize {
		rightEntries := make([]PointIndexEntry[T], len(blk.entries)-pointIndexSplitSize)
		copy(rightEntries, blk.entries[pointIndexSplitSize:])
		clear(blk.entries[pointIndexSplitSize:])
		blk.entries = blk.entries[:pointIndexSplitSize]
		right := &pointBlock[T]{entries: rightEntries}
		p.blocks = slices.Insert(p.blocks, bi+1, right)
	}
}

// Remove deletes one occurrence of the given (point, data) pair from the index.
// Both the point and data must match. Returns true if an entry was removed, or
// false if no matching entry was found. Invalidates all iterators.
func (p *PointIndex[T]) Remove(pt Point, data T) bool {
	if len(p.blocks) == 0 {
		return false
	}
	id := cellIDFromPoint(pt)

	// Find the first block whose max CellID >= id.
	bi := sort.Search(len(p.blocks), func(i int) bool {
		es := p.blocks[i].entries
		return es[len(es)-1].CellID >= id
	})
	if bi == len(p.blocks) {
		return false
	}

	// Find the first entry in block bi with CellID >= id.
	ei := sort.Search(len(p.blocks[bi].entries), func(i int) bool {
		return p.blocks[bi].entries[i].CellID >= id
	})

	// Scan across consecutive entries with CellID == id (which may span blocks).
	for bi < len(p.blocks) {
		blk := p.blocks[bi]
		for ; ei < len(blk.entries); ei++ {
			e := blk.entries[ei]
			if e.CellID != id {
				return false
			}
			if e.Point == pt && e.Data == data {
				blk.entries = slices.Delete(blk.entries, ei, ei+1)
				if len(blk.entries) == 0 {
					p.blocks = slices.Delete(p.blocks, bi, bi+1)
				}
				p.numPoints--
				return true
			}
		}
		bi++
		ei = 0
	}
	return false
}

// Iterator returns a new PointIndexIterator positioned at the first entry (if any).
func (p *PointIndex[T]) Iterator() *PointIndexIterator[T] {
	return &PointIndexIterator[T]{index: p}
}

// PointIndexIterator provides low-level seekable iteration over a PointIndex
// in non-decreasing CellID order.
type PointIndexIterator[T comparable] struct {
	index *PointIndex[T]
	bi    int
	ei    int
}

// Init reinitializes the iterator for the given index and positions it at the
// first entry (if any).
func (it *PointIndexIterator[T]) Init(index *PointIndex[T]) {
	it.index = index
	it.bi = 0
	it.ei = 0
}

// Begin positions the iterator at the first entry in the index (if any).
func (it *PointIndexIterator[T]) Begin() {
	it.bi = 0
	it.ei = 0
}

// Finish positions the iterator past the last entry so Done() returns true.
func (it *PointIndexIterator[T]) Finish() {
	it.bi = len(it.index.blocks)
	it.ei = 0
}

// Done reports whether the iterator is positioned past the last entry.
func (it *PointIndexIterator[T]) Done() bool {
	return it.bi >= len(it.index.blocks)
}

// CellID returns the leaf CellID of the current entry. Requires !it.Done().
func (it *PointIndexIterator[T]) CellID() CellID {
	return it.index.blocks[it.bi].entries[it.ei].CellID
}

// Point returns the Point of the current entry. Requires !it.Done().
func (it *PointIndexIterator[T]) Point() Point {
	return it.index.blocks[it.bi].entries[it.ei].Point
}

// Data returns the auxiliary data of the current entry. Requires !it.Done().
func (it *PointIndexIterator[T]) Data() T {
	return it.index.blocks[it.bi].entries[it.ei].Data
}

// Entry returns the current PointIndexEntry. Requires !it.Done().
func (it *PointIndexIterator[T]) Entry() PointIndexEntry[T] {
	return it.index.blocks[it.bi].entries[it.ei]
}

// Next advances the iterator to the next entry. Requires !it.Done().
func (it *PointIndexIterator[T]) Next() {
	it.ei++
	if it.ei >= len(it.index.blocks[it.bi].entries) {
		it.bi++
		it.ei = 0
	}
}

// Prev moves the iterator to the previous entry and reports whether it was not
// already at the beginning.
func (it *PointIndexIterator[T]) Prev() bool {
	if it.bi == 0 && it.ei == 0 {
		return false
	}
	if it.ei > 0 {
		it.ei--
		return true
	}
	it.bi--
	it.ei = len(it.index.blocks[it.bi].entries) - 1
	return true
}

// Seek positions the iterator at the first entry whose CellID >= target, or
// at Finish() if no such entry exists.
func (it *PointIndexIterator[T]) Seek(target CellID) {
	blocks := it.index.blocks
	bi := sort.Search(len(blocks), func(i int) bool {
		es := blocks[i].entries
		return es[len(es)-1].CellID >= target
	})
	if bi == len(blocks) {
		it.bi = len(blocks)
		it.ei = 0
		return
	}
	es := blocks[bi].entries
	ei := sort.Search(len(es), func(i int) bool {
		return es[i].CellID >= target
	})
	it.bi = bi
	it.ei = ei
}

// LocatePoint positions the iterator at the first entry whose leaf CellID
// contains p, returning true if such an entry exists.
func (it *PointIndexIterator[T]) LocatePoint(p Point) bool {
	target := cellIDFromPoint(p)
	it.Seek(target)
	return !it.Done() && it.CellID() == target
}

// LocateCellID positions the iterator relative to target:
//   - Indexed: target is a leaf cell that equals an indexed entry's CellID.
//   - Subdivided: target contains one or more smaller indexed leaf cells;
//     the iterator is positioned at the first such entry.
//   - Disjoint: no indexed entries intersect target.
func (it *PointIndexIterator[T]) LocateCellID(target CellID) CellRelation {
	it.Seek(target.RangeMin())
	if !it.Done() {
		id := it.CellID()
		if id >= target && id.RangeMin() <= target {
			return Indexed
		}
		if id <= target.RangeMax() {
			return Subdivided
		}
	}
	if it.Prev() && it.CellID().RangeMax() >= target {
		return Indexed
	}
	return Disjoint
}
