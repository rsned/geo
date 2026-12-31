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
	"math"
	"testing"

	"github.com/golang/geo/s1"
)

func allFaceCells() CellUnion {
	return CellUnion{
		CellIDFromFace(0),
		CellIDFromFace(1),
		CellIDFromFace(2),
		CellIDFromFace(3),
		CellIDFromFace(4),
		CellIDFromFace(5),
	}
}

func TestShapeIndexBufferedRegionEmptyIndex(t *testing.T) {
	// Test buffering an empty ShapeIndex (both truly empty and containing an empty shape).
	emptyIndices := []*ShapeIndex{
		NewShapeIndex(),
		makeShapeIndex("# # empty"),
	}
	radii := []s1.ChordAngle{
		0,
		s1.ChordAngleFromAngle(2 * s1.Degree),
		s1.StraightChordAngle,
		s1.InfChordAngle(),
	}
	coverer := NewRegionCoverer()
	face0 := CellFromCellID(CellIDFromFace(0))
	p := parsePoint("10:20")

	for i, index := range emptyIndices {
		for _, radius := range radii {
			region := NewShapeIndexBufferedRegion(index, radius)
			if region.Index() != index {
				t.Errorf("case %d (radius=%v): Index() != input index", i, radius)
			}
			if region.Radius() != radius {
				t.Errorf("case %d: Radius() = %v, want %v", i, region.Radius(), radius)
			}
			if covering := coverer.Covering(region); len(covering) != 0 {
				t.Errorf("case %d (radius=%v): Covering() = %v, want empty", i, radius, covering)
			}
			if !region.CapBound().IsEmpty() {
				t.Errorf("case %d (radius=%v): CapBound() = %v, want empty", i, radius, region.CapBound())
			}
			if !region.RectBound().IsEmpty() {
				t.Errorf("case %d (radius=%v): RectBound() = %v, want empty", i, radius, region.RectBound())
			}
			if bound := region.CellUnionBound(); len(bound) != 0 {
				t.Errorf("case %d (radius=%v): CellUnionBound() = %v, want empty", i, radius, bound)
			}
			if region.ContainsCell(face0) {
				t.Errorf("case %d (radius=%v): ContainsCell(face0) = true, want false", i, radius)
			}
			if region.IntersectsCell(face0) {
				t.Errorf("case %d (radius=%v): IntersectsCell(face0) = true, want false", i, radius)
			}
			if region.ContainsPoint(p) {
				t.Errorf("case %d (radius=%v): ContainsPoint(p) = true, want false", i, radius)
			}
		}
	}
}

func TestShapeIndexBufferedRegionInitAndZeroValue(t *testing.T) {
	// Zero-value region behaves as empty without panicking.
	var region ShapeIndexBufferedRegion
	if region.Index() != nil {
		t.Errorf("zero-value Index() = %v, want nil", region.Index())
	}
	if !region.CapBound().IsEmpty() {
		t.Errorf("zero-value CapBound() = %v, want empty", region.CapBound())
	}
	if !region.RectBound().IsEmpty() {
		t.Errorf("zero-value RectBound() = %v, want empty", region.RectBound())
	}
	if len(region.CellUnionBound()) != 0 {
		t.Errorf("zero-value CellUnionBound() = %v, want empty", region.CellUnionBound())
	}
	if region.ContainsPoint(parsePoint("0:0")) {
		t.Errorf("zero-value ContainsPoint = true, want false")
	}

	// Initialize with empty index.
	empty := NewShapeIndex()
	radius := s1.ChordAngleFromAngle(2 * s1.Degree)
	region.Init(empty, radius)
	if region.Index() != empty {
		t.Errorf("Index() != empty index after Init")
	}
	if region.Radius() != radius {
		t.Errorf("Radius() = %v, want %v", region.Radius(), radius)
	}
	coverer := NewRegionCoverer()
	if covering := coverer.Covering(&region); len(covering) != 0 {
		t.Errorf("Covering(empty) = %v, want empty", covering)
	}
	if !region.CapBound().IsEmpty() {
		t.Errorf("CapBound(empty) = %v, want empty", region.CapBound())
	}

	// Re-initialize with a non-empty index.
	nonEmpty := makeShapeIndex("10:20 # #")
	region.Init(nonEmpty, radius)
	if region.Index() != nonEmpty {
		t.Errorf("Index() != nonEmpty after re-Init")
	}
	if !region.ContainsPoint(parsePoint("10:20")) {
		t.Errorf("ContainsPoint(10:20) = false, want true after re-Init")
	}
}

func TestShapeIndexBufferedRegionNegativeRadius(t *testing.T) {
	// Buffering even a full polygon by a negative radius yields an empty region.
	indices := []*ShapeIndex{
		makeShapeIndex("10:20 # #"),
		makeShapeIndex("# # full"),
	}
	face0 := CellFromCellID(CellIDFromFace(0))
	p := parsePoint("10:20")
	coverer := NewRegionCoverer()

	for i, index := range indices {
		for _, region := range []*ShapeIndexBufferedRegion{
			NewShapeIndexBufferedRegion(index, s1.NegativeChordAngle),
			NewShapeIndexBufferedRegionFromAngle(index, -1*s1.Degree),
		} {
			if !region.CapBound().IsEmpty() {
				t.Errorf("case %d: CapBound() = %v, want empty", i, region.CapBound())
			}
			if !region.RectBound().IsEmpty() {
				t.Errorf("case %d: RectBound() = %v, want empty", i, region.RectBound())
			}
			if len(region.CellUnionBound()) != 0 {
				t.Errorf("case %d: CellUnionBound() = %v, want empty", i, region.CellUnionBound())
			}
			if region.ContainsCell(face0) {
				t.Errorf("case %d: ContainsCell(face0) = true, want false", i)
			}
			if region.IntersectsCell(face0) {
				t.Errorf("case %d: IntersectsCell(face0) = true, want false", i)
			}
			if region.ContainsPoint(p) {
				t.Errorf("case %d: ContainsPoint(p) = true, want false", i)
			}
			if covering := coverer.Covering(region); len(covering) != 0 {
				t.Errorf("case %d: Covering() = %v, want empty", i, covering)
			}
		}
	}
}

func TestShapeIndexBufferedRegionFullPolygon(t *testing.T) {
	// Test buffering a ShapeIndex that contains a full polygon.
	index := makeShapeIndex("# # full")
	radius := s1.ChordAngleFromAngle(2 * s1.Degree)
	region := NewShapeIndexBufferedRegion(index, radius)
	coverer := NewRegionCoverer()
	covering := coverer.Covering(region)
	if len(covering) != 6 {
		t.Fatalf("len(covering) = %d, want 6", len(covering))
	}
	for _, id := range covering {
		if !id.isFace() {
			t.Errorf("covering cell %v is not a face cell", id)
		}
	}
	if !region.CapBound().IsFull() {
		t.Errorf("CapBound() = %v, want full", region.CapBound())
	}
	if !region.RectBound().IsFull() {
		t.Errorf("RectBound() = %v, want full", region.RectBound())
	}
}

func TestShapeIndexBufferedRegionFullAfterBuffering(t *testing.T) {
	// Test a region that becomes the full sphere after buffering.
	index := makeShapeIndex("0:0 | 0:90 | 0:180 | 0:-90 | 90:0 | -90:0 # #")
	region := NewShapeIndexBufferedRegionFromAngle(index, 60*s1.Degree)
	coverer := &RegionCoverer{MinLevel: 0, MaxLevel: MaxLevel, LevelMod: 1, MaxCells: 1000}
	covering := coverer.Covering(region)
	if len(covering) != 6 {
		t.Fatalf("len(covering) = %d, want 6", len(covering))
	}
	for _, id := range covering {
		if !id.isFace() {
			t.Errorf("covering cell %v is not a face cell", id)
		}
	}
}

func TestShapeIndexBufferedRegionPointZeroRadius(t *testing.T) {
	// Test that buffering a point using a zero radius produces a non-empty
	// covering. (This requires using "less than or equal to" distance tests.)
	index := makeShapeIndex("34:25 # #")
	region := NewShapeIndexBufferedRegion(index, 0)
	coverer := NewRegionCoverer()
	covering := coverer.Covering(region)
	if len(covering) != 1 {
		t.Fatalf("len(covering) = %d, want 1", len(covering))
	}
	for _, id := range covering {
		if !id.IsLeaf() {
			t.Errorf("covering cell %v is not a leaf cell", id)
		}
	}
	pt := parsePoint("34:25")
	if !region.ContainsPoint(pt) {
		t.Errorf("ContainsPoint(%v) = false, want true", pt)
	}
	if region.ContainsPoint(parsePoint("35:25")) {
		t.Errorf("ContainsPoint(35:25) = true, want false")
	}
	if !region.IntersectsCell(CellFromPoint(pt)) {
		t.Errorf("IntersectsCell(CellFromPoint(pt)) = false, want true")
	}
}

func TestShapeIndexBufferedRegionBufferedPointVsCap(t *testing.T) {
	// Compute a CellUnion covering of a buffered Point, then make sure that the
	// covering is equivalent to the corresponding Cap.
	index := makeShapeIndex("3:5 # #")
	point := parsePoint("3:5")
	radius := s1.ChordAngleFromAngle(2 * s1.Degree)
	region := NewShapeIndexBufferedRegion(index, radius)
	coverer := &RegionCoverer{MinLevel: 0, MaxLevel: MaxLevel, LevelMod: 1, MaxCells: 50}
	covering := coverer.Covering(region)
	equivalentCap := CapFromCenterChordAngle(point, radius)

	checkCoveringTight(t, equivalentCap, covering, true, 0)

	// Verify ContainsPoint / IntersectsCell / ContainsCell parity with the equivalent Cap.
	capBound := region.CapBound()
	rectBound := region.RectBound()
	if !capBound.Contains(equivalentCap) {
		t.Errorf("CapBound() %v does not contain equivalent cap %v", capBound, equivalentCap)
	}
	if !rectBound.Contains(equivalentCap.RectBound()) {
		t.Errorf("RectBound() %v does not contain equivalent cap rect bound %v", rectBound, equivalentCap.RectBound())
	}

	// Test points inside and outside the cap.
	insidePts := []Point{
		point,
		parsePoint("3:6"),
		parsePoint("4:5"),
	}
	for _, p := range insidePts {
		if got, want := region.ContainsPoint(p), equivalentCap.ContainsPoint(p); got != want {
			t.Errorf("ContainsPoint(%v) = %v, want %v", p, got, want)
		}
		if !rectBound.ContainsPoint(p) {
			t.Errorf("RectBound() %v does not contain inside point %v", rectBound, p)
		}
		if !capBound.ContainsPoint(p) {
			t.Errorf("CapBound() %v does not contain inside point %v", capBound, p)
		}
	}

	outsidePts := []Point{
		parsePoint("3:8"),
		parsePoint("10:5"),
		parsePoint("-3:-175"),
	}
	for _, p := range outsidePts {
		if got, want := region.ContainsPoint(p), equivalentCap.ContainsPoint(p); got != want {
			t.Errorf("ContainsPoint(%v) = %v, want %v", p, got, want)
		}
	}

	// Test cells at various levels: ContainsCell is conservative (may return false
	// when cap contains cell), IntersectsCell must agree closely with Cap.IntersectsCell.
	for _, id := range covering {
		c := CellFromCellID(id)
		if !region.IntersectsCell(c) {
			t.Errorf("IntersectsCell(%v) = false, want true", id)
		}
		if region.ContainsCell(c) && !equivalentCap.ContainsCell(c) {
			t.Errorf("ContainsCell(%v) = true, but equivalentCap.ContainsCell = false", id)
		}
	}
	// A tiny cell centered at the point must be contained by the buffered region.
	smallCell := CellFromCellID(cellIDFromPoint(point).Parent(15))
	if !region.ContainsCell(smallCell) {
		t.Errorf("ContainsCell(smallCell at center) = false, want true")
	}
	// A far cell must neither be contained nor intersected.
	farCell := CellFromCellID(cellIDFromPoint(parsePoint("-3:-175")).Parent(5))
	if region.ContainsCell(farCell) {
		t.Errorf("ContainsCell(farCell) = true, want false")
	}
	if region.IntersectsCell(farCell) {
		t.Errorf("IntersectsCell(farCell) = true, want false")
	}
}

// testBufferIndex verifies that an arbitrary ShapeIndex is buffered correctly:
// (a) the covering is valid and tight with respect to the buffered region,
// (b) every cell in the complement of the covering is at distance >= radius
// from the original geometry (which implies the covering contains the original
// geometry AND the distance from the covering boundary to the original geometry
// is at least radius), and
// (c) CapBound and RectBound contain all buffered sample points.
func testBufferIndex(t *testing.T, indexStr string, radiusAngle s1.Angle, coverer *RegionCoverer) {
	t.Helper()
	index := makeShapeIndex(indexStr)
	radius := s1.ChordAngleFromAngle(radiusAngle)
	region := NewShapeIndexBufferedRegion(index, radius)
	covering := coverer.Covering(region)

	// Verify covering validity and tightness against region.
	checkCovering(t, coverer, region, covering, false)

	// Compute the exact complement of covering on the sphere.
	complement := CellUnionFromDifference(allFaceCells(), covering)

	// Every cell in the complement must be at distance >= radius from the index
	// (including polygon interiors). Because cells are closed sets, the boundary
	// of covering is contained in the union of complement cells, so this verifies
	// both containment of the original index and the minimum buffer margin.
	query := NewClosestEdgeQuery(index, NewClosestEdgeQueryOptions().IncludeInteriors(true))
	for _, id := range complement {
		c := CellFromCellID(id)
		if query.IsDistanceLess(NewMinDistanceToCellTarget(c), radius) {
			t.Errorf("complement cell %v has distance < %v to index %q", id, radiusAngle, indexStr)
		}
	}

	// Verify all vertices of the original index are contained in the covering,
	// buffered region, CapBound, and RectBound.
	capBound := region.CapBound()
	rectBound := region.RectBound()
	for shapeID := int32(0); shapeID < index.nextID; shapeID++ {
		shape := index.Shape(shapeID)
		if shape == nil {
			continue
		}
		for e := range shape.NumEdges() {
			edge := shape.Edge(e)
			for _, p := range []Point{edge.V0, edge.V1} {
				if !covering.ContainsPoint(p) {
					t.Errorf("covering does not contain original vertex %v", p)
				}
				if !region.ContainsPoint(p) {
					t.Errorf("region.ContainsPoint(%v) = false, want true", p)
				}
				if !capBound.ContainsPoint(p) {
					t.Errorf("CapBound %v does not contain original vertex %v", capBound, p)
				}
				if !rectBound.ContainsPoint(p) {
					t.Errorf("RectBound %v does not contain original vertex %v", rectBound, p)
				}
			}
		}
	}
}

func TestShapeIndexBufferedRegionPointSet(t *testing.T) {
	coverer := &RegionCoverer{MinLevel: 0, MaxLevel: MaxLevel, LevelMod: 1, MaxCells: 100}
	testBufferIndex(t, "10:20 | 10:23 | 10:26 # #", 5*s1.Degree, coverer)
}

func TestShapeIndexBufferedRegionPolyline(t *testing.T) {
	coverer := &RegionCoverer{MinLevel: 0, MaxLevel: MaxLevel, LevelMod: 1, MaxCells: 100}
	testBufferIndex(t, "# 10:5, 20:30, -10:60, -60:100 #", 2*s1.Degree, coverer)
}

func TestShapeIndexBufferedRegionPolygonWithHole(t *testing.T) {
	coverer := &RegionCoverer{MinLevel: 0, MaxLevel: MaxLevel, LevelMod: 1, MaxCells: 100}
	testBufferIndex(t, "# # 10:10, 10:100, 70:0; 11:11, 69:0, 11:99", 2*s1.Degree, coverer)
}

func TestShapeIndexBufferedRegionHugeBufferRadius(t *testing.T) {
	coverer := &RegionCoverer{MinLevel: 0, MaxLevel: MaxLevel, LevelMod: 1, MaxCells: 100}
	testBufferIndex(t, "10:20 # #", 200*s1.Degree, coverer)

	// Explicitly verify huge / antipodal radius covers every face cell and point.
	index := makeShapeIndex("10:20 # #")
	region := NewShapeIndexBufferedRegionFromAngle(index, 200*s1.Degree)
	covering := coverer.Covering(region)
	if len(covering) != 6 {
		t.Fatalf("len(covering) = %d, want 6", len(covering))
	}
	for f := range 6 {
		faceCell := CellFromCellID(CellIDFromFace(f))
		if !region.ContainsCell(faceCell) {
			t.Errorf("ContainsCell(face %d) = false, want true", f)
		}
		if !region.IntersectsCell(faceCell) {
			t.Errorf("IntersectsCell(face %d) = false, want true", f)
		}
	}
	// Antipode of 10:20 is -10:-160.
	if !region.ContainsPoint(parsePoint("-10:-160")) {
		t.Errorf("ContainsPoint(antipode) = false, want true")
	}
	if !region.CapBound().IsFull() {
		t.Errorf("CapBound() = %v, want full", region.CapBound())
	}
	if !region.RectBound().IsFull() {
		t.Errorf("RectBound() = %v, want full", region.RectBound())
	}
}

func TestShapeIndexBufferedRegionContainsCellUnbufferedPolygon(t *testing.T) {
	// A cell inside an unbuffered polygon is contained even with zero buffer radius.
	index := makeShapeIndex("# # 0:0, 0:20, 20:20, 20:0")
	region := NewShapeIndexBufferedRegion(index, 0)
	interiorCell := CellFromCellID(cellIDFromPoint(parsePoint("10:10")).Parent(10))
	if !region.ContainsCell(interiorCell) {
		t.Errorf("ContainsCell(interiorCell) = false, want true")
	}
	if !region.IntersectsCell(interiorCell) {
		t.Errorf("IntersectsCell(interiorCell) = false, want true")
	}
	if !region.ContainsPoint(parsePoint("10:10")) {
		t.Errorf("ContainsPoint(10:10) = false, want true")
	}
	outsideCell := CellFromCellID(cellIDFromPoint(parsePoint("-30:-30")).Parent(10))
	if region.ContainsCell(outsideCell) {
		t.Errorf("ContainsCell(outsideCell) = true, want false")
	}
	if region.IntersectsCell(outsideCell) {
		t.Errorf("IntersectsCell(outsideCell) = true, want false")
	}
}

func TestShapeIndexBufferedRegionAntimeridianAndPoles(t *testing.T) {
	// Verify RectBound and CapBound work across the antimeridian and near poles.
	coverer := &RegionCoverer{MinLevel: 0, MaxLevel: MaxLevel, LevelMod: 1, MaxCells: 50}
	testBufferIndex(t, "88:179 | -88:-179 # #", 5*s1.Degree, coverer)
	testBufferIndex(t, "# 0:178, 0:-178 #", 3*s1.Degree, coverer)
}

func TestShapeIndexBufferedRegionNaNRadius(t *testing.T) {
	// NaN radius must behave as an empty region across all Region methods.
	indices := []*ShapeIndex{
		makeShapeIndex("10:20 # #"),
		makeShapeIndex("# # full"),
	}
	face0 := CellFromCellID(CellIDFromFace(0))
	p := parsePoint("10:20")
	coverer := NewRegionCoverer()

	for i, index := range indices {
		for j, region := range []*ShapeIndexBufferedRegion{
			NewShapeIndexBufferedRegion(index, s1.ChordAngle(math.NaN())),
			NewShapeIndexBufferedRegionFromAngle(index, s1.Angle(math.NaN())),
		} {
			if !region.CapBound().IsEmpty() {
				t.Errorf("case %d/%d: CapBound() = %v, want empty", i, j, region.CapBound())
			}
			if !region.RectBound().IsEmpty() {
				t.Errorf("case %d/%d: RectBound() = %v, want empty", i, j, region.RectBound())
			}
			if bound := region.CellUnionBound(); len(bound) != 0 {
				t.Errorf("case %d/%d: CellUnionBound() = %v, want empty", i, j, bound)
			}
			if region.ContainsCell(face0) {
				t.Errorf("case %d/%d: ContainsCell(face0) = true, want false", i, j)
			}
			if region.IntersectsCell(face0) {
				t.Errorf("case %d/%d: IntersectsCell(face0) = true, want false", i, j)
			}
			if region.ContainsPoint(p) {
				t.Errorf("case %d/%d: ContainsPoint(p) = true, want false", i, j)
			}
			if covering := coverer.Covering(region); len(covering) != 0 {
				t.Errorf("case %d/%d: Covering() = %v, want empty", i, j, covering)
			}
		}
	}
}

func TestShapeIndexBufferedRegionLargeAndInfiniteChordAngle(t *testing.T) {
	// Both finite ChordAngles > 4.0 and InfChordAngle on a non-empty index
	// must produce a full covering and full bounds.
	index := makeShapeIndex("10:20 # #")
	coverer := NewRegionCoverer()
	antipode := parsePoint("-10:-160")

	for _, radius := range []s1.ChordAngle{s1.ChordAngle(4.5), s1.InfChordAngle()} {
		region := NewShapeIndexBufferedRegion(index, radius)
		if !region.CapBound().IsFull() {
			t.Errorf("radius=%v: CapBound() = %v, want full", radius, region.CapBound())
		}
		if !region.RectBound().IsFull() {
			t.Errorf("radius=%v: RectBound() = %v, want full", radius, region.RectBound())
		}
		bound := region.CellUnionBound()
		if len(bound) != 6 {
			t.Fatalf("radius=%v: len(CellUnionBound()) = %d, want 6", radius, len(bound))
		}
		for _, id := range bound {
			if !id.isFace() {
				t.Errorf("radius=%v: CellUnionBound cell %v is not a face cell", radius, id)
			}
		}
		covering := coverer.Covering(region)
		if len(covering) != 6 {
			t.Fatalf("radius=%v: len(Covering()) = %d, want 6", radius, len(covering))
		}
		for f := range 6 {
			faceCell := CellFromCellID(CellIDFromFace(f))
			if !region.ContainsCell(faceCell) {
				t.Errorf("radius=%v: ContainsCell(face %d) = false, want true", radius, f)
			}
			if !region.IntersectsCell(faceCell) {
				t.Errorf("radius=%v: IntersectsCell(face %d) = false, want true", radius, f)
			}
		}
		if !region.ContainsPoint(antipode) {
			t.Errorf("radius=%v: ContainsPoint(antipode) = false, want true", radius)
		}
	}
}

func TestShapeIndexBufferedRegionNilIndex(t *testing.T) {
	radius := s1.ChordAngleFromAngle(5 * s1.Degree)
	region := NewShapeIndexBufferedRegion(nil, radius)
	if region.Index() != nil {
		t.Errorf("Index() = %v, want nil", region.Index())
	}
	if region.Radius() != radius {
		t.Errorf("Radius() = %v, want %v", region.Radius(), radius)
	}
	if !region.CapBound().IsEmpty() {
		t.Errorf("CapBound() = %v, want empty", region.CapBound())
	}
	if !region.RectBound().IsEmpty() {
		t.Errorf("RectBound() = %v, want empty", region.RectBound())
	}
	if len(region.CellUnionBound()) != 0 {
		t.Errorf("CellUnionBound() = %v, want empty", region.CellUnionBound())
	}
	face0 := CellFromCellID(CellIDFromFace(0))
	if region.ContainsCell(face0) {
		t.Errorf("ContainsCell(face0) = true, want false")
	}
	if region.IntersectsCell(face0) {
		t.Errorf("IntersectsCell(face0) = true, want false")
	}
	if region.ContainsPoint(parsePoint("0:0")) {
		t.Errorf("ContainsPoint(0:0) = true, want false")
	}
	if covering := NewRegionCoverer().Covering(region); len(covering) != 0 {
		t.Errorf("Covering() = %v, want empty", covering)
	}
}
