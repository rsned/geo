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
	"math"
	"testing"

	"github.com/golang/geo/s1"
)

func TestSignedEdgeOrVertexCrossing(t *testing.T) {
	a := PointFromLatLng(LatLngFromDegrees(0, 0))
	b := PointFromLatLng(LatLngFromDegrees(0, 10))
	cSouth := PointFromLatLng(LatLngFromDegrees(-5, 5))
	dNorth := PointFromLatLng(LatLngFromDegrees(5, 5))

	// AB goes east; cSouth->dNorth goes north (AB crosses left-to-right => -1).
	crosser := NewEdgeCrosser(a, b)
	if got := crosser.SignedEdgeOrVertexCrossing(cSouth, dNorth); got != -1 {
		t.Errorf("SignedEdgeOrVertexCrossing(south->north) = %d, want -1", got)
	}
	// Reversing CD (north->south) flips the sign to +1.
	if got := crosser.SignedEdgeOrVertexCrossing(dNorth, cSouth); got != 1 {
		t.Errorf("SignedEdgeOrVertexCrossing(north->south) = %d, want +1", got)
	}
	// Non-crossing edges return 0.
	far1 := PointFromLatLng(LatLngFromDegrees(10, 0))
	far2 := PointFromLatLng(LatLngFromDegrees(10, 10))
	if got := crosser.SignedEdgeOrVertexCrossing(far1, far2); got != 0 {
		t.Errorf("SignedEdgeOrVertexCrossing(non-crossing) = %d, want 0", got)
	}

	// Shared vertex: |SignedVertexCrossing| == 1 iff VertexCrossing is true, and
	// reversing CD negates SignedVertexCrossing.
	sharedPts := []Point{
		PointFromLatLng(LatLngFromDegrees(1, 0)),
		PointFromLatLng(LatLngFromDegrees(0, 1)),
		PointFromLatLng(LatLngFromDegrees(-1, 0)),
		PointFromLatLng(LatLngFromDegrees(0, -1)),
	}
	for _, p := range sharedPts {
		for _, q := range sharedPts {
			vc := VertexCrossing(a, p, a, q)
			svc := SignedVertexCrossing(a, p, a, q)
			if vc != (svc != 0) {
				t.Errorf("VertexCrossing=%v vs SignedVertexCrossing=%d", vc, svc)
			}
			svcRev := SignedVertexCrossing(a, p, q, a)
			if svcRev != -svc {
				t.Errorf("SignedVertexCrossing(%v,%v,%v,%v)=%d, rev=%d", a, p, a, q, svc, svcRev)
			}
		}
	}
}

func TestLaxPolygonLayer(t *testing.T) {
	// Normal polygon + degenerate sibling pair + isolated vertex preserved when
	// DegenerateBoundariesKeep is set.
	a := PointFromLatLng(LatLngFromDegrees(0, 0))
	b := PointFromLatLng(LatLngFromDegrees(0, 5))
	c := PointFromLatLng(LatLngFromDegrees(5, 0))
	p := PointFromLatLng(LatLngFromDegrees(20, 20))
	q1 := PointFromLatLng(LatLngFromDegrees(-10, -10))
	q2 := PointFromLatLng(LatLngFromDegrees(-10, -5))

	idx := NewShapeIndex()
	layer := NewIndexedLaxPolygonLayer(idx, nil)
	builder := NewBuilder(nil)
	builder.StartLayer(layer)
	builder.AddLoopVertices([]Point{a, b, c})
	builder.AddPoint(p)
	builder.AddEdge(q1, q2)
	builder.AddEdge(q2, q1)
	if err := builder.Build(); err != nil {
		t.Fatalf("LaxPolygonLayer Build failed: %v", err)
	}
	poly := layer.Polygon()
	if poly == nil || poly.IsEmpty() {
		t.Fatalf("expected non-empty LaxPolygon")
	}
	if poly.NumChains() != 3 {
		t.Errorf("NumChains() = %d, want 3 (triangle + degenerate vertex + sibling pair)", poly.NumChains())
	}

	// Empty and full polygon predicates.
	for _, full := range []bool{false, true} {
		l := NewLaxPolygonLayer(nil)
		bd := NewBuilder(nil)
		bd.StartLayer(l)
		bd.AddIsFullPolygonPredicate(IsFullPolygon(full))
		if err := bd.Build(); err != nil {
			t.Fatalf("full=%v Build failed: %v", full, err)
		}
		if l.Polygon().IsFull() != full || l.Polygon().IsEmpty() == full {
			t.Errorf("full=%v: IsFull=%v IsEmpty=%v", full, l.Polygon().IsFull(), l.Polygon().IsEmpty())
		}
	}

	// Full polygon with a degenerate hole must preserve the empty full loop
	// alongside the degenerate hole chain.
	fullHoleLayer := NewLaxPolygonLayer(NewLaxPolygonLayerOptions())
	bdFullHole := NewBuilder(nil)
	bdFullHole.StartLayer(fullHoleLayer)
	bdFullHole.AddPoint(p)
	bdFullHole.AddIsFullPolygonPredicate(IsFullPolygon(true))
	if err := bdFullHole.Build(); err != nil {
		t.Fatalf("full+degenerate hole Build failed: %v", err)
	}
	if fullHoleLayer.Polygon().NumChains() != 2 || fullHoleLayer.Polygon().Chain(0).Length != 0 {
		t.Errorf("full+degenerate hole: NumChains=%d chain0.Length=%d, want 2 and 0",
			fullHoleLayer.Polygon().NumChains(), fullHoleLayer.Polygon().Chain(0).Length)
	}
}

func TestWindingOperationRulesAndBooleans(t *testing.T) {
	// Two overlapping squares centered at (0:-2) and (0:+2) with radius 4 deg.
	c1 := PointFromLatLng(LatLngFromDegrees(0, -2))
	c2 := PointFromLatLng(LatLngFromDegrees(0, 2))
	l1 := RegularLoop(c1, 4*s1.Degree, 16)
	l2 := RegularLoop(c2, 4*s1.Degree, 16)
	ref := PointFromLatLng(LatLngFromDegrees(-60, 0)) // outside both (winding 0)

	only1 := PointFromLatLng(LatLngFromDegrees(0, -4))
	both := PointFromLatLng(LatLngFromDegrees(0, 0))
	only2 := PointFromLatLng(LatLngFromDegrees(0, 4))
	outside := PointFromLatLng(LatLngFromDegrees(30, 30))

	// 1. Union: WindingRulePositive with refWinding = 0 (winding >= 1).
	unionLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op := NewWindingOperation(unionLayer, nil)
	op.AddLoop(l1.Vertices())
	op.AddLoop(l2.Vertices())
	if err := op.Build(ref, 0, WindingRulePositive); err != nil {
		t.Fatalf("Union Build failed: %v", err)
	}
	uPoly := unionLayer.Polygon()
	if !uPoly.ContainsPoint(only1) || !uPoly.ContainsPoint(both) || !uPoly.ContainsPoint(only2) || uPoly.ContainsPoint(outside) {
		t.Errorf("Union containment wrong: only1=%v both=%v only2=%v out=%v",
			uPoly.ContainsPoint(only1), uPoly.ContainsPoint(both), uPoly.ContainsPoint(only2), uPoly.ContainsPoint(outside))
	}

	// 2. Intersection: WindingRulePositive with refWinding = -1 (winding >= 2).
	interLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op.Init(interLayer, nil)
	op.AddLoop(l1.Vertices())
	op.AddLoop(l2.Vertices())
	if err := op.Build(ref, -1, WindingRulePositive); err != nil {
		t.Fatalf("Intersection Build failed: %v", err)
	}
	iPoly := interLayer.Polygon()
	if iPoly.ContainsPoint(only1) || !iPoly.ContainsPoint(both) || iPoly.ContainsPoint(only2) || iPoly.ContainsPoint(outside) {
		t.Errorf("Intersection containment wrong: only1=%v both=%v only2=%v out=%v",
			iPoly.ContainsPoint(only1), iPoly.ContainsPoint(both), iPoly.ContainsPoint(only2), iPoly.ContainsPoint(outside))
	}

	// 3. Symmetric difference: WindingRuleOdd with refWinding = 0.
	symLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op.Init(symLayer, nil)
	op.AddLoop(l1.Vertices())
	op.AddLoop(l2.Vertices())
	if err := op.Build(ref, 0, WindingRuleOdd); err != nil {
		t.Fatalf("SymDiff Build failed: %v", err)
	}
	sPoly := symLayer.Polygon()
	if !sPoly.ContainsPoint(only1) || sPoly.ContainsPoint(both) || !sPoly.ContainsPoint(only2) || sPoly.ContainsPoint(outside) {
		t.Errorf("SymDiff containment wrong: only1=%v both=%v only2=%v out=%v",
			sPoly.ContainsPoint(only1), sPoly.ContainsPoint(both), sPoly.ContainsPoint(only2), sPoly.ContainsPoint(outside))
	}

	// Area conservation: Area(Union) + Area(Intersection) == Area(l1) + Area(l2),
	// and Area(SymDiff) == Area(Union) - Area(Intersection).
	if !float64Near(uPoly.Area()+iPoly.Area(), l1.Area()+l2.Area(), 1e-10) {
		t.Errorf("Area(U)+Area(I) = %v, want %v", uPoly.Area()+iPoly.Area(), l1.Area()+l2.Area())
	}
	if !float64Near(sPoly.Area(), uPoly.Area()-iPoly.Area(), 1e-10) {
		t.Errorf("Area(SymDiff) = %v, want %v", sPoly.Area(), uPoly.Area()-iPoly.Area())
	}

	// 4. Full sphere (empty input with refWinding = 1) and empty sphere (refWinding = 0).
	fullLayer := NewPolygonLayer(nil)
	op.Init(fullLayer, nil)
	if err := op.Build(ref, 1, WindingRulePositive); err != nil {
		t.Fatalf("Full Build failed: %v", err)
	}
	if !fullLayer.Polygon().IsFull() {
		t.Errorf("expected full polygon")
	}

	// 5. Snapping reference vertex inside loop (tests SnappedWindingDelta).
	snapLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	snapOpts := NewWindingOperationOptionsWithSnapper(NewIdentitySnapper(0.5 * s1.Degree))
	op.Init(snapLayer, snapOpts)
	op.AddLoop(l1.Vertices())
	// Reference point very close to l1's boundary (will snap to a loop vertex).
	nearBoundary := PointFromLatLng(LatLngFromDegrees(0, 2.05)) // just outside l1 (radius 4 from 0:-2)
	if err := op.Build(nearBoundary, 0, WindingRulePositive); err != nil {
		t.Fatalf("Snapped Build failed: %v", err)
	}
	if !snapLayer.Polygon().ContainsPoint(c1) || snapLayer.Polygon().ContainsPoint(outside) {
		t.Errorf("Snapped winding result wrong: c1=%v outside=%v",
			snapLayer.Polygon().ContainsPoint(c1), snapLayer.Polygon().ContainsPoint(outside))
	}
}

func TestBufferOperationPointsPolylinesAndPolygons(t *testing.T) {
	// 1. Buffer a point by 5 degrees and verify boundary radius within MaxError().
	center := PointFromLatLng(LatLngFromDegrees(10, 20))
	radius := 5 * s1.Degree
	opts := NewBufferOperationOptionsWithRadius(radius).SetErrorFraction(0.01)
	layer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	bo := NewBufferOperation(layer, opts)
	bo.AddPoint(center)
	if err := bo.Build(); err != nil {
		t.Fatalf("AddPoint buffer failed: %v", err)
	}
	poly := layer.Polygon()
	if !poly.ContainsPoint(center) {
		t.Fatalf("buffered point does not contain center")
	}
	wantArea := CapFromCenterAngle(center, radius).Area()
	if math.Abs(poly.Area()-wantArea)/wantArea > 0.03 {
		t.Errorf("buffered point area = %v, want ~%v", poly.Area(), wantArea)
	}
	// Check every output vertex distance to center is within radius +/- MaxError.
	maxErr := opts.MaxError()
	for i := range poly.Loop(0).NumVertices() {
		d := center.Distance(poly.Loop(0).Vertex(i))
		if (d - radius).Abs() > maxErr {
			t.Errorf("vertex %d dist=%v, want %v +/- %v", i, d, radius, maxErr)
		}
	}

	// 2. Buffer a polyline with round vs flat caps and left/right sides.
	p0 := PointFromLatLng(LatLngFromDegrees(0, 0))
	p1 := PointFromLatLng(LatLngFromDegrees(0, 10))
	pl := []Point{p0, p1}

	roundLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	boRound := NewBufferOperation(roundLayer, NewBufferOperationOptionsWithRadius(2*s1.Degree).
		SetEndCapStyle(BufferEndCapRound))
	boRound.AddPolyline(pl)
	if err := boRound.Build(); err != nil {
		t.Fatalf("round polyline buffer failed: %v", err)
	}
	flatLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	boFlat := NewBufferOperation(flatLayer, NewBufferOperationOptionsWithRadius(2*s1.Degree).
		SetEndCapStyle(BufferEndCapFlat))
	boFlat.AddPolyline(pl)
	if err := boFlat.Build(); err != nil {
		t.Fatalf("flat polyline buffer failed: %v", err)
	}
	pastEnd := PointFromLatLng(LatLngFromDegrees(0, 11))
	if !roundLayer.Polygon().ContainsPoint(pastEnd) {
		t.Errorf("round cap should contain point 1 deg past endpoint")
	}
	if flatLayer.Polygon().ContainsPoint(pastEnd) {
		t.Errorf("flat cap should NOT contain point 1 deg past endpoint")
	}

	// Left-only polyline buffer contains north of equator, not south.
	leftLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	boLeft := NewBufferOperation(leftLayer, NewBufferOperationOptionsWithRadius(2*s1.Degree).
		SetPolylineSide(BufferPolylineSideLeft).SetEndCapStyle(BufferEndCapFlat))
	boLeft.AddPolyline(pl)
	if err := boLeft.Build(); err != nil {
		t.Fatalf("left polyline buffer failed: %v", err)
	}
	north := PointFromLatLng(LatLngFromDegrees(1, 5))
	south := PointFromLatLng(LatLngFromDegrees(-1, 5))
	if !leftLayer.Polygon().ContainsPoint(north) || leftLayer.Polygon().ContainsPoint(south) {
		t.Errorf("left buffer containment wrong: north=%v south=%v",
			leftLayer.Polygon().ContainsPoint(north), leftLayer.Polygon().ContainsPoint(south))
	}

	// 3. Negative buffer radius shrinks polygon and rejects multiple polygon layers.
	square := RegularLoop(center, 10*s1.Degree, 32)
	shrinkLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	boShrink := NewBufferOperation(shrinkLayer, NewBufferOperationOptionsWithRadius(-3*s1.Degree))
	boShrink.AddLoop(square.Vertices())
	if err := boShrink.Build(); err != nil {
		t.Fatalf("negative buffer failed: %v", err)
	}
	shrunk := shrinkLayer.Polygon()
	if !shrunk.ContainsPoint(center) {
		t.Errorf("shrunk polygon should still contain center")
	}
	if shrunk.Area() >= square.Area() {
		t.Errorf("shrunk area %v should be < original %v", shrunk.Area(), square.Area())
	}

	// Multiple polygon layers with negative buffer radius must error.
	errLayer := NewPolygonLayer(nil)
	boErr := NewBufferOperation(errLayer, NewBufferOperationOptionsWithRadius(-1*s1.Degree))
	boErr.AddLoop(square.Vertices())
	boErr.AddLoop(RegularLoop(PointFromLatLng(LatLngFromDegrees(-20, -20)), 5*s1.Degree, 16).Vertices())
	if err := boErr.Build(); !errors.Is(err, ErrBufferNegativeMultipleLayers) {
		t.Errorf("negative multi-layer error = %v, want ErrBufferNegativeMultipleLayers", err)
	}

	// 4. Buffering by >= 180 deg yields FullPolygon; <= -180 deg yields empty.
	fullLayer := NewPolygonLayer(nil)
	boFull := NewBufferOperation(fullLayer, NewBufferOperationOptionsWithRadius(180*s1.Degree))
	boFull.AddPoint(center)
	if err := boFull.Build(); err != nil || !fullLayer.Polygon().IsFull() {
		t.Errorf("180-deg buffer: err=%v IsFull=%v, want full", err, fullLayer.Polygon().IsFull())
	}
	emptyLayer := NewPolygonLayer(nil)
	boEmpty := NewBufferOperation(emptyLayer, NewBufferOperationOptionsWithRadius(-180*s1.Degree))
	boEmpty.AddLoop(square.Vertices())
	if err := boEmpty.Build(); err != nil || !emptyLayer.Polygon().IsEmpty() {
		t.Errorf("-180-deg buffer: err=%v IsEmpty=%v, want empty", err, emptyLayer.Polygon().IsEmpty())
	}

	// Negative 180-deg buffer of a polygon containing OriginPoint() must be empty,
	// while negative 180-deg buffer of FullPolygon() remains full.
	originLoop := RegularLoop(OriginPoint(), 10*s1.Degree, 12)
	emptyOriginLayer := NewPolygonLayer(nil)
	boOrigin := NewBufferOperation(emptyOriginLayer, NewBufferOperationOptionsWithRadius(-180*s1.Degree))
	boOrigin.AddLoop(originLoop.Vertices())
	if err := boOrigin.Build(); err != nil || !emptyOriginLayer.Polygon().IsEmpty() {
		t.Errorf("-180-deg buffer around OriginPoint: err=%v IsEmpty=%v, want empty", err, emptyOriginLayer.Polygon().IsEmpty())
	}
	fullShrinkLayer := NewPolygonLayer(nil)
	boFullShrink := NewBufferOperation(fullShrinkLayer, NewBufferOperationOptionsWithRadius(-180*s1.Degree))
	boFullShrink.AddShape(FullPolygon())
	if err := boFullShrink.Build(); err != nil || !fullShrinkLayer.Polygon().IsFull() {
		t.Errorf("-180-deg buffer of FullPolygon: err=%v IsFull=%v, want full", err, fullShrinkLayer.Polygon().IsFull())
	}

	// 5. AddShapeIndex buffers a full ShapeIndex (polygon with hole).
	idx := NewShapeIndex()
	outer := RegularLoop(center, 8*s1.Degree, 24)
	hole := RegularLoop(center, 3*s1.Degree, 24)
	idx.Add(PolygonFromLoops([]*Loop{outer, hole}))
	idx.Build()
	idxLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	boIdx := NewBufferOperation(idxLayer, NewBufferOperationOptionsWithRadius(1*s1.Degree))
	boIdx.AddShapeIndex(idx)
	if err := boIdx.Build(); err != nil {
		t.Fatalf("AddShapeIndex buffer failed: %v", err)
	}
	// Hole should shrink from 3 deg to ~2 deg (center still outside), outer grows to ~9 deg.
	if idxLayer.Polygon().ContainsPoint(center) {
		t.Errorf("buffered donut should still have hole containing center")
	}
	if !idxLayer.Polygon().ContainsPoint(PointFromLatLng(LatLngFromDegrees(10, 28.5))) {
		t.Errorf("buffered donut should contain point at 8.5 deg from center")
	}

	// 6. Concave L-shaped polygon buffered positively (exercises concave vertex splicing)
	// and >90-degree radius (exercises edgeStep == 0 branch).
	lShape := []Point{
		PointFromLatLng(LatLngFromDegrees(0, 0)),
		PointFromLatLng(LatLngFromDegrees(0, 6)),
		PointFromLatLng(LatLngFromDegrees(2, 6)),
		PointFromLatLng(LatLngFromDegrees(2, 2)),
		PointFromLatLng(LatLngFromDegrees(6, 2)),
		PointFromLatLng(LatLngFromDegrees(6, 0)),
	}
	concaveLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	boConcave := NewBufferOperation(concaveLayer, NewBufferOperationOptionsWithRadius(1*s1.Degree))
	boConcave.AddLoop(lShape)
	if err := boConcave.Build(); err != nil {
		t.Fatalf("concave L-shape buffer failed: %v", err)
	}
	if !concaveLayer.Polygon().ContainsPoint(PointFromLatLng(LatLngFromDegrees(2.5, 2.5))) {
		t.Errorf("concave L-shape buffer should fill inner corner at (2.5, 2.5)")
	}
	if concaveLayer.Polygon().ContainsPoint(PointFromLatLng(LatLngFromDegrees(5, 5))) {
		t.Errorf("concave L-shape buffer should not contain far outside (5, 5)")
	}

	bigRadLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	boBig := NewBufferOperation(bigRadLayer, NewBufferOperationOptionsWithRadius(110*s1.Degree))
	boBig.AddLoop(lShape)
	if err := boBig.Build(); err != nil {
		t.Fatalf(">90deg buffer failed: %v", err)
	}
	if !bigRadLayer.Polygon().ContainsPoint(PointFromLatLng(LatLngFromDegrees(0, 100))) {
		t.Errorf("110-deg buffer should contain point at (0, 100)")
	}
	if bigRadLayer.Polygon().ContainsPoint(PointFromLatLng(LatLngFromDegrees(-3, -177))) {
		t.Errorf("110-deg buffer should not contain antipode (-3, -177)")
	}
}

func TestWindingOperationNegativeNonZeroAndDegeneracies(t *testing.T) {
	// Clockwise loop -> interior has winding -1.
	ccw := RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 0)), 4*s1.Degree, 12)
	cwVerts := append([]Point(nil), ccw.Vertices()...)
	for i, j := 0, len(cwVerts)-1; i < j; i, j = i+1, j-1 {
		cwVerts[i], cwVerts[j] = cwVerts[j], cwVerts[i]
	}
	ref := PointFromLatLng(LatLngFromDegrees(-50, 0))
	inside := PointFromLatLng(LatLngFromDegrees(0, 0))

	negLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op := NewWindingOperation(negLayer, nil)
	op.AddLoop(cwVerts)
	if err := op.Build(ref, 0, WindingRuleNegative); err != nil {
		t.Fatalf("WindingRuleNegative Build failed: %v", err)
	}
	if !negLayer.Polygon().ContainsPoint(inside) || negLayer.Polygon().ContainsPoint(ref) {
		t.Errorf("WindingRuleNegative containment wrong")
	}

	nzLayer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op.Init(nzLayer, nil)
	op.AddLoop(cwVerts)
	if err := op.Build(ref, 0, WindingRuleNonZero); err != nil {
		t.Fatalf("WindingRuleNonZero Build failed: %v", err)
	}
	if !nzLayer.Polygon().ContainsPoint(inside) || nzLayer.Polygon().ContainsPoint(ref) {
		t.Errorf("WindingRuleNonZero containment wrong")
	}

	// IncludeDegeneracies preserves isolated degenerate point in winding-0 region.
	laxLayer := NewLaxPolygonLayer(NewLaxPolygonLayerOptions())
	op.Init(laxLayer, NewWindingOperationOptions().SetIncludeDegeneracies(true))
	op.AddLoop(ccw.Vertices())
	op.AddLoop([]Point{PointFromLatLng(LatLngFromDegrees(20, 20))})
	if err := op.Build(ref, 0, WindingRulePositive); err != nil {
		t.Fatalf("IncludeDegeneracies Build failed: %v", err)
	}
	if laxLayer.Polygon().NumChains() != 2 {
		t.Errorf("IncludeDegeneracies NumChains() = %d, want 2 (loop + degenerate point)", laxLayer.Polygon().NumChains())
	}
}
