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
	"github.com/golang/geo/s1"
)

// ShapeIndexBufferedRegion provides a way to expand an arbitrary collection of
// geometry by a fixed radius (an operation variously known as "buffering",
// "offsetting", or "Minkowski sum with a disc") in order to compute a CellID
// covering (see RegionCoverer). The resulting covering contains all points
// within the given radius of any point in the original geometry.
//
// This type does not actually buffer the geometry; instead it implements the
// Region interface by computing the distance from candidate CellIDs to the
// original geometry. If this distance is at most the given radius then the
// CellID intersects the buffered geometry. For example, if the original
// geometry consists of a single Point then the buffered geometry is exactly
// equivalent to a Cap with the given radius. (Note that the region is not
// approximated as a polygonal loop.)
//
// Example usage:
//
//	coverer := &s2.RegionCoverer{MaxLevel: s2.MaxLevel, LevelMod: 1, MaxCells: 20}
//	region := s2.NewShapeIndexBufferedRegionFromAngle(index, radius)
//	covering := coverer.Covering(region)
//
// ShapeIndexBufferedRegion is not safe for concurrent use by multiple
// goroutines. To use it concurrently, each goroutine should construct its own
// instance (this is inexpensive).
type ShapeIndexBufferedRegion struct {
	radius s1.ChordAngle

	// In order to handle (radius == 0) correctly, we need to test whether
	// distances are less than or equal to radius. This is done by testing
	// whether distances are less than radius.Successor().
	radiusSuccessor s1.ChordAngle

	// query is mutable and not safe for concurrent use.
	query *EdgeQuery
}

// Enforce Region interface satisfaction.
var _ Region = (*ShapeIndexBufferedRegion)(nil)

// NewShapeIndexBufferedRegion constructs a region representing all points
// within the given radius of any point in the given ShapeIndex.
//
// If radius is negative, the resulting region is empty.
func NewShapeIndexBufferedRegion(index *ShapeIndex, radius s1.ChordAngle) *ShapeIndexBufferedRegion {
	r := &ShapeIndexBufferedRegion{}
	r.Init(index, radius)
	return r
}

// NewShapeIndexBufferedRegionFromAngle is a convenience constructor that
// accepts an s1.Angle for the buffer radius.
//
// If radius is negative, the resulting region is empty.
func NewShapeIndexBufferedRegionFromAngle(index *ShapeIndex, radius s1.Angle) *ShapeIndexBufferedRegion {
	return NewShapeIndexBufferedRegion(index, s1.ChordAngleFromAngle(radius))
}

// Init initializes the region to represent all points within the given radius
// of any point in the given ShapeIndex.
//
// If radius is negative, the resulting region is empty.
func (r *ShapeIndexBufferedRegion) Init(index *ShapeIndex, radius s1.ChordAngle) {
	r.radius = radius
	r.radiusSuccessor = radius.Successor()
	if index == nil {
		r.query = nil
		return
	}
	r.query = NewClosestEdgeQuery(index, NewClosestEdgeQueryOptions().IncludeInteriors(true))
}

// Index returns the underlying ShapeIndex.
func (r *ShapeIndexBufferedRegion) Index() *ShapeIndex {
	if r.query == nil {
		return nil
	}
	return r.query.index
}

// Radius returns the buffer radius as an s1.ChordAngle.
func (r *ShapeIndexBufferedRegion) Radius() s1.ChordAngle {
	return r.radius
}

// isEmpty reports whether the region is trivially empty because it has no
// underlying index or has a negative or NaN buffer radius.
func (r *ShapeIndexBufferedRegion) isEmpty() bool {
	return r.query == nil || r.query.index == nil || !(r.radius >= 0)
}

// CapBound returns a bounding spherical cap for the buffered region.
// This is not guaranteed to be exact.
func (r *ShapeIndexBufferedRegion) CapBound() Cap {
	if r.isEmpty() {
		return EmptyCap()
	}
	origCap := r.query.index.Region().CapBound()
	// Expanding an empty region remains empty since there are no nearby points.
	if origCap.IsEmpty() {
		return origCap
	}
	if r.radius >= s1.StraightChordAngle {
		return FullCap()
	}
	return CapFromCenterChordAngle(origCap.Center(), origCap.radius.Add(r.radius))
}

// RectBound returns a bounding latitude-longitude rectangle for the buffered
// region. The bounds are not guaranteed to be tight.
func (r *ShapeIndexBufferedRegion) RectBound() Rect {
	if r.isEmpty() {
		return EmptyRect()
	}
	origRect := r.query.index.Region().RectBound()
	if origRect.IsEmpty() {
		return origRect
	}
	if r.radius == 0 {
		return origRect
	}
	if r.radius >= s1.StraightChordAngle {
		return FullRect()
	}
	// Expand by taking the union of the original rectangle and a cap of the
	// given radius centered on each of its four vertices.
	bound := origRect
	for k := range 4 {
		bound = bound.Union(CapFromCenterChordAngle(PointFromLatLng(origRect.Vertex(k)), r.radius).RectBound())
	}
	return bound
}

// CellUnionBound returns a small non-optimal covering that may include
// duplicate or overlapping cells. It should not be used directly; instead,
// use RegionCoverer.Covering or RegionCoverer.FastCovering.
func (r *ShapeIndexBufferedRegion) CellUnionBound() []CellID {
	if r.isEmpty() {
		return nil
	}
	origCellIDs := r.query.index.Region().CellUnionBound()
	if len(origCellIDs) == 0 {
		return nil
	}
	if r.radius >= s1.StraightChordAngle {
		return FullCap().CellUnionBound()
	}

	// Get the max level to add neighbors at, or return the full union if the
	// buffer radius is huge.
	radians := r.radius.Angle().Radians()
	maxLevel := MinWidthMetric.MaxLevel(radians) - 1
	if maxLevel < 0 {
		return FullCap().CellUnionBound()
	}

	// We start with a covering of the original ShapeIndex, and then expand it
	// by replacing each cell with a block of 4 cells whose union contains the
	// original cell buffered by the given radius.
	//
	// This increases the number of cells in the covering by a factor of 4 and
	// increases the covered area by a factor of 16, so it is not a very good
	// covering, but it is much better than always returning the 6 face cells.
	cellIDs := make([]CellID, 0, 4*len(origCellIDs))
	for _, id := range origCellIDs {
		if id.isFace() {
			return FullCap().CellUnionBound()
		}
		cellIDs = append(cellIDs, id.VertexNeighbors(min(maxLevel, id.Level()-1))...)
	}
	return cellIDs
}

// ContainsCell reports whether the buffered region contains the given cell.
//
// The implementation is approximate but conservative; it always returns false
// if the cell is not contained by the buffered region, but it may also return
// false in some cases where cell is in fact contained.
func (r *ShapeIndexBufferedRegion) ContainsCell(cell Cell) bool {
	if r.isEmpty() {
		return false
	}
	// Return true if the buffered region is guaranteed to cover the whole globe,
	// provided the underlying index is non-empty.
	if r.radiusSuccessor > s1.StraightChordAngle {
		return !r.query.index.Iterator().Done()
	}

	// To implement this method perfectly would require computing the directed
	// Hausdorff distance, which is expensive (and not currently implemented).
	// However the following heuristic is almost as good in practice and much
	// cheaper to compute.

	// Return true if the unbuffered region contains this cell.
	if r.query.index.Region().ContainsCell(cell) {
		return true
	}

	// Otherwise approximate the cell by its bounding cap.
	//
	// NOTE: It would be slightly more accurate to first find the closest point
	// in the indexed geometry to the cell, and then measure the actual maximum
	// distance from that point to the cell (a poor man's Hausdorff distance).
	// But based on actual tests this is not worthwhile.
	cap := cell.CapBound()
	if r.radius < cap.radius {
		return false
	}

	// Return true if the distance to the bounding cap center plus the radius of
	// the cell's bounding cap is less than or equal to radius.
	target := NewMinDistanceToPointTarget(cap.Center())
	return r.query.IsDistanceLess(target, r.radiusSuccessor.Sub(cap.radius))
}

// IntersectsCell reports whether any buffered shape intersects the given cell
// (to within a very small error margin).
func (r *ShapeIndexBufferedRegion) IntersectsCell(cell Cell) bool {
	if r.isEmpty() {
		return false
	}
	// Return true if the distance is less than or equal to radius.
	target := NewMinDistanceToCellTarget(cell)
	return r.query.IsDistanceLess(target, r.radiusSuccessor)
}

// ContainsPoint reports whether the given point is contained by the buffered
// region, i.e. if it is within the given radius of any original shape.
func (r *ShapeIndexBufferedRegion) ContainsPoint(p Point) bool {
	if r.isEmpty() {
		return false
	}
	// Return true if the distance is less than or equal to radius.
	target := NewMinDistanceToPointTarget(p)
	return r.query.IsDistanceLess(target, r.radiusSuccessor)
}
