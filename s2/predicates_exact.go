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
	"fmt"
	"math"
	"math/big"

	"github.com/golang/geo/r3"
	"github.com/golang/geo/s1"
)

var (
	bigTwo     = newBigFloatFromFloat64(2.0)
	bigFour    = newBigFloatFromFloat64(4.0)
	bigQuarter = newBigFloatFromFloat64(0.25)
)

func newBigFloatFromFloat64(f float64) *big.Float {
	return new(big.Float).SetPrec(big.MaxPrec).SetFloat64(f)
}

func precAdd(a, b *big.Float) *big.Float {
	return new(big.Float).SetPrec(big.MaxPrec).Add(a, b)
}

func clampSign(v int) int {
	return max(-1, min(1, v))
}

func preciseVectorCmp(a, b r3.PreciseVector) int {
	if c := a.X.Cmp(b.X); c != 0 {
		return c
	}
	if c := a.Y.Cmp(b.Y); c != 0 {
		return c
	}
	return a.Z.Cmp(b.Z)
}

func arePointsLinearlyDependent(x, y r3.PreciseVector) bool {
	return x.Cross(y).IsZero()
}

// unperturbedSign returns the exact direction sign of the unperturbed points A, B, C.
// Unlike RobustSign, this method does not apply symbolic perturbations when the
// input points are exactly coplanar with the origin (i.e., linearly dependent).
func unperturbedSign(a, b, c Point) Direction {
	if sign := triageSign(a, b, c); sign != Indeterminate {
		return sign
	}
	if a == b || b == c || c == a {
		return Indeterminate
	}
	if sign := stableSign(a, b, c); sign != Indeterminate {
		return sign
	}
	return exactSign(a, b, c, false)
}

// triageCompareDistance compares the distance XY against the squared chord
// distance r2 using float64 triage.
func triageCompareDistance(x, y Point, r2 float64) int {
	if math.IsInf(r2, 1) {
		return -1
	}
	// The Sin2 method is much more accurate for small distances, but it is only
	// valid when the actual distance and the distance limit are both less than
	// 90 degrees. So we always start with the Cos method.
	//
	// For obtuse thresholds (r2 > 2.0, cosR < 0), compute cosRError with
	// math.Abs(cosR) locally so the bound remains sound even before
	// s2/predicates.go's triageCompareCosDistance uses math.Abs(cosR).
	var sign int
	if r2 <= 2.0 {
		sign = triageCompareCosDistance(x, y, r2)
	} else {
		cosXY, cosXYError := cosDistance(x, y)
		cosR := 1.0 - 0.5*r2
		cosRError := 2.0 * unitRoundoff64 * math.Abs(cosR)
		diff := cosXY - cosR
		err := cosXYError + cosRError
		if diff > err {
			sign = -1
		} else if diff < -err {
			sign = 1
		}
	}
	if sign == 0 && r2 >= 0 && r2 < float64(ca45Degrees) {
		sign = triageCompareSin2Distance(x, y, r2)
	}
	return sign
}

func comparePointDistance(x, y Point, r s1.ChordAngle) int {
	if r <= s1.RightChordAngle {
		return CompareDistance(x, y, r)
	}
	if sign := triageCompareDistance(x, y, float64(r)); sign != 0 {
		return sign
	}
	return exactCompareDistance(
		r3.PreciseVectorFromVector(x.Vector),
		r3.PreciseVectorFromVector(y.Vector),
		newBigFloatFromFloat64(float64(r)),
	)
}

// closestVertex returns a0 or a1, whichever is closer to x, along with the
// squared Euclidean distance from the returned point to x.
func closestVertex(x, a0, a1 Point) (Point, float64) {
	a0x2 := a0.Sub(x.Vector).Norm2()
	a1x2 := a1.Sub(x.Vector).Norm2()
	if a0x2 < a1x2 || (a0x2 == a1x2 && a0.Cmp(a1.Vector) < 0) {
		return a0, a0x2
	}
	return a1, a1x2
}

// triageCompareLineSin2Distance returns -1, 0, or +1 according to whether the
// distance from x to the great circle through (a0, a1) is less than, equal to,
// or greater than the squared chord length r2. This computes squared sines,
// which is more accurate for small distances (< 45 degrees).
func triageCompareLineSin2Distance(x, a0, a1 Point, r2 float64, n r3.Vector, n1, n2 float64) int {
	// The minimum distance is to a point on the edge interior. Since the true
	// distance to the edge is always less than 90 degrees, we can return
	// immediately if the limit is 90 degrees or larger.
	if r2 >= 2.0 {
		return -1 // distance < limit
	}
	if r2 < 0 {
		return 1 // distance >= 0 > limit
	}

	// Otherwise compute sin^2(distance to edge) for best accuracy when r2 is small.
	n2sin2R := n2 * r2 * (1 - 0.25*r2)
	n2sin2RError := 6 * unitRoundoff64 * n2sin2R
	v, ax2 := closestVertex(x, a0, a1)
	xDn := x.Sub(v.Vector).Dot(n)
	xDn2 := xDn * xDn
	c1 := ((3.5+2*sqrt3)*n1 + 32*sqrt3*unitRoundoff64) * unitRoundoff64 * math.Sqrt(ax2)
	xDn2Error := 4*unitRoundoff64*xDn2 + (2*math.Abs(xDn)+c1)*c1

	// X is guaranteed to be unit length to within a tolerance of 4 * unitRoundoff64.
	n2sin2RError += 8 * unitRoundoff64 * n2sin2R
	diff := xDn2 - n2sin2R
	err := xDn2Error + n2sin2RError
	if diff > err {
		return 1
	}
	if diff < -err {
		return -1
	}
	return 0
}

// triageCompareLineCos2Distance is like triageCompareLineSin2Distance, but
// computes squared cosines. It is more accurate when distances are > 45 degrees.
func triageCompareLineCos2Distance(x, a0, a1 Point, r2 float64, n r3.Vector, n1, n2 float64) int {
	if r2 >= 2.0 {
		return -1 // distance < limit
	}
	if r2 < 0 {
		return 1 // distance >= 0 > limit
	}

	cosR := 1 - 0.5*r2
	n2cos2R := n2 * cosR * cosR
	n2cos2RError := 7 * unitRoundoff64 * n2cos2R

	// The length of M = X.Cross(N) is the cosine of the distance.
	m2 := x.Cross(n).Norm2()
	m1 := math.Sqrt(m2)
	m1Error := ((1+8/sqrt3)*n1 + 32*sqrt3*unitRoundoff64) * unitRoundoff64
	m2Error := 3*unitRoundoff64*m2 + (2*m1+m1Error)*m1Error

	// X is guaranteed to be unit length to within a tolerance of 4 * unitRoundoff64.
	n2cos2RError += 8 * unitRoundoff64 * n2cos2R
	diff := m2 - n2cos2R
	err := m2Error + n2cos2RError
	if diff > err {
		return -1
	}
	if diff < -err {
		return 1
	}
	return 0
}

func triageCompareLineDistance(x, a0, a1 Point, r2 float64, n r3.Vector, n1, n2 float64) int {
	if r2 < float64(ca45Degrees) {
		return triageCompareLineSin2Distance(x, a0, a1, r2, n, n1, n2)
	}
	return triageCompareLineCos2Distance(x, a0, a1, r2, n, n1, n2)
}

func triageCompareEdgeDistance(x, a0, a1 Point, r2 float64) int {
	// First decide whether the closest point is an edge endpoint or somewhere in
	// the interior. Letting M be the normal to the plane perpendicular to (a0, a1)
	// passing through X, the closest point is in the edge interior iff a0.M < 0
	// and a1.M > 0.
	n := a0.Sub(a1.Vector).Cross(a0.Add(a1.Vector))
	m := n.Cross(x.Vector)
	// For better accuracy when the edge (a0, a1) is very short, subtract x before
	// computing the dot products with M.
	a0Dir := a0.Sub(x.Vector)
	a1Dir := a1.Sub(x.Vector)
	a0Sign := a0Dir.Dot(m)
	a1Sign := a1Dir.Dot(m)
	n2 := n.Norm2()
	n1 := math.Sqrt(n2)
	n1Error := ((3.5+8/sqrt3)*n1 + 32*sqrt3*unitRoundoff64) * unitRoundoff64
	a0SignError := n1Error * a0Dir.Norm()
	a1SignError := n1Error * a1Dir.Norm()
	if a0Sign < a0SignError && a1Sign > -a1SignError {
		if a0Sign > -a0SignError || a1Sign < a1SignError {
			// It is uncertain whether minimum distance is to an edge vertex or to
			// the edge interior. Compute both distances and check whether they
			// yield the same result; otherwise the result is uncertain.
			vertexSign := min(triageCompareDistance(x, a0, r2), triageCompareDistance(x, a1, r2))
			lineSign := triageCompareLineDistance(x, a0, a1, r2, n, n1, n2)
			if vertexSign == lineSign {
				return lineSign
			}
			return 0
		}
		// The minimum distance is to the edge interior.
		return triageCompareLineDistance(x, a0, a1, r2, n, n1, n2)
	}
	// The minimum distance is to an edge endpoint.
	return min(triageCompareDistance(x, a0, r2), triageCompareDistance(x, a1, r2))
}

// exactCompareLineDistance compares the distance from x to the great circle
// through (a0, a1) against squared chord length r2 using exact arithmetic.
// Requires that the closest point to x lies in the interior of edge (a0, a1).
func exactCompareLineDistance(x, a0, a1 r3.PreciseVector, r2 *big.Float) int {
	// Since the closest point is in the edge interior, the true distance is
	// always less than 90 degrees (squared chord length 2.0).
	if r2.Cmp(bigTwo) >= 0 {
		return -1 // distance < limit
	}
	if r2.Sign() < 0 {
		return 1 // distance >= 0 > limit
	}
	n := a0.Cross(a1)
	sinD := x.Dot(n)
	sin2R := precMul(r2, precSub(bigOne, precMul(bigQuarter, r2)))
	cmp := precSub(precMul(sinD, sinD), precMul(precMul(sin2R, x.Norm2()), n.Norm2()))
	return cmp.Sign()
}

func exactCompareEdgeDistance(x, a0, a1 Point, r s1.ChordAngle) int {
	if r.IsInfinity() {
		return -1
	}
	// CompareEdgeDirections requires that no edge has antipodal endpoints,
	// therefore handle the cases a0 == -x and a1 == -x separately.
	negX := Point{x.Mul(-1)}
	if a0 != negX && a1 != negX &&
		CompareEdgeDirections(a0, a1, a0, x) > 0 &&
		CompareEdgeDirections(a0, a1, x, a1) > 0 {
		// The closest point to x is along the interior of the edge.
		return exactCompareLineDistance(
			r3.PreciseVectorFromVector(x.Vector),
			r3.PreciseVectorFromVector(a0.Vector),
			r3.PreciseVectorFromVector(a1.Vector),
			newBigFloatFromFloat64(float64(r)),
		)
	}
	// The closest point to x is one of the edge endpoints.
	return min(comparePointDistance(x, a0, r), comparePointDistance(x, a1, r))
}

// CompareEdgeDistance returns -1, 0, or +1 according to whether the distance
// from the point x to the edge (a0, a1) is less than, equal to, or greater
// than r respectively. Distances are measured with respect to the positions of
// all points as though they were projected to lie exactly on the surface of
// the unit sphere.
//
// Requires that a0 and a1 do not project to antipodal points (e.g., a0 == -a1).
func CompareEdgeDistance(x, a0, a1 Point, r s1.ChordAngle) int {
	if r.IsInfinity() {
		return -1
	}
	sign := triageCompareEdgeDistance(x, a0, a1, float64(r))
	if sign != 0 {
		return sign
	}
	// Optimization for the case where the edge is degenerate.
	if a0 == a1 {
		return comparePointDistance(x, a0, r)
	}
	return exactCompareEdgeDistance(x, a0, a1, r)
}

// CompareEdgePairDistance returns -1, 0, or +1 according to whether the
// distance from edge (a0, a1) to edge (b0, b1) is less than, equal to, or
// greater than r respectively. Distances are measured with respect to the
// positions of all points as though they were projected to lie exactly on the
// surface of the unit sphere.
//
// Requires that neither edge consists of antipodal points.
func CompareEdgePairDistance(a0, a1, b0, b1 Point, r s1.ChordAngle) int {
	// If the edges cross or share an endpoint, the minimum distance is zero.
	if CrossingSign(a0, a1, b0, b1) != DoNotCross {
		if r > 0 {
			return -1
		}
		if r < 0 {
			return 1
		}
		return 0
	}
	// Otherwise, the minimum distance is achieved at an endpoint of at least
	// one of the two edges.
	return min(
		CompareEdgeDistance(a0, b0, b1, r),
		CompareEdgeDistance(a1, b0, b1, r),
		CompareEdgeDistance(b0, a0, a1, r),
		CompareEdgeDistance(b1, a0, a1, r),
	)
}

func triageCompareEdgeDirections(a0, a1, b0, b1 Point) int {
	na := a0.Sub(a1.Vector).Cross(a0.Add(a1.Vector))
	nb := b0.Sub(b1.Vector).Cross(b0.Add(b1.Vector))
	naLen := na.Norm()
	nbLen := nb.Norm()
	cosAB := na.Dot(nb)
	cosABError := ((5+4*sqrt3)*naLen*nbLen +
		32*sqrt3*unitRoundoff64*(naLen+nbLen)) * unitRoundoff64
	if cosAB > cosABError {
		return 1
	}
	if cosAB < -cosABError {
		return -1
	}
	return 0
}

func exactCompareEdgeDirections(a0, a1, b0, b1 r3.PreciseVector) int {
	return a0.Cross(a1).Dot(b0.Cross(b1)).Sign()
}

// CompareEdgeDirections returns -1, 0, or +1 according to whether the normal
// of edge (a0, a1) has negative, zero, or positive dot product with the normal
// of edge (b0, b1). This essentially measures whether the edges are closer to
// proceeding in the same direction or in opposite directions around the sphere.
//
// This method returns an exact result without symbolic perturbations: the
// result is zero if and only if the two edges are exactly perpendicular or at
// least one edge is degenerate (both endpoints project to the same point).
//
// Requires that neither edge consists of antipodal points.
func CompareEdgeDirections(a0, a1, b0, b1 Point) int {
	sign := triageCompareEdgeDirections(a0, a1, b0, b1)
	if sign != 0 {
		return sign
	}
	// Optimization for the case where either edge is degenerate.
	if a0 == a1 || b0 == b1 {
		return 0
	}
	return exactCompareEdgeDirections(
		r3.PreciseVectorFromVector(a0.Vector),
		r3.PreciseVectorFromVector(a1.Vector),
		r3.PreciseVectorFromVector(b0.Vector),
		r3.PreciseVectorFromVector(b1.Vector),
	)
}

func triageCircleEdgeIntersectionSign(a, b, n, x Point) int {
	// The normal vector for the edge is A×B. The vector for the line of
	// intersection between the plane defined by N and A×B is (A×B)×N.
	// Expanding ((A×B)×N)•X via Lagrange's formula gives:
	//   (N•A)(X•B) - (N•B)(X•A)
	// which has a maximum absolute error of 14ε (see Gappa proof in predicates.go).
	const maxError = 14 * machineEpsilon64

	ndota := n.Dot(a.Vector)
	ndotb := n.Dot(b.Vector)
	xdota := x.Dot(a.Vector)
	xdotb := x.Dot(b.Vector)

	prod := ndota*xdotb - ndotb*xdota
	if math.Abs(prod) <= maxError {
		return 0
	}
	if prod < 0 {
		return -1
	}
	return 1
}

func exactCircleEdgeIntersectionSign(a, b, n, x r3.PreciseVector) int {
	ndota := n.Dot(a)
	ndotb := n.Dot(b)
	xdota := x.Dot(a)
	xdotb := x.Dot(b)

	prod := precSub(precMul(ndota, xdotb), precMul(ndotb, xdota))
	return prod.Sign()
}

// CircleEdgeIntersectionSign forms the intersection of edge (a, b) with the
// great circle specified by normal n as (a×b)×n and returns the exact sign
// (-1, 0, or +1) of that point dotted with x.
//
// Requires that a and b are unit-length, are not equal or antipodal, are not
// coplanar with n, that |n|^2 <= 2 and |x|^2 <= 2 with components in [-1, 1],
// and that edge (a, b) crosses n (vertices have opposite dot product signs with n).
func CircleEdgeIntersectionSign(a, b, n, x Point) int {
	if ans := triageCircleEdgeIntersectionSign(a, b, n, x); ans != 0 {
		return ans
	}
	return exactCircleEdgeIntersectionSign(
		r3.PreciseVectorFromVector(a.Vector),
		r3.PreciseVectorFromVector(b.Vector),
		r3.PreciseVectorFromVector(n.Vector),
		r3.PreciseVectorFromVector(x.Vector),
	)
}

// circumcenter returns the circumcenter of triangle ABC (or its negation if ABC
// has negative sign) along with an upper bound on its norm error.
func circumcenter(a, b, c Point) (r3.Vector, float64) {
	// Compute the circumcenter using the intersection of the perpendicular
	// bisectors of AB and BC:
	//   Z = ((A x B) x (A + B)) x ((B x C) x (B + C)),
	// computing (A x B) as (A - B) x (A + B) for numerical stability.
	abDiff := a.Sub(b.Vector)
	abSum := a.Add(b.Vector)
	bcDiff := b.Sub(c.Vector)
	bcSum := b.Add(c.Vector)
	nab := abDiff.Cross(abSum)
	nabLen := nab.Norm()
	abLen := abDiff.Norm()
	nbc := bcDiff.Cross(bcSum)
	nbcLen := nbc.Norm()
	bcLen := bcDiff.Norm()
	mab := nab.Cross(abSum)
	mbc := nbc.Cross(bcSum)
	err := ((16+24*sqrt3)*unitRoundoff64+8*unitRoundoff64*(abLen+bcLen))*nabLen*nbcLen +
		128*sqrt3*unitRoundoff64*unitRoundoff64*(nabLen+nbcLen) +
		3*4096*unitRoundoff64*unitRoundoff64*unitRoundoff64*unitRoundoff64
	return mab.Cross(mbc), err
}

func triageEdgeCircumcenterSign(x0, x1, a, b, c Point, abcSign Direction) int {
	z, zError := circumcenter(a, b, c)
	nx := x0.Sub(x1.Vector).Cross(x0.Add(x1.Vector))
	// If the sign of triangle ABC is negative, we computed -Z so negate result.
	result := float64(abcSign) * nx.Dot(z)

	zLen := z.Norm()
	nxLen := nx.Norm()
	nxError := ((1+2*sqrt3)*nxLen + 32*sqrt3*unitRoundoff64) * unitRoundoff64
	resultError := (3*unitRoundoff64*nxLen+nxError)*zLen + zError*nxLen
	if result > resultError {
		return 1
	}
	if result < -resultError {
		return -1
	}
	return 0
}

func exactEdgeCircumcenterSign(x0, x1, a, b, c r3.PreciseVector, abcSign Direction) int {
	// Return zero if the edge X is degenerate.
	if arePointsLinearlyDependent(x0, x1) {
		return 0
	}
	// Evaluate the exact sign of
	//   (X0 x X1) . (|C|(A x B) + |A|(B x C) + |B|(C x A))
	// by eliminating the square roots |A|, |B|, |C| through two rounds of
	// isolating and squaring with sign checks.
	nx := x0.Cross(x1)
	dab := nx.Dot(a.Cross(b))
	dbc := nx.Dot(b.Cross(c))
	dca := nx.Dot(c.Cross(a))
	abc2 := precMul(a.Norm2(), precMul(dbc, dbc))
	bca2 := precMul(b.Norm2(), precMul(dca, dca))
	cab2 := precMul(c.Norm2(), precMul(dab, dab))

	// Test (3): |C| dAB > -|A| dBC
	lhs3Sgn := dab.Sign()
	rhs3Sgn := -dbc.Sign()
	lhs2Sgn := clampSign(lhs3Sgn - rhs3Sgn)
	if lhs2Sgn == 0 && lhs3Sgn != 0 {
		lhs2Sgn = precSub(cab2, abc2).Sign() * lhs3Sgn
	}

	// Test (2): |C| dAB + |A| dBC > -|B| dCA
	rhs2Sgn := -dca.Sign()
	result := clampSign(lhs2Sgn - rhs2Sgn)
	if result == 0 && lhs2Sgn != 0 {
		// Square both sides of (2) and rewrite as:
		// (4) 2 |A| |C| dAB dBC > |B|^2 dCA^2 - |C|^2 dAB^2 - |A|^2 dBC^2
		lhs4Sgn := dab.Sign() * dbc.Sign()
		rhs4 := precSub(precSub(bca2, cab2), abc2)
		result = clampSign(lhs4Sgn - rhs4.Sign())
		if result == 0 && lhs4Sgn != 0 {
			lhs4Sq := precMul(bigFour, precMul(abc2, cab2))
			rhs4Sq := precMul(rhs4, rhs4)
			result = precSub(lhs4Sq, rhs4Sq).Sign() * lhs4Sgn
		}
		// Correct the sign if both sides of (2) were negative.
		result *= lhs2Sgn
	}
	return int(abcSign) * result
}

// symbolicEdgeCircumcenterSign resolves ties when exactEdgeCircumcenterSign == 0
// using the pedestal symbolic perturbation model (matching symbolicCompareDistances).
func symbolicEdgeCircumcenterSign(x0, x1, a, b, c Point) int {
	if a == b || b == c || c == a {
		return 0
	}
	// Sort A, B, C in lexicographic order.
	pa, pb, pc := &a, &b, &c
	if pb.Cmp(pa.Vector) < 0 {
		pa, pb = pb, pa
	}
	if pc.Cmp(pb.Vector) < 0 {
		pb, pc = pc, pb
	}
	if pb.Cmp(pa.Vector) < 0 {
		pa, pb = pb, pa
	}

	// Consider the perturbations in decreasing order of size.
	if sign := unperturbedSign(x0, x1, *pa); sign != Indeterminate {
		return int(sign)
	}
	if sign := unperturbedSign(x0, x1, *pb); sign != Indeterminate {
		return int(sign)
	}
	return int(unperturbedSign(x0, x1, *pc))
}

// EdgeCircumcenterSign returns the sign of (x0, x1, z) where z is the
// circumcenter of triangle (a, b, c). The return value is +1 if z is to the
// left of edge (x0, x1), and -1 if z is to the right of edge (x0, x1). The
// return value is 0 if a == b, b == c, or c == a (exactly), or if x0 and x1
// project to identical points on the sphere (e.g., x0 == x1).
//
// This method uses symbolic perturbations to compute a consistent non-zero
// result even when z lies exactly on edge (x0, x1).
//
// Requires that x0 and x1 do not project to antipodal points.
func EdgeCircumcenterSign(x0, x1, a, b, c Point) int {
	abcSign := RobustSign(a, b, c)
	if sign := triageEdgeCircumcenterSign(x0, x1, a, b, c, abcSign); sign != 0 {
		return sign
	}
	// Optimization for cases that return zero anyway.
	if x0 == x1 || a == b || b == c || c == a {
		return 0
	}
	if sign := exactEdgeCircumcenterSign(
		r3.PreciseVectorFromVector(x0.Vector),
		r3.PreciseVectorFromVector(x1.Vector),
		r3.PreciseVectorFromVector(a.Vector),
		r3.PreciseVectorFromVector(b.Vector),
		r3.PreciseVectorFromVector(c.Vector),
		abcSign,
	); sign != 0 {
		return sign
	}
	// Unlike the other methods, symbolicEdgeCircumcenterSign does not depend
	// on the sign of triangle ABC.
	return symbolicEdgeCircumcenterSign(x0, x1, a, b, c)
}

// Excluded indicates which Voronoi site (if any) has an empty intersection
// with an edge within a given coverage radius.
type Excluded int

const (
	// ExcludedFirst indicates that site A has an empty intersection with the edge.
	ExcludedFirst Excluded = iota
	// ExcludedSecond indicates that site B has an empty intersection with the edge.
	ExcludedSecond
	// ExcludedNeither indicates that neither site has an empty intersection.
	ExcludedNeither
	// ExcludedUncertain indicates that the result could not be determined at
	// the current precision (or A == B).
	ExcludedUncertain
)

// String returns the string representation of an Excluded value.
func (e Excluded) String() string {
	switch e {
	case ExcludedFirst:
		return "FIRST"
	case ExcludedSecond:
		return "SECOND"
	case ExcludedNeither:
		return "NEITHER"
	case ExcludedUncertain:
		return "UNCERTAIN"
	default:
		return fmt.Sprintf("Excluded(%d)", int(e))
	}
}

func triageVoronoiSiteExclusion(a, b, x0, x1 Point, r2 float64) Excluded {
	n := x0.Sub(x1.Vector).Cross(x0.Add(x1.Vector)) // 2 * x0.Cross(x1)
	n2 := n.Norm2()
	n1 := math.Sqrt(n2)
	// Factor used in error terms of dot products with n below.
	dnError := ((3.5+2*sqrt3)*n1 + 32*sqrt3*unitRoundoff64) * unitRoundoff64

	cosR := 1 - 0.5*r2
	sin2R := r2 * (1 - 0.25*r2)
	n2sin2R := n2 * sin2R

	// "ra" and "rb" denote sin(ra) and sin(rb) after scaling.
	va, ax2 := closestVertex(a, x0, x1)
	aDn := a.Sub(va.Vector).Dot(n)
	aDn2 := aDn * aDn
	aDnError := dnError * math.Sqrt(ax2)
	ra2 := n2sin2R - aDn2
	ra2Error := (8*unitRoundoff64+4*unitRoundoff64)*aDn2 +
		(2*math.Abs(aDn)+aDnError)*aDnError + 6*unitRoundoff64*n2sin2R
	minRa2 := ra2 - ra2Error
	if minRa2 <= 0 {
		return ExcludedUncertain
	}
	ra := math.Sqrt(ra2)
	raError := 1.5*unitRoundoff64*ra + 0.5*ra2Error/math.Sqrt(minRa2)

	vb, bx2 := closestVertex(b, x0, x1)
	bDn := b.Sub(vb.Vector).Dot(n)
	bDn2 := bDn * bDn
	bDnError := dnError * math.Sqrt(bx2)
	rb2 := n2sin2R - bDn2
	rb2Error := (8*unitRoundoff64+4*unitRoundoff64)*bDn2 +
		(2*math.Abs(bDn)+bDnError)*bDnError + 6*unitRoundoff64*n2sin2R
	minRb2 := rb2 - rb2Error
	if minRb2 <= 0 {
		return ExcludedUncertain
	}
	rb := math.Sqrt(rb2)
	rbError := 1.5*unitRoundoff64*rb + 0.5*rb2Error/math.Sqrt(minRb2)

	// The sign of LHS(3) before abs determines which site may be excluded.
	lhs3 := cosR * (rb - ra)
	absLhs3 := math.Abs(lhs3)
	lhs3Error := cosR*(raError+rbError) + 3*unitRoundoff64*absLhs3

	// Evaluate RHS(3), which is proportional to sin(d).
	aXb := a.Sub(b.Vector).Cross(a.Add(b.Vector)) // 2 * a.Cross(b)
	aXb1 := aXb.Norm()
	sinD := 0.5 * aXb.Dot(n)
	sinDError := (4*unitRoundoff64+(2.5+2*sqrt3)*unitRoundoff64)*aXb1*n1 +
		16*sqrt3*unitRoundoff64*unitRoundoff64*(aXb1+n1)

	// If LHS(3) is definitely less than RHS(3), neither site excludes the other.
	result := absLhs3 - sinD
	resultError := lhs3Error + sinDError
	if result < -resultError {
		return ExcludedNeither
	}

	// Handle d < 0: keep A if d(A, X0) < pi/2 and keep B if d(B, X1) < pi/2.
	if sinD < -sinDError {
		r90 := float64(s1.RightChordAngle)
		ca := triageCompareCosDistance(a, x0, r90)
		cb := triageCompareCosDistance(b, x1, r90)
		if ca < 0 && cb < 0 {
			return ExcludedNeither
		}
		if ca <= 0 && cb <= 0 {
			return ExcludedUncertain
		}
		if ca > 0 {
			return ExcludedFirst
		}
		return ExcludedSecond
	}
	if sinD <= sinDError {
		return ExcludedUncertain
	}

	// Check that |d| <= pi/2 via scaled cos(d) = (a.b)|n|^2 - (a.n)(b.n).
	cosD := a.Dot(b.Vector)*n2 - aDn*bDn
	cosDError := ((8*unitRoundoff64+5*unitRoundoff64)*math.Abs(aDn)+aDnError)*math.Abs(bDn) +
		(math.Abs(aDn)+aDnError)*bDnError + (8*unitRoundoff64+8*unitRoundoff64)*n2
	if cosD <= -cosDError {
		return ExcludedNeither
	}
	if cosD < cosDError {
		return ExcludedUncertain
	}

	// Finish checking predicate (3).
	if result <= resultError {
		return ExcludedUncertain
	}
	if lhs3 > 0 {
		return ExcludedFirst
	}
	return ExcludedSecond
}

func exactVoronoiSiteExclusion(a, b, x0, x1 r3.PreciseVector, r2 *big.Float) Excluded {
	n := x0.Cross(x1)
	rhs2 := a.Cross(b).Dot(n)
	rhs2Sgn := rhs2.Sign()
	if rhs2Sgn < 0 {
		// Handle d < 0 (see triageVoronoiSiteExclusion).
		ca := exactCompareDistance(a, x0, bigTwo)
		cb := exactCompareDistance(b, x1, bigTwo)
		if ca < 0 && cb < 0 {
			return ExcludedNeither
		}
		if ca > 0 {
			return ExcludedFirst
		}
		return ExcludedSecond
	}

	// Check that cos(d) >= 0.
	n2 := n.Norm2()
	aDn := a.Dot(n)
	bDn := b.Dot(n)
	cosD := precSub(precMul(a.Dot(b), n2), precMul(aDn, bDn))
	if cosD.Sign() < 0 {
		return ExcludedNeither
	}

	// Evaluate the LHS of (2):
	//   sa = |b| sqrt(sin^2(r) |a|^2 |n|^2 - |a.n|^2)
	//   sb = |a| sqrt(sin^2(r) |b|^2 |n|^2 - |b.n|^2)
	a2 := a.Norm2()
	b2 := b.Norm2()
	n2sin2R := precMul(precMul(r2, precSub(bigOne, precMul(bigQuarter, r2))), n2)
	sa2 := precMul(b2, precSub(precMul(n2sin2R, a2), precMul(aDn, aDn)))
	sb2 := precMul(a2, precSub(precMul(n2sin2R, b2), precMul(bDn, bDn)))
	lhs2Sgn := precSub(sb2, sa2).Sign()
	if lhs2Sgn == 0 {
		return ExcludedNeither
	}

	// Square both sides of (2) to obtain:
	// (3) cos^2(r) (sb^2 + sa^2) - (aXb.n)^2 > 2 cos^2(r) sa sb
	cosR := precSub(bigOne, precMul(bigHalf, r2))
	cos2R := precMul(cosR, cosR)
	lhs3 := precSub(precMul(cos2R, precAdd(sa2, sb2)), precMul(rhs2, rhs2))
	if lhs3.Sign() < 0 {
		return ExcludedNeither
	}

	// Square both sides of (3) to obtain:
	// (4) LHS(3)^2 > 4 cos^4(r) sa^2 sb^2
	lhs4 := precMul(lhs3, lhs3)
	rhs4 := precMul(bigFour, precMul(precMul(cos2R, cos2R), precMul(sa2, sb2)))
	result := precSub(lhs4, rhs4).Sign()
	if result < 0 {
		return ExcludedNeither
	}
	if result == 0 {
		// |rb - ra| == d with d > 0: intervals share a common endpoint at distance r.
		// Resolve via symbolic perturbations (A is closer to an equidistant point iff A > B).
		if (lhs2Sgn > 0) == (preciseVectorCmp(a, b) > 0) {
			return ExcludedNeither
		}
	}
	if lhs2Sgn > 0 {
		return ExcludedFirst
	}
	return ExcludedSecond
}

// VoronoiSiteExclusion computes whether either Voronoi site a or b has an empty
// intersection with edge (x0, x1) when each Voronoi region is intersected with
// a disc of radius r.
//
// It returns ExcludedFirst if site a has an empty intersection, ExcludedSecond
// if site b has an empty intersection, or ExcludedNeither if neither site is
// excluded. (ExcludedUncertain is only used internally by triage.)
//
// Requires:
//   - r < s1.RightChordAngle (90 degrees)
//   - CompareDistances(x0, a, b) < 0
//   - CompareEdgeDistance(a, x0, x1, r) <= 0
//   - CompareEdgeDistance(b, x0, x1, r) <= 0
//   - x0 and x1 do not project to antipodal points
func VoronoiSiteExclusion(a, b, x0, x1 Point, r s1.ChordAngle) Excluded {
	// If site A is closer than site B to both endpoints of X, then it is closer
	// to every point on X (including symbolically when X is the perpendicular
	// bisector of AB).
	if CompareDistances(x1, a, b) < 0 {
		return ExcludedSecond
	}
	if result := triageVoronoiSiteExclusion(a, b, x0, x1, float64(r)); result != ExcludedUncertain {
		return result
	}
	return exactVoronoiSiteExclusion(
		r3.PreciseVectorFromVector(a.Vector),
		r3.PreciseVectorFromVector(b.Vector),
		r3.PreciseVectorFromVector(x0.Vector),
		r3.PreciseVectorFromVector(x1.Vector),
		newBigFloatFromFloat64(float64(r)),
	)
}
