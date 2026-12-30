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
	"testing"

	"github.com/golang/geo/s1"
)

func TestFindPolygonDegeneracies(t *testing.T) {
	// Outer CCW loop around (0:0) radius 10 deg, containing:
	// - an interior degenerate point at (0:0) -> hole
	// - an interior sibling edge pair at (0:1)-(0:2) -> hole
	// - an exterior degenerate point at (30:30) -> shell
	// - an exterior sibling edge pair at (30:31)-(30:32) -> shell
	outer := RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 0)), 10*s1.Degree, 12)
	inPt := PointFromLatLng(LatLngFromDegrees(0, 0))
	in1 := PointFromLatLng(LatLngFromDegrees(0, 1))
	in2 := PointFromLatLng(LatLngFromDegrees(0, 2))
	outPt := PointFromLatLng(LatLngFromDegrees(30, 30))
	out1 := PointFromLatLng(LatLngFromDegrees(30, 31))
	out2 := PointFromLatLng(LatLngFromDegrees(30, 32))

	var gotDeg []PolygonDegeneracy
	var gotGraph *BuilderGraph
	var fullyDeg bool

	inspectLayer := &testDegeneracyInspectLayer{
		onBuild: func(g *BuilderGraph) error {
			gotGraph = g
			fullyDeg = IsFullyDegenerate(g)
			var err error
			gotDeg, err = FindPolygonDegeneracies(g)
			return err
		},
	}

	b := NewBuilder(nil)
	b.StartLayer(inspectLayer)
	b.AddLoop(outer)
	b.AddPoint(inPt)
	b.AddEdge(in1, in2)
	b.AddEdge(in2, in1)
	b.AddPoint(outPt)
	b.AddEdge(out1, out2)
	b.AddEdge(out2, out1)
	if err := b.Build(); err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	if fullyDeg {
		t.Errorf("IsFullyDegenerate = true, want false")
	}
	// Expect 6 degenerate edges: 1 inPt + 2 inSibling + 1 outPt + 2 outSibling.
	if len(gotDeg) != 6 {
		t.Fatalf("len(degeneracies) = %d, want 6", len(gotDeg))
	}
	holes, shells := 0, 0
	for _, d := range gotDeg {
		ed := gotGraph.Edge(d.EdgeID)
		v := gotGraph.Vertex(ed.Src)
		wantHole := outer.ContainsPoint(v)
		if d.IsHole != wantHole {
			t.Errorf("degeneracy at %v: IsHole=%v, want %v", LatLngFromPoint(v), d.IsHole, wantHole)
		}
		if d.IsHole {
			holes++
		} else {
			shells++
		}
	}
	if holes != 3 || shells != 3 {
		t.Errorf("holes=%d shells=%d, want 3 and 3", holes, shells)
	}

	// Fully degenerate full polygon: all degeneracies are holes.
	b2 := NewBuilder(nil)
	b2.StartLayer(inspectLayer)
	b2.AddPoint(outPt)
	b2.AddIsFullPolygonPredicate(IsFullPolygon(true))
	if err := b2.Build(); err != nil {
		t.Fatalf("full degenerate Build failed: %v", err)
	}
	if !fullyDeg {
		t.Errorf("IsFullyDegenerate = false, want true")
	}
	if len(gotDeg) != 1 || !gotDeg[0].IsHole {
		t.Errorf("full degenerate result = %+v, want 1 hole", gotDeg)
	}
}

type testDegeneracyInspectLayer struct {
	onBuild func(g *BuilderGraph) error
}

func (l *testDegeneracyInspectLayer) GraphOptions() BuilderGraphOptions {
	return NewBuilderGraphOptions(
		BuilderEdgeTypeDirected,
		DegenerateEdgesDiscardExcess,
		DuplicateEdgesKeep,
		SiblingPairsDiscardExcess,
	)
}

func (l *testDegeneracyInspectLayer) Build(g *BuilderGraph) error {
	return l.onBuild(g)
}

func TestNormalizeClosedSet(t *testing.T) {
	// Polygon with a degenerate point shell, a sibling-pair shell, and a degenerate
	// point hole; plus a point coincident with a polygon vertex (should be suppressed).
	outer := RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 0)), 8*s1.Degree, 8)
	holePt := PointFromLatLng(LatLngFromDegrees(0, 0))
	shellPt := PointFromLatLng(LatLngFromDegrees(25, 25))
	sib1 := PointFromLatLng(LatLngFromDegrees(-25, -25))
	sib2 := PointFromLatLng(LatLngFromDegrees(-25, -20))

	idx := NewShapeIndex()
	ptLayer := NewIndexedPointVectorLayer(idx, DuplicateEdgesMerge)
	plLayer := NewPolylineVectorLayer(&PolylineVectorLayerOptions{
		EdgeType:       BuilderEdgeTypeUndirected,
		DuplicateEdges: DuplicateEdgesMerge,
	})
	polyLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})

	normLayers := NormalizeClosedSet([3]BuilderLayer{ptLayer, plLayer, polyLayer}, nil)
	b := NewBuilder(nil)
	// Dim 0: point coincident with outer vertex (should be suppressed).
	b.StartLayer(normLayers[0])
	b.AddPoint(outer.Vertex(0))
	// Dim 1: empty.
	b.StartLayer(normLayers[1])
	// Dim 2: outer shell + degenerate hole (discarded) + degenerate shell pt (demoted to dim 0)
	// + degenerate sibling pair shell (demoted to dim 1).
	b.StartLayer(normLayers[2])
	b.AddLoop(outer)
	b.AddPoint(holePt)
	b.AddPoint(shellPt)
	b.AddEdge(sib1, sib2)
	b.AddEdge(sib2, sib1)

	if err := b.Build(); err != nil {
		t.Fatalf("NormalizeClosedSet Build failed: %v", err)
	}
	var gotPts []Point
	for _, s := range idx.shapes {
		if pv, ok := s.(*PointVector); ok {
			gotPts = append(gotPts, *pv...)
		}
	}
	if len(gotPts) != 1 || gotPts[0] != shellPt {
		t.Errorf("points = %v, want [%v]", gotPts, shellPt)
	}
	if len(plLayer.Polylines()) != 1 {
		t.Errorf("polylines count = %d, want 1", len(plLayer.Polylines()))
	}
	if polyLayer.Polygon().NumLoops() != 1 {
		t.Errorf("polygon NumLoops = %d, want 1", polyLayer.Polygon().NumLoops())
	}
}

func TestBooleanOperationPolygons(t *testing.T) {
	c1 := PointFromLatLng(LatLngFromDegrees(0, -2))
	c2 := PointFromLatLng(LatLngFromDegrees(0, 2))
	p1 := PolygonFromLoops([]*Loop{RegularLoop(c1, 4*s1.Degree, 16)})
	p2 := PolygonFromLoops([]*Loop{RegularLoop(c2, 4*s1.Degree, 16)})

	only1 := PointFromLatLng(LatLngFromDegrees(0, -4))
	both := PointFromLatLng(LatLngFromDegrees(0, 0))
	only2 := PointFromLatLng(LatLngFromDegrees(0, 4))
	out := PointFromLatLng(LatLngFromDegrees(30, 30))

	u, err := PolygonFromUnion(p1, p2, nil)
	if err != nil {
		t.Fatalf("PolygonFromUnion failed: %v", err)
	}
	inter, err := PolygonFromIntersection(p1, p2, nil)
	if err != nil {
		t.Fatalf("PolygonFromIntersection failed: %v", err)
	}
	diff, err := PolygonFromDifference(p1, p2, nil)
	if err != nil {
		t.Fatalf("PolygonFromDifference failed: %v", err)
	}
	sym, err := PolygonFromSymmetricDifference(p1, p2, nil)
	if err != nil {
		t.Fatalf("PolygonFromSymmetricDifference failed: %v", err)
	}

	// Containment checks.
	if !u.ContainsPoint(only1) || !u.ContainsPoint(both) || !u.ContainsPoint(only2) || u.ContainsPoint(out) {
		t.Errorf("Union containment failed")
	}
	if inter.ContainsPoint(only1) || !inter.ContainsPoint(both) || inter.ContainsPoint(only2) || inter.ContainsPoint(out) {
		t.Errorf("Intersection containment failed")
	}
	if !diff.ContainsPoint(only1) || diff.ContainsPoint(both) || diff.ContainsPoint(only2) || diff.ContainsPoint(out) {
		t.Errorf("Difference containment failed")
	}
	if !sym.ContainsPoint(only1) || sym.ContainsPoint(both) || !sym.ContainsPoint(only2) || sym.ContainsPoint(out) {
		t.Errorf("SymDiff containment failed")
	}

	// Exact area conservation identities.
	if !float64Near(u.Area()+inter.Area(), p1.Area()+p2.Area(), 1e-10) {
		t.Errorf("Area(U)+Area(I)=%v, want %v", u.Area()+inter.Area(), p1.Area()+p2.Area())
	}
	if !float64Near(diff.Area(), p1.Area()-inter.Area(), 1e-10) {
		t.Errorf("Area(Diff)=%v, want %v", diff.Area(), p1.Area()-inter.Area())
	}
	if !float64Near(sym.Area(), u.Area()-inter.Area(), 1e-10) {
		t.Errorf("Area(Sym)=%v, want %v", sym.Area(), u.Area()-inter.Area())
	}

	// Boolean predicates.
	idx1 := NewShapeIndex()
	idx1.Add(p1)
	idx2 := NewShapeIndex()
	idx2.Add(p2)
	idxU := NewShapeIndex()
	idxU.Add(u)

	if !BooleanOpIntersects(idx1, idx2, nil) {
		t.Errorf("BooleanOpIntersects(p1, p2) = false, want true")
	}
	if BooleanOpContains(idx1, idx2, nil) {
		t.Errorf("BooleanOpContains(p1, p2) = true, want false")
	}
	if !BooleanOpContains(idxU, idx1, nil) || !BooleanOpContains(idxU, idx2, nil) {
		t.Errorf("BooleanOpContains(u, p1/p2) = false, want true")
	}
	if !BooleanOpEquals(idx1, idx1, nil) {
		t.Errorf("BooleanOpEquals(p1, p1) = false, want true")
	}
	if BooleanOpEquals(idx1, idx2, nil) {
		t.Errorf("BooleanOpEquals(p1, p2) = true, want false")
	}
}

func TestBooleanOperationTouchingPolygonsModels(t *testing.T) {
	// Two adjacent cells sharing an edge: interior disjoint, boundary shared.
	c0 := CellIDFromFace(0).ChildBeginAtLevel(4)
	c1 := c0.Next()
	p0 := PolygonFromCell(CellFromCellID(c0))
	p1 := PolygonFromCell(CellFromCellID(c1))
	idx0 := NewShapeIndex()
	idx0.Add(p0)
	idx1 := NewShapeIndex()
	idx1.Add(p1)

	if BooleanOpIntersects(idx0, idx1, NewBooleanOperationOptions().SetPolygonModel(PolygonModelOpen)) {
		t.Errorf("touching cells should NOT intersect under PolygonModelOpen")
	}
	if BooleanOpIntersects(idx0, idx1, NewBooleanOperationOptions().SetPolygonModel(PolygonModelSemiOpen)) {
		t.Errorf("touching cells should NOT intersect under PolygonModelSemiOpen")
	}
	if !BooleanOpIntersects(idx0, idx1, NewBooleanOperationOptions().SetPolygonModel(PolygonModelClosed)) {
		t.Errorf("touching cells SHOULD intersect under PolygonModelClosed")
	}

	// Self-difference and self-containment under PolygonModelClosed must succeed.
	if !BooleanOpContains(idx0, idx0, NewBooleanOperationOptions().SetPolygonModel(PolygonModelClosed)) {
		t.Errorf("BooleanOpContains(p0, p0, Closed) = false, want true")
	}
	if !BooleanOpIsEmpty(BooleanOpDifference, idx0, idx0, NewBooleanOperationOptions().SetPolygonModel(PolygonModelClosed)) {
		t.Errorf("Difference(p0, p0, Closed) should be empty")
	}

	// Disjoint polygons remain non-intersecting under predicates even with large Snapper.
	farPoly := PolygonFromLoops([]*Loop{RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 10)), 1*s1.Degree, 8)})
	nearPoly := PolygonFromLoops([]*Loop{RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 13)), 1*s1.Degree, 8)})
	idxFar := NewShapeIndex()
	idxFar.Add(farPoly)
	idxNear := NewShapeIndex()
	idxNear.Add(nearPoly)
	if BooleanOpIntersects(idxFar, idxNear, NewBooleanOperationOptionsWithSnapper(NewIdentitySnapper(5*s1.Degree))) {
		t.Errorf("disjoint polygons must not intersect under exact predicate even with 5-deg snapper")
	}
}

func TestBooleanOperationPolylineModelsAndTouches(t *testing.T) {
	// Two polylines AB and BC sharing endpoint B:
	// - OPEN and SEMI_OPEN: B is not in both -> do NOT intersect.
	// - CLOSED: B is in both -> DO intersect.
	a := PointFromLatLng(LatLngFromDegrees(0, 0))
	b := PointFromLatLng(LatLngFromDegrees(0, 5))
	c := PointFromLatLng(LatLngFromDegrees(0, 10))
	plAB := Polyline{a, b}
	plBC := Polyline{b, c}
	idxAB := NewShapeIndex()
	idxAB.Add(&plAB)
	idxBC := NewShapeIndex()
	idxBC.Add(&plBC)

	if BooleanOpIntersects(idxAB, idxBC, NewBooleanOperationOptions().SetPolylineModel(PolylineModelOpen)) {
		t.Errorf("AB and BC should NOT intersect under PolylineModelOpen")
	}
	if BooleanOpIntersects(idxAB, idxBC, NewBooleanOperationOptions().SetPolylineModel(PolylineModelSemiOpen)) {
		t.Errorf("AB and BC should NOT intersect under PolylineModelSemiOpen")
	}
	if !BooleanOpIntersects(idxAB, idxBC, NewBooleanOperationOptions().SetPolylineModel(PolylineModelClosed)) {
		t.Errorf("AB and BC SHOULD intersect under PolylineModelClosed")
	}

	// Closed polyline touching a closed polygon at a single shared vertex.
	cell := CellFromCellID(CellIDFromFace(0).ChildBeginAtLevel(4))
	poly := PolygonFromCell(cell)
	v := cell.Vertex(0)
	// Extend outward from cell vertex away from cell center.
	outPt := Point{v.Sub(cell.Center().Mul(0.5)).Normalize()}
	plTouch := Polyline{v, outPt}
	idxPoly := NewShapeIndex()
	idxPoly.Add(poly)
	idxTouch := NewShapeIndex()
	idxTouch.Add(&plTouch)

	if !BooleanOpIntersects(idxTouch, idxPoly, NewBooleanOperationOptions().
		SetPolygonModel(PolygonModelClosed).SetPolylineModel(PolylineModelClosed)) {
		t.Errorf("polyline touching closed polygon at vertex should intersect")
	}
	if BooleanOpIntersects(idxTouch, idxPoly, NewBooleanOperationOptions().
		SetPolygonModel(PolygonModelOpen).SetPolylineModel(PolylineModelClosed)) {
		t.Errorf("polyline touching open polygon only at vertex should NOT intersect")
	}
}

func TestBooleanOperationMixedDimensions(t *testing.T) {
	// Polygon A: square around (0:0) radius 5 deg.
	polyA := PolygonFromLoops([]*Loop{RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 0)), 5*s1.Degree, 16)})
	idxA := NewShapeIndex()
	idxA.Add(polyA)

	// Region B: a polyline crossing A from (0:-10) to (0:+10), plus 2 points
	// (one inside A at (0:0), one outside A at (20:20)).
	plB := Polyline{
		PointFromLatLng(LatLngFromDegrees(0, -10)),
		PointFromLatLng(LatLngFromDegrees(0, 10)),
	}
	ptInside := PointFromLatLng(LatLngFromDegrees(0, 0))
	ptOutside := PointFromLatLng(LatLngFromDegrees(20, 20))
	ptsB := PointVector{ptInside, ptOutside}
	idxB := NewShapeIndex()
	idxB.Add(&plB)
	idxB.Add(&ptsB)

	// Intersection(B, A): keeps inside point (dim 0) and clipped polyline segment inside A (dim 1).
	outIdx := NewShapeIndex()
	ptLayer := NewIndexedPointVectorLayer(outIdx, DuplicateEdgesMerge)
	plLayer := NewPolylineVectorLayer(nil)
	polyLayer := NewPolygonLayer(nil)

	op := NewBooleanOperationWithLayers(BooleanOpIntersection, [3]BuilderLayer{ptLayer, plLayer, polyLayer}, nil)
	if err := op.Build(idxB, idxA); err != nil {
		t.Fatalf("Mixed Intersection failed: %v", err)
	}
	var interPts []Point
	for _, s := range outIdx.shapes {
		if pv, ok := s.(*PointVector); ok {
			interPts = append(interPts, *pv...)
		}
	}
	if len(interPts) != 1 || interPts[0] != ptInside {
		t.Errorf("intersection points = %v, want [%v]", interPts, ptInside)
	}
	if len(plLayer.Polylines()) != 1 {
		t.Fatalf("intersection polylines = %d, want 1", len(plLayer.Polylines()))
	}
	clipped := plLayer.Polylines()[0]
	// Clipped polyline length should be ~10 deg (from -5 to +5 deg), not 20 deg.
	if !float64Near(clipped.Length().Degrees(), 10.0, 0.3) {
		t.Errorf("clipped polyline length = %.2f deg, want ~10.0 deg", clipped.Length().Degrees())
	}

	// Difference(B, A): keeps outside point and 2 exterior polyline segments (~5 deg each).
	diffIdx := NewShapeIndex()
	dPt := NewIndexedPointVectorLayer(diffIdx, DuplicateEdgesMerge)
	dPl := NewPolylineVectorLayer(nil)
	dPoly := NewPolygonLayer(nil)
	opDiff := NewBooleanOperationWithLayers(BooleanOpDifference, [3]BuilderLayer{dPt, dPl, dPoly}, nil)
	if err := opDiff.Build(idxB, idxA); err != nil {
		t.Fatalf("Mixed Difference failed: %v", err)
	}
	var diffPts []Point
	for _, s := range diffIdx.shapes {
		if pv, ok := s.(*PointVector); ok {
			diffPts = append(diffPts, *pv...)
		}
	}
	if len(diffPts) != 1 || diffPts[0] != ptOutside {
		t.Errorf("difference points = %v, want [%v]", diffPts, ptOutside)
	}
	if len(dPl.Polylines()) != 2 {
		t.Fatalf("difference polylines = %d, want 2 exterior segments", len(dPl.Polylines()))
	}
	totalDiffLen := dPl.Polylines()[0].Length().Degrees() + dPl.Polylines()[1].Length().Degrees()
	if !float64Near(totalDiffLen, 10.0, 0.3) {
		t.Errorf("difference total polyline length = %.2f deg, want ~10.0 deg", totalDiffLen)
	}
}
