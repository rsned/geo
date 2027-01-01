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
	"math"
	"testing"

	"github.com/golang/geo/r3"
	"github.com/golang/geo/s1"
)

// The various Crossing methods are tested via s2edge_crosser_test

var distanceAbsError = s1.Angle(3 * machineEpsilon64)

func TestEdgeutilIntersectionError(t *testing.T) {
	// We repeatedly construct two edges that cross near a random point "p", and
	// measure the distance from the actual intersection point "x" to the
	// exact intersection point and also to the edges.

	var maxPointDist, maxEdgeDist s1.Angle
	for range 5000 {
		// We construct two edges AB and CD that intersect near "p".  The angle
		// between AB and CD (expressed as a slope) is chosen randomly between
		// 1e-15 and 1e15 such that its logarithm is uniformly distributed.
		// Similarly, two edge lengths approximately between 1e-15 and 1 are
		// chosen.  The edge endpoints are chosen such that they are often very
		// close to the other edge (i.e., barely crossing).  Taken together this
		// ensures that we test both long and very short edges that intersect at
		// both large and very small angles.
		//
		// Sometimes the edges we generate will not actually cross, in which case
		// we simply try again.
		f := randomFrame()
		p := f.col(0)
		d1 := f.col(1)
		d2 := f.col(2)

		slope := 1e-15 * math.Pow(1e30, randomFloat64())
		d2 = Point{d1.Add(d2.Mul(slope)).Normalize()}
		var a, b, c, d Point

		// Find a pair of segments that cross.
		for {
			abLen := math.Pow(1e-15, randomFloat64())
			cdLen := math.Pow(1e-15, randomFloat64())
			aFraction := math.Pow(1e-5, randomFloat64())
			if oneIn(2) {
				aFraction = 1 - aFraction
			}
			cFraction := math.Pow(1e-5, randomFloat64())
			if oneIn(2) {
				cFraction = 1 - cFraction
			}
			a = Point{p.Sub(d1.Mul(aFraction * abLen)).Normalize()}
			b = Point{p.Add(d1.Mul((1 - aFraction) * abLen)).Normalize()}
			c = Point{p.Sub(d2.Mul(cFraction * cdLen)).Normalize()}
			d = Point{p.Add(d2.Mul((1 - cFraction) * cdLen)).Normalize()}
			if NewEdgeCrosser(a, b).CrossingSign(c, d) == Cross {
				break
			}
		}

		// Each constructed edge should be at most 1.5 * machineEpsilon64 away from the
		// original point P.
		if got, want := DistanceFromSegment(p, a, b), s1.Angle(1.5*machineEpsilon64)+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v, want %v", p, a, b, got, want)
		}
		if got, want := DistanceFromSegment(p, c, d), s1.Angle(1.5*machineEpsilon64)+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v, want %v", p, c, d, got, want)
		}

		// Verify that the expected intersection point is close to both edges and
		// also close to the original point P. (It might not be very close to P
		// if the angle between the edges is very small.)
		expected := intersectionExact(a, b, c, d)
		if got, want := DistanceFromSegment(expected, a, b), s1.Angle(3*machineEpsilon64)+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v, want %v", expected, a, b, got, want)
		}
		if got, want := DistanceFromSegment(expected, c, d), s1.Angle(3*machineEpsilon64)+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v, want %v", expected, c, d, got, want)
		}
		if got, want := expected.Distance(p), s1.Angle(3*machineEpsilon64/slope)+intersectionError; got > want {
			t.Errorf("%v.Distance(%v) = %v, want %v", expected, p, got, want)
		}

		// Now we actually test the Intersection() method.
		actual := Intersection(a, b, c, d)
		distAB := DistanceFromSegment(actual, a, b)
		distCD := DistanceFromSegment(actual, c, d)
		pointDist := expected.Distance(actual)
		if got, want := distAB, intersectionError+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v want <= %v", actual, a, b, got, want)
		}
		if got, want := distCD, intersectionError+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v want <= %v", actual, c, d, got, want)
		}
		if got, want := pointDist, intersectionError; got > want {
			t.Errorf("%v.Distance(%v) = %v want <= %v", expected, actual, got, want)
		}
		maxEdgeDist = max(maxEdgeDist, distAB, distCD)
		maxPointDist = max(maxPointDist, pointDist)
	}
}

func TestAngleContainsVertex(t *testing.T) {
	a := PointFromCoords(1, 0, 0)
	b := PointFromCoords(0, 1, 0)
	refB := b.referenceDir()

	// Degenerate angle ABA.
	if AngleContainsVertex(a, b, a) {
		t.Errorf("AngleContainsVertex(%v, %v, %v = true, want false", a, b, a)
	}

	// An angle where A == referenceDir(B).
	if !AngleContainsVertex(refB, b, a) {
		t.Errorf("AngleContainsVertex(%v, %v, %v = false, want true", refB, b, a)
	}

	// An angle where C == referenceDir(B).
	if AngleContainsVertex(a, b, refB) {
		t.Errorf("AngleContainsVertex(%v, %v, %v = true, want false", a, b, refB)
	}

	// Verify that when a set of polygons tile the region around the vertex,
	// exactly one of those polygons contains the vertex.
	loop := RegularLoop(b, s1.Angle(10)*s1.Degree, 10)
	count := 0
	for i, v := range loop.Vertices() {
		if AngleContainsVertex(loop.Vertex(i+1), b, v) {
			count++
		}
	}
	if count != 1 {
		t.Errorf("with a set of polygons tiled around a vertex, only one should contain the vertex, got %d", count)
	}
}

func TestExactIntersectionUnderflow(t *testing.T) {
	// Two collinear edges whose normals underflow in float64 when normalized.
	a0 := PointFromCoords(1, 0, 0)
	a1 := PointFromCoords(1, 2e-300, 0)
	b0 := PointFromCoords(1, 1e-300, 0)
	b1 := PointFromCoords(1, 3e-300, 0)
	want := PointFromCoords(1, 1e-300, 0)
	for _, tc := range [][4]Point{
		{a0, a1, b0, b1},
		{a1, a0, b0, b1},
		{b0, b1, a0, a1},
		{b1, b0, a1, a0},
	} {
		if got := Intersection(tc[0], tc[1], tc[2], tc[3]); got != want {
			t.Errorf("Intersection(%v, %v, %v, %v) = %v, want %v", tc[0], tc[1], tc[2], tc[3], got, want)
		}
	}
}

func TestExactIntersectionSignCollinear(t *testing.T) {
	// Two collinear edges with nearly antipodal endpoints.
	a0 := PointFromCoords(-1, -1.6065916409055676e-10, 0)
	a1 := PointFromCoords(1, 0, 0)
	b0 := PointFromCoords(1, -4.7617930898495072e-13, 0)
	b1 := PointFromCoords(-1, 1.2678623820887328e-09, 0)
	want := b0
	if got := Intersection(a0, a1, b0, b1); got != want {
		t.Errorf("Intersection(%v, %v, %v, %v) = %v, want %v", a0, a1, b0, b1, got, want)
	}
}

func TestExactIntersectionSignNonCollinear(t *testing.T) {
	want := PointFromCoords(1, 0, 0)

	// 1. Well-conditioned crossing edges exercising both signs of b0Dist < b1Dist
	// in intersectionStableSorted (which must succeed with ok == true) and both
	// signs of RobustSign(a0, a1, b1) in intersectionExact.
	sa0 := PointFromLatLng(LatLngFromDegrees(0, -20))
	sa1 := PointFromLatLng(LatLngFromDegrees(0, 30))
	sb0 := PointFromLatLng(LatLngFromDegrees(-20, 0))
	sb1 := PointFromLatLng(LatLngFromDegrees(30, 0))
	if got := CrossingSign(sa0, sa1, sb0, sb1); got != Cross {
		t.Fatalf("CrossingSign(%v, %v, %v, %v) = %v, want Cross", sa0, sa1, sb0, sb1, got)
	}
	for _, tc := range [][4]Point{
		{sa0, sa1, sb0, sb1},
		{sa1, sa0, sb0, sb1},
		{sa0, sa1, sb1, sb0},
		{sb0, sb1, sa0, sa1},
	} {
		gotStable, ok := intersectionStableSorted(tc[0], tc[1], tc[2], tc[3])
		if !ok {
			t.Errorf("intersectionStableSorted(%v, %v, %v, %v) = (%v, false), want ok=true",
				tc[0], tc[1], tc[2], tc[3], gotStable)
		} else if dist := gotStable.Distance(want); dist > intersectionError {
			t.Errorf("intersectionStableSorted(%v, %v, %v, %v) = %v (distance %v), want within %v of %v",
				tc[0], tc[1], tc[2], tc[3], gotStable, dist, intersectionError, want)
		}
		if got := intersectionExact(tc[0], tc[1], tc[2], tc[3]); got.Distance(want) > intersectionError {
			t.Errorf("intersectionExact(%v, %v, %v, %v) = %v (distance %v), want within %v of %v",
				tc[0], tc[1], tc[2], tc[3], got, got.Distance(want), intersectionError, want)
		}
		if got := Intersection(tc[0], tc[1], tc[2], tc[3]); got.Distance(want) > intersectionError {
			t.Errorf("Intersection(%v, %v, %v, %v) = %v (distance %v), want within %v of %v",
				tc[0], tc[1], tc[2], tc[3], got, got.Distance(want), intersectionError, want)
		}
	}

	// 2. Nearly-antipodal non-collinear edges crossing at (1, 0, 0), exercising
	// both signs of RobustSign(a0, a1, b1) in intersectionExact's non-collinear
	// !xP.IsZero() path via fallback from intersectionStable.
	na0 := PointFromLatLng(LatLngFromDegrees(0, -1))
	na1 := PointFromLatLng(LatLngFromDegrees(0, 178))
	nb0 := PointFromLatLng(LatLngFromDegrees(-1, 0))
	nb1 := PointFromLatLng(LatLngFromDegrees(178, 0))
	if got := CrossingSign(na0, na1, nb0, nb1); got != Cross {
		t.Fatalf("CrossingSign(%v, %v, %v, %v) = %v, want Cross", na0, na1, nb0, nb1, got)
	}
	for _, tc := range [][4]Point{
		{na0, na1, nb0, nb1},
		{na1, na0, nb0, nb1},
		{na0, na1, nb1, nb0},
		{nb0, nb1, na0, na1},
	} {
		if got := intersectionExact(tc[0], tc[1], tc[2], tc[3]); got.Distance(want) > intersectionError {
			t.Errorf("intersectionExact(%v, %v, %v, %v) = %v (distance %v), want within %v of %v",
				tc[0], tc[1], tc[2], tc[3], got, got.Distance(want), intersectionError, want)
		}
		if got := Intersection(tc[0], tc[1], tc[2], tc[3]); got.Distance(want) > intersectionError {
			t.Errorf("Intersection(%v, %v, %v, %v) = %v (distance %v), want within %v of %v",
				tc[0], tc[1], tc[2], tc[3], got, got.Distance(want), intersectionError, want)
		}
	}
}

func TestIntersectionStableSortedUnderflowFallback(t *testing.T) {
	// Tiny subnormal cross-product norm triggers smallestNormalFloat64 fallback
	// in intersectionStableSorted instead of returning a non-unit vector.
	a0 := PointFromCoords(1, 0, 0)
	a1 := PointFromCoords(1, 1e-200, 0)
	b0 := PointFromCoords(1, 0.5e-200, -1e-200)
	b1 := PointFromCoords(1, 0.5e-200, 1e-200)
	if got, ok := intersectionStableSorted(a0, a1, b0, b1); ok {
		t.Errorf("intersectionStableSorted(%v, %v, %v, %v) = (%v, true), want ok=false fallback", a0, a1, b0, b1, got)
	}
	got := Intersection(a0, a1, b0, b1)
	if !got.IsUnit() || got.Distance(a0) > intersectionError {
		t.Errorf("Intersection(%v, %v, %v, %v) = %v (unit=%v, distance %v), want unit point within %v of %v",
			a0, a1, b0, b1, got, got.IsUnit(), got.Distance(a0), intersectionError, a0)
	}
}

func TestSymbolicCrossProd(t *testing.T) {
	// Cover all 4 branches of symbolicCrossProdSorted and both orderings of
	// symbolicCrossProd (matching C++ s2edge_crossings_test.cc).
	tests := []struct {
		name string
		a, b Point
		want Point
	}{
		// Branch 1: b.X != 0 || b.Y != 0
		{
			name: "b_xy_nonzero_a_lt_b",
			a:    Point{r3.Vector{X: 1, Y: 0, Z: 0}},
			b:    Point{r3.Vector{X: 1 + machineEpsilon64, Y: 0, Z: 0}},
			want: Point{r3.Vector{X: 0, Y: 1, Z: 0}},
		},
		{
			name: "b_xy_nonzero_b_lt_a",
			a:    Point{r3.Vector{X: 0, Y: 1 + machineEpsilon64, Z: 0}},
			b:    Point{r3.Vector{X: 0, Y: 1, Z: 0}},
			want: Point{r3.Vector{X: 1, Y: 0, Z: 0}},
		},
		{
			name: "b_y_neg_nonzero",
			a:    Point{r3.Vector{X: 0, Y: 0, Z: 0}},
			b:    Point{r3.Vector{X: 0, Y: -1, Z: 0}},
			want: Point{r3.Vector{X: 1, Y: 0, Z: 0}},
		},
		// Branch 2: b.X == 0 && b.Y == 0 && b.Z != 0
		{
			name: "b_z_nonzero_b_lt_a",
			a:    Point{r3.Vector{X: 0, Y: 0, Z: 1}},
			b:    Point{r3.Vector{X: 0, Y: 0, Z: -1}},
			want: Point{r3.Vector{X: -1, Y: 0, Z: 0}},
		},
		{
			name: "b_z_nonzero_zero_a",
			a:    Point{r3.Vector{X: 0, Y: 0, Z: 0}},
			b:    Point{r3.Vector{X: 0, Y: 0, Z: -1}},
			want: Point{r3.Vector{X: -1, Y: 0, Z: 0}},
		},
		// Branch 3: b == 0 && (a.X != 0 || a.Y != 0)
		{
			name: "b_zero_a_xy_nonzero",
			a:    Point{r3.Vector{X: -1, Y: 0, Z: 0}},
			b:    Point{r3.Vector{X: 0, Y: 0, Z: 0}},
			want: Point{r3.Vector{X: 0, Y: 1, Z: 0}},
		},
		// Branch 4: a == 0 && b == 0 (or a = (0,0,-1), b = (0,0,0))
		{
			name: "b_zero_a_z_nonzero",
			a:    Point{r3.Vector{X: 0, Y: 0, Z: -1}},
			b:    Point{r3.Vector{X: 0, Y: 0, Z: 0}},
			want: Point{r3.Vector{X: 1, Y: 0, Z: 0}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Point{symbolicCrossProd(tc.a, tc.b).Normalize()}
			if got != tc.want {
				t.Errorf("symbolicCrossProd(%v, %v).Normalize() = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestAntipodalIntersection(t *testing.T) {
	// Antipodal collinear pairs with CrossingSign == Cross exercise the
	// symbolicCrossProd fallback (including non-unit normal normalization)
	// and lexicographically smallest interior endpoint selection in intersectionExact.
	tests := []struct {
		name           string
		a0, a1, b0, b1 Point
		want           Point
	}{
		{
			name: "one_antipodal_collinear_xz",
			a0:   PointFromCoords(1, 0, 0),
			a1:   PointFromCoords(-1, 0, 0),
			b0:   PointFromCoords(0, 0, 1),
			b1:   PointFromCoords(1, 0, -1),
			want: PointFromCoords(0, 0, 1),
		},
		{
			name: "both_antipodal_collinear_xz",
			a0:   PointFromCoords(1, 0, 0),
			a1:   PointFromCoords(-1, 0, 0),
			b0:   PointFromCoords(1, 0, -1),
			b1:   PointFromCoords(-1, 0, 1),
			want: PointFromCoords(-1, 0, 1),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if gotSign := CrossingSign(tc.a0, tc.a1, tc.b0, tc.b1); gotSign != Cross {
				t.Fatalf("CrossingSign(%v, %v, %v, %v) = %v, want Cross", tc.a0, tc.a1, tc.b0, tc.b1, gotSign)
			}
			if got := intersectionExact(tc.a0, tc.a1, tc.b0, tc.b1); got != tc.want {
				t.Errorf("intersectionExact(%v, %v, %v, %v) = %v, want %v", tc.a0, tc.a1, tc.b0, tc.b1, got, tc.want)
			}
		})
	}
}

func TestCompareEdgesOrderInvariant(t *testing.T) {
	v0 := PointFromCoords(0, 1, 0)
	v1 := PointFromCoords(1, 0, 0)
	v2 := PointFromCoords(0, 0, 1) // v2 < v0 < v1 lexicographically
	tests := []struct {
		name           string
		a0, a1, b0, b1 Point
		want           bool
	}{
		{name: "equal_same_order", a0: v0, a1: v1, b0: v0, b1: v1, want: false},
		{name: "equal_a_reversed", a0: v1, a1: v0, b0: v0, b1: v1, want: false},
		{name: "equal_b_reversed", a0: v0, a1: v1, b0: v1, b1: v0, want: false},
		{name: "equal_both_reversed", a0: v1, a1: v0, b0: v1, b1: v0, want: false},
		{name: "shared_min_a1_lt_b1", a0: v2, a1: v0, b0: v2, b1: v1, want: true},
		{name: "shared_min_reversed_a1_lt_b1", a0: v0, a1: v2, b0: v1, b1: v2, want: true},
		{name: "shared_min_a1_gt_b1", a0: v2, a1: v1, b0: v2, b1: v0, want: false},
		{name: "shared_min_reversed_a1_gt_b1", a0: v1, a1: v2, b0: v0, b1: v2, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := compareEdges(tc.a0, tc.a1, tc.b0, tc.b1); got != tc.want {
				t.Errorf("compareEdges(%v, %v, %v, %v) = %v, want %v", tc.a0, tc.a1, tc.b0, tc.b1, got, tc.want)
			}
		})
	}
}

func TestIntersectionInvariants(t *testing.T) {
	for range 2000 {
		var a, b, c, d Point
		for {
			a = randomPoint()
			b = randomPoint()
			// Swap X and Y without re-normalizing so (a-b).Norm2() == (c-d).Norm2()
			// holds identically (matching C++ GetIntersectionInvariants).
			c = Point{r3.Vector{X: a.Y, Y: a.X, Z: a.Z}}
			d = Point{r3.Vector{X: b.Y, Y: b.X, Z: b.Z}}
			if CrossingSign(a, b, c, d) == Cross {
				break
			}
		}
		if aLen2, cLen2 := a.Sub(b.Vector).Norm2(), c.Sub(d.Vector).Norm2(); aLen2 != cLen2 {
			t.Fatalf("equal-length construction mismatch: (%v,%v).Norm2() = %v, want %v (from (%v,%v))", a, b, aLen2, cLen2, c, d)
		}
		want := Intersection(a, b, c, d)
		// Test all 7 non-identity edge swap/reversal symmetries deterministically.
		perms := [7][4]Point{
			{b, a, c, d},
			{a, b, d, c},
			{b, a, d, c},
			{c, d, a, b},
			{d, c, a, b},
			{c, d, b, a},
			{d, c, b, a},
		}
		for _, p := range perms {
			if got := Intersection(p[0], p[1], p[2], p[3]); got != want {
				t.Errorf("Intersection(%v, %v, %v, %v) = %v, want %v (from (%v, %v, %v, %v))",
					p[0], p[1], p[2], p[3], got, want, a, b, c, d)
			}
		}
		if t.Failed() {
			return
		}
	}
}

// TODO(roberts): Differences from C++:
// func TestEdgeCrossingsRobustCrossProdCoverage(t* testing.T)
// func TestEdgeCrossingsSymbolicCrossProdConsistentWithSign(t* testing.T)
// func TestEdgeCrossingsRobustCrossProdMagnitude(t* testing.T)
// func TestEdgeCrossingsRobustCrossProdError(t* testing.T)
// func TestEdgeCrossingsIntersectionError(t* testing.T)
// func TestEdgeCrossingsGrazingIntersections(t* testing.T)
