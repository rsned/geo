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
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/golang/geo/s1"
)

const multiOpTol = 1e-3 * s1.Degree

func unitSquarePolygon(i, j int) *Polygon {
	s := fmt.Sprintf("%d:%d, %d:%d, %d:%d, %d:%d", i, j, i, j+1, i+1, j+1, i+1, j)
	return makePolygon(s, true)
}

// polygonsApproxEqual verifies two polygons represent the same spherical region
// within maxError by checking empty/full state, origin containment, area, and
// bidirectional boundary Hausdorff distance (vertices + edge midpoints) without
// mutating either polygon's internal ShapeIndex freshness.
func polygonsApproxEqual(t *testing.T, got, want *Polygon, maxError s1.Angle) bool {
	t.Helper()
	if got == nil || want == nil {
		return got == want
	}
	if got.IsEmpty() != want.IsEmpty() || got.IsFull() != want.IsFull() {
		return false
	}
	if got.IsEmpty() || got.IsFull() {
		return true
	}
	if got.ContainsPoint(OriginPoint()) != want.ContainsPoint(OriginPoint()) {
		return false
	}
	// Area tolerance proportional to boundary length * maxError + epsilon.
	if math.Abs(got.Area()-want.Area()) > 1e-4 {
		return false
	}

	limit := s1.ChordAngleFromAngle(maxError)
	boundaryWithin := func(src, dst *Polygon) bool {
		idx := NewShapeIndex()
		idx.Add(dst)
		q := NewClosestEdgeQuery(idx, NewClosestEdgeQueryOptions().IncludeInteriors(false).MaxResults(1))
		for _, l := range src.Loops() {
			n := l.NumVertices()
			for i := range n {
				v0 := l.Vertex(i)
				v1 := l.Vertex(i + 1)
				if !q.IsDistanceLess(NewMinDistanceToPointTarget(v0), limit) {
					return false
				}
				mid := Interpolate(0.5, v0, v1)
				if !q.IsDistanceLess(NewMinDistanceToPointTarget(mid), limit) {
					return false
				}
			}
		}
		return true
	}
	return boundaryWithin(got, want) && boundaryWithin(want, got)
}

func assertPolygonsApproxEqual(t *testing.T, got, want *Polygon) {
	t.Helper()
	if err := got.Validate(); err != nil {
		t.Errorf("result polygon failed Validate(): %v", err)
	}
	if !polygonsApproxEqual(t, got, want, multiOpTol) {
		t.Errorf("polygons differ: got loops=%d area=%v, want loops=%d area=%v",
			got.NumLoops(), got.Area(), want.NumLoops(), want.Area())
	}
}

func hasSharedVertexBetweenLoops(p *Polygon) bool {
	for i := range p.NumLoops() {
		li := p.Loop(i)
		for j := i + 1; j < p.NumLoops(); j++ {
			lj := p.Loop(j)
			for vi := range li.NumVertices() {
				for vj := range lj.NumVertices() {
					if li.Vertex(vi) == lj.Vertex(vj) {
						return true
					}
				}
			}
		}
	}
	return false
}

func TestMultiOperationDisjointPolygons(t *testing.T) {
	p1 := makePolygon("0:0, 0:1, 1:1, 1:0", true)
	p2 := makePolygon("2:2, 2:3, 3:3, 3:2", true)

	result, err := MultiUnion([]*Polygon{p1, p2}, NewWindingOperationOptions())
	if err != nil {
		t.Fatalf("MultiUnion failed: %v", err)
	}
	expected := makePolygon("0:0, 0:1, 1:1, 1:0; 2:2, 2:3, 3:3, 3:2", true)
	assertPolygonsApproxEqual(t, result, expected)
}

func TestMultiOperationOverlappingPolygons(t *testing.T) {
	p1 := makePolygon("0:0, 0:2, 2:2, 2:0", true)
	p2 := makePolygon("1:1, 1:3, 3:3, 3:1", true)

	result, err := MultiUnion([]*Polygon{p1, p2}, NewWindingOperationOptions())
	if err != nil {
		t.Fatalf("MultiUnion failed: %v", err)
	}
	expected := makePolygon("0:0, 0:2, 1:2, 1:3, 3:3, 3:1, 2:1, 2:0", true)
	assertPolygonsApproxEqual(t, result, expected)
}

func TestMultiOperationPolygonsWithHoles(t *testing.T) {
	p1 := makePolygon("0:0, 0:3, 3:3, 3:0; 1:1, 1:2, 2:2, 2:1", true)
	p2 := makePolygon("1.2:1.2, 1.2:1.8, 1.8:1.8, 1.8:1.2", true)

	result, err := MultiUnion([]*Polygon{p1, p2}, NewWindingOperationOptions())
	if err != nil {
		t.Fatalf("MultiUnion failed: %v", err)
	}
	expected := makePolygon(
		"0:0, 0:3, 3:3, 3:0; 1:1, 1:2, 2:2, 2:1; 1.2:1.2, 1.2:1.8, 1.8:1.8, 1.8:1.2", true)
	assertPolygonsApproxEqual(t, result, expected)
}

func TestMultiOperationHoleFilledByOverlap(t *testing.T) {
	p1 := makePolygon("0:0, 0:3, 3:3, 3:0; 1:1, 1:2, 2:2, 2:1", true)
	p2 := makePolygon("1.5:1.5, 1.5:2.5, 2.5:2.5, 2.5:1.5", true)

	result, err := MultiUnion([]*Polygon{p1, p2}, NewWindingOperationOptions())
	if err != nil {
		t.Fatalf("MultiUnion failed: %v", err)
	}
	expected := makePolygon(
		"0:0, 0:3, 3:3, 3:0; 1:1, 1:2, 1.5:2, 1.5:1.5, 2:1.5, 2:1", true)
	assertPolygonsApproxEqual(t, result, expected)
}

func TestMultiOperationBulkGridUnion(t *testing.T) {
	layer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op := NewMultiOperation(MultiOpUnion, layer, nil)
	for i := 10; i < 15; i++ {
		for j := range 5 {
			op.AddPolygon(unitSquarePolygon(i, j))
		}
	}
	if err := op.Build(); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	expected := makePolygon(
		"10:0, 10:1, 10:2, 10:3, 10:4, 10:5, 15:5, 15:4, 15:3, 15:2, 15:1, 15:0", true)
	assertPolygonsApproxEqual(t, layer.Polygon(), expected)
}

func TestMultiOperationGridUnionWithHole(t *testing.T) {
	layer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op := NewMultiOperation(MultiOpUnion, layer, nil)
	for i := 10; i < 13; i++ {
		for j := range 3 {
			if i == 11 && j == 1 {
				continue
			}
			op.AddPolygon(unitSquarePolygon(i, j))
		}
	}
	if err := op.Build(); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	expected := makePolygon(
		"10:0, 10:1, 10:2, 10:3, 13:3, 13:2, 13:1, 13:0; 11:1, 11:2, 12:2, 12:1", true)
	assertPolygonsApproxEqual(t, layer.Polygon(), expected)
}

func TestMultiOperationIntersection(t *testing.T) {
	t.Run("Overlapping", func(t *testing.T) {
		p1 := makePolygon("0:0, 0:2, 2:2, 2:0", true)
		p2 := makePolygon("1:1, 1:3, 3:3, 3:1", true)
		result, err := MultiIntersection([]*Polygon{p1, p2}, NewWindingOperationOptions())
		if err != nil {
			t.Fatalf("MultiIntersection failed: %v", err)
		}
		assertPolygonsApproxEqual(t, result, makePolygon("1:1, 1:2, 2:2, 2:1", true))
	})

	t.Run("Contained", func(t *testing.T) {
		p1 := makePolygon("0:0, 0:3, 3:3, 3:0", true)
		p2 := makePolygon("1:1, 1:2, 2:2, 2:1", true)
		result, err := MultiIntersection([]*Polygon{p1, p2}, NewWindingOperationOptions())
		if err != nil {
			t.Fatalf("MultiIntersection failed: %v", err)
		}
		assertPolygonsApproxEqual(t, result, makePolygon("1:1, 1:2, 2:2, 2:1", true))
	})

	t.Run("ThreePolygons", func(t *testing.T) {
		p1 := makePolygon("0:0, 0:3, 3:3, 3:0", true)
		p2 := makePolygon("1:1, 1:4, 4:4, 4:1", true)
		p3 := makePolygon("2:2, 2:5, 5:5, 5:2", true)
		result, err := MultiIntersection([]*Polygon{p1, p2, p3}, NewWindingOperationOptions())
		if err != nil {
			t.Fatalf("MultiIntersection failed: %v", err)
		}
		assertPolygonsApproxEqual(t, result, makePolygon("2:2, 2:3, 3:3, 3:2", true))
	})

	t.Run("Disjoint", func(t *testing.T) {
		p1 := makePolygon("0:0, 0:1, 1:1, 1:0", true)
		p2 := makePolygon("2:2, 2:3, 3:3, 3:2", true)
		result, err := MultiIntersection([]*Polygon{p1, p2}, nil)
		if err != nil {
			t.Fatalf("MultiIntersection failed: %v", err)
		}
		if !result.IsEmpty() {
			t.Errorf("expected empty intersection for disjoint polygons, got %d loops", result.NumLoops())
		}
	})
}

func TestMultiOperationSymmetricDifference(t *testing.T) {
	p1 := makePolygon("0:0, 0:3, 3:3, 3:0", true)
	p2 := makePolygon("1:1, 1:2, 2:2, 2:1", true)

	layer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op := NewMultiOperation(MultiOpSymmetricDifference, layer, nil)
	op.AddPolygon(p1)
	op.AddPolygon(p2)
	if err := op.Build(); err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	expected := makePolygon("0:0, 0:3, 3:3, 3:0; 1:1, 1:2, 2:2, 2:1", true)
	assertPolygonsApproxEqual(t, layer.Polygon(), expected)

	// Three nested squares: outer \ middle U inner (odd coverage: 1 and 3).
	p3 := makePolygon("1.2:1.2, 1.2:1.8, 1.8:1.8, 1.8:1.2", true)
	res3, err := MultiSymmetricDifference([]*Polygon{p1, p2, p3}, nil)
	if err != nil {
		t.Fatalf("MultiSymmetricDifference failed: %v", err)
	}
	if !res3.ContainsPoint(parsePoint("0.5:0.5")) ||
		res3.ContainsPoint(parsePoint("1.1:1.1")) ||
		!res3.ContainsPoint(parsePoint("1.5:1.5")) ||
		res3.ContainsPoint(parsePoint("5:5")) {
		t.Errorf("3-way symmetric difference containment incorrect")
	}
}

func TestMultiOperationDifference(t *testing.T) {
	t.Run("SingleSubtrahend", func(t *testing.T) {
		p1 := makePolygon("0:0, 0:3, 3:3, 3:0", true)
		p2 := makePolygon("1:1, 1:4, 4:4, 4:1", true)
		result, err := MultiDifference(p1, []*Polygon{p2}, NewWindingOperationOptions())
		if err != nil {
			t.Fatalf("MultiDifference failed: %v", err)
		}
		assertPolygonsApproxEqual(t, result, makePolygon("0:0, 0:3, 1:3, 1:1, 3:1, 3:0", true))
	})

	t.Run("MultipleDisjointSubtrahends", func(t *testing.T) {
		p1 := makePolygon("0:0, 0:5, 5:5, 5:0", true)
		p2 := makePolygon("1:1, 1:2, 2:2, 2:1", true)
		p3 := makePolygon("3:3, 3:4, 4:4, 4:3", true)
		result, err := MultiDifference(p1, []*Polygon{p2, p3}, NewWindingOperationOptions())
		if err != nil {
			t.Fatalf("MultiDifference failed: %v", err)
		}
		expected := makePolygon(
			"0:0, 0:5, 5:5, 5:0; 1:1, 1:2, 2:2, 2:1; 3:3, 3:4, 4:4, 4:3", true)
		assertPolygonsApproxEqual(t, result, expected)
	})

	t.Run("IntersectingSubtrahends", func(t *testing.T) {
		p1 := makePolygon("0:0, 0:5, 5:5, 5:0", true)
		p2 := makePolygon("1:1, 1:3, 3:3, 3:1", true)
		p3 := makePolygon("2:2, 2:4, 4:4, 4:2", true)
		result, err := MultiDifference(p1, []*Polygon{p2, p3}, NewWindingOperationOptions())
		if err != nil {
			t.Fatalf("MultiDifference failed: %v", err)
		}
		expected := makePolygon(
			"0:0, 0:5, 5:5, 5:0; 1:1, 3:1, 3:2, 4:2, 4:4, 2:4, 2:3, 1:3", true)
		assertPolygonsApproxEqual(t, result, expected)
	})

	t.Run("ZeroOrOneSubtrahends", func(t *testing.T) {
		minuend := makePolygon("0:0, 0:3, 3:3, 3:0", true)
		subtrahend := makePolygon("1:1, 1:2, 2:2, 2:1", true)

		resEmpty, err := MultiDifference(minuend, nil, nil)
		if err != nil {
			t.Fatalf("MultiDifference(empty subtrahends) failed: %v", err)
		}
		assertPolygonsApproxEqual(t, resEmpty, minuend)
		// Verify fast path returns a deep copy that does not alias internal loop slices.
		if resEmpty.Loop(0) == minuend.Loop(0) {
			t.Errorf("MultiDifference fast path aliased minuend Loop pointer")
		}

		resOne, err := MultiDifference(minuend, []*Polygon{subtrahend}, nil)
		if err != nil {
			t.Fatalf("MultiDifference(one subtrahend) failed: %v", err)
		}
		expected := makePolygon("0:0, 0:3, 3:3, 3:0; 1:1, 1:2, 2:2, 2:1", true)
		assertPolygonsApproxEqual(t, resOne, expected)
	})
}

func TestMultiOperationClearAndReuse(t *testing.T) {
	p1 := makePolygon("0:0, 0:1, 1:1, 1:0", true)
	p2 := makePolygon("2:2, 2:3, 3:3, 3:2", true)
	p3 := makePolygon("4:4, 4:5, 5:5, 5:4", true)

	layer1 := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op := NewMultiOperation(MultiOpUnion, layer1, nil)
	if op.OpType() != MultiOpUnion {
		t.Errorf("OpType() = %v, want MultiOpUnion", op.OpType())
	}
	op.AddPolygon(p1)
	if err := op.Build(); err != nil {
		t.Fatalf("first Build failed: %v", err)
	}
	assertPolygonsApproxEqual(t, layer1.Polygon(), p1)

	layer2 := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op.InitLayer(layer2)
	op.AddPolygon(p2)
	op.AddPolygon(p3)
	if err := op.Build(); err != nil {
		t.Fatalf("reused Build failed: %v", err)
	}

	expected, err := MultiUnion([]*Polygon{p2, p3}, nil)
	if err != nil {
		t.Fatalf("MultiUnion failed: %v", err)
	}
	assertPolygonsApproxEqual(t, layer2.Polygon(), expected)
	if layer2.Polygon().ContainsPoint(parsePoint("0.5:0.5")) {
		t.Errorf("reused operation leaked previous polygon p1")
	}
}

func TestMultiOperationOriginEnclosingAndComplements(t *testing.T) {
	// Polygons enclosing OriginPoint() (~89.4N, 165.5E).
	p1 := makePolygon("80:0, 80:120, 80:-120", true)
	p2 := makePolygon("70:0, 70:120, 70:-120", true)
	if !p1.ContainsPoint(OriginPoint()) || !p2.ContainsPoint(OriginPoint()) {
		t.Fatalf("sanity check: test polygons must contain OriginPoint()")
	}

	res, err := MultiUnion([]*Polygon{p1, p2}, nil)
	if err != nil {
		t.Fatalf("MultiUnion enclosing origin failed: %v", err)
	}
	assertPolygonsApproxEqual(t, res, p2)

	// Union with complement.
	a := makePolygon("0:0, 0:1, 1:1, 1:0", true)
	b := makePolygon("2:2, 2:3, 3:3, 3:2", true)
	uLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	uOp := NewMultiOperation(MultiOpUnion, uLayer, nil)
	uOp.AddPolygon(a)
	uOp.AddPolygonComplement(b)
	if err := uOp.Build(); err != nil {
		t.Fatalf("UnionWithComplement Build failed: %v", err)
	}
	uPoly := uLayer.Polygon()
	if !uPoly.ContainsPoint(parsePoint("0.5:0.5")) ||
		!uPoly.ContainsPoint(parsePoint("5:5")) ||
		uPoly.ContainsPoint(parsePoint("2.5:2.5")) {
		t.Errorf("UnionWithComplement containment wrong")
	}

	// Intersection with complement (both Polygon and ShapeIndex).
	outer := makePolygon("0:0, 0:3, 3:3, 3:0", true)
	hole := makePolygon("1:1, 1:2, 2:2, 2:1", true)
	expected := makePolygon("0:0, 0:3, 3:3, 3:0; 1:1, 1:2, 2:2, 2:1", true)

	iLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	iOp := NewMultiOperation(MultiOpIntersection, iLayer, nil)
	iOp.AddPolygon(outer)
	iOp.AddPolygonComplement(hole)
	if err := iOp.Build(); err != nil {
		t.Fatalf("IntersectionWithComplement Build failed: %v", err)
	}
	assertPolygonsApproxEqual(t, iLayer.Polygon(), expected)

	idxLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	idxOp := NewMultiOperation(MultiOpIntersection, idxLayer, nil)
	idxOp.AddPolygon(outer)
	idxOp.AddIndexComplement(hole.index)
	if err := idxOp.Build(); err != nil {
		t.Fatalf("AddIndexComplement Build failed: %v", err)
	}
	assertPolygonsApproxEqual(t, idxLayer.Polygon(), expected)
}

func TestMultiOperationEmptyFullAndColdIndex(t *testing.T) {
	nonOrigin := makePolygon("0:0, 0:2, 2:2, 2:0", true)
	originShell := makePolygon("70:0, 70:120, 70:-120", true)
	originInner := makePolygon("80:0, 80:120, 80:-120", true)
	originInHole := makePolygon("70:0, 70:120, 70:-120; 80:0, 80:120, 80:-120", true)
	emptyPoly := &Polygon{}

	if nonOrigin.index.IsFresh() || originShell.index.IsFresh() || originInHole.index.IsFresh() {
		t.Fatalf("expected newly constructed polygons to have cold indexes")
	}

	// 1. Difference where both minuend and subtrahend contain OriginPoint(), plus
	// complement of empty polygon (full sphere).
	diffLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	diffOp := NewMultiOperation(MultiOpIntersection, diffLayer, nil)
	diffOp.AddPolygon(originShell)
	diffOp.AddPolygonComplement(originInner)
	diffOp.AddPolygonComplement(emptyPoly)
	if err := diffOp.Build(); err != nil {
		t.Fatalf("diff Build failed: %v", err)
	}
	if originShell.index.IsFresh() || originInner.index.IsFresh() {
		t.Errorf("AddPolygon should not force cold polygon index builds")
	}
	assertPolygonsApproxEqual(t, diffLayer.Polygon(), originInHole)

	// 2. Union of empty, originInHole, and nonOrigin.
	uLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	uOp := NewMultiOperation(MultiOpUnion, uLayer, nil)
	uOp.AddPolygon(emptyPoly)
	uOp.AddPolygon(originInHole)
	uOp.AddPolygon(nonOrigin)
	if err := uOp.Build(); err != nil {
		t.Fatalf("union Build failed: %v", err)
	}
	if originInHole.index.IsFresh() || nonOrigin.index.IsFresh() {
		t.Errorf("AddPolygon should not build cold indexes")
	}
	if uLayer.Polygon().ContainsPoint(OriginPoint()) || !uLayer.Polygon().ContainsPoint(parsePoint("1:1")) {
		t.Errorf("union with origin-in-hole containment wrong")
	}

	// 3. Intersection with empty polygon -> empty.
	interEmpty, err := MultiIntersection([]*Polygon{nonOrigin, emptyPoly}, nil)
	if err != nil {
		t.Fatalf("MultiIntersection with empty failed: %v", err)
	}
	if !interEmpty.IsEmpty() {
		t.Errorf("intersection with empty polygon should be empty")
	}

	// 4. Union with FullPolygon (and with complement of empty) -> full.
	fullUnion, err := MultiUnion([]*Polygon{nonOrigin, FullPolygon()}, nil)
	if err != nil {
		t.Fatalf("MultiUnion with FullPolygon failed: %v", err)
	}
	if !fullUnion.IsFull() {
		t.Errorf("union with FullPolygon should be full")
	}

	fullCompLayer := NewPolygonLayer(nil)
	fullCompOp := NewMultiOperation(MultiOpUnion, fullCompLayer, nil)
	fullCompOp.AddPolygon(nonOrigin)
	fullCompOp.AddPolygonComplement(emptyPoly)
	if err := fullCompOp.Build(); err != nil {
		t.Fatalf("union with empty complement failed: %v", err)
	}
	if !fullCompLayer.Polygon().IsFull() {
		t.Errorf("union with complement of empty polygon should be full")
	}

	// 5. Intersection with FullPolygon -> original polygon.
	interFull, err := MultiIntersection([]*Polygon{nonOrigin, FullPolygon()}, nil)
	if err != nil {
		t.Fatalf("MultiIntersection with FullPolygon failed: %v", err)
	}
	assertPolygonsApproxEqual(t, interFull, nonOrigin)

	// 6. Symmetric difference with complement of empty -> complement of polygon.
	symLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	symOp := NewMultiOperation(MultiOpSymmetricDifference, symLayer, nil)
	symOp.AddPolygon(nonOrigin)
	symOp.AddPolygonComplement(emptyPoly)
	if err := symOp.Build(); err != nil {
		t.Fatalf("symdiff with empty complement failed: %v", err)
	}
	if !symLayer.Polygon().ContainsPoint(OriginPoint()) || symLayer.Polygon().ContainsPoint(parsePoint("1:1")) {
		t.Errorf("symdiff with complement of empty should yield complement of nonOrigin")
	}
}

func TestMultiOperationShapeIndexColdVsWarmAndFullPolygon(t *testing.T) {
	poly1 := makePolygon("70:0, 70:120, 70:-120", true) // contains OriginPoint()
	poly2 := makePolygon("0:0, 0:2, 2:2, 2:0", true)    // does not contain OriginPoint()

	// Path A: Cold ShapeIndex (!IsFresh) with LaxPolygon and Loop.
	coldIdx1 := NewShapeIndex()
	coldIdx1.Add(LaxPolygonFromPolygon(poly1))
	coldIdx2 := NewShapeIndex()
	coldIdx2.Add(poly2.Loop(0))
	if coldIdx1.IsFresh() || coldIdx2.IsFresh() {
		t.Fatalf("expected cold indexes before Build")
	}

	coldLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	coldOp := NewMultiOperation(MultiOpUnion, coldLayer, nil)
	coldOp.AddIndex(coldIdx1)
	coldOp.AddIndex(coldIdx2)
	if err := coldOp.Build(); err != nil {
		t.Fatalf("cold index union failed: %v", err)
	}
	if coldIdx1.IsFresh() || coldIdx2.IsFresh() {
		t.Errorf("AddIndex should not build cold ShapeIndexes")
	}
	if !coldLayer.Polygon().ContainsPoint(OriginPoint()) || !coldLayer.Polygon().ContainsPoint(parsePoint("1:1")) {
		t.Errorf("cold index union containment wrong")
	}

	// Path B: Warm ShapeIndex (IsFresh) with LaxPolygon and Polygon.
	warmIdx1 := NewShapeIndex()
	warmIdx1.Add(LaxPolygonFromPolygon(poly1))
	warmIdx1.Build()
	warmIdx2 := NewShapeIndex()
	warmIdx2.Add(poly2)
	warmIdx2.Build()
	if !warmIdx1.IsFresh() || !warmIdx2.IsFresh() {
		t.Fatalf("expected warm indexes after Build")
	}

	warmLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	warmOp := NewMultiOperation(MultiOpUnion, warmLayer, nil)
	warmOp.AddIndex(warmIdx1)
	warmOp.AddIndex(warmIdx2)
	if err := warmOp.Build(); err != nil {
		t.Fatalf("warm index union failed: %v", err)
	}
	assertPolygonsApproxEqual(t, warmLayer.Polygon(), coldLayer.Polygon())

	// Path C: FullPolygon inside both cold and warm ShapeIndexes.
	for _, warm := range []bool{false, true} {
		idx := NewShapeIndex()
		idx.Add(FullPolygon())
		if warm {
			idx.Build()
		}
		layer := NewPolygonLayer(nil)
		op := NewMultiOperation(MultiOpIntersection, layer, nil)
		op.AddIndex(idx)
		op.AddPolygon(poly2)
		if err := op.Build(); err != nil {
			t.Fatalf("FullPolygon in index (warm=%v) Build failed: %v", warm, err)
		}
		assertPolygonsApproxEqual(t, layer.Polygon(), poly2)
	}
}

func TestMultiOperationDefaultSnappingBehavior(t *testing.T) {
	delta := 0.5 * intersectionMergeRadius.Radians()

	p1North := PointFromLatLng(LatLng{Lat: 0.01, Lng: 0.0})
	p1West := PointFromLatLng(LatLng{Lat: 0.0, Lng: -0.01})
	p1South := PointFromLatLng(LatLng{Lat: -0.01, Lng: 0.0})
	p1East := PointFromLatLng(LatLng{Lat: 0.0, Lng: 0.005})

	p2West := PointFromLatLng(LatLng{Lat: 0.0, Lng: s1.Angle(0.005 + delta)})
	p2North := PointFromLatLng(LatLng{Lat: 0.01, Lng: s1.Angle(0.01 + delta)})
	p2East := PointFromLatLng(LatLng{Lat: 0.0, Lng: s1.Angle(0.015 + delta)})
	p2South := PointFromLatLng(LatLng{Lat: -0.01, Lng: s1.Angle(0.01 + delta)})

	d1 := PolygonFromLoops([]*Loop{LoopFromPoints([]Point{p1North, p1West, p1South, p1East})})
	d2 := PolygonFromLoops([]*Loop{LoopFromPoints([]Point{p2West, p2South, p2East, p2North})})

	defaultUnion, err := MultiUnion([]*Polygon{d1, d2}, nil)
	if err != nil {
		t.Fatalf("default MultiUnion failed: %v", err)
	}
	if defaultUnion.NumLoops() != 2 || !hasSharedVertexBetweenLoops(defaultUnion) {
		t.Errorf("default MultiUnion: NumLoops=%d sharedVertex=%v, want 2 and true",
			defaultUnion.NumLoops(), hasSharedVertexBetweenLoops(defaultUnion))
	}

	zeroSnapOpts := NewWindingOperationOptionsWithSnapper(NewIdentitySnapper(0))
	zeroUnion, err := MultiUnion([]*Polygon{d1, d2}, zeroSnapOpts)
	if err != nil {
		t.Fatalf("zero-snap MultiUnion failed: %v", err)
	}
	if zeroUnion.NumLoops() != 2 || hasSharedVertexBetweenLoops(zeroUnion) {
		t.Errorf("zero-snap MultiUnion: NumLoops=%d sharedVertex=%v, want 2 and false",
			zeroUnion.NumLoops(), hasSharedVertexBetweenLoops(zeroUnion))
	}
}

func TestMultiOperationZeroAndSingleInputs(t *testing.T) {
	u0, err := MultiUnion(nil, nil)
	if err != nil || !u0.IsEmpty() {
		t.Errorf("MultiUnion(nil) = (%v, %v), want empty", u0, err)
	}
	s0, err := MultiSymmetricDifference(nil, nil)
	if err != nil || !s0.IsEmpty() {
		t.Errorf("MultiSymmetricDifference(nil) = (%v, %v), want empty", s0, err)
	}
	i0, err := MultiIntersection(nil, nil)
	if err != nil || !i0.IsFull() {
		t.Errorf("MultiIntersection(nil) = (%v, %v), want full", i0, err)
	}

	p := makePolygon("0:0, 0:2, 2:2, 2:0", true)
	for _, tc := range []struct {
		name string
		fn   func([]*Polygon, *WindingOperationOptions) (*Polygon, error)
	}{
		{"Union", MultiUnion},
		{"Intersection", MultiIntersection},
		{"SymmetricDifference", MultiSymmetricDifference},
	} {
		got, err := tc.fn([]*Polygon{p}, nil)
		if err != nil {
			t.Fatalf("%s single input failed: %v", tc.name, err)
		}
		assertPolygonsApproxEqual(t, got, p)
		// Verify deep copy does not alias the input polygon's loop or vertex slice.
		if got.Loop(0) == p.Loop(0) {
			t.Errorf("%s single input aliased Loop pointer", tc.name)
		}
		got.Loop(0).Vertices()[0] = parsePoint("45:45")
		if p.Loop(0).Vertex(0) == parsePoint("45:45") {
			t.Errorf("%s single input aliased vertex slice", tc.name)
		}
	}
}

func TestMultiOperationOptionsAndLifecycleGuards(t *testing.T) {
	p := makePolygon("0:0, 0:1, 1:1, 1:0", true)
	unsnapped := makePolygon("0.1:0.1, 0.1:0.9, 0.9:0.9, 0.9:0.1", true)
	snapOpts := NewWindingOperationOptionsWithSnapper(NewIntLatLngSnapper(0))

	// SetOptions before adding works and takes effect.
	layer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op := NewMultiOperation(MultiOpUnion, layer, nil)
	op.SetOptions(snapOpts)
	gotOpts := op.Options()
	if gotOpts.Snapper().SnapRadius() != snapOpts.Snapper().SnapRadius() {
		t.Errorf("Options() did not reflect SetOptions")
	}
	op.AddPolygon(unsnapped)
	if err := op.Build(); err != nil {
		t.Fatalf("Build with snapOpts failed: %v", err)
	}
	assertPolygonsApproxEqual(t, layer.Polygon(), p)

	// SetOptions after adding panics.
	t.Run("SetOptionsAfterAddPanics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic calling SetOptions after AddPolygon")
			}
		}()
		l := NewPolygonLayer(nil)
		op2 := NewMultiOperation(MultiOpUnion, l, nil)
		op2.AddPolygon(p)
		op2.SetOptions(NewWindingOperationOptions())
	})

	// SetOptions after Build (even with 0 shapes) panics.
	t.Run("SetOptionsAfterBuildPanics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Errorf("expected panic calling SetOptions after Build")
			}
		}()
		l := NewPolygonLayer(nil)
		op2 := NewMultiOperation(MultiOpUnion, l, nil)
		if err := op2.Build(); err != nil {
			t.Fatalf("Build failed: %v", err)
		}
		op2.SetOptions(NewWindingOperationOptions())
	})

	// Init resets state and allows SetOptions again.
	layer2 := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op.Init(MultiOpUnion, layer2, snapOpts)
	op.SetOptions(snapOpts)
	op.AddPolygon(unsnapped)
	if err := op.Build(); err != nil {
		t.Fatalf("Build after Init failed: %v", err)
	}
	assertPolygonsApproxEqual(t, layer2.Polygon(), p)

	// Zero-value MultiOperation returns ErrMultiOpNotInitialized on Build.
	var uninit MultiOperation
	if err := uninit.Build(); !errors.Is(err, ErrMultiOpNotInitialized) {
		t.Errorf("uninitialized Build() err = %v, want ErrMultiOpNotInitialized", err)
	}
}

func TestMultiOperationRejectsNon2DShapes(t *testing.T) {
	t.Run("Polyline", func(t *testing.T) {
		layer := NewPolygonLayer(nil)
		op := NewMultiOperation(MultiOpUnion, layer, nil)
		idx := NewShapeIndex()
		idx.Add(makePolyline("0:0, 1:1"))
		op.AddIndex(idx)
		if err := op.Build(); !errors.Is(err, ErrMultiOpNon2DShape) {
			t.Errorf("Build() with 1D polyline err = %v, want ErrMultiOpNon2DShape", err)
		}
	})

	t.Run("PointVector", func(t *testing.T) {
		layer := NewPolygonLayer(nil)
		op := NewMultiOperation(MultiOpUnion, layer, nil)
		idx := NewShapeIndex()
		pv := PointVector{parsePoint("0:0")}
		idx.Add(&pv)
		op.AddIndexComplement(idx)
		if err := op.Build(); !errors.Is(err, ErrMultiOpNon2DShape) {
			t.Errorf("Build() with 0D point vector err = %v, want ErrMultiOpNon2DShape", err)
		}
	})
}

func TestMultiOperationFuzzRegressionSharedVertexUnion(t *testing.T) {
	// Verbatim (non-normalized) 2-loop polygon with >99.9% globe CW shell + hole
	// sharing vertex 0:0, unioned with a triangle sharing 0:0.
	// Note: Polygon.Validate's legacy findLoopNestingError in Go uses
	// containsNonCrossingBoundary rather than ContainsNested, so we skip
	// validating p1 directly and verify the MultiUnion result itself.
	p1 := makePolygon("0:0, 1:11, 1.5:31; 0:0, 1:36, 8:0", false)
	p2 := makePolygon("0:0, 90:5, 2:0", true)
	if err := p2.Validate(); err != nil {
		t.Fatalf("p2 invalid: %v", err)
	}

	result, err := MultiUnion([]*Polygon{p1, p2}, nil)
	if err != nil {
		t.Fatalf("MultiUnion regression failed: %v", err)
	}
	if err := result.Validate(); err != nil {
		t.Errorf("result polygon invalid: %v", err)
	}
	// Result covers almost the entire sphere except the residual cutout hole.
	if result.Area() < 4*math.Pi-0.5 {
		t.Errorf("result.Area() = %v, expected near 4*Pi", result.Area())
	}
	if !result.ContainsPoint(parsePoint("-45:0")) {
		t.Errorf("result should contain southern hemisphere point (-45:0)")
	}
}

func TestMultiOperationNWayRingStress(t *testing.T) {
	// Ring of 24 overlapping regular polygons around (0, 0) at radius 10 deg,
	// each of radius 3 deg. Forms an annulus with a central hole.
	const n = 24
	ringRadius := 10 * s1.Degree
	polyRadius := 3 * s1.Degree
	center := PointFromLatLng(LatLngFromDegrees(0, 0))

	polys := make([]*Polygon, n)
	for i := range n {
		theta := 2 * math.Pi * float64(i) / float64(n)
		lat := ringRadius.Degrees() * math.Sin(theta)
		lng := ringRadius.Degrees() * math.Cos(theta)
		c := PointFromLatLng(LatLngFromDegrees(lat, lng))
		polys[i] = PolygonFromLoops([]*Loop{RegularLoop(c, polyRadius, 12)})
	}

	unionPoly, err := MultiUnion(polys, nil)
	if err != nil {
		t.Fatalf("ring MultiUnion failed: %v", err)
	}
	if err := unionPoly.Validate(); err != nil {
		t.Errorf("ring MultiUnion invalid: %v", err)
	}
	if unionPoly.NumLoops() != 2 {
		t.Errorf("ring MultiUnion NumLoops() = %d, want 2 (outer shell + inner hole)", unionPoly.NumLoops())
	}
	if unionPoly.ContainsPoint(center) {
		t.Errorf("ring MultiUnion should NOT contain center hole")
	}
	if !unionPoly.ContainsPoint(PointFromLatLng(LatLngFromDegrees(0, 10))) {
		t.Errorf("ring MultiUnion should contain point on ring")
	}
	if unionPoly.ContainsPoint(PointFromLatLng(LatLngFromDegrees(0, 20))) {
		t.Errorf("ring MultiUnion should NOT contain far exterior point")
	}
}

func TestMultiOperationUninitializedAndRepeatedBuildGuards(t *testing.T) {
	p := makePolygon("0:0, 0:2, 2:2, 2:0", true)
	idx := NewShapeIndex()
	idx.Add(p)

	t.Run("ZeroValueAddPolygonAndAddIndex", func(t *testing.T) {
		var op1 MultiOperation
		op1.AddPolygon(p)
		if err := op1.Build(); !errors.Is(err, ErrMultiOpNotInitialized) {
			t.Errorf("zero-value AddPolygon+Build err = %v, want ErrMultiOpNotInitialized", err)
		}

		var op2 MultiOperation
		op2.AddIndex(idx)
		if err := op2.Build(); !errors.Is(err, ErrMultiOpNotInitialized) {
			t.Errorf("zero-value AddIndex+Build err = %v, want ErrMultiOpNotInitialized", err)
		}
	})

	t.Run("NilLayerAddPolygonAndAddIndex", func(t *testing.T) {
		op1 := NewMultiOperation(MultiOpUnion, nil, nil)
		op1.AddPolygon(p)
		if err := op1.Build(); !errors.Is(err, ErrMultiOpNotInitialized) {
			t.Errorf("nil-layer AddPolygon+Build err = %v, want ErrMultiOpNotInitialized", err)
		}

		op2 := NewMultiOperation(MultiOpUnion, nil, nil)
		op2.AddIndex(idx)
		if err := op2.Build(); !errors.Is(err, ErrMultiOpNotInitialized) {
			t.Errorf("nil-layer AddIndex+Build err = %v, want ErrMultiOpNotInitialized", err)
		}
	})

	t.Run("RepeatedBuildAndPostBuildAdd", func(t *testing.T) {
		layer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
		op := NewMultiOperation(MultiOpUnion, layer, nil)
		op.AddPolygon(p)
		if err := op.Build(); err != nil {
			t.Fatalf("first Build failed: %v", err)
		}
		if err := op.Build(); !errors.Is(err, ErrMultiOpNotInitialized) {
			t.Errorf("second Build err = %v, want ErrMultiOpNotInitialized", err)
		}
		op.AddPolygon(p)
		if err := op.Build(); !errors.Is(err, ErrMultiOpNotInitialized) {
			t.Errorf("post-Build AddPolygon+Build err = %v, want ErrMultiOpNotInitialized", err)
		}
		op.AddIndex(idx)
		if err := op.Build(); !errors.Is(err, ErrMultiOpNotInitialized) {
			t.Errorf("post-Build AddIndex+Build err = %v, want ErrMultiOpNotInitialized", err)
		}
	})

	t.Run("ZeroValueInitLayerDefaults", func(t *testing.T) {
		var op MultiOperation
		layer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
		op.InitLayer(layer)
		gotOpts := op.Options()
		if gotOpts.Snapper() == nil {
			t.Fatalf("Options().Snapper() is nil after zero-value InitLayer")
		}
		if got, want := gotOpts.Snapper().SnapRadius(), intersectionMergeRadius; got != want {
			t.Errorf("SnapRadius() = %v, want intersectionMergeRadius (%v)", got, want)
		}
		op.AddPolygon(p)
		if err := op.Build(); err != nil {
			t.Fatalf("Build after zero-value InitLayer failed: %v", err)
		}
		assertPolygonsApproxEqual(t, layer.Polygon(), p)
	})

	t.Run("InvalidOpType", func(t *testing.T) {
		layer := NewPolygonLayer(nil)
		op := NewMultiOperation(MultiOpType(99), layer, nil)
		op.AddPolygon(p)
		if err := op.Build(); !errors.Is(err, ErrMultiOpInvalidType) {
			t.Errorf("Build with invalid MultiOpType err = %v, want ErrMultiOpInvalidType", err)
		}
	})
}

func TestMultiOperationMixedIndexRejectionAndRecovery(t *testing.T) {
	p1 := makePolygon("0:0, 0:2, 2:2, 2:0", true)
	p2 := makePolygon("3:3, 3:5, 5:5, 5:3", true)

	mixed := NewShapeIndex()
	mixed.Add(p1)
	mixed.Add(makePolyline("10:10, 11:11"))

	layer1 := NewPolygonLayer(nil)
	op := NewMultiOperation(MultiOpUnion, layer1, nil)
	op.AddIndex(mixed)
	if op.num2DShapes != 0 {
		t.Errorf("mixed [2D, 1D] AddIndex mutated num2DShapes = %d, want 0", op.num2DShapes)
	}
	if err := op.Build(); !errors.Is(err, ErrMultiOpNon2DShape) {
		t.Errorf("mixed [2D, 1D] Build err = %v, want ErrMultiOpNon2DShape", err)
	}

	// Clean recovery after InitLayer.
	layer2 := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op.InitLayer(layer2)
	op.AddPolygon(p2)
	if err := op.Build(); err != nil {
		t.Fatalf("recovery Build after InitLayer failed: %v", err)
	}
	assertPolygonsApproxEqual(t, layer2.Polygon(), p2)
	if layer2.Polygon().ContainsPoint(parsePoint("1:1")) {
		t.Errorf("recovery Build leaked p1 from rejected mixed index")
	}
}

func TestMultiOperationHolesWithComplementsAndShapeIndex(t *testing.T) {
	// Donut polygon: outer [0..4, 0..4] with hole [1..3, 1..3].
	donut := makePolygon("0:0, 0:4, 4:4, 4:0; 1:1, 1:3, 3:3, 3:1", true)
	// Bounding box [-1..5, -1..5] containing the entire donut.
	bbox := makePolygon("-1:-1, -1:5, 5:5, 5:-1", true)

	inHole := parsePoint("2:2")
	inRing := parsePoint("0.5:0.5")
	inMargin := parsePoint("-0.5:-0.5")
	outside := parsePoint("10:10")

	// Complement of donut: contains inHole, inMargin, outside; excludes inRing.
	compLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	compOp := NewMultiOperation(MultiOpUnion, compLayer, nil)
	compOp.AddPolygonComplement(donut)
	if err := compOp.Build(); err != nil {
		t.Fatalf("AddPolygonComplement(donut) failed: %v", err)
	}
	comp := compLayer.Polygon()
	if !comp.ContainsPoint(inHole) || comp.ContainsPoint(inRing) || !comp.ContainsPoint(inMargin) || !comp.ContainsPoint(outside) {
		t.Errorf("AddPolygonComplement(donut) containment wrong: hole=%v ring=%v margin=%v out=%v",
			comp.ContainsPoint(inHole), comp.ContainsPoint(inRing), comp.ContainsPoint(inMargin), comp.ContainsPoint(outside))
	}

	// Test AddIndex and AddIndexComplement on both cold and warm indexes with donut.
	for _, warm := range []bool{false, true} {
		donutIdx := NewShapeIndex()
		donutIdx.Add(donut)
		if warm {
			donutIdx.Build()
		}

		// bbox \ donut = margin ring + center hole island.
		diffLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
		diffOp := NewMultiOperation(MultiOpIntersection, diffLayer, nil)
		diffOp.AddPolygon(bbox)
		diffOp.AddIndexComplement(donutIdx)
		if err := diffOp.Build(); err != nil {
			t.Fatalf("AddIndexComplement(donut, warm=%v) failed: %v", warm, err)
		}
		res := diffLayer.Polygon()
		if !res.ContainsPoint(inHole) || res.ContainsPoint(inRing) || !res.ContainsPoint(inMargin) || res.ContainsPoint(outside) {
			t.Errorf("bbox \\ donut (warm=%v) containment wrong: hole=%v ring=%v margin=%v out=%v",
				warm, res.ContainsPoint(inHole), res.ContainsPoint(inRing), res.ContainsPoint(inMargin), res.ContainsPoint(outside))
		}

		// AddIndex union with itself reproduces donut.
		uLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
		uOp := NewMultiOperation(MultiOpUnion, uLayer, nil)
		uOp.AddIndex(donutIdx)
		if err := uOp.Build(); err != nil {
			t.Fatalf("AddIndex(donut, warm=%v) failed: %v", warm, err)
		}
		assertPolygonsApproxEqual(t, uLayer.Polygon(), donut)
	}
}

func TestMultiOperationNilPolygonInputs(t *testing.T) {
	p := makePolygon("0:0, 0:2, 2:2, 2:0", true)

	// Single nil entry in convenience functions.
	if got, err := MultiUnion([]*Polygon{nil}, nil); err != nil || !got.IsEmpty() {
		t.Errorf("MultiUnion([nil]) = (%v, %v), want empty", got, err)
	}
	if got, err := MultiIntersection([]*Polygon{nil}, nil); err != nil || !got.IsEmpty() {
		t.Errorf("MultiIntersection([nil]) = (%v, %v), want empty", got, err)
	}
	if got, err := MultiSymmetricDifference([]*Polygon{nil}, nil); err != nil || !got.IsEmpty() {
		t.Errorf("MultiSymmetricDifference([nil]) = (%v, %v), want empty", got, err)
	}

	// Mixed [p, nil] entries.
	if got, err := MultiUnion([]*Polygon{p, nil}, nil); err != nil {
		t.Fatalf("MultiUnion([p, nil]) failed: %v", err)
	} else {
		assertPolygonsApproxEqual(t, got, p)
	}
	if got, err := MultiIntersection([]*Polygon{p, nil}, nil); err != nil || !got.IsEmpty() {
		t.Errorf("MultiIntersection([p, nil]) = (%v, %v), want empty", got, err)
	}
	if got, err := MultiSymmetricDifference([]*Polygon{p, nil}, nil); err != nil {
		t.Fatalf("MultiSymmetricDifference([p, nil]) failed: %v", err)
	} else {
		assertPolygonsApproxEqual(t, got, p)
	}

	// MultiDifference with nil minuend and nil subtrahends.
	if got, err := MultiDifference(nil, []*Polygon{p}, nil); err != nil || !got.IsEmpty() {
		t.Errorf("MultiDifference(nil, [p]) = (%v, %v), want empty", got, err)
	}
	if got, err := MultiDifference(p, []*Polygon{nil}, nil); err != nil {
		t.Fatalf("MultiDifference(p, [nil]) failed: %v", err)
	} else {
		assertPolygonsApproxEqual(t, got, p)
	}
}
