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

func TestChainInterpolationQueryEmptyAndUninitialized(t *testing.T) {
	var uninit ChainInterpolationQuery
	if got := uninit.Length(); got != 0 {
		t.Errorf("uninitialized.Length() = %v, want 0", got)
	}
	if res := uninit.AtDistance(0); res.IsValid() {
		t.Errorf("uninitialized.AtDistance(0).IsValid() = true, want false")
	}
	if res := uninit.AtFraction(0.5); res.IsValid() {
		t.Errorf("uninitialized.AtFraction(0.5).IsValid() = true, want false")
	}
	if got := uninit.Slice(0, 1); len(got) != 0 {
		t.Errorf("uninitialized.Slice(0, 1) = %v, want empty", got)
	}

	nilQuery := NewChainInterpolationQuery(nil, -1)
	if nilQuery.AtDistance(0).IsValid() {
		t.Errorf("nil shape query returned valid result")
	}

	// Empty polyline shape has no edges.
	emptyPoly := &Polyline{}
	q := NewChainInterpolationQuery(emptyPoly, -1)
	if got := q.Length(); got != 0 {
		t.Errorf("empty polyline Length() = %v, want 0", got)
	}
	if res := q.AtFraction(0); res.IsValid() {
		t.Errorf("empty polyline AtFraction(0) valid, want invalid")
	}
	if got := q.Slice(0, 1); len(got) != 0 {
		t.Errorf("empty polyline Slice = %v, want empty", got)
	}

	// Full polygon has 1 chain with 0 edges.
	fullPoly := FullPolygon()
	qFull := NewChainInterpolationQuery(fullPoly, 0)
	if got := qFull.Length(); got != 0 {
		t.Errorf("full polygon Length() = %v, want 0", got)
	}
	if qFull.AtDistance(0).IsValid() {
		t.Errorf("full polygon chain 0 returned valid result")
	}
}

func TestChainInterpolationQuerySinglePolyline(t *testing.T) {
	// Equator polyline: (0:0) -> (0:1) -> (0:3) -> (0:6), edge lengths 1, 2, 3 deg.
	p0 := PointFromLatLng(LatLngFromDegrees(0, 0))
	p1 := PointFromLatLng(LatLngFromDegrees(0, 1))
	p2 := PointFromLatLng(LatLngFromDegrees(0, 3))
	p3 := PointFromLatLng(LatLngFromDegrees(0, 6))
	pl := Polyline{p0, p1, p2, p3}

	q := NewChainInterpolationQuery(&pl, -1)
	wantTotal := 6 * s1.Degree
	if !float64Near(q.Length().Radians(), wantTotal.Radians(), 1e-13) {
		t.Fatalf("Length() = %v, want %v", q.Length(), wantTotal)
	}

	// LengthBeforeEdge at every valid index [0, 3].
	wantBefore := []s1.Angle{0, 1 * s1.Degree, 3 * s1.Degree, 6 * s1.Degree}
	for i, want := range wantBefore {
		got := q.LengthBeforeEdge(i)
		if !float64Near(got.Radians(), want.Radians(), 1e-13) {
			t.Errorf("LengthBeforeEdge(%d) = %v, want %v", i, got, want)
		}
	}

	tests := []struct {
		name      string
		dist      s1.Angle
		wantLng   float64
		wantEdge  int
		wantClamp s1.Angle
	}{
		{name: "negative_clamps_to_start", dist: -1 * s1.Degree, wantLng: 0, wantEdge: 0, wantClamp: 0},
		{name: "start", dist: 0, wantLng: 0, wantEdge: 0, wantClamp: 0},
		{name: "mid_edge_0", dist: 0.5 * s1.Degree, wantLng: 0.5, wantEdge: 0, wantClamp: 0.5 * s1.Degree},
		{name: "vertex_1", dist: 1 * s1.Degree, wantLng: 1, wantEdge: 0, wantClamp: 1 * s1.Degree},
		{name: "mid_edge_1", dist: 2 * s1.Degree, wantLng: 2, wantEdge: 1, wantClamp: 2 * s1.Degree},
		{name: "vertex_2", dist: 3 * s1.Degree, wantLng: 3, wantEdge: 1, wantClamp: 3 * s1.Degree},
		{name: "mid_edge_2", dist: 4.5 * s1.Degree, wantLng: 4.5, wantEdge: 2, wantClamp: 4.5 * s1.Degree},
		{name: "end", dist: 6 * s1.Degree, wantLng: 6, wantEdge: 2, wantClamp: 6 * s1.Degree},
		{name: "past_end_clamps", dist: 10 * s1.Degree, wantLng: 6, wantEdge: 2, wantClamp: 6 * s1.Degree},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := q.AtDistance(tc.dist)
			if !res.IsValid() {
				t.Fatalf("AtDistance(%v) invalid", tc.dist)
			}
			if res.EdgeID() != tc.wantEdge {
				t.Errorf("EdgeID() = %d, want %d", res.EdgeID(), tc.wantEdge)
			}
			if !float64Near(res.Distance().Radians(), tc.wantClamp.Radians(), 1e-13) {
				t.Errorf("Distance() = %v, want %v", res.Distance(), tc.wantClamp)
			}
			wantPt := PointFromLatLng(LatLngFromDegrees(0, tc.wantLng))
			if d := res.Point().Distance(wantPt); d > 1e-12 {
				t.Errorf("Point() = %v, want %v (dist=%v)", LatLngFromPoint(res.Point()), LatLngFromPoint(wantPt), d)
			}
		})
	}
}

func TestChainInterpolationQueryMultiChainAndDegenerateEdges(t *testing.T) {
	// Multi-chain Polygon with 2 loops: chain 0 (4 edges) and chain 1 (3 edges).
	l0 := RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 0)), 2*s1.Degree, 4)
	l1 := RegularLoop(PointFromLatLng(LatLngFromDegrees(10, 10)), 1*s1.Degree, 3)
	poly := PolygonFromLoops([]*Loop{l0, l1})

	qAll := NewChainInterpolationQuery(poly, -1)
	q0 := NewChainInterpolationQuery(poly, 0)
	q1 := NewChainInterpolationQuery(poly, 1)

	if !float64Near(qAll.Length().Radians(), (q0.Length() + q1.Length()).Radians(), 1e-13) {
		t.Errorf("all chains Length() = %v, want sum %v", qAll.Length(), q0.Length()+q1.Length())
	}

	// Chain 1 starts at edge ID 4 in the polygon shape.
	chain1Start := poly.Chain(1).Start
	chain1Len := poly.Chain(1).Length
	if got := q1.LengthBeforeEdge(chain1Start); got != 0 {
		t.Errorf("q1.LengthBeforeEdge(%d) = %v, want 0", chain1Start, got)
	}
	if got := q1.LengthBeforeEdge(chain1Start + chain1Len); got != q1.Length() {
		t.Errorf("q1.LengthBeforeEdge(%d) = %v, want %v", chain1Start+chain1Len, got, q1.Length())
	}
	res1 := q1.AtFraction(0.5)
	if !res1.IsValid() || res1.EdgeID() < chain1Start || res1.EdgeID() >= chain1Start+chain1Len {
		t.Errorf("q1.AtFraction(0.5) edgeID = %d, want in [%d, %d)", res1.EdgeID(), chain1Start, chain1Start+chain1Len)
	}
	// Slice on a non-zero chainID with out-of-range fractions clamps cleanly.
	clamped := q1.Slice(-0.5, 1.5)
	if len(clamped) != chain1Len+1 {
		t.Errorf("q1.Slice(-0.5, 1.5) len = %d, want %d", len(clamped), chain1Len+1)
	}

	// Re-initializing an existing query resets cumulative values cleanly.
	wantL1Len := q1.Length()
	q1.Init(nil, -1)
	if q1.Length() != 0 || q1.AtFraction(0.5).IsValid() {
		t.Errorf("after Init(nil), query should be empty/invalid")
	}
	// LaxPolygon with an empty (full) chain 0 and non-empty chain 1.
	lax := LaxPolygonFromPoints([][]Point{{}, l1.Vertices()})
	q1.Init(lax, 0)
	if q1.Length() != 0 || q1.AtDistance(0).IsValid() {
		t.Errorf("empty chain 0 in LaxPolygon should be invalid")
	}
	q1.Init(lax, 1)
	if !float64Near(q1.Length().Radians(), wantL1Len.Radians(), 1e-13) {
		t.Errorf("LaxPolygon chain 1 Length() = %v, want %v", q1.Length(), wantL1Len)
	}

	// Degenerate zero-length edges: (0:0) -> (0:0) -> (0:2) -> (0:2) -> (0:2).
	a := PointFromLatLng(LatLngFromDegrees(0, 0))
	b := PointFromLatLng(LatLngFromDegrees(0, 2))
	degen := Polyline{a, a, b, b, b}
	qDeg := NewChainInterpolationQuery(&degen, -1)
	if !float64Near(qDeg.Length().Radians(), (2 * s1.Degree).Radians(), 1e-13) {
		t.Fatalf("degenerate polyline Length() = %v, want 2 deg", qDeg.Length())
	}
	// At distance 0, returns first degenerate edge (edge 0).
	if res := qDeg.AtDistance(0); !res.IsValid() || res.EdgeID() != 0 {
		t.Errorf("AtDistance(0) = %+v, want edge 0", res)
	}
	// At distance = total length, returns first edge reaching total length (edge 1).
	if res := qDeg.AtDistance(qDeg.Length()); !res.IsValid() || res.EdgeID() != 1 {
		t.Errorf("AtDistance(Length) = %+v, want edge 1", res)
	}
	// All-degenerate polyline: every edge has length 0.
	allDegen := Polyline{a, a, a}
	qAllDegen := NewChainInterpolationQuery(&allDegen, -1)
	if res := qAllDegen.AtDistance(0); !res.IsValid() || res.EdgeID() != 0 || res.Point() != a {
		t.Errorf("all-degenerate AtDistance(0) = %+v, want edge 0 at %v", res, a)
	}
}

func TestChainInterpolationQuerySlice(t *testing.T) {
	// Equator polyline: (0:0) -> (0:1) -> (0:3) -> (0:6).
	p0 := PointFromLatLng(LatLngFromDegrees(0, 0))
	p1 := PointFromLatLng(LatLngFromDegrees(0, 1))
	p2 := PointFromLatLng(LatLngFromDegrees(0, 3))
	p3 := PointFromLatLng(LatLngFromDegrees(0, 6))
	pl := Polyline{p0, p1, p2, p3}
	q := NewChainInterpolationQuery(&pl, -1)

	// Full forward slice (0, 1) -> all 4 vertices.
	full := q.Slice(0, 1)
	if len(full) != 4 {
		t.Fatalf("Slice(0, 1) len = %d, want 4", len(full))
	}
	for i, want := range []Point{p0, p1, p2, p3} {
		if d := full[i].Distance(want); d > 1e-12 {
			t.Errorf("full[%d] dist to want = %v", i, d)
		}
	}

	// Partial slice (1/12, 5/6) = 0.5 deg to 5.0 deg -> [0.5, 1, 3, 5].
	part := q.Slice(0.5/6.0, 5.0/6.0)
	wantLngs := []float64{0.5, 1.0, 3.0, 5.0}
	if len(part) != len(wantLngs) {
		t.Fatalf("partial Slice len = %d, want %d", len(part), len(wantLngs))
	}
	for i, lng := range wantLngs {
		want := PointFromLatLng(LatLngFromDegrees(0, lng))
		if d := part[i].Distance(want); d > 1e-12 {
			t.Errorf("part[%d] = %v, want lng %v (dist=%v)", i, LatLngFromPoint(part[i]), lng, d)
		}
	}

	// Reversed slice (5/6, 1/12) -> [5, 3, 1, 0.5] appended to existing prefix.
	prefix := []Point{p3}
	rev := q.AddSlice(5.0/6.0, 0.5/6.0, prefix)
	if len(rev) != 1+len(wantLngs) {
		t.Fatalf("AddSlice reversed len = %d, want %d", len(rev), 1+len(wantLngs))
	}
	if rev[0] != p3 {
		t.Errorf("AddSlice corrupted prefix element")
	}
	for i := range wantLngs {
		want := PointFromLatLng(LatLngFromDegrees(0, wantLngs[len(wantLngs)-1-i]))
		if d := rev[1+i].Distance(want); d > 1e-12 {
			t.Errorf("rev[%d] = %v, want %v (dist=%v)", 1+i, LatLngFromPoint(rev[1+i]), LatLngFromPoint(want), d)
		}
	}

	// Zero-length slice (0.5, 0.5) returns two identical points.
	zeroSlice := q.Slice(0.5, 0.5)
	if len(zeroSlice) != 2 || zeroSlice[0].Distance(zeroSlice[1]) > 1e-15 {
		t.Errorf("Slice(0.5, 0.5) = %v, want 2 equal points", zeroSlice)
	}
}

func TestChainInterpolationQueryPanics(t *testing.T) {
	pl := Polyline{
		PointFromLatLng(LatLngFromDegrees(0, 0)),
		PointFromLatLng(LatLngFromDegrees(0, 1)),
	}
	q := NewChainInterpolationQuery(&pl, 0)

	expectPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s: expected panic, got none", name)
			}
		}()
		fn()
	}

	expectPanic("chainID out of range", func() {
		NewChainInterpolationQuery(&pl, 1)
	})
	expectPanic("LengthBeforeEdge negative", func() {
		q.LengthBeforeEdge(-1)
	})
	expectPanic("LengthBeforeEdge MinInt", func() {
		q.LengthBeforeEdge(math.MinInt)
	})
	expectPanic("LengthBeforeEdge past end", func() {
		q.LengthBeforeEdge(2)
	})
	expectPanic("LengthBeforeEdge uninitialized", func() {
		var u ChainInterpolationQuery
		u.LengthBeforeEdge(0)
	})
	expectPanic("LengthBeforeEdge before non-zero chain start", func() {
		l0 := RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 0)), 2*s1.Degree, 4)
		l1 := RegularLoop(PointFromLatLng(LatLngFromDegrees(10, 10)), 1*s1.Degree, 3)
		p := PolygonFromLoops([]*Loop{l0, l1})
		q1 := NewChainInterpolationQuery(p, 1)
		q1.LengthBeforeEdge(p.Chain(1).Start - 1)
	})
}
