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

import "iter"

// Cells returns an iterator over all (CellID, *ShapeIndexCell) pairs in the
// index in ascending CellID order. It builds the index if needed and uses a
// fresh local iterator, so concurrent calls are safe once the index is built.
// If s is nil or empty, the returned sequence yields nothing.
func (s *ShapeIndex) Cells() iter.Seq2[CellID, *ShapeIndexCell] {
	return func(yield func(CellID, *ShapeIndexCell) bool) {
		if s == nil {
			return
		}
		for it := s.Iterator(); !it.Done(); it.Next() {
			if !yield(it.CellID(), it.IndexCell()) {
				return
			}
		}
	}
}

// Shapes returns an iterator over all non-nil (shapeID, Shape) pairs in the
// index in ascending shapeID order, skipping gaps left by removed shapes.
// If s is nil or empty, the returned sequence yields nothing.
func (s *ShapeIndex) Shapes() iter.Seq2[int32, Shape] {
	return func(yield func(int32, Shape) bool) {
		if s == nil {
			return
		}
		for id := int32(0); id < s.nextID; id++ {
			shape := s.shapes[id]
			if shape == nil {
				continue
			}
			if !yield(id, shape) {
				return
			}
		}
	}
}

// Edges returns an iterator over all (ShapeEdgeID, Edge) pairs across all
// non-nil shapes in the index in ascending (shapeID, edgeID) order, skipping
// gaps left by removed shapes. If s is nil or empty, the returned sequence
// yields nothing.
func (s *ShapeIndex) Edges() iter.Seq2[ShapeEdgeID, Edge] {
	return func(yield func(ShapeEdgeID, Edge) bool) {
		if s == nil {
			return
		}
		for id := int32(0); id < s.nextID; id++ {
			shape := s.shapes[id]
			if shape == nil {
				continue
			}
			numEdges := shape.NumEdges()
			for e := range numEdges {
				if !yield(ShapeEdgeID{ShapeID: id, EdgeID: int32(e)}, shape.Edge(e)) {
					return
				}
			}
		}
	}
}

// All returns an iterator over all remaining (CellID, *ShapeIndexCell) pairs
// from the iterator's current position to the end, advancing s on each step.
// If s is nil, unpositioned, or already done, the returned sequence yields
// nothing. If iteration stops early, s remains positioned at the last yielded
// cell.
func (s *ShapeIndexIterator) All() iter.Seq2[CellID, *ShapeIndexCell] {
	return func(yield func(CellID, *ShapeIndexCell) bool) {
		if s == nil || s.index == nil {
			return
		}
		for !s.Done() && s.cell != nil {
			if !yield(s.CellID(), s.IndexCell()) {
				return
			}
			s.Next()
		}
	}
}

// All returns an iterator over all remaining (ShapeEdgeID, Edge) pairs from
// the iterator's current position to the end, advancing e on each step.
// If e is nil or already done, the returned sequence yields nothing.
// If iteration stops early, e remains positioned at the last yielded edge.
func (e *EdgeIterator) All() iter.Seq2[ShapeEdgeID, Edge] {
	return func(yield func(ShapeEdgeID, Edge) bool) {
		if e == nil || e.index == nil {
			return
		}
		for !e.Done() {
			if !yield(e.ShapeEdgeID(), e.Edge()) {
				return
			}
			e.Next()
		}
	}
}

// CellIndexRange represents a half-open range of leaf CellIDs [StartID, LimitID)
// in a built CellIndex.
type CellIndexRange struct {
	StartID CellID
	LimitID CellID
	IsEmpty bool
}

// Ranges returns an iterator over all non-overlapping leaf cell ranges in the
// built CellIndex in ascending StartID order. If c is nil or has not been
// built, the returned sequence yields nothing.
func (c *CellIndex) Ranges() iter.Seq[CellIndexRange] {
	return func(yield func(CellIndexRange) bool) {
		if c == nil || len(c.rangeNodes) < 2 {
			return
		}
		for i := 0; i < len(c.rangeNodes)-1; i++ {
			r := CellIndexRange{
				StartID: c.rangeNodes[i].startID,
				LimitID: c.rangeNodes[i+1].startID,
				IsEmpty: c.rangeNodes[i].contents == cellIndexDoneContents,
			}
			if !yield(r) {
				return
			}
		}
	}
}

// NonEmptyRanges returns an iterator over all non-empty leaf cell ranges in the
// built CellIndex in ascending StartID order. If c is nil or has not been
// built, the returned sequence yields nothing.
func (c *CellIndex) NonEmptyRanges() iter.Seq[CellIndexRange] {
	return func(yield func(CellIndexRange) bool) {
		if c == nil || len(c.rangeNodes) < 2 {
			return
		}
		for i := 0; i < len(c.rangeNodes)-1; i++ {
			if c.rangeNodes[i].contents == cellIndexDoneContents {
				continue
			}
			r := CellIndexRange{
				StartID: c.rangeNodes[i].startID,
				LimitID: c.rangeNodes[i+1].startID,
				IsEmpty: false,
			}
			if !yield(r) {
				return
			}
		}
	}
}

// Cells returns an iterator over all (CellID, label) pairs stored in the
// CellIndex in unspecified order. If c is nil or empty, the returned sequence
// yields nothing.
func (c *CellIndex) Cells() iter.Seq2[CellID, int32] {
	return func(yield func(CellID, int32) bool) {
		if c == nil {
			return
		}
		for _, node := range c.cellTree {
			if !yield(node.cellID, node.label) {
				return
			}
		}
	}
}

// RangeContents returns an iterator over all (CellID, label) pairs covering
// the leaf cell range containing startID (for example, a CellIndexRange.StartID
// returned by Ranges or NonEmptyRanges). startID must be a valid leaf CellID
// (matching CellIndexRangeIterator.Seek). It uses local iterators and does not
// mutate shared state. If c is nil, unbuilt, or startID is not a valid leaf
// CellID, the returned sequence yields nothing.
func (c *CellIndex) RangeContents(startID CellID) iter.Seq2[CellID, int32] {
	return func(yield func(CellID, int32) bool) {
		if c == nil || len(c.rangeNodes) < 2 || !startID.IsValid() || !startID.IsLeaf() {
			return
		}
		r := NewCellIndexRangeIterator(c)
		r.Seek(startID)
		if r.Done() || r.IsEmpty() {
			return
		}
		contents := NewCellIndexContentsIterator(c)
		for contents.StartUnion(r); !contents.Done(); contents.Next() {
			if !yield(contents.CellID(), contents.Label()) {
				return
			}
		}
	}
}

// IntersectingCells returns an iterator over every indexed (CellID, label) pair
// that intersects cu. Each indexed entry is yielded at most once, even if it
// spans multiple ranges or overlaps multiple cells of cu. If cu is not already
// valid and sorted, a normalized copy is used without modifying cu. If c is
// nil, unbuilt, or cu is empty, the returned sequence yields nothing.
func (c *CellIndex) IntersectingCells(cu CellUnion) iter.Seq2[CellID, int32] {
	return func(yield func(CellID, int32) bool) {
		if c == nil || len(c.rangeNodes) < 2 || len(cu) == 0 {
			return
		}
		target := cu
		if !target.IsValid() {
			cleaned := make(CellUnion, 0, len(cu))
			for _, id := range cu {
				if id.IsValid() {
					cleaned = append(cleaned, id)
				}
			}
			if len(cleaned) == 0 {
				return
			}
			cleaned.Normalize()
			target = cleaned
		}

		r := NewCellIndexNonEmptyRangeIterator(c)
		r.Begin()
		contents := NewCellIndexContentsIterator(c)
		for _, id := range target {
			if r.Done() {
				return
			}
			rmin := id.RangeMin()
			rmax := id.RangeMax()
			if r.StartID() > rmax {
				continue
			}
			if r.LimitID() <= rmin {
				r.Seek(rmin)
			}
			for !r.Done() && r.StartID() <= rmax {
				for contents.StartUnion(r); !contents.Done(); contents.Next() {
					if !yield(contents.CellID(), contents.Label()) {
						return
					}
				}
				r.Next()
			}
		}
	}
}

// AllChildren returns an iterator over all descendants of ci at the given level
// (ci.Level() <= level <= MaxLevel) in Hilbert-curve order. If ci is invalid,
// level < ci.Level(), or level > MaxLevel, the returned sequence yields nothing.
func (ci CellID) AllChildren(level int) iter.Seq[CellID] {
	return func(yield func(CellID) bool) {
		if !ci.IsValid() || level < ci.Level() || level > MaxLevel {
			return
		}
		end := ci.ChildEndAtLevel(level)
		for child := ci.ChildBeginAtLevel(level); child != end; child = child.Next() {
			if !yield(child) {
				return
			}
		}
	}
}
