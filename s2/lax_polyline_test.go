// Copyright 2017 Google Inc. All rights reserved.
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
	"testing"

	"github.com/golang/geo/s1"
)

// verifyDimension1ShapeContract checks all Shape interface invariants for a
// 1-dimensional polyline shape.
func verifyDimension1ShapeContract(t *testing.T, shape Shape, wantTag typeTag, wantEdges []Edge) {
	t.Helper()

	if got := shape.Dimension(); got != 1 {
		t.Errorf("Dimension() = %d, want 1", got)
	}
	if got := shape.typeTag(); got != wantTag {
		t.Errorf("typeTag() = %v, want %v", got, wantTag)
	}
	if got := shape.ReferencePoint(); got != OriginReferencePoint(false) {
		t.Errorf("ReferencePoint() = %+v, want %+v", got, OriginReferencePoint(false))
	}
	if shape.IsFull() {
		t.Errorf("IsFull() = true, want false")
	}

	wantEmpty := len(wantEdges) == 0
	if got := shape.IsEmpty(); got != wantEmpty {
		t.Errorf("IsEmpty() = %v, want %v", got, wantEmpty)
	}
	if got := shape.NumEdges(); got != len(wantEdges) {
		t.Fatalf("NumEdges() = %d, want %d", got, len(wantEdges))
	}

	wantChains := 0
	if len(wantEdges) > 0 {
		wantChains = 1
	}
	if got := shape.NumChains(); got != wantChains {
		t.Fatalf("NumChains() = %d, want %d", got, wantChains)
	}

	if wantChains > 0 {
		c := shape.Chain(0)
		if c.Start != 0 || c.Length != len(wantEdges) {
			t.Errorf("Chain(0) = %+v, want {Start:0 Length:%d}", c, len(wantEdges))
		}
	}

	for e, want := range wantEdges {
		if got := shape.Edge(e); got != want {
			t.Errorf("Edge(%d) = %+v, want %+v", e, got, want)
		}
		if got := shape.ChainEdge(0, e); got != want {
			t.Errorf("ChainEdge(0, %d) = %+v, want %+v", e, got, want)
		}
		if got := shape.ChainPosition(e); got != (ChainPosition{ChainID: 0, Offset: e}) {
			t.Errorf("ChainPosition(%d) = %+v, want {ChainID:0 Offset:%d}", e, got, e)
		}
	}
}

func TestLaxPolylineNoVertices(t *testing.T) {
	for _, vertices := range [][]Point{nil, {}} {
		p := LaxPolylineFromPoints(vertices)
		if got := p.NumVertices(); got != 0 {
			t.Errorf("NumVertices() = %d, want 0", got)
		}
		verifyDimension1ShapeContract(t, p, typeTagLaxPolyline, nil)
	}
}

func TestLaxPolylineOneVertex(t *testing.T) {
	v0 := PointFromCoords(1, 0, 0)
	p := LaxPolylineFromPoints([]Point{v0})

	// A degenerate polyline with one vertex has 0 edges and 0 chains, while
	// NumVertices() and Vertex(0) still expose the stored vertex (matching C++).
	if got := p.NumVertices(); got != 1 {
		t.Errorf("NumVertices() = %d, want 1", got)
	}
	if got := p.Vertex(0); got != v0 {
		t.Errorf("Vertex(0) = %v, want %v", got, v0)
	}
	verifyDimension1ShapeContract(t, p, typeTagLaxPolyline, nil)
}

func TestLaxPolylineTwoVertices(t *testing.T) {
	vertices := parsePoints("0:0, 0:1")
	p := LaxPolylineFromPoints(vertices)
	if got := p.NumVertices(); got != 2 {
		t.Fatalf("NumVertices() = %d, want 2", got)
	}
	for i, v := range vertices {
		if got := p.Vertex(i); got != v {
			t.Errorf("Vertex(%d) = %v, want %v", i, got, v)
		}
	}
	verifyDimension1ShapeContract(t, p, typeTagLaxPolyline, []Edge{
		{vertices[0], vertices[1]},
	})
}

func TestLaxPolylineEdgeAccess(t *testing.T) {
	vertices := parsePoints("0:0, 0:1, 1:1")
	p := LaxPolylineFromPoints(vertices)
	if got := p.NumVertices(); got != 3 {
		t.Fatalf("NumVertices() = %d, want 3", got)
	}
	for i, v := range vertices {
		if got := p.Vertex(i); got != v {
			t.Errorf("Vertex(%d) = %v, want %v", i, got, v)
		}
	}
	verifyDimension1ShapeContract(t, p, typeTagLaxPolyline, []Edge{
		{vertices[0], vertices[1]},
		{vertices[1], vertices[2]},
	})
}

func TestLaxPolylineFromPolyline(t *testing.T) {
	// Nil and empty Polyline.
	nilPoly := LaxPolylineFromPolyline(nil)
	if got := nilPoly.NumVertices(); got != 0 {
		t.Errorf("LaxPolylineFromPolyline(nil).NumVertices() = %d, want 0", got)
	}
	verifyDimension1ShapeContract(t, nilPoly, typeTagLaxPolyline, nil)

	emptyPoly := LaxPolylineFromPolyline(Polyline{})
	if got := emptyPoly.NumVertices(); got != 0 {
		t.Errorf("LaxPolylineFromPolyline(empty).NumVertices() = %d, want 0", got)
	}
	verifyDimension1ShapeContract(t, emptyPoly, typeTagLaxPolyline, nil)

	// Non-empty Polyline and defensive copy safety.
	orig := Polyline(parsePoints("0:0, 0:2, 2:2, 2:0"))
	snap := append([]Point(nil), orig...)
	lp := LaxPolylineFromPolyline(orig)

	// Mutating the source Polyline must not affect the LaxPolyline.
	orig[0] = parsePoint("45:45")
	if got := lp.Vertex(0); got != snap[0] {
		t.Errorf("LaxPolyline aliased source Polyline: Vertex(0) = %v, want %v", got, snap[0])
	}
	verifyDimension1ShapeContract(t, lp, typeTagLaxPolyline, []Edge{
		{snap[0], snap[1]},
		{snap[1], snap[2]},
		{snap[2], snap[3]},
	})
}

func TestLaxPolylineDefensiveCopy(t *testing.T) {
	vertices := parsePoints("1:1, 4:4, 2:2, 3:3")
	want := append([]Point(nil), vertices...)
	lp := LaxPolylineFromPoints(vertices)

	vertices[1] = parsePoint("-50:-50")
	for i, w := range want {
		if got := lp.Vertex(i); got != w {
			t.Errorf("Vertex(%d) = %v after mutating input slice, want %v", i, got, w)
		}
	}
}

func TestLaxPolylineDegenerateAndAntipodalVertices(t *testing.T) {
	// Duplicate adjacent vertices produce a degenerate edge (allowed in LaxPolyline).
	p0 := PointFromCoords(1, 0, 0)
	antipode := Point{p0.Mul(-1)}
	p1 := PointFromCoords(0, 1, 0)

	dup := LaxPolylineFromPoints([]Point{p0, p0})
	verifyDimension1ShapeContract(t, dup, typeTagLaxPolyline, []Edge{{p0, p0}})
	if !dup.Edge(0).IsDegenerate() {
		t.Errorf("expected degenerate edge for repeated vertex")
	}

	// Antipodal adjacent vertices are allowed in LaxPolyline.
	anti := LaxPolylineFromPoints([]Point{p0, antipode, p1, p1})
	verifyDimension1ShapeContract(t, anti, typeTagLaxPolyline, []Edge{
		{p0, antipode},
		{antipode, p1},
		{p1, p1},
	})
}

func TestLaxClosedPolylineEmptyAndLoopConversions(t *testing.T) {
	cases := []struct {
		name  string
		shape *LaxClosedPolyline
	}{
		{"nilPoints", LaxClosedPolylineFromPoints(nil)},
		{"emptyPoints", LaxClosedPolylineFromPoints([]Point{})},
		{"nilLoop", LaxClosedPolylineFromLoop(nil)},
		{"emptyLoop", LaxClosedPolylineFromLoop(EmptyLoop())},
		{"fullLoop", LaxClosedPolylineFromLoop(FullLoop())},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.shape.NumVertices(); got != 0 {
				t.Errorf("NumVertices() = %d, want 0", got)
			}
			verifyDimension1ShapeContract(t, tc.shape, typeTagNone, nil)
		})
	}
}

func TestLaxClosedPolylineVertexCountsAndLoop(t *testing.T) {
	p0 := parsePoint("0:0")
	p1 := parsePoint("0:2")
	p2 := parsePoint("2:2")
	p3 := parsePoint("2:0")

	// 1 vertex: 1 degenerate edge (p0 -> p0), 1 chain, non-empty.
	one := LaxClosedPolylineFromPoints([]Point{p0})
	if got := one.NumVertices(); got != 1 {
		t.Fatalf("1-vertex NumVertices() = %d, want 1", got)
	}
	if got := one.Vertex(0); got != p0 {
		t.Errorf("1-vertex Vertex(0) = %v, want %v", got, p0)
	}
	verifyDimension1ShapeContract(t, one, typeTagNone, []Edge{{p0, p0}})

	// 2 vertices: 2 edges (p0->p1, p1->p0).
	two := LaxClosedPolylineFromPoints([]Point{p0, p1})
	verifyDimension1ShapeContract(t, two, typeTagNone, []Edge{
		{p0, p1},
		{p1, p0},
	})

	// 4 vertices + antipodal / duplicate vertices allowed.
	antipode := Point{p0.Mul(-1)}
	lax := LaxClosedPolylineFromPoints([]Point{p0, p0, antipode, p2})
	verifyDimension1ShapeContract(t, lax, typeTagNone, []Edge{
		{p0, p0},
		{p0, antipode},
		{antipode, p2},
		{p2, p0},
	})

	// FromLoop preserves all vertices and wraps last to first.
	loop := LoopFromPoints([]Point{p0, p1, p2, p3})
	fromLoop := LaxClosedPolylineFromLoop(loop)
	if got := fromLoop.NumVertices(); got != 4 {
		t.Fatalf("FromLoop NumVertices() = %d, want 4", got)
	}
	verifyDimension1ShapeContract(t, fromLoop, typeTagNone, []Edge{
		{p0, p1},
		{p1, p2},
		{p2, p3},
		{p3, p0},
	})

	// Defensive copy check on LaxClosedPolylineFromPoints and LaxClosedPolylineFromLoop.
	src := []Point{p0, p1, p2}
	cp := LaxClosedPolylineFromPoints(src)
	src[0] = p3
	if got := cp.Vertex(0); got != p0 {
		t.Errorf("LaxClosedPolylineFromPoints aliased input slice: Vertex(0) = %v, want %v", got, p0)
	}
	loop.Vertices()[0] = p3
	if got := fromLoop.Vertex(0); got != p0 {
		t.Errorf("LaxClosedPolylineFromLoop aliased Loop vertices: Vertex(0) = %v, want %v", got, p0)
	}
}

func TestLaxPolylineShapeIndexIntegration(t *testing.T) {
	// L-shaped open polyline from (0:0) -> (0:4) -> (4:4).
	pts := parsePoints("0:0, 0:4, 4:4")
	lp := LaxPolylineFromPoints(pts)

	index := NewShapeIndex()
	index.Add(lp)

	// ContainsPointQuery: 1D shapes have no interior; only VertexModelClosed contains vertices.
	for _, model := range []VertexModel{VertexModelOpen, VertexModelSemiOpen} {
		q := NewContainsPointQuery(index, model)
		if q.Contains(pts[1]) {
			t.Errorf("ContainsPointQuery(model=%v).Contains(vertex) = true, want false", model)
		}
		if q.Contains(parsePoint("2:2")) {
			t.Errorf("ContainsPointQuery(model=%v).Contains(interior) = true, want false", model)
		}
	}
	closedQ := NewContainsPointQuery(index, VertexModelClosed)
	for i, v := range pts {
		if !closedQ.Contains(v) {
			t.Errorf("ContainsPointQuery(Closed).Contains(vertex[%d]) = false, want true", i)
		}
	}
	if closedQ.Contains(parsePoint("2:2")) {
		t.Errorf("ContainsPointQuery(Closed).Contains(2:2) = true, want false")
	}

	// ClosestEdgeQuery: point (1:2) is 1 degree from edge 0 ((0:0)->(0:4)).
	closestQ := NewClosestEdgeQuery(index, NewClosestEdgeQueryOptions().MaxResults(1))
	target := NewMinDistanceToPointTarget(parsePoint("1:2"))
	results := closestQ.FindEdges(target)
	if len(results) != 1 || results[0].EdgeID() != 0 {
		t.Fatalf("ClosestEdgeQuery.FindEdges(1:2) = %+v, want 1 result with EdgeID=0", results)
	}
	if got := results[0].Distance().Angle().Degrees(); !float64Near(got, 1.0, 1e-6) {
		t.Errorf("ClosestEdgeQuery distance = %v deg, want 1.0 deg", got)
	}

	// CrossingEdgeQuery: edge (-1:2)->(1:2) crosses edge 0; edge (2:3)->(2:5) crosses edge 1.
	crossQ := NewCrossingEdgeQuery(index)
	if got := crossQ.Crossings(parsePoint("-1:2"), parsePoint("1:2"), lp, CrossingTypeInterior); !slices.Equal(got, []int{0}) {
		t.Errorf("Crossings((-1:2)->(1:2)) = %v, want [0]", got)
	}
	if got := crossQ.Crossings(parsePoint("2:3"), parsePoint("2:5"), lp, CrossingTypeInterior); !slices.Equal(got, []int{1}) {
		t.Errorf("Crossings((2:3)->(2:5)) = %v, want [1]", got)
	}
	// Edge touching vertex (0:4) reports both edges 0 and 1 under CrossingTypeAll.
	if got := crossQ.Crossings(parsePoint("-1:4"), pts[1], lp, CrossingTypeAll); !slices.Equal(got, []int{0, 1}) {
		t.Errorf("Crossings(All at shared vertex) = %v, want [0 1]", got)
	}
}

func TestLaxClosedPolylineNoInteriorAndShapeIndexIntegration(t *testing.T) {
	// Closed square around (1:1). Unlike LaxLoop, LaxClosedPolyline has NO interior.
	loop := makeLoop("0:0, 0:2, 2:2, 2:0")
	cp := LaxClosedPolylineFromLoop(loop)

	index := NewShapeIndex()
	index.Add(cp)

	center := parsePoint("1:1")
	if !loop.ContainsPoint(center) {
		t.Fatalf("sanity check failed: loop should contain center (1:1)")
	}

	// ContainsPointQuery: center is NOT contained under any VertexModel; vertices only under Closed.
	for _, model := range []VertexModel{VertexModelOpen, VertexModelSemiOpen, VertexModelClosed} {
		q := NewContainsPointQuery(index, model)
		if q.Contains(center) {
			t.Errorf("LaxClosedPolyline ContainsPointQuery(model=%v).Contains(center) = true, want false", model)
		}
	}
	closedQ := NewContainsPointQuery(index, VertexModelClosed)
	for i := range cp.NumVertices() {
		if !closedQ.Contains(cp.Vertex(i)) {
			t.Errorf("LaxClosedPolyline ContainsPointQuery(Closed).Contains(vertex[%d]) = false, want true", i)
		}
	}

	// ClosestEdgeQuery: even with IncludeInteriors(true), distance from center (1:1)
	// is ~1 degree to the boundary (not 0), confirming 1D non-interior behavior.
	closestQ := NewClosestEdgeQuery(index, NewClosestEdgeQueryOptions().IncludeInteriors(true).MaxResults(1))
	dist := closestQ.Distance(NewMinDistanceToPointTarget(center))
	if dist.Angle() < 0.9*s1.Degree || dist.Angle() > 1.1*s1.Degree {
		t.Errorf("ClosestEdgeQuery distance from center = %v, want ~1 deg", dist.Angle())
	}

	// CrossingEdgeQuery: edge from (1:-1) to (1:3) crosses the closing edge (edge 3)
	// and edge 1 ((0:2)->(2:2)).
	crossQ := NewCrossingEdgeQuery(index)
	got := crossQ.Crossings(parsePoint("1:-1"), parsePoint("1:3"), cp, CrossingTypeInterior)
	if !slices.Equal(got, []int{1, 3}) {
		t.Errorf("Crossings((1:-1)->(1:3)) = %v, want [1 3]", got)
	}
}

func TestLaxSingleVertexShapeIndexIntegration(t *testing.T) {
	p0 := parsePoint("10:20")
	far := parsePoint("-10:-20")

	t.Run("LaxClosedPolylineOneVertex", func(t *testing.T) {
		// 1-vertex LaxClosedPolyline has 1 degenerate edge {p0, p0}.
		cp := LaxClosedPolylineFromPoints([]Point{p0})
		index := NewShapeIndex()
		index.Add(cp)

		for _, model := range []VertexModel{VertexModelOpen, VertexModelSemiOpen} {
			q := NewContainsPointQuery(index, model)
			if q.Contains(p0) {
				t.Errorf("ContainsPointQuery(model=%v).Contains(p0) = true, want false", model)
			}
		}
		closedQ := NewContainsPointQuery(index, VertexModelClosed)
		if !closedQ.Contains(p0) {
			t.Errorf("ContainsPointQuery(Closed).Contains(p0) = false, want true")
		}
		if closedQ.Contains(far) {
			t.Errorf("ContainsPointQuery(Closed).Contains(far) = true, want false")
		}

		closestQ := NewClosestEdgeQuery(index, NewClosestEdgeQueryOptions().MaxResults(1))
		results := closestQ.FindEdges(NewMinDistanceToPointTarget(p0))
		if len(results) != 1 || results[0].EdgeID() != 0 || results[0].Distance() != 0 {
			t.Errorf("ClosestEdgeQuery.FindEdges(p0) = %+v, want 1 result with EdgeID=0 Distance=0", results)
		}

		crossQ := NewCrossingEdgeQuery(index)
		if got := crossQ.Crossings(parsePoint("9:20"), p0, cp, CrossingTypeInterior); len(got) != 0 {
			t.Errorf("Crossings(Interior) = %v, want empty", got)
		}
		if got := crossQ.Crossings(parsePoint("9:20"), p0, cp, CrossingTypeAll); !slices.Equal(got, []int{0}) {
			t.Errorf("Crossings(All) = %v, want [0]", got)
		}
	})

	t.Run("LaxPolylineOneVertex", func(t *testing.T) {
		// 1-vertex LaxPolyline has 0 edges and is empty in ShapeIndex.
		lp := LaxPolylineFromPoints([]Point{p0})
		index := NewShapeIndex()
		index.Add(lp)

		for _, model := range []VertexModel{VertexModelOpen, VertexModelSemiOpen, VertexModelClosed} {
			q := NewContainsPointQuery(index, model)
			if q.Contains(p0) {
				t.Errorf("1-vertex LaxPolyline ContainsPointQuery(model=%v).Contains(p0) = true, want false", model)
			}
		}

		closestQ := NewClosestEdgeQuery(index, NewClosestEdgeQueryOptions().MaxResults(1))
		if results := closestQ.FindEdges(NewMinDistanceToPointTarget(p0)); len(results) != 0 {
			t.Errorf("1-vertex LaxPolyline ClosestEdgeQuery.FindEdges(p0) = %+v, want empty", results)
		}
		if got := closestQ.Distance(NewMinDistanceToPointTarget(p0)); got != s1.InfChordAngle() {
			t.Errorf("1-vertex LaxPolyline ClosestEdgeQuery.Distance(p0) = %v, want InfChordAngle", got)
		}

		crossQ := NewCrossingEdgeQuery(index)
		if got := crossQ.Crossings(parsePoint("9:20"), p0, lp, CrossingTypeAll); len(got) != 0 {
			t.Errorf("1-vertex LaxPolyline Crossings(All) = %v, want empty", got)
		}
	})
}
