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

	"github.com/golang/geo/r3"
	"github.com/golang/geo/s1"
)

func rawPoint(x, y, z float64) Point {
	return Point{r3.Vector{X: x, Y: y, Z: z}}
}

func normalizeIfNeeded(p Point) Point {
	if !p.IsUnit() {
		return Point{p.Normalize()}
	}
	return p
}

func checkCompareEdgeDistance(t *testing.T, x, a0, a1 Point, r s1.ChordAngle, wantSign int, wantPrec precision) {
	t.Helper()
	x = normalizeIfNeeded(x)
	a0 = normalizeIfNeeded(a0)
	a1 = normalizeIfNeeded(a1)

	dblSign := triageCompareEdgeDistance(x, a0, a1, float64(r))
	exactSign := exactCompareEdgeDistance(x, a0, a1, r)

	if exactSign != wantSign {
		t.Errorf("exactCompareEdgeDistance(%v, %v, %v, %v) = %d, want %d", x, a0, a1, r, exactSign, wantSign)
	}
	if dblSign != 0 && dblSign != exactSign {
		t.Errorf("triageCompareEdgeDistance(%v, %v, %v, %v) = %d, want %d", x, a0, a1, r, dblSign, exactSign)
	}

	gotPrec := exactPrecision
	if dblSign != 0 {
		gotPrec = float64Precision
	}
	if gotPrec != wantPrec {
		t.Errorf("CompareEdgeDistance(%v, %v, %v, %v) precision = %v, want %v", x, a0, a1, r, gotPrec, wantPrec)
	}

	if got := CompareEdgeDistance(x, a0, a1, r); got != wantSign {
		t.Errorf("CompareEdgeDistance(%v, %v, %v, %v) = %d, want %d", x, a0, a1, r, got, wantSign)
	}
}

func TestCompareEdgeDistanceCoverage(t *testing.T) {
	// Test triageCompareLineSin2Distance.
	checkCompareEdgeDistance(t,
		rawPoint(1, 1e-10, 1e-15), rawPoint(1, 0, 0), rawPoint(0, 1, 0),
		s1.ChordAngleFromAngle(s1.Angle(1e-15+machineEpsilon64)), -1, float64Precision)
	checkCompareEdgeDistance(t,
		rawPoint(1, 1, 1e-15), rawPoint(1, 0, 0), rawPoint(0, 1, 0),
		s1.ChordAngleFromAngle(s1.Angle(1e-15+machineEpsilon64)), -1, exactPrecision)
	checkCompareEdgeDistance(t,
		rawPoint(1, 1, 1e-40), rawPoint(1, 0, 0), rawPoint(0, 1, 0),
		s1.ChordAngleFromAngle(s1.Angle(1e-40)), -1, exactPrecision)
	checkCompareEdgeDistance(t,
		rawPoint(1, 1, 0), rawPoint(1, 0, 0), rawPoint(0, 1, 0),
		0, 0, exactPrecision)

	// Test triageCompareLineCos2Distance.
	// Note: C++ uses 3*DBL_EPSILON here; Go's math.Sin rounds ChordAngleFromAngle
	// 1 ULP higher near pi/2, so 4*machineEpsilon64 is needed to clear the
	// float64 triage error bound.
	checkCompareEdgeDistance(t,
		rawPoint(1e-15, 0, 1), rawPoint(1, 0, 0), rawPoint(0, 1, 0),
		s1.ChordAngleFromAngle(s1.Angle(math.Pi/2-1e-15-4*machineEpsilon64)),
		1, float64Precision)
	checkCompareEdgeDistance(t,
		rawPoint(1e-15, 0, 1), rawPoint(1, 0, 0), rawPoint(0, 1, 0),
		s1.ChordAngleFromAngle(s1.Angle(math.Pi/2-1e-15-machineEpsilon64)),
		1, exactPrecision)
	checkCompareEdgeDistance(t,
		rawPoint(1e-40, 0, 1), rawPoint(1, 0, 0), rawPoint(0, 1, 0),
		s1.RightChordAngle, -1, exactPrecision)
	checkCompareEdgeDistance(t,
		rawPoint(0, 0, 1), rawPoint(1, 0, 0), rawPoint(0, 1, 0),
		s1.RightChordAngle, 0, exactPrecision)

	// Test cases where the closest point is an edge endpoint.
	checkCompareEdgeDistance(t,
		rawPoint(1e-15, -1, 0), rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		s1.RightChordAngle, -1, float64Precision)
	checkCompareEdgeDistance(t,
		rawPoint(-1, -1, 1), rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		s1.RightChordAngle, 1, float64Precision)
	checkCompareEdgeDistance(t,
		rawPoint(1e-18, -1, 0), rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		s1.RightChordAngle, -1, exactPrecision)
	checkCompareEdgeDistance(t,
		rawPoint(1e-100, -1, 0), rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		s1.RightChordAngle, -1, exactPrecision)
	checkCompareEdgeDistance(t,
		rawPoint(0, -1, 0), rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		s1.RightChordAngle, 0, exactPrecision)

	// Test cases where x == -a0 or x == -a1.
	checkCompareEdgeDistance(t,
		rawPoint(-1, 0, 0), rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		s1.RightChordAngle, 1, float64Precision)
	checkCompareEdgeDistance(t,
		rawPoint(-1, 0, 0), rawPoint(1, 0, 0), rawPoint(1e-18, 1, 0),
		s1.RightChordAngle, 1, exactPrecision)
	checkCompareEdgeDistance(t,
		rawPoint(-1, 0, 0), rawPoint(1, 0, 0), rawPoint(1e-100, 1, 0),
		s1.RightChordAngle, 1, exactPrecision)
	checkCompareEdgeDistance(t,
		rawPoint(0, -1, 0), rawPoint(1, 0, 0), rawPoint(0, 1, 0),
		s1.RightChordAngle, 0, exactPrecision)

	// Test degenerate edge (a0 == a1).
	checkCompareEdgeDistance(t,
		rawPoint(1, 0, 0), rawPoint(0, 1, 0), rawPoint(0, 1, 0),
		s1.RightChordAngle, 0, exactPrecision)
	// Test obtuse thresholds (r > RightChordAngle) closest to an endpoint.
	checkCompareEdgeDistance(t,
		rawPoint(-1, 0, 0), rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		s1.ChordAngleFromAngle(2*math.Pi/3), 1, float64Precision)
	// Obtuse borderline case where |cosXY - cosR| = 10*unitRoundoff64 lies
	// within the sound error bound (13*unitRoundoff64) and must fall back to exact.
	checkCompareEdgeDistance(t,
		rawPoint(1, 0, 0), rawPoint(-1, 0, 0), rawPoint(-1, 0, 0),
		s1.ChordAngleFromSquaredLength(4-10*machineEpsilon64), 1, exactPrecision)

	// Test special chord angle bounds (negative and infinite).
	if got := CompareEdgeDistance(PointFromCoords(1, 1, 0), PointFromCoords(1, 0, 0), PointFromCoords(0, 1, 0), s1.NegativeChordAngle); got != 1 {
		t.Errorf("CompareEdgeDistance with NegativeChordAngle = %d, want 1", got)
	}
	if got := CompareEdgeDistance(PointFromCoords(0, 0, 1), PointFromCoords(1, 0, 0), PointFromCoords(0, 1, 0), s1.InfChordAngle()); got != -1 {
		t.Errorf("CompareEdgeDistance with InfChordAngle = %d, want -1", got)
	}
}

func TestCompareEdgeDistanceConsistency(t *testing.T) {
	const iters = 1000
	for range iters {
		a0 := choosePointNearPlaneOrAxes()
		length := s1.Angle(math.Pi * math.Pow(1e-20, randomFloat64()))
		a1 := InterpolateAtDistance(length, a0, choosePointNearPlaneOrAxes())
		if oneIn(2) {
			a1 = Point{a1.Mul(-1)}
		}
		if a0.Vector == a1.Mul(-1) {
			continue // Not allowed by API.
		}
		n := Point{a0.PointCross(a1).Normalize()}
		f := math.Pow(1e-20, randomFloat64())
		a := Point{a0.Mul(1 - f).Add(a1.Mul(f)).Normalize()}
		r := s1.Angle(math.Pi / 2 * math.Pow(1e-20, randomFloat64()))
		if oneIn(2) {
			r = s1.Angle(math.Pi/2) - r
		}
		x := InterpolateAtDistance(r, a, n)
		if oneIn(5) {
			// Replace x with a random point that is closest to an edge endpoint.
			for {
				x = choosePointNearPlaneOrAxes()
				if !(CompareEdgeDirections(a0, x, a0, a1) > 0 && CompareEdgeDirections(x, a1, a0, a1) > 0) {
					break
				}
			}
			r = min(x.Distance(a0), x.Distance(a1))
		}
		ca := s1.ChordAngleFromAngle(r)
		dblSign := triageCompareEdgeDistance(x, a0, a1, float64(ca))
		exactSign := exactCompareEdgeDistance(x, a0, a1, ca)
		if got := CompareEdgeDistance(x, a0, a1, ca); got != exactSign {
			t.Errorf("CompareEdgeDistance(%v, %v, %v, %v) = %d, want %d", x, a0, a1, ca, got, exactSign)
		}
		if dblSign != 0 && dblSign != exactSign {
			t.Errorf("triageCompareEdgeDistance(%v, %v, %v, %v) = %d, want %d", x, a0, a1, ca, dblSign, exactSign)
		}
	}
}

func TestCompareEdgePairDistanceCoverage(t *testing.T) {
	x := PointFromCoords(1, 0, 0)
	y := PointFromCoords(0, 1, 0)
	z := PointFromCoords(0, 0, 1)
	a := rawPoint(1, 1e-100, 1e-99)
	b := rawPoint(1, 1e-100, -1e-99)

	tests := []struct {
		name           string
		a0, a1, b0, b1 Point
		r              s1.ChordAngle
		want           int
	}{
		// Interior crossing.
		{"crossing r=0", x, y, a, b, 0, 0},
		{"crossing r=1", x, y, a, b, s1.ChordAngleFromAngle(1), -1},
		{"crossing r=-1", x, y, a, b, s1.ChordAngleFromAngle(-1), 1},

		// Shared endpoint.
		{"shared a0==b0", x, y, x, z, 0, 0},
		{"shared a0==b1", x, y, z, x, 0, 0},
		{"shared a1==b0", y, x, x, z, 0, 0},
		{"shared a1==b1", y, x, z, x, 0, 0},

		// One degenerate edge.
		{"degen A touching", x, x, x, y, 0, 0},
		{"degen B touching", x, y, x, x, 0, 0},
		{"degen A disjoint", x, x, y, z, s1.ChordAngleFromAngle(1), 1},
		{"degen B disjoint", y, z, x, x, s1.ChordAngleFromAngle(1), 1},

		// Both edges degenerate.
		{"both degen equal", x, x, x, x, 0, 0},
		{"both degen distinct", x, x, y, y, s1.ChordAngleFromAngle(1), 1},

		// Non-zero minimum distance achieved at each of the four endpoints.
		{"min at a0 hi", a, y, x, z, s1.ChordAngleFromAngle(1e-100 + 1e-115), -1},
		{"min at a0 lo", a, y, x, z, s1.ChordAngleFromAngle(1e-100 - 1e-115), 1},
		{"min at a1 hi", y, a, x, z, s1.ChordAngleFromAngle(1e-100 + 1e-115), -1},
		{"min at a1 lo", y, a, x, z, s1.ChordAngleFromAngle(1e-100 - 1e-115), 1},
		{"min at b0 hi", x, z, a, y, s1.ChordAngleFromAngle(1e-100 + 1e-115), -1},
		{"min at b0 lo", x, z, a, y, s1.ChordAngleFromAngle(1e-100 - 1e-115), 1},
		{"min at b1 hi", x, z, y, a, s1.ChordAngleFromAngle(1e-100 + 1e-115), -1},
		{"min at b1 lo", x, z, y, a, s1.ChordAngleFromAngle(1e-100 - 1e-115), 1},
	}

	for _, tc := range tests {
		if got := CompareEdgePairDistance(tc.a0, tc.a1, tc.b0, tc.b1, tc.r); got != tc.want {
			t.Errorf("%s: CompareEdgePairDistance = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func checkCompareEdgeDirections(t *testing.T, a0, a1, b0, b1 Point, wantSign int, wantPrec precision) {
	t.Helper()
	a0 = normalizeIfNeeded(a0)
	a1 = normalizeIfNeeded(a1)
	b0 = normalizeIfNeeded(b0)
	b1 = normalizeIfNeeded(b1)

	dblSign := triageCompareEdgeDirections(a0, a1, b0, b1)
	exactSign := exactCompareEdgeDirections(
		r3.PreciseVectorFromVector(a0.Vector),
		r3.PreciseVectorFromVector(a1.Vector),
		r3.PreciseVectorFromVector(b0.Vector),
		r3.PreciseVectorFromVector(b1.Vector),
	)

	if exactSign != wantSign {
		t.Errorf("exactCompareEdgeDirections = %d, want %d", exactSign, wantSign)
	}
	if dblSign != 0 && dblSign != exactSign {
		t.Errorf("triageCompareEdgeDirections = %d, want %d", dblSign, exactSign)
	}
	gotPrec := exactPrecision
	if dblSign != 0 {
		gotPrec = float64Precision
	}
	if gotPrec != wantPrec {
		t.Errorf("CompareEdgeDirections precision = %v, want %v", gotPrec, wantPrec)
	}

	neg := func(p Point) Point { return Point{p.Mul(-1)} }
	identities := []struct {
		name           string
		p0, p1, q0, q1 Point
		want           int
	}{
		{"base", a0, a1, b0, b1, wantSign},
		{"swap edges", b0, b1, a0, a1, wantSign},
		{"neg A", neg(a0), neg(a1), b0, b1, wantSign},
		{"neg B", a0, a1, neg(b0), neg(b1), wantSign},
		{"rev A", a1, a0, b0, b1, -wantSign},
		{"rev B", a0, a1, b1, b0, -wantSign},
		{"neg a0", neg(a0), a1, b0, b1, -wantSign},
		{"neg a1", a0, neg(a1), b0, b1, -wantSign},
		{"neg b0", a0, a1, neg(b0), b1, -wantSign},
		{"neg b1", a0, a1, b0, neg(b1), -wantSign},
	}
	for _, id := range identities {
		if got := CompareEdgeDirections(id.p0, id.p1, id.q0, id.q1); got != id.want {
			t.Errorf("CompareEdgeDirections(%s) = %d, want %d", id.name, got, id.want)
		}
	}
}

func TestCompareEdgeDirectionsCoverage(t *testing.T) {
	checkCompareEdgeDirections(t,
		rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		rawPoint(1, -1, 0), rawPoint(1, 0, 0),
		1, float64Precision)
	checkCompareEdgeDirections(t,
		rawPoint(1, 0, 1.5e-15), rawPoint(1, 1, 0),
		rawPoint(0, -1, 0), rawPoint(0, 0, 1),
		1, float64Precision)
	checkCompareEdgeDirections(t,
		rawPoint(1, 0, 1e-18), rawPoint(1, 1, 0),
		rawPoint(0, -1, 0), rawPoint(0, 0, 1),
		1, exactPrecision)
	checkCompareEdgeDirections(t,
		rawPoint(1, 0, 1e-50), rawPoint(1, 1, 0),
		rawPoint(0, -1, 0), rawPoint(0, 0, 1),
		1, exactPrecision)
	checkCompareEdgeDirections(t,
		rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		rawPoint(0, -1, 0), rawPoint(0, 0, 1),
		0, exactPrecision)
	// Degenerate edge (a0 == a1) returns 0.
	checkCompareEdgeDirections(t,
		rawPoint(1, 0, 0), rawPoint(1, 0, 0),
		rawPoint(0, -1, 0), rawPoint(0, 0, 1),
		0, exactPrecision)
}

func TestCompareEdgeDirectionsConsistency(t *testing.T) {
	const iters = 1000
	for range iters {
		a0 := choosePointNearPlaneOrAxes()
		aLen := s1.Angle(math.Pi * math.Pow(1e-20, randomFloat64()))
		a1 := InterpolateAtDistance(aLen, a0, choosePointNearPlaneOrAxes())
		aNorm := Point{a0.PointCross(a1).Normalize()}
		b0 := choosePointNearPlaneOrAxes()
		bLen := s1.Angle(math.Pi * math.Pow(1e-20, randomFloat64()))
		b1 := InterpolateAtDistance(bLen, b0, aNorm)
		if a0.Vector == a1.Mul(-1) || b0.Vector == b1.Mul(-1) {
			continue // Not allowed by API.
		}
		dblSign := triageCompareEdgeDirections(a0, a1, b0, b1)
		exactSign := exactCompareEdgeDirections(
			r3.PreciseVectorFromVector(a0.Vector),
			r3.PreciseVectorFromVector(a1.Vector),
			r3.PreciseVectorFromVector(b0.Vector),
			r3.PreciseVectorFromVector(b1.Vector),
		)
		if got := CompareEdgeDirections(a0, a1, b0, b1); got != exactSign {
			t.Errorf("CompareEdgeDirections(%v, %v, %v, %v) = %d, want %d", a0, a1, b0, b1, got, exactSign)
		}
		if dblSign != 0 && dblSign != exactSign {
			t.Errorf("triageCompareEdgeDirections(%v, %v, %v, %v) = %d, want %d", a0, a1, b0, b1, dblSign, exactSign)
		}
	}
}

func checkCircleEdgeIntersectionSign(t *testing.T, a, b, n, x Point, want int, wantPrec precision) {
	t.Helper()
	if got := CircleEdgeIntersectionSign(a, b, n, x); got != want {
		t.Errorf("CircleEdgeIntersectionSign(%v, %v, %v, %v) = %d, want %d", a, b, n, x, got, want)
	}
	gotPrec := exactPrecision
	if triageCircleEdgeIntersectionSign(a, b, n, x) != 0 {
		gotPrec = float64Precision
	}
	if gotPrec != wantPrec {
		t.Errorf("CircleEdgeIntersectionSign precision = %v, want %v", gotPrec, wantPrec)
	}
}

func TestCircleEdgeIntersectionSign(t *testing.T) {
	// Two cells whose left and right edges are on the prime meridian.
	cell0 := CellFromCellID(CellIDFromToken("054"))
	cell1 := CellFromCellID(CellIDFromToken("1ac"))

	// Three neighbors above them.
	cella := CellFromCellID(CellIDFromToken("0fc"))
	cellb := CellFromCellID(CellIDFromToken("104"))
	cellc := CellFromCellID(CellIDFromToken("10c"))

	// Top, left, and right edges of cell1 as unnormalized vectors.
	nt := cell1.EdgeRaw(2)
	nl := cell1.EdgeRaw(3)
	nr := cell1.EdgeRaw(1)
	v0 := cell1.Center()

	checkCircleEdgeIntersectionSign(t, v0, cella.Vertex(0), nt, nl, -1, float64Precision)
	checkCircleEdgeIntersectionSign(t, v0, cella.Vertex(0), nt, nr, 1, float64Precision)

	checkCircleEdgeIntersectionSign(t, v0, cell1.Vertex(3), nt, nl, 0, exactPrecision)
	checkCircleEdgeIntersectionSign(t, v0, cell1.Vertex(3), nt, nr, 1, float64Precision)

	checkCircleEdgeIntersectionSign(t, v0, cellb.Center(), nt, nl, 1, float64Precision)
	checkCircleEdgeIntersectionSign(t, v0, cellb.Center(), nt, nr, 1, float64Precision)

	checkCircleEdgeIntersectionSign(t, v0, cellc.Vertex(1), nt, nl, 1, float64Precision)
	checkCircleEdgeIntersectionSign(t, v0, cellc.Vertex(1), nt, nr, -1, float64Precision)

	// Test landing exactly on the right edge.
	nt0 := cell0.EdgeRaw(2)
	nl0 := cell0.EdgeRaw(3)
	nr0 := cell0.EdgeRaw(1)
	v00 := cell0.Center()

	checkCircleEdgeIntersectionSign(t, v00, cell0.Vertex(2), nt0, nl0, 1, float64Precision)
	checkCircleEdgeIntersectionSign(t, v00, cell0.Vertex(2), nt0, nr0, 0, exactPrecision)
}

func checkEdgeCircumcenterSign(t *testing.T, x0, x1, a, b, c Point, wantSign int, wantPrec precision) {
	t.Helper()
	x0 = normalizeIfNeeded(x0)
	x1 = normalizeIfNeeded(x1)
	a = normalizeIfNeeded(a)
	b = normalizeIfNeeded(b)
	c = normalizeIfNeeded(c)

	abcSign := RobustSign(a, b, c)
	dblSign := triageEdgeCircumcenterSign(x0, x1, a, b, c, abcSign)
	exactSign := exactEdgeCircumcenterSign(
		r3.PreciseVectorFromVector(x0.Vector),
		r3.PreciseVectorFromVector(x1.Vector),
		r3.PreciseVectorFromVector(a.Vector),
		r3.PreciseVectorFromVector(b.Vector),
		r3.PreciseVectorFromVector(c.Vector),
		abcSign,
	)
	actualSign := exactSign
	if exactSign == 0 {
		actualSign = symbolicEdgeCircumcenterSign(x0, x1, a, b, c)
	}

	if actualSign != wantSign {
		t.Errorf("actual EdgeCircumcenterSign = %d, want %d", actualSign, wantSign)
	}
	if dblSign != 0 && dblSign != exactSign {
		t.Errorf("triageEdgeCircumcenterSign = %d, want %d", dblSign, exactSign)
	}

	gotPrec := symbolicPrecision
	if dblSign != 0 {
		gotPrec = float64Precision
	} else if exactSign != 0 {
		gotPrec = exactPrecision
	}
	if gotPrec != wantPrec {
		t.Errorf("EdgeCircumcenterSign precision = %v, want %v", gotPrec, wantPrec)
	}

	// Verify top-level function and permutation/negation identities.
	neg := func(p Point) Point { return Point{p.Mul(-1)} }
	identities := []struct {
		name               string
		p0, p1, pa, pb, pc Point
		want               int
	}{
		{"base", x0, x1, a, b, c, wantSign},
		{"a,c,b", x0, x1, a, c, b, wantSign},
		{"b,a,c", x0, x1, b, a, c, wantSign},
		{"b,c,a", x0, x1, b, c, a, wantSign},
		{"c,a,b", x0, x1, c, a, b, wantSign},
		{"c,b,a", x0, x1, c, b, a, wantSign},
		{"rev X", x1, x0, a, b, c, -wantSign},
		{"neg X", neg(x0), neg(x1), a, b, c, wantSign},
	}
	for _, id := range identities {
		if got := EdgeCircumcenterSign(id.p0, id.p1, id.pa, id.pb, id.pc); got != id.want {
			t.Errorf("EdgeCircumcenterSign(%s) = %d, want %d", id.name, got, id.want)
		}
	}
	if actualSign == exactSign {
		// Negating A, B, C may not preserve the result under symbolic perturbations.
		if got := EdgeCircumcenterSign(x0, x1, neg(a), neg(b), neg(c)); got != -wantSign {
			t.Errorf("EdgeCircumcenterSign(neg ABC) = %d, want %d", got, -wantSign)
		}
	}
}

func TestEdgeCircumcenterSignCoverage(t *testing.T) {
	checkEdgeCircumcenterSign(t,
		rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		rawPoint(0, 0, 1), rawPoint(1, 0, 1), rawPoint(0, 1, 1),
		1, float64Precision)
	checkEdgeCircumcenterSign(t,
		rawPoint(1, 0, 0), rawPoint(1, 1, 0),
		rawPoint(0, 0, -1), rawPoint(1, 0, -1), rawPoint(0, 1, -1),
		-1, float64Precision)
	checkEdgeCircumcenterSign(t,
		rawPoint(1, -1, 0), rawPoint(1, 1, 0),
		rawPoint(1, -1e-5, 1), rawPoint(1, 1e-5, -1), rawPoint(1, 1-1e-5, 1e-5),
		-1, float64Precision)
	checkEdgeCircumcenterSign(t,
		rawPoint(1, -1, 0), rawPoint(1, 1, 0),
		rawPoint(1, -1e-5, 1), rawPoint(1, 1e-5, -1), rawPoint(1, 1-1e-9, 1e-5),
		-1, exactPrecision)
	checkEdgeCircumcenterSign(t,
		rawPoint(1, -1, 0), rawPoint(1, 1, 0),
		rawPoint(1, -1e-5, 1), rawPoint(1, 1e-5, -1), rawPoint(1, 1-1e-15, 1e-5),
		-1, exactPrecision)
	checkEdgeCircumcenterSign(t,
		rawPoint(1, -1, 0), rawPoint(1, 1, 0),
		rawPoint(1, -1e-5, 1), rawPoint(1, 1e-5, -1), rawPoint(1, 1, 1e-5),
		1, symbolicPrecision)

	// Falls back to the second symbolic perturbation.
	checkEdgeCircumcenterSign(t,
		rawPoint(1, -1, 0), rawPoint(1, 1, 0),
		rawPoint(0, -1, 0), rawPoint(0, 0, -1), rawPoint(0, 0, 1),
		-1, symbolicPrecision)

	// Falls back to the third symbolic perturbation.
	checkEdgeCircumcenterSign(t,
		rawPoint(0, -1, 1), rawPoint(0, 1, 1),
		rawPoint(0, 1, 0), rawPoint(0, -1, 0), rawPoint(1, 0, 0),
		-1, symbolicPrecision)
}

func TestEdgeCircumcenterSignConsistency(t *testing.T) {
	const iters = 1000
	for range iters {
		x0 := choosePointNearPlaneOrAxes()
		x1 := choosePointNearPlaneOrAxes()
		if x0.Vector == x1.Mul(-1) {
			continue // Not allowed by API.
		}
		c0 := math.Pow(1e-20, randomFloat64())
		if oneIn(2) {
			c0 = -c0
		}
		c1 := math.Pow(1e-20, randomFloat64())
		if oneIn(2) {
			c1 = -c1
		}
		z := Point{x0.Mul(c0).Add(x1.Mul(c1)).Normalize()}
		r := s1.Angle(math.Pi * math.Pow(1e-30, randomFloat64()))
		a := InterpolateAtDistance(r, z, choosePointNearPlaneOrAxes())
		b := InterpolateAtDistance(r, z, choosePointNearPlaneOrAxes())
		c := InterpolateAtDistance(r, z, choosePointNearPlaneOrAxes())

		abcSign := RobustSign(a, b, c)
		dblSign := triageEdgeCircumcenterSign(x0, x1, a, b, c, abcSign)
		exactSign := exactEdgeCircumcenterSign(
			r3.PreciseVectorFromVector(x0.Vector),
			r3.PreciseVectorFromVector(x1.Vector),
			r3.PreciseVectorFromVector(a.Vector),
			r3.PreciseVectorFromVector(b.Vector),
			r3.PreciseVectorFromVector(c.Vector),
			abcSign,
		)
		if dblSign != 0 && dblSign != exactSign {
			t.Errorf("triageEdgeCircumcenterSign = %d, exact = %d", dblSign, exactSign)
		}
		got := EdgeCircumcenterSign(x0, x1, a, b, c)
		if exactSign != 0 {
			if got != exactSign {
				t.Errorf("EdgeCircumcenterSign = %d, want exact %d", got, exactSign)
			}
		} else {
			symSign := symbolicEdgeCircumcenterSign(x0, x1, a, b, c)
			if got != symSign {
				t.Errorf("EdgeCircumcenterSign = %d, want symbolic %d", got, symSign)
			}
		}
	}
}

func checkVoronoiSiteExclusion(t *testing.T, a, b, x0, x1 Point, r s1.ChordAngle, want Excluded, wantPrec precision) {
	t.Helper()
	a = normalizeIfNeeded(a)
	b = normalizeIfNeeded(b)
	x0 = normalizeIfNeeded(x0)
	x1 = normalizeIfNeeded(x1)

	if CompareDistances(x1, a, b) < 0 {
		if want != ExcludedSecond {
			t.Errorf("CompareDistances(x1, a, b) < 0 requires want == ExcludedSecond, got %v", want)
		}
		if wantPrec != float64Precision {
			t.Errorf("CompareDistances(x1, a, b) < 0 requires wantPrec == float64Precision, got %v", wantPrec)
		}
	} else {
		dblResult := triageVoronoiSiteExclusion(a, b, x0, x1, float64(r))
		exactResult := exactVoronoiSiteExclusion(
			r3.PreciseVectorFromVector(a.Vector),
			r3.PreciseVectorFromVector(b.Vector),
			r3.PreciseVectorFromVector(x0.Vector),
			r3.PreciseVectorFromVector(x1.Vector),
			newBigFloatFromFloat64(float64(r)),
		)
		if exactResult != want {
			t.Errorf("exactVoronoiSiteExclusion = %v, want %v", exactResult, want)
		}
		if dblResult != ExcludedUncertain && dblResult != exactResult {
			t.Errorf("triageVoronoiSiteExclusion = %v, want %v", dblResult, exactResult)
		}
		gotPrec := exactPrecision
		if dblResult != ExcludedUncertain {
			gotPrec = float64Precision
		}
		if gotPrec != wantPrec {
			t.Errorf("VoronoiSiteExclusion precision = %v, want %v", gotPrec, wantPrec)
		}
	}

	if got := VoronoiSiteExclusion(a, b, x0, x1, r); got != want {
		t.Errorf("VoronoiSiteExclusion = %v, want %v", got, want)
	}

	// If site B is closer to X1, then the same site should be excluded when
	// swapping sites and edge direction.
	var swappedWant Excluded
	switch want {
	case ExcludedFirst:
		swappedWant = ExcludedSecond
	case ExcludedSecond:
		swappedWant = ExcludedFirst
	case ExcludedNeither:
		swappedWant = ExcludedNeither
	case ExcludedUncertain:
		swappedWant = ExcludedUncertain
	}
	if CompareDistances(x1, b, a) < 0 {
		if got := VoronoiSiteExclusion(b, a, x1, x0, r); got != swappedWant {
			t.Errorf("VoronoiSiteExclusion(swapped) = %v, want %v", got, swappedWant)
		}
	}
}

func TestVoronoiSiteExclusionCoverage(t *testing.T) {
	// Verify Excluded.String().
	for _, tc := range []struct {
		e    Excluded
		want string
	}{
		{ExcludedFirst, "FIRST"},
		{ExcludedSecond, "SECOND"},
		{ExcludedNeither, "NEITHER"},
		{ExcludedUncertain, "UNCERTAIN"},
		{Excluded(99), "Excluded(99)"},
	} {
		if got := tc.e.String(); got != tc.want {
			t.Errorf("Excluded(%d).String() = %q, want %q", int(tc.e), got, tc.want)
		}
	}

	// Both sites closest to edge endpoint X0.
	checkVoronoiSiteExclusion(t,
		rawPoint(1, -1e-5, 0), rawPoint(1, -2e-5, 0),
		rawPoint(1, 0, 0), rawPoint(1, 1, 0), s1.ChordAngleFromAngle(1e-3),
		ExcludedSecond, float64Precision)

	// Both sites closest to edge endpoint X1.
	checkVoronoiSiteExclusion(t,
		rawPoint(1, 1, 1e-30), rawPoint(1, 1, -1e-20),
		rawPoint(1, 0, 0), rawPoint(1, 1, 0), s1.ChordAngleFromAngle(1e-10),
		ExcludedSecond, float64Precision)

	// Neither site excluded.
	checkVoronoiSiteExclusion(t,
		rawPoint(1, -1e-10, 1e-5), rawPoint(1, 1e-10, -1e-5),
		rawPoint(1, -1, 0), rawPoint(1, 1, 0), s1.ChordAngleFromAngle(1e-4),
		ExcludedNeither, float64Precision)
	checkVoronoiSiteExclusion(t,
		rawPoint(1, -1e-10, 1e-5), rawPoint(1, 1e-10, -1e-5),
		rawPoint(1, -1, 0), rawPoint(1, 1, 0), s1.ChordAngleFromAngle(1e-5),
		ExcludedNeither, exactPrecision)
	checkVoronoiSiteExclusion(t,
		rawPoint(1, -1e-17, 1e-5), rawPoint(1, 1e-17, -1e-5),
		rawPoint(1, -1, 0), rawPoint(1, 1, 0), s1.ChordAngleFromAngle(1e-4),
		ExcludedNeither, exactPrecision)
	checkVoronoiSiteExclusion(t,
		rawPoint(1, -1e-20, 1e-5), rawPoint(1, 1e-20, -1e-5),
		rawPoint(1, -1, 0), rawPoint(1, 1, 0), s1.ChordAngleFromAngle(1e-5),
		ExcludedNeither, exactPrecision)

	// First site excluded (second site excluded is tested via swap check).
	checkVoronoiSiteExclusion(t,
		rawPoint(1, -1e-6, 1.0049999999e-5), rawPoint(1, 0, -1e-5),
		rawPoint(1, -1, 0), rawPoint(1, 1, 0), s1.ChordAngleFromAngle(1.005e-5),
		ExcludedFirst, float64Precision)
	checkVoronoiSiteExclusion(t,
		rawPoint(1, -1.00105e-6, 1.0049999999e-5), rawPoint(1, 0, -1e-5),
		rawPoint(1, -1, 0), rawPoint(1, 1, 0), s1.ChordAngleFromAngle(1.005e-5),
		ExcludedFirst, exactPrecision)
	checkVoronoiSiteExclusion(t,
		rawPoint(1, -1e-6, 1.005e-5), rawPoint(1, 0, -1e-5),
		rawPoint(1, -1, 0), rawPoint(1, 1, 0), s1.ChordAngleFromAngle(1.005e-5),
		ExcludedFirst, exactPrecision)
	checkVoronoiSiteExclusion(t,
		rawPoint(1, -1e-31, 1.005e-30), rawPoint(1, 0, -1e-30),
		rawPoint(1, -1, 0), rawPoint(1, 1, 0), s1.ChordAngleFromAngle(1.005e-30),
		ExcludedFirst, exactPrecision)

	// Cases for the (d < 0) portion of the algorithm:
	// 1. pi/2 < d(X0, X1) + r < pi. Only one site is kept.
	checkVoronoiSiteExclusion(t,
		rawPoint(1, -1e-5, 1e-4), rawPoint(1, -1.00000001e-5, 0),
		rawPoint(-1, -1, 0), rawPoint(1, 0, 0), s1.ChordAngleFromAngle(1),
		ExcludedFirst, float64Precision)
	checkVoronoiSiteExclusion(t,
		rawPoint(1, 1e-10, 0.1), rawPoint(1, -1e-10, 1e-8),
		rawPoint(-1, -1, 0), rawPoint(1, 0, 0), s1.ChordAngleFromAngle(1),
		ExcludedFirst, float64Precision)
	checkVoronoiSiteExclusion(t,
		rawPoint(1, 2e-10, 0.1), rawPoint(1, 1e-10, 0),
		rawPoint(-1, -1, 0), rawPoint(1, 0, 0), s1.ChordAngleFromAngle(1),
		ExcludedFirst, float64Precision)
	checkVoronoiSiteExclusion(t,
		rawPoint(1, 1.1, 0), rawPoint(1, 1.01, 0.01),
		rawPoint(-1, -1, 0), rawPoint(1, 0, 0), s1.ChordAngleFromAngle(1),
		ExcludedFirst, float64Precision)

	// 2. d(X0, X1) + r > pi and only one site is kept (sin(d) < 0 before cos(d) < 0).
	checkVoronoiSiteExclusion(t,
		rawPoint(1, 1.1, 0), rawPoint(1, -1, 0),
		rawPoint(-1, 0, 0), rawPoint(1, -1e-10, 0), s1.ChordAngleFromAngle(70*s1.Degree),
		ExcludedFirst, float64Precision)

	// 3. d(X0, X1) + r > pi and both sites are kept.
	checkVoronoiSiteExclusion(t,
		rawPoint(-1, 0.1, 0.001), rawPoint(1, 1.1, 0),
		rawPoint(-1, -1, 0), rawPoint(1, 0, 0), s1.ChordAngleFromAngle(1),
		ExcludedNeither, float64Precision)
	checkVoronoiSiteExclusion(t,
		rawPoint(-1, 0.1, 0), rawPoint(1, 1.1, 0.001),
		rawPoint(-1, -1, 0), rawPoint(1, 0, 0), s1.ChordAngleFromAngle(1),
		ExcludedNeither, float64Precision)

	// Symbolic perturbation tie-breaking at shared interval endpoints
	// (60 degrees from midpoints (1, 1, 0) and (-1, 1, 0) respectively).
	checkVoronoiSiteExclusion(t,
		rawPoint(0, 1, 1), rawPoint(1, 0, 1),
		rawPoint(0, 1, 1), rawPoint(1, 0, -1), s1.ChordAngleFromSquaredLength(1),
		ExcludedNeither, exactPrecision)
	checkVoronoiSiteExclusion(t,
		rawPoint(0, 1, 1), rawPoint(-1, 0, 1),
		rawPoint(0, 1, 1), rawPoint(-1, 0, -1), s1.ChordAngleFromSquaredLength(1),
		ExcludedSecond, exactPrecision)
}

func TestVoronoiSiteExclusionConsistency(t *testing.T) {
	const iters = 1000
	for range iters {
		x0 := choosePointNearPlaneOrAxes()
		x1 := choosePointNearPlaneOrAxes()
		if x0.Vector == x1.Mul(-1) {
			continue // Not allowed by API.
		}
		f := math.Pow(1e-20, randomFloat64())
		p := Point{x0.Mul(1 - f).Add(x1.Mul(f)).Normalize()}
		r1 := s1.Angle(math.Pi / 2 * math.Pow(1e-20, randomFloat64()))
		r := s1.ChordAngleFromAngle(r1)
		if r >= s1.RightChordAngle {
			continue // VoronoiSiteExclusion requires r < s1.RightChordAngle.
		}
		a := InterpolateAtDistance(r1, p, choosePointNearPlaneOrAxes())
		b := InterpolateAtDistance(r1, p, choosePointNearPlaneOrAxes())
		if CompareEdgeDistance(a, x0, x1, r) > 0 {
			continue
		}
		if CompareEdgeDistance(b, x0, x1, r) > 0 {
			continue
		}
		if CompareDistances(x0, a, b) > 0 {
			a, b = b, a
		}
		if a == b {
			continue
		}
		if CompareDistances(x1, a, b) < 0 {
			if got := VoronoiSiteExclusion(a, b, x0, x1, r); got != ExcludedSecond {
				t.Errorf("VoronoiSiteExclusion = %v, want ExcludedSecond", got)
			}
			continue
		}

		dblResult := triageVoronoiSiteExclusion(a, b, x0, x1, float64(r))
		exactResult := exactVoronoiSiteExclusion(
			r3.PreciseVectorFromVector(a.Vector),
			r3.PreciseVectorFromVector(b.Vector),
			r3.PreciseVectorFromVector(x0.Vector),
			r3.PreciseVectorFromVector(x1.Vector),
			newBigFloatFromFloat64(float64(r)),
		)
		if got := VoronoiSiteExclusion(a, b, x0, x1, r); got != exactResult {
			t.Errorf("VoronoiSiteExclusion = %v, want %v", got, exactResult)
		}
		if exactResult == ExcludedUncertain {
			t.Errorf("exactVoronoiSiteExclusion returned ExcludedUncertain")
		}
		if dblResult != ExcludedUncertain && dblResult != exactResult {
			t.Errorf("triageVoronoiSiteExclusion = %v, want %v", dblResult, exactResult)
		}
	}
}

// ---------------------------------- Benchmarks ---------------------------

func BenchmarkCompareEdgeDistance(b *testing.B) {
	pts := benchmarkPoints(256)
	r := s1.ChordAngleFromAngle(0.1)
	b.ReportAllocs()
	j := 0
	for b.Loop() {
		if CompareEdgeDistance(pts[j], pts[j+1], pts[j+2], r) > 0 {
			j++
		}
		j++
		if j+2 >= len(pts) {
			j = 0
		}
	}
}

func BenchmarkCompareEdgePairDistance(b *testing.B) {
	pts := benchmarkPoints(256)
	r := s1.ChordAngleFromAngle(0.1)
	b.ReportAllocs()
	j := 0
	for b.Loop() {
		if CompareEdgePairDistance(pts[j], pts[j+1], pts[j+2], pts[j+3], r) > 0 {
			j++
		}
		j++
		if j+3 >= len(pts) {
			j = 0
		}
	}
}

func BenchmarkCompareEdgeDirections(b *testing.B) {
	pts := benchmarkPoints(256)
	b.ReportAllocs()
	j := 0
	for b.Loop() {
		if CompareEdgeDirections(pts[j], pts[j+1], pts[j+2], pts[j+3]) > 0 {
			j++
		}
		j++
		if j+3 >= len(pts) {
			j = 0
		}
	}
}

func BenchmarkCircleEdgeIntersectionSign(b *testing.B) {
	cell1 := CellFromCellID(CellIDFromToken("1ac"))
	cellb := CellFromCellID(CellIDFromToken("104"))
	v0 := cell1.Center()
	v1 := cellb.Center()
	nt := cell1.EdgeRaw(2)
	nl := cell1.EdgeRaw(3)
	b.ReportAllocs()
	sink := 0
	for b.Loop() {
		sink += CircleEdgeIntersectionSign(v0, v1, nt, nl)
	}
	_ = sink
}

func BenchmarkEdgeCircumcenterSign(b *testing.B) {
	pts := benchmarkPoints(256)
	b.ReportAllocs()
	j := 0
	for b.Loop() {
		if EdgeCircumcenterSign(pts[j], pts[j+1], pts[j+2], pts[j+3], pts[j+4]) > 0 {
			j++
		}
		j++
		if j+4 >= len(pts) {
			j = 0
		}
	}
}

func BenchmarkVoronoiSiteExclusion(b *testing.B) {
	a := normalizeIfNeeded(rawPoint(1, -1e-6, 1.0049999999e-5))
	bp := normalizeIfNeeded(rawPoint(1, 0, -1e-5))
	x0 := normalizeIfNeeded(rawPoint(1, -1, 0))
	x1 := normalizeIfNeeded(rawPoint(1, 1, 0))
	r := s1.ChordAngleFromAngle(1.005e-5)
	b.ReportAllocs()
	sink := ExcludedNeither
	for b.Loop() {
		sink = VoronoiSiteExclusion(a, bp, x0, x1, r)
	}
	_ = sink
}
