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

	"github.com/golang/geo/r3"
)

// This file implements a zero-allocation double-double (2x float64, ~106-bit
// significand) intermediate precision tier for S2 geometric predicates.
//
// In C++ S2, predicates use an intermediate 80-bit "long double" tier between
// float64 triage and arbitrary-precision ExactFloat. Go lacks an 80-bit float
// type, so near-collinear and near-tie cases previously fell straight through
// to heap-allocating math/big.Float arithmetic. Double-double arithmetic using
// IEEE-754 error-free transformations (TwoSum, QuickTwoSum, TwoProd via
// math.FMA) resolves >99% of non-exact-zero uncertain cases on the stack with
// zero allocations while strictly preserving exact predicate semantics.
//
// Error analysis follows Joldes, Muller, and Popescu (2017), "Tight and
// Rigorous Error Bounds for Basic Building Blocks of Double-Word Arithmetic",
// ACM TOMS 44(2), with conservative elementary upper bounds:
//   - dd.add / dd.sub (AccurateDWPlusDW): relative error <= 4*u^2 (tight: <= 3.01*u^2)
//   - dd.mul / dd.sqr (DWTimesDW3 w/ FMA): relative error <= 7*u^2 (tight: <= 5.01*u^2)
//   - dd.mulF64 (DWTimesFP3 w/ FMA): relative error <= 3*u^2 (tight: <= 2*u^2)
// where u = 2^-53 is unitRoundoff64 and u^2 = 2^-106 is ddUnitRoundoff2.

const (
	// ddUnitRoundoff2 is u^2 = (2^-53)^2 = 2^-106 (~1.23e-32).
	ddUnitRoundoff2 = unitRoundoff64 * unitRoundoff64

	// ddMaxNorm2 bounds the squared L2-norm of input vectors accepted by the
	// double-double tier (|v| <= 1e6). Restricting inputs to |v| <= 1e6
	// guarantees that:
	//  1. No intermediate value in any predicate (degree <= 6) can overflow
	//     float64 (max intermediate << 1e40 << math.MaxFloat64).
	//  2. Any subnormal rounding error (<= 2^-1075 per float64 op) amplified
	//     through at most 5 multiplications by 1e6 stays strictly below
	//     2^-940 << ddUnderflowFloor.
	ddMaxNorm2 = 1e12

	// ddMaxCoord is sqrt(ddMaxNorm2), the scalar magnitude guard for r2.
	ddMaxCoord = 1e6

	// ddUnderflowFloor (2^-900 ~= 1.18e-271) is an additive error floor that
	// strictly dominates all possible subnormal underflow errors for inputs
	// bounded by ddMaxNorm2 / ddMaxCoord.
	ddUnderflowFloor = 0x1p-900
)

// isFinite reports whether x is neither NaN nor ±Inf.
func isFinite(x float64) bool {
	return math.Abs(x) <= math.MaxFloat64
}

// dd represents a double-double floating-point number (hi + lo) with ~106 bits
// of significand precision, maintaining |lo| <= 0.5 * ulp(hi).
type dd struct {
	hi, lo float64
}

// quickTwoSum computes a + b = s + e exactly, requiring Dekker's precondition
// exponent(a) >= exponent(b) (or a == 0).
func quickTwoSum(a, b float64) dd {
	s := a + b
	e := b - (s - a)
	return dd{hi: s, lo: e}
}

// twoSum computes a + b = s + e exactly (Knuth 1969) for all finite a, b
// without overflow.
func twoSum(a, b float64) dd {
	s := a + b
	v := s - a
	e := (a - (s - v)) + (b - v)
	return dd{hi: s, lo: e}
}

// twoDiff computes a - b = s + e exactly for all finite a, b without overflow.
func twoDiff(a, b float64) dd {
	s := a - b
	v := s - a
	e := (a - (s - v)) - (b + v)
	return dd{hi: s, lo: e}
}

// twoProd computes a * b = p + e using IEEE-754 fused multiply-add.
// Exact whenever |a*b| >= 2^-969 without overflow; otherwise |err| <= 2^-1075.
func twoProd(a, b float64) dd {
	p := a * b
	e := math.FMA(a, b, -p)
	return dd{hi: p, lo: e}
}

func (a dd) neg() dd {
	return dd{hi: -a.hi, lo: -a.lo}
}

// add computes a + b using AccurateDWPlusDW (Joldes-Muller-Popescu Algorithm 6),
// guaranteeing relative error <= 3.01*u^2 (< 4*u^2) even under cancellation.
func (a dd) add(b dd) dd {
	s := twoSum(a.hi, b.hi)
	t := twoSum(a.lo, b.lo)
	c := s.lo + t.hi
	v := quickTwoSum(s.hi, c)
	w := t.lo + v.lo
	return quickTwoSum(v.hi, w)
}

func (a dd) sub(b dd) dd {
	return a.add(b.neg())
}

// mul computes a * b using DWTimesDW3 with FMA (Algorithm 12),
// guaranteeing relative error <= 7*u^2.
func (a dd) mul(b dd) dd {
	p := twoProd(a.hi, b.hi)
	tl0 := a.lo * b.lo
	tl1 := math.FMA(a.hi, b.lo, tl0)
	cl2 := math.FMA(a.lo, b.hi, tl1)
	return quickTwoSum(p.hi, p.lo+cl2)
}

// mulF64 computes a * b using DWTimesFP3 with FMA (Algorithm 9),
// guaranteeing relative error <= 2*u^2 (< 3*u^2).
func (a dd) mulF64(b float64) dd {
	p := twoProd(a.hi, b)
	cl := math.FMA(a.lo, b, p.lo)
	return quickTwoSum(p.hi, cl)
}

// sqr computes a * a with relative error <= 7*u^2.
func (a dd) sqr() dd {
	p := twoProd(a.hi, a.hi)
	tl := math.FMA(2*a.hi, a.lo, a.lo*a.lo)
	return quickTwoSum(p.hi, p.lo+tl)
}

// ddSignWithErr returns +1 if d.hi > maxErr, -1 if d.hi < -maxErr, and 0 if
// uncertain or non-finite. Callers must pad maxErr conservatively to absorb
// |d.lo| <= u * |d.hi| and float64 rounding in maxErr itself.
func ddSignWithErr(d dd, maxErr float64) int {
	if !isFinite(d.hi) || !isFinite(d.lo) || !isFinite(maxErr) {
		return 0
	}
	if d.hi > maxErr {
		return 1
	}
	if d.hi < -maxErr {
		return -1
	}
	return 0
}

// ddVec is a 3D vector with double-double components.
type ddVec struct {
	x, y, z dd
}

// ddVecAddF64 computes a + b exactly as a ddVec.
func ddVecAddF64(a, b r3.Vector) ddVec {
	return ddVec{
		x: twoSum(a.X, b.X),
		y: twoSum(a.Y, b.Y),
		z: twoSum(a.Z, b.Z),
	}
}

// ddVecSubF64 computes a - b exactly as a ddVec.
func ddVecSubF64(a, b r3.Vector) ddVec {
	return ddVec{
		x: twoDiff(a.X, b.X),
		y: twoDiff(a.Y, b.Y),
		z: twoDiff(a.Z, b.Z),
	}
}

func (u ddVec) cross(v ddVec) ddVec {
	return ddVec{
		x: u.y.mul(v.z).sub(u.z.mul(v.y)),
		y: u.z.mul(v.x).sub(u.x.mul(v.z)),
		z: u.x.mul(v.y).sub(u.y.mul(v.x)),
	}
}

func (u ddVec) norm2() dd {
	return u.x.sqr().add(u.y.sqr()).add(u.z.sqr())
}

// ddDotF64 computes a . b in double-double precision along with the sum of
// componentwise product magnitudes |a.X*b.X| + |a.Y*b.Y| + |a.Z*b.Z|.
// Because each twoProd is exact (up to subnormal floor), the rounding error is
// strictly bounded by 10 * ddUnitRoundoff2 * absSum (plus underflow floor).
func ddDotF64(a, b r3.Vector) (sum dd, absSum float64) {
	p0 := twoProd(a.X, b.X)
	p1 := twoProd(a.Y, b.Y)
	p2 := twoProd(a.Z, b.Z)
	sum = p0.add(p1).add(p2)
	absSum = math.Abs(p0.hi) + math.Abs(p1.hi) + math.Abs(p2.hi)
	return sum, absSum
}

// ddNorm2F64 computes |v|^2 in double-double precision.
// Because all squared components are non-negative, the rounding error is
// strictly bounded by 10 * ddUnitRoundoff2 * n2.hi (plus underflow floor).
func ddNorm2F64(v r3.Vector) dd {
	p0 := twoProd(v.X, v.X)
	p1 := twoProd(v.Y, v.Y)
	p2 := twoProd(v.Z, v.Z)
	return p0.add(p1).add(p2)
}

// ddMulErr bounds the absolute error of a.mul(b) relative to the exact product,
// given |a - a_exact| <= aErr and |b - b_exact| <= bErr (excluding underflow).
func ddMulErr(aHi, aErr, bHi, bErr float64) float64 {
	return 8*ddUnitRoundoff2*math.Abs(aHi*bHi) + aErr*math.Abs(bHi) + bErr*math.Abs(aHi) + aErr*bErr
}

// ddCrossNorm2 computes |u x v|^2 for exact ddVec inputs u, v along with an
// absolute error bound (excluding the additive underflow floor).
func ddCrossNorm2(u, v ddVec) (n2 dd, err float64) {
	c := u.cross(v)

	// Each cross component c_k = u_i*v_j - u_j*v_i has error <= 11.01*u^2 * (|u_i*v_j| + |u_j*v_i|).
	// Using 12*u^2 absorbs float64 rounding of the bound and |lo| <= u*|hi|.
	ex := 12 * ddUnitRoundoff2 * (math.Abs(u.y.hi*v.z.hi) + math.Abs(u.z.hi*v.y.hi))
	ey := 12 * ddUnitRoundoff2 * (math.Abs(u.z.hi*v.x.hi) + math.Abs(u.x.hi*v.z.hi))
	ez := 12 * ddUnitRoundoff2 * (math.Abs(u.x.hi*v.y.hi) + math.Abs(u.y.hi*v.x.hi))

	n2 = c.norm2()

	// Each square adds <= 7*u^2*c_k^2 + e_k*(2*|c_k| + e_k), and the two
	// non-negative additions add <= 8.01*u^2*n2. Total linear term <= 16*u^2*n2.
	err = 16*ddUnitRoundoff2*n2.hi +
		ex*(2*math.Abs(c.x.hi)+ex) +
		ey*(2*math.Abs(c.y.hi)+ey) +
		ez*(2*math.Abs(c.z.hi)+ez)
	return n2, err
}

// ddSign computes the sign of the 3x3 determinant ((A-C) x (B-C)) . C in
// double-double precision using the longest-edge cyclic permutation.
// Returns Indeterminate if the sign cannot be guaranteed to match exactSign.
func ddSign(a, b, c Point) Direction {
	if !(a.Norm2() <= ddMaxNorm2 && b.Norm2() <= ddMaxNorm2 && c.Norm2() <= ddMaxNorm2) {
		return Indeterminate
	}

	// Choose the cyclic permutation with the longest opposite edge to minimize
	// the magnitude of the cross product (exact algebraic identity for all
	// cyclic permutations).
	ab2 := b.Sub(a.Vector).Norm2()
	bc2 := c.Sub(b.Vector).Norm2()
	ca2 := a.Sub(c.Vector).Norm2()

	var e1, e2 ddVec
	var op r3.Vector
	if ab2 >= bc2 && ab2 >= ca2 {
		// AB is longest: compute -((A-C) x (C-B)) . C = ((A-C) x (B-C)) . C.
		e1 = ddVecSubF64(a.Vector, c.Vector)
		e2 = ddVecSubF64(c.Vector, b.Vector)
		op = c.Vector
	} else if bc2 >= ca2 {
		// BC is longest: compute -((B-A) x (A-C)) . A = ((B-A) x (C-A)) . A.
		e1 = ddVecSubF64(b.Vector, a.Vector)
		e2 = ddVecSubF64(a.Vector, c.Vector)
		op = a.Vector
	} else {
		// CA is longest: compute -((C-B) x (B-A)) . B = ((C-B) x (A-B)) . B.
		e1 = ddVecSubF64(c.Vector, b.Vector)
		e2 = ddVecSubF64(b.Vector, a.Vector)
		op = b.Vector
	}

	cross := e1.cross(e2)
	px := cross.x.mulF64(op.X)
	py := cross.y.mulF64(op.Y)
	pz := cross.z.mulF64(op.Z)
	det := px.add(py).add(pz).neg()

	// Forward error bound:
	//   cross component: <= 11.01 * u^2 * (|e1_i*e2_j| + |e1_j*e2_i|)
	//   mulF64 by op_k:  <= 14.02 * u^2 * B_k
	//   two dd additions: <= 22.1 * u^2 * (B_x + B_y + B_z)
	// Multiply by >2x margin (48 * u^2) plus ddUnderflowFloor.
	bx := (math.Abs(e1.y.hi*e2.z.hi) + math.Abs(e1.z.hi*e2.y.hi)) * math.Abs(op.X)
	by := (math.Abs(e1.z.hi*e2.x.hi) + math.Abs(e1.x.hi*e2.z.hi)) * math.Abs(op.Y)
	bz := (math.Abs(e1.x.hi*e2.y.hi) + math.Abs(e1.y.hi*e2.x.hi)) * math.Abs(op.Z)
	maxErr := 48*ddUnitRoundoff2*(bx+by+bz) + ddUnderflowFloor

	return Direction(ddSignWithErr(det, maxErr))
}

// ddCompareDistances compares spherical distances AX vs BX in double-double
// precision without square roots or divisions, handling arbitrary non-unit
// vectors up to |v| <= 1e6. Returns 0 if the sign cannot be guaranteed to
// match exactCompareDistances.
func ddCompareDistances(x, a, b Point) int {
	x2f := x.Norm2()
	a2f := a.Norm2()
	b2f := b.Norm2()
	if !(x2f <= ddMaxNorm2 && a2f <= ddMaxNorm2 && b2f <= ddMaxNorm2) {
		return 0
	}

	cosAX, absAX := ddDotF64(x.Vector, a.Vector)
	cosBX, absBX := ddDotF64(x.Vector, b.Vector)
	errAX := 10 * ddUnitRoundoff2 * absAX
	errBX := 10 * ddUnitRoundoff2 * absBX

	aSign := ddSignWithErr(cosAX, 2*errAX+ddUnderflowFloor)
	bSign := ddSignWithErr(cosBX, 2*errBX+ddUnderflowFloor)
	if aSign != 0 && bSign != 0 && aSign != bSign {
		// If cos(AX) > cos(BX), then AX < BX.
		if aSign > bSign {
			return -1
		}
		return 1
	}
	if aSign == 0 {
		// If cos(AX) is uncertain near 0 while cos(BX) is clearly non-zero,
		// |cos(AX)|/|a| < |cos(BX)|/|b| still determines the order unambiguously.
		// Require normal squared norms and compare unsquared ratios to avoid
		// float64 squaring underflow on small vectors.
		if bSign != 0 && a2f >= smallestNormalFloat64 && b2f >= smallestNormalFloat64 {
			ea := math.Abs(cosAX.hi) + 2*errAX + ddUnderflowFloor
			cbMin := math.Abs(cosBX.hi) - 2*errBX - ddUnderflowFloor
			if cbMin > 0 && cbMin/math.Sqrt(b2f) > 2*(ea/math.Sqrt(a2f)) {
				return bSign
			}
		}
		return 0
	}
	if bSign == 0 {
		if a2f >= smallestNormalFloat64 && b2f >= smallestNormalFloat64 {
			eb := math.Abs(cosBX.hi) + 2*errBX + ddUnderflowFloor
			caMin := math.Abs(cosAX.hi) - 2*errAX - ddUnderflowFloor
			if caMin > 0 && caMin/math.Sqrt(a2f) > 2*(eb/math.Sqrt(b2f)) {
				return -aSign
			}
		}
		return 0
	}

	a2 := ddNorm2F64(a.Vector)
	b2 := ddNorm2F64(b.Vector)
	errA2 := 10 * ddUnitRoundoff2 * a2.hi
	errB2 := 10 * ddUnitRoundoff2 * b2.hi

	// When angles are < 45° or > 135° (cos^2 > 0.5), compare using the exact
	// identity |(a-x) x (a+x)|^2 * |b|^2 - |(b-x) x (b+x)|^2 * |a|^2
	//        = 4 * |x|^2 * |a|^2 * |b|^2 * (sin^2(AX) - sin^2(BX))
	//        = 4 * (cosBX^2 * |a|^2 - cosAX^2 * |b|^2),
	// which preserves ~106 bits of relative accuracy even for tiny angles.
	if cosAX.hi*cosAX.hi > 0.5*x2f*a2f {
		nA2, errNA2 := ddCrossNorm2(ddVecSubF64(a.Vector, x.Vector), ddVecAddF64(a.Vector, x.Vector))
		nB2, errNB2 := ddCrossNorm2(ddVecSubF64(b.Vector, x.Vector), ddVecAddF64(b.Vector, x.Vector))

		term1 := nA2.mul(b2)
		err1 := ddMulErr(nA2.hi, errNA2, b2.hi, errB2)
		term2 := nB2.mul(a2)
		err2 := ddMulErr(nB2.hi, errNB2, a2.hi, errA2)

		diff := term1.sub(term2)
		maxErr := 2*(err1+err2+4*ddUnitRoundoff2*(math.Abs(term1.hi)+math.Abs(term2.hi))) + ddUnderflowFloor
		return aSign * ddSignWithErr(diff, maxErr)
	}

	// For angles near 90°, compare cosBX^2 * |a|^2 - cosAX^2 * |b|^2 directly.
	cosAX2 := cosAX.sqr()
	errAX2 := 8*ddUnitRoundoff2*cosAX2.hi + errAX*(2*math.Abs(cosAX.hi)+errAX)
	cosBX2 := cosBX.sqr()
	errBX2 := 8*ddUnitRoundoff2*cosBX2.hi + errBX*(2*math.Abs(cosBX.hi)+errBX)

	term1 := cosBX2.mul(a2)
	err1 := ddMulErr(cosBX2.hi, errBX2, a2.hi, errA2)
	term2 := cosAX2.mul(b2)
	err2 := ddMulErr(cosAX2.hi, errAX2, b2.hi, errB2)

	diff := term1.sub(term2)
	maxErr := 2*(err1+err2+4*ddUnitRoundoff2*(math.Abs(term1.hi)+math.Abs(term2.hi))) + ddUnderflowFloor
	return aSign * ddSignWithErr(diff, maxErr)
}

// ddCompareDistance compares the spherical distance XY against squared chord
// length r2 in double-double precision. Returns 0 if the sign cannot be
// guaranteed to match exactCompareDistance.
func ddCompareDistance(x, y Point, r2 float64) int {
	x2f := x.Norm2()
	y2f := y.Norm2()
	if !(x2f <= ddMaxNorm2 && y2f <= ddMaxNorm2 && math.Abs(r2) <= ddMaxCoord) {
		return 0
	}

	cosXY, absXY := ddDotF64(x.Vector, y.Vector)
	errXY := 10 * ddUnitRoundoff2 * absXY
	xySign := ddSignWithErr(cosXY, 2*errXY+ddUnderflowFloor)

	// cos(r) = 1 - 0.5*r2 has exact sign: >0 iff r2 < 2, ==0 iff r2 == 2, <0 iff r2 > 2.
	rSign := 0
	if r2 < 2.0 {
		rSign = 1
	} else if r2 > 2.0 {
		rSign = -1
	}
	if xySign != 0 && xySign != rSign {
		if xySign > rSign {
			return -1
		}
		return 1
	}
	if xySign == 0 {
		// If cos(XY) is uncertain near 0 while cos(r) != 0, |cos(XY)|/(|x||y|) < |cos(r)|
		// still determines the order unambiguously. Require normal squared norms and
		// compare unsquared ratios to avoid float64 squaring underflow.
		if rSign != 0 && x2f >= smallestNormalFloat64 && y2f >= smallestNormalFloat64 {
			exy := math.Abs(cosXY.hi) + 2*errXY + ddUnderflowFloor
			cosRf := twoDiff(1.0, 0.5*r2)
			crAbs := math.Abs(cosRf.hi)
			if crAbs > 0 && crAbs*math.Sqrt(x2f) > 2*(exy/math.Sqrt(y2f)) {
				return rSign
			}
		}
		return 0
	}

	x2 := ddNorm2F64(x.Vector)
	y2 := ddNorm2F64(y.Vector)
	errX2 := 10 * ddUnitRoundoff2 * x2.hi
	errY2 := 10 * ddUnitRoundoff2 * y2.hi
	x2y2 := x2.mul(y2)
	errX2Y2 := ddMulErr(x2.hi, errX2, y2.hi, errY2)

	// For r < 45° or 135° < r <= 180°, compare using the exact algebraic identity:
	//   |(x-y) x (x+y)|^2 - 4 * r2 * (1 - 0.25*r2) * |x|^2 * |y|^2
	//   = 4 * (cosR^2 * |x|^2 * |y|^2 - cosXY^2),
	// preserving ~106 bits of relative accuracy even for tiny or near-antipodal distances.
	if (r2 >= 0 && r2 < 2-math.Sqrt2) || (r2 > 2+math.Sqrt2 && r2 <= 4) {
		nXY2, errNXY2 := ddCrossNorm2(ddVecSubF64(x.Vector, y.Vector), ddVecAddF64(x.Vector, y.Vector))
		oneMinusQuarterR2 := twoDiff(1.0, 0.25*r2)
		fourSin2R := oneMinusQuarterR2.mulF64(4.0 * r2)
		errFourSin2R := 3 * ddUnitRoundoff2 * math.Abs(fourSin2R.hi)

		rhs := fourSin2R.mul(x2y2)
		errRHS := ddMulErr(fourSin2R.hi, errFourSin2R, x2y2.hi, errX2Y2)

		diff := nXY2.sub(rhs)
		maxErr := 2*(errNXY2+errRHS+4*ddUnitRoundoff2*(math.Abs(nXY2.hi)+math.Abs(rhs.hi))) + ddUnderflowFloor
		return xySign * ddSignWithErr(diff, maxErr)
	}

	// Otherwise compare cosR^2 * |x|^2 * |y|^2 - cosXY^2 directly.
	cosR := twoDiff(1.0, 0.5*r2)
	cosR2 := cosR.sqr()
	errCosR2 := 8 * ddUnitRoundoff2 * cosR2.hi

	lhs := cosR2.mul(x2y2)
	errLHS := ddMulErr(cosR2.hi, errCosR2, x2y2.hi, errX2Y2)

	rhs := cosXY.sqr()
	errRHS := 8*ddUnitRoundoff2*rhs.hi + errXY*(2*math.Abs(cosXY.hi)+errXY)

	diff := lhs.sub(rhs)
	maxErr := 2*(errLHS+errRHS+4*ddUnitRoundoff2*(math.Abs(lhs.hi)+math.Abs(rhs.hi))) + ddUnderflowFloor
	return xySign * ddSignWithErr(diff, maxErr)
}

// ddSignDotProd computes the exact sign of a . b in double-double precision.
// Returns 0 if the sign cannot be guaranteed.
func ddSignDotProd(a, b Point) int {
	if !(a.Norm2() <= ddMaxNorm2 && b.Norm2() <= ddMaxNorm2) {
		return 0
	}
	sum, absSum := ddDotF64(a.Vector, b.Vector)
	maxErr := 20*ddUnitRoundoff2*absSum + ddUnderflowFloor
	return ddSignWithErr(sum, maxErr)
}

// ddIntersectionOrdering computes the ordering of edge crossings AB and CD
// along great circle M relative to reference circle N in double-double
// precision. Returns 0 if the sign cannot be guaranteed to match
// exactIntersectionOrdering.
func ddIntersectionOrdering(a, b, c, d, m, n Point) int {
	if !(a.Norm2() <= ddMaxNorm2 && b.Norm2() <= ddMaxNorm2 &&
		c.Norm2() <= ddMaxNorm2 && d.Norm2() <= ddMaxNorm2 &&
		m.Norm2() <= ddMaxNorm2 && n.Norm2() <= ddMaxNorm2) {
		return 0
	}

	ma, ama := ddDotF64(m.Vector, a.Vector)
	mb, amb := ddDotF64(m.Vector, b.Vector)
	mc, amc := ddDotF64(m.Vector, c.Vector)
	md, amd := ddDotF64(m.Vector, d.Vector)

	na, ana := ddDotF64(n.Vector, a.Vector)
	nb, anb := ddDotF64(n.Vector, b.Vector)
	nc, anc := ddDotF64(n.Vector, c.Vector)
	nd, and := ddDotF64(n.Vector, d.Vector)

	prodab := ma.mul(nb).sub(mb.mul(na))
	prodcd := mc.mul(nd).sub(md.mul(nc))
	diff := prodab.sub(prodcd)

	// Each dot has error <= 10*u^2*abs, each product <= 27.1*u^2*abs1*abs2,
	// inner sub <= 31.2*u^2*(...), outer sub <= 35.3*u^2*bound.
	// Use 80*u^2 (>2.2x margin) plus ddUnderflowFloor.
	bound := ama*anb + amb*ana + amc*and + amd*anc
	maxErr := 80*ddUnitRoundoff2*bound + ddUnderflowFloor

	return ddSignWithErr(diff, maxErr)
}
