// Copyright 2023 Google Inc. All rights reserved.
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
	"sync"
	"testing"
)

// set padding to at least twice the maximum error for reliable results.
const shapeIndexCellPadding = 2 * (faceClipErrorUVCoord + intersectsRectErrorUVDist)

func padCell(id CellID, paddingUV float64) Shape {
	face, i, j, _ := id.faceIJOrientation()

	uv := ijLevelToBoundUV(i, j, id.Level()).ExpandedByMargin(paddingUV)

	vertices := make([]Point, 4)
	for i, v := range uv.Vertices() {
		vertices[i] = Point{faceUVToXYZ(face, v.X, v.Y).Normalize()}
	}

	return LaxLoopFromPoints(vertices)
}

func TestShapeIndexRegionCapBound(t *testing.T) {
	id := CellIDFromString("3/0123012301230123012301230123")

	// Add a polygon that is slightly smaller than the cell being tested.
	index := NewShapeIndex()
	index.Add(padCell(id, -shapeIndexCellPadding))

	cellBound := CellFromCellID(id).CapBound()
	indexBound := index.Region().CapBound()
	if !indexBound.Contains(cellBound) {
		t.Errorf("%v.Contains(%v) = false, want true", indexBound, cellBound)
	}

	// Note that CellUnion.CapBound returns a slightly larger bound than
	// Cell.CapBound even when the cell union consists of a single CellID.
	if got, want := indexBound.Radius(), 1.00001*cellBound.Radius(); got > want {
		t.Errorf("%v.CapBound.Radius() = %v, want %v", index, got, want)
	}
}

func TestShapeIndexRegionRectBound(t *testing.T) {
	id := CellIDFromString("3/0123012301230123012301230123")

	// Add a polygon that is slightly smaller than the cell being tested.
	index := NewShapeIndex()
	index.Add(padCell(id, -shapeIndexCellPadding))
	cellBound := CellFromCellID(id).RectBound()
	indexBound := index.Region().RectBound()

	if indexBound != cellBound {
		t.Errorf("%v.RectBound() = %v, want %v", index, indexBound, cellBound)
	}
}

func TestShapeIndexRegionCellUnionBoundMultipleFaces(t *testing.T) {
	have := []CellID{
		CellIDFromString("3/00123"),
		CellIDFromString("2/11200013"),
	}

	index := NewShapeIndex()
	for _, id := range have {
		index.Add(padCell(id, -shapeIndexCellPadding))
	}

	got := index.Region().CellUnionBound()

	sortCellIDs(have)

	if !CellUnion(have).Equal(CellUnion(got)) {
		t.Errorf("%v.CellUnionBound() = %v, want %v", index, got, have)
	}
}

func TestShapeIndexRegionCellUnionBoundOneFace(t *testing.T) {
	// This tests consists of 3 pairs of CellIDs.  Each pair is located within
	// one of the children of face 5, namely the cells 5/0, 5/1, and 5/3.
	// We expect CellUnionBound to compute the smallest cell that bounds the
	// pair on each face.
	have := []CellID{
		CellIDFromString("5/010"),
		CellIDFromString("5/0211030"),
		CellIDFromString("5/110230123"),
		CellIDFromString("5/11023021133"),
		CellIDFromString("5/311020003003030303"),
		CellIDFromString("5/311020023"),
	}

	want := []CellID{
		CellIDFromString("5/0"),
		CellIDFromString("5/110230"),
		CellIDFromString("5/3110200"),
	}

	index := NewShapeIndex()
	for _, id := range have {
		// Add each shape 3 times to ensure that the ShapeIndex subdivides.
		index.Add(padCell(id, -shapeIndexCellPadding))
		index.Add(padCell(id, -shapeIndexCellPadding))
		index.Add(padCell(id, -shapeIndexCellPadding))
	}

	sortCellIDs(have)

	got := index.Region().CellUnionBound()
	if !CellUnion(want).Equal(CellUnion(got)) {
		t.Errorf("%v.CellUnionBound() = %v, want %v", index, got, want)
	}
}

func TestShapeIndexRegionContainsCellMultipleShapes(t *testing.T) {
	id := CellIDFromString("3/0123012301230123012301230123")

	// Add a polygon that is slightly smaller than the cell being tested.
	index := NewShapeIndex()
	index.Add(padCell(id, -shapeIndexCellPadding))
	if got := index.Region().ContainsCell(CellFromCellID(id)); got {
		t.Errorf("index.Region().ContainsCell(%v) = %v, want false", id, got)
	}

	// Add a second polygon that is slightly larger than the cell being tested.
	// ContainsCell should return true if *any* shape contains the cell.
	index2 := NewShapeIndex()
	index2.Add(padCell(id, -shapeIndexCellPadding))
	index2.Add(padCell(id, shapeIndexCellPadding))
	r := index2.Region()
	if got := r.ContainsCell(CellFromCellID(id)); !got {
		t.Errorf("index2.Region().ContainsCell(%v) = %v, want true", id, got)
	}

	// Verify that all children of the cell are also contained.
	for child := id.ChildBegin(); child != id.ChildEnd(); child = child.Next() {
		if got := r.ContainsCell(CellFromCellID(child)); !got {
			t.Errorf("index2.Region().ContainsCell(child %v) = %v, want true", child, got)
		}
	}

	// Subdivided ancestor cell: ContainsCell returns false, IntersectsCell returns true.
	parent := CellFromCellID(id.Parent(id.Level() - 1))
	if got := r.ContainsCell(parent); got {
		t.Errorf("index2.Region().ContainsCell(parent %v) = %v, want false", parent.ID(), got)
	}
	if got := r.IntersectsCell(parent); !got {
		t.Errorf("index2.Region().IntersectsCell(parent %v) = %v, want true", parent.ID(), got)
	}

	// Union of 4 child shapes covers parent cell, but no single shape contains it:
	// ContainsCell must return false (it checks single-shape containment only).
	unionIdx := NewShapeIndex()
	for child := id.ChildBegin(); child != id.ChildEnd(); child = child.Next() {
		unionIdx.Add(padCell(child, shapeIndexCellPadding))
	}
	if got := unionIdx.Region().ContainsCell(CellFromCellID(id)); got {
		t.Errorf("unionIdx.Region().ContainsCell(%v) = %v, want false", id, got)
	}

	// Child cell straddling a polygon boundary inside an ancestor index cell exercises
	// the iter.CellID() != target.id path where anyEdgeIntersects returns true.
	boundaryIdx := NewShapeIndex()
	boundaryIdx.Add(makeLoop("0:0, 0:10, 10:10, 10:0"))
	edgeCell := CellFromPoint(Interpolate(0.5, parsePoint("0:0"), parsePoint("0:10")))
	if got := boundaryIdx.Region().ContainsCell(edgeCell); got {
		t.Errorf("boundaryIdx.Region().ContainsCell(edge cell) = %v, want false", got)
	}
	if got := boundaryIdx.Region().IntersectsCell(edgeCell); !got {
		t.Errorf("boundaryIdx.Region().IntersectsCell(edge cell) = %v, want true", got)
	}
}

func TestShapeIndexRegionIntersectsShrunkenCell(t *testing.T) {
	target := CellIDFromString("3/0123012301230123012301230123")

	// Add a polygon that is slightly smaller than the cell being tested.
	index := NewShapeIndex()
	index.Add(padCell(target, -shapeIndexCellPadding))
	region := index.Region()

	// Check that the index intersects the cell itself, but not any of its neighbors.
	if got := region.IntersectsCell(CellFromCellID(target)); !got {
		t.Errorf("region.IntersectsCell(%v) = %v, want true", target, got)
	}
	for _, id := range target.AllNeighbors(target.Level()) {
		if got := region.IntersectsCell(CellFromCellID(id)); got {
			t.Errorf("region.IntersectsCell(neighbor %v) = %v, want false", id, got)
		}
	}
}

func TestShapeIndexRegionIntersectsExactCell(t *testing.T) {
	target := CellIDFromString("3/0123012301230123012301230123")

	// Add a polygon that exactly follows a cell boundary.
	index := NewShapeIndex()
	index.Add(padCell(target, 0.0))
	region := index.Region()

	// Check that the index intersects the cell and all of its neighbors.
	ids := append([]CellID{target}, target.AllNeighbors(target.Level())...)
	for _, id := range ids {
		if got := region.IntersectsCell(CellFromCellID(id)); !got {
			t.Errorf("region.IntersectsCell(%v) = %v, want true", id, got)
		}
	}
}

func TestShapeIndexRegionContainsPointAndCovering(t *testing.T) {
	// Test empty index first.
	empty := NewShapeIndex()
	er := empty.Region()
	if er.ContainsPoint(PointFromCoords(1, 0, 0)) {
		t.Errorf("empty ShapeIndexRegion.ContainsPoint = true, want false")
	}
	if er.ContainsCell(CellFromCellID(CellIDFromFace(0))) {
		t.Errorf("empty ShapeIndexRegion.ContainsCell = true, want false")
	}
	if er.IntersectsCell(CellFromCellID(CellIDFromFace(0))) {
		t.Errorf("empty ShapeIndexRegion.IntersectsCell = true, want false")
	}

	// Build an index with a polygon and a polyline.
	loop := makeLoop("0:0, 0:10, 10:10, 10:0")
	line := makePolyline("20:20, 20:30")
	index := NewShapeIndex()
	index.Add(loop)
	index.Add(line)
	r := index.Region()

	if !r.ContainsPoint(parsePoint("5:5")) {
		t.Errorf("ShapeIndexRegion.ContainsPoint(5:5) = false, want true")
	}
	if r.ContainsPoint(parsePoint("50:50")) {
		t.Errorf("ShapeIndexRegion.ContainsPoint(50:50) = true, want false")
	}
	// Polylines do not contain points under SemiOpen vertex model, but do intersect cells.
	lineMid := Interpolate(0.5, parsePoint("20:20"), parsePoint("20:30"))
	if r.ContainsPoint(lineMid) {
		t.Errorf("ShapeIndexRegion.ContainsPoint(lineMid) = true, want false")
	}
	lineCell := CellFromPoint(lineMid)
	if !r.IntersectsCell(lineCell) {
		t.Errorf("ShapeIndexRegion.IntersectsCell(polyline cell) = false, want true")
	}
	if r.ContainsCell(lineCell) {
		t.Errorf("ShapeIndexRegion.ContainsCell(polyline cell) = true, want false")
	}

	// Verify RegionCoverer works directly with ShapeIndexRegion.
	rc := &RegionCoverer{MinLevel: 0, MaxLevel: 12, MaxCells: 8}
	covering := rc.Covering(r)
	if len(covering) == 0 {
		t.Fatalf("RegionCoverer.Covering(ShapeIndexRegion) returned empty covering")
	}
	if !covering.ContainsPoint(parsePoint("5:5")) {
		t.Errorf("covering %v does not contain interior point 5:5", covering)
	}
	if !covering.ContainsPoint(lineMid) {
		t.Errorf("covering %v does not contain polyline midpoint", covering)
	}
}

func TestShapeIndexRegionConcurrentReads(t *testing.T) {
	index := NewShapeIndex()
	index.Add(makeLoop("0:0, 0:10, 10:10, 10:0"))
	index.Add(makeLoop("-20:-20, -20:-10, -10:-10, -10:-20"))
	index.Build()
	region := index.Region()

	pts := []Point{parsePoint("5:5"), parsePoint("-15:-15"), parsePoint("50:50")}
	cells := []Cell{CellFromPoint(pts[0]), CellFromPoint(pts[1]), CellFromPoint(pts[2])}
	want := []bool{true, true, false}

	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 200 {
				idx := (id + i) % len(pts)
				p := pts[idx]
				c := cells[idx]
				if region.CapBound().IsEmpty() {
					t.Errorf("CapBound() = empty, want non-empty")
				}
				if region.RectBound().IsEmpty() {
					t.Errorf("RectBound() = empty, want non-empty")
				}
				if len(region.CellUnionBound()) == 0 {
					t.Errorf("CellUnionBound() = empty, want non-empty")
				}
				if got := region.ContainsPoint(p); got != want[idx] {
					t.Errorf("ContainsPoint(%v) = %v, want %v", p, got, want[idx])
				}
				if got := region.ContainsCell(c); got != want[idx] {
					t.Errorf("ContainsCell(%v) = %v, want %v", c.ID(), got, want[idx])
				}
				if got := region.IntersectsCell(c); got != want[idx] {
					t.Errorf("IntersectsCell(%v) = %v, want %v", c.ID(), got, want[idx])
				}
			}
		}(g)
	}
	wg.Wait()
}

// TODO(roberts): remaining tests
// Add VisitIntersectingShapes tests
// Benchmarks
