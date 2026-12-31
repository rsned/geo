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
	"math/big"
	"math/rand/v2"
	"testing"

	"github.com/golang/geo/r3"
	"github.com/golang/geo/s1"
)

func ddToBig(d dd) *big.Float {
	hi := new(big.Float).SetPrec(big.MaxPrec).SetFloat64(d.hi)
	lo := new(big.Float).SetPrec(big.MaxPrec).SetFloat64(d.lo)
	return new(big.Float).SetPrec(big.MaxPrec).Add(hi, lo)
}

func bigAbsDiff(a, b *big.Float) float64 {
	diff := new(big.Float).SetPrec(big.MaxPrec).Sub(a, b)
	diff.Abs(diff)
	f, _ := diff.Float64()
	return f
}

func TestDDArithmeticPrimitives(t *testing.T) {
	rng := rand.New(rand.NewPCG(42, 1337))
	randF64 := func() float64 {
		m := rng.Float64()*2 - 1
		exp := rng.IntN(40) - 20
		return math.Ldexp(m, exp)
	}

	for range 5000 {
		a := randF64()
		b := randF64()
		ba := new(big.Float).SetPrec(big.MaxPrec).SetFloat64(a)
		bb := new(big.Float).SetPrec(big.MaxPrec).SetFloat64(b)

		// twoSum must be exact.
		s := twoSum(a, b)
		wantSum := new(big.Float).SetPrec(big.MaxPrec).Add(ba, bb)
		if diff := bigAbsDiff(ddToBig(s), wantSum); diff != 0 {
			t.Fatalf("twoSum(%g, %g) error = %g, want 0", a, b, diff)
		}

		// twoDiff must be exact.
		d := twoDiff(a, b)
		wantDiff := new(big.Float).SetPrec(big.MaxPrec).Sub(ba, bb)
		if diff := bigAbsDiff(ddToBig(d), wantDiff); diff != 0 {
			t.Fatalf("twoDiff(%g, %g) error = %g, want 0", a, b, diff)
		}

		// twoProd must be exact (exponents in [-20, 20], well above underflow).
		p := twoProd(a, b)
		wantProd := new(big.Float).SetPrec(big.MaxPrec).Mul(ba, bb)
		if diff := bigAbsDiff(ddToBig(p), wantProd); diff != 0 {
			t.Fatalf("twoProd(%g, %g) error = %g, want 0", a, b, diff)
		}

		// dd.add, dd.sub, dd.mul, dd.sqr, dd.mulF64.
		x := twoSum(a, randF64()*1e-17)
		y := twoSum(b, randF64()*1e-17)
		bx := ddToBig(x)
		by := ddToBig(y)

		gotAdd := x.add(y)
		wantAdd := new(big.Float).SetPrec(big.MaxPrec).Add(bx, by)
		wantAddAbs, _ := new(big.Float).Abs(wantAdd).Float64()
		if diff := bigAbsDiff(ddToBig(gotAdd), wantAdd); diff > 4*ddUnitRoundoff2*wantAddAbs+1e-300 {
			t.Fatalf("dd.add error %g > bound %g", diff, 4*ddUnitRoundoff2*wantAddAbs)
		}

		gotSub := x.sub(y)
		wantSub := new(big.Float).SetPrec(big.MaxPrec).Sub(bx, by)
		wantSubAbs, _ := new(big.Float).Abs(wantSub).Float64()
		if diff := bigAbsDiff(ddToBig(gotSub), wantSub); diff > 4*ddUnitRoundoff2*wantSubAbs+1e-300 {
			t.Fatalf("dd.sub error %g > bound %g", diff, 4*ddUnitRoundoff2*wantSubAbs)
		}

		gotMul := x.mul(y)
		wantMul := new(big.Float).SetPrec(big.MaxPrec).Mul(bx, by)
		wantMulAbs, _ := new(big.Float).Abs(wantMul).Float64()
		if diff := bigAbsDiff(ddToBig(gotMul), wantMul); diff > 7*ddUnitRoundoff2*wantMulAbs+1e-300 {
			t.Fatalf("dd.mul error %g > bound %g", diff, 7*ddUnitRoundoff2*wantMulAbs)
		}

		gotSqr := x.sqr()
		wantSqr := new(big.Float).SetPrec(big.MaxPrec).Mul(bx, bx)
		wantSqrAbs, _ := new(big.Float).Abs(wantSqr).Float64()
		if diff := bigAbsDiff(ddToBig(gotSqr), wantSqr); diff > 7*ddUnitRoundoff2*wantSqrAbs+1e-300 {
			t.Fatalf("dd.sqr error %g > bound %g", diff, 7*ddUnitRoundoff2*wantSqrAbs)
		}

		gotMulF64 := x.mulF64(b)
		wantMulF64 := new(big.Float).SetPrec(big.MaxPrec).Mul(bx, bb)
		wantMulF64Abs, _ := new(big.Float).Abs(wantMulF64).Float64()
		if diff := bigAbsDiff(ddToBig(gotMulF64), wantMulF64); diff > 3*ddUnitRoundoff2*wantMulF64Abs+1e-300 {
			t.Fatalf("dd.mulF64 error %g > bound %g", diff, 3*ddUnitRoundoff2*wantMulF64Abs)
		}
	}

	// Catastrophic cancellation in dd.add: a.hi = -b.hi and a.hi = -b.hi + ulp.
	for range 2000 {
		hi := randF64()
		if hi == 0 {
			continue
		}
		ulp := math.Nextafter(hi, math.Inf(1)) - hi
		loA := (rng.Float64() - 0.5) * ulp
		loB := (rng.Float64() - 0.5) * ulp
		for _, shift := range []float64{0, ulp, -ulp} {
			a := quickTwoSum(hi, loA)
			b := quickTwoSum(-hi+shift, loB)
			got := a.add(b)
			want := new(big.Float).SetPrec(big.MaxPrec).Add(ddToBig(a), ddToBig(b))
			wantAbs, _ := new(big.Float).Abs(want).Float64()
			if diff := bigAbsDiff(ddToBig(got), want); diff > 4*ddUnitRoundoff2*wantAbs+math.Ldexp(1, -1070) {
				t.Fatalf("catastrophic cancellation dd.add(%+v, %+v): error %g > bound %g", a, b, diff, 4*ddUnitRoundoff2*wantAbs)
			}
		}
	}

	// twoProd underflow-floor test: for |a*b| < 2^-969, error must stay <= 2^-1075.
	underflowBound := math.Ldexp(1, -1075)
	for range 1000 {
		ea := -485 - rng.IntN(40)
		eb := -485 - rng.IntN(40)
		a := math.Ldexp(1+rng.Float64(), ea)
		b := math.Ldexp(1+rng.Float64(), eb)
		if rng.IntN(2) == 0 {
			a = -a
		}
		p := twoProd(a, b)
		want := new(big.Float).SetPrec(big.MaxPrec).Mul(
			new(big.Float).SetPrec(big.MaxPrec).SetFloat64(a),
			new(big.Float).SetPrec(big.MaxPrec).SetFloat64(b),
		)
		if diff := bigAbsDiff(ddToBig(p), want); diff > underflowBound {
			t.Fatalf("twoProd underflow(%g, %g): error %g > 2^-1075", a, b, diff)
		}
	}

	// Verify ddVec operations (ddVecAddF64, ddVecSubF64, cross, norm2).
	v1 := r3.Vector{X: 1.0, Y: 2.0, Z: 3.0}
	v2 := r3.Vector{X: -4.0, Y: 5.0, Z: -6.0}
	u := ddVecAddF64(v1, r3.Vector{})
	w := ddVecSubF64(v2, r3.Vector{})
	if sum := ddVecAddF64(v1, v2); sum.x.hi != -3 || sum.y.hi != 7 || sum.z.hi != -3 {
		t.Errorf("ddVecAddF64 = %+v, want (-3, 7, -3)", sum)
	}
	if dif := ddVecSubF64(v1, v2); dif.x.hi != 5 || dif.y.hi != -3 || dif.z.hi != 9 {
		t.Errorf("ddVecSubF64 = %+v, want (5, -3, 9)", dif)
	}
	if cr := u.cross(w); cr.x.hi != -27 || cr.y.hi != -6 || cr.z.hi != 13 {
		t.Errorf("ddVec.cross = %+v, want (-27, -6, 13)", cr)
	}
	if n2 := u.norm2(); n2.hi != 14 || n2.lo != 0 {
		t.Errorf("ddVec.norm2 = %+v, want 14", n2)
	}
}

func randUnitPoint(rng *rand.Rand) Point {
	for {
		v := r3.Vector{
			X: rng.NormFloat64(),
			Y: rng.NormFloat64(),
			Z: rng.NormFloat64(),
		}
		if v.Norm2() > 1e-12 {
			return Point{v.Normalize()}
		}
	}
}

func randFrame(rng *rand.Rand) (a, b, c Point) {
	a = randUnitPoint(rng)
	for {
		t := randUnitPoint(rng)
		cr := a.Cross(t.Vector)
		if cr.Norm2() > 1e-6 {
			b = Point{cr.Normalize()}
			c = Point{a.Cross(b.Vector).Normalize()}
			return a, b, c
		}
	}
}

func TestDDSignAdversarial(t *testing.T) {
	rng := rand.New(rand.NewPCG(101, 202))
	const totalTrials = 25000

	var triageFailedNonZero, ddResolved int
	check := func(a, b, c Point) {
		gotDD := ddSign(a, b, c)
		// Check exact determinant WITHOUT symbolic perturbation: if exact det is 0,
		// ddSign MUST return Indeterminate.
		exactUnperturbed := exactSign(a, b, c, false)
		if gotDD != Indeterminate && gotDD != exactUnperturbed {
			t.Fatalf("ddSign disagreement: a=%v b=%v c=%v dd=%v exactUnperturbed=%v", a, b, c, gotDD, exactUnperturbed)
		}
		// Top-level RobustSign must always match exactSign(..., true).
		want := exactSign(a, b, c, true)
		if a == b || b == c || c == a {
			want = Indeterminate
		}
		if got := RobustSign(a, b, c); got != want {
			t.Fatalf("RobustSign disagreement: a=%v b=%v c=%v got=%v want=%v", a, b, c, got, want)
		}
		if triageSign(a, b, c) == Indeterminate && stableSign(a, b, c) == Indeterminate && exactUnperturbed != Indeterminate {
			triageFailedNonZero++
			if gotDD != Indeterminate {
				ddResolved++
			}
		}
	}

	// 1. Near-collinear triples with perturbations from 1e-8 down to 1e-16 (and exact 0).
	for i := range totalTrials {
		u, v, w := randFrame(rng)
		var a, b, c Point
		switch i % 5 {
		case 0:
			// Great-circle points with tiny perpendicular perturbation (1e-8 to 1e-16).
			theta1 := rng.Float64() * 2 * math.Pi
			theta2 := theta1 + math.Pow(10, -rng.Float64()*8)
			eps := math.Pow(10, -8-rng.Float64()*8)
			if rng.IntN(2) == 0 {
				eps = -eps
			}
			a = u
			b = Point{u.Mul(math.Cos(theta1)).Add(v.Mul(math.Sin(theta1))).Normalize()}
			c = Point{u.Mul(math.Cos(theta2)).Add(v.Mul(math.Sin(theta2))).Add(w.Mul(eps)).Normalize()}
		case 1:
			// Nearly-collinear short segment where stableSign frequently fails.
			m := math.Pow(10, -rng.Float64()*6)
			eps := math.Pow(10, -14-rng.Float64()*4)
			if rng.IntN(2) == 0 {
				eps = -eps
			}
			a = u
			b = Point{u.Sub(v.Mul(m)).Normalize()}
			c = Point{u.Add(v.Mul(m)).Add(w.Mul(eps * m)).Normalize()}
		case 2:
			// Equator / coordinate-plane points with tiny Z perturbations.
			t1 := rng.Float64() * 2 * math.Pi
			t2 := rng.Float64() * 2 * math.Pi
			t3 := rng.Float64() * 2 * math.Pi
			z := math.Pow(10, -10-rng.Float64()*10)
			if rng.IntN(5) == 0 {
				z = 0 // exact coplanar
			}
			a = Point{r3.Vector{X: math.Cos(t1), Y: math.Sin(t1), Z: 0}.Normalize()}
			b = Point{r3.Vector{X: math.Cos(t2), Y: math.Sin(t2), Z: 0}.Normalize()}
			c = Point{r3.Vector{X: math.Cos(t3), Y: math.Sin(t3), Z: z}.Normalize()}
		case 3:
			// Nearly antipodal points (stableSign fails often here!).
			eps1 := math.Pow(10, -10-rng.Float64()*6)
			eps2 := math.Pow(10, -10-rng.Float64()*6)
			if rng.IntN(2) == 0 {
				eps2 = -eps2
			}
			a = u
			b = Point{u.Mul(-1).Add(v.Mul(eps1)).Normalize()}
			c = Point{v.Mul(rng.Float64()*2 - 1).Add(w.Mul(eps2)).Add(u.Mul(rng.Float64()*2 - 1)).Normalize()}
		case 4:
			// Unnormalized vectors up to sqrt(2) (e.g. cell edge normals).
			s1 := 1.0 + rng.Float64()*0.414
			s2 := 1.0 + rng.Float64()*0.414
			eps := math.Pow(10, -12-rng.Float64()*5)
			a = Point{u.Mul(s1)}
			b = Point{v.Mul(s2)}
			c = Point{u.Add(v.Vector).Mul(0.7).Add(w.Mul(eps))}
		}
		check(a, b, c)
	}

	// 2. Exact collinear, proportional, subnormal, huge, and NaN/Inf edge cases.
	check(poA, poB, poC)
	check(x1, x2, Point{x1.Mul(-1)})
	check(x3, x4, Point{x3.Mul(-1)})
	check(y1, y2, Point{y1.Mul(-1)})

	// Subnormal inputs: ddSign must not disagree with exactSign.
	subA := Point{r3.Vector{X: 1, Y: 1e-310, Z: 2e-310}}
	subB := Point{r3.Vector{X: 1, Y: 3e-310, Z: 5e-310}}
	subC := Point{r3.Vector{X: 1, Y: 7e-310, Z: 1.1e-309}}
	check(subA, subB, subC)

	// Huge inputs (beyond ddMaxNorm2): ddSign must return Indeterminate cleanly.
	huge := Point{r3.Vector{X: 1e100, Y: 2e100, Z: 3e100}}
	if got := ddSign(huge, PointFromCoords(1, 0, 0), PointFromCoords(0, 1, 0)); got != Indeterminate {
		t.Errorf("ddSign(huge) = %v, want Indeterminate", got)
	}

	// NaN and Inf inputs: ddSign must return Indeterminate cleanly.
	nanPt := Point{r3.Vector{X: math.NaN(), Y: 0, Z: 1}}
	infPt := Point{r3.Vector{X: math.Inf(1), Y: 0, Z: 1}}
	ninfPt := Point{r3.Vector{X: math.Inf(-1), Y: 0, Z: 1}}
	p1 := PointFromCoords(1, 0, 0)
	p2 := PointFromCoords(0, 1, 0)
	for _, bad := range []Point{nanPt, infPt, ninfPt} {
		if got := ddSign(bad, p1, p2); got != Indeterminate {
			t.Errorf("ddSign(%v, p1, p2) = %v, want Indeterminate", bad, got)
		}
		if got := ddSign(p1, bad, p2); got != Indeterminate {
			t.Errorf("ddSign(p1, %v, p2) = %v, want Indeterminate", bad, got)
		}
		if got := ddSign(p1, p2, bad); got != Indeterminate {
			t.Errorf("ddSign(p1, p2, %v) = %v, want Indeterminate", bad, got)
		}
	}

	if triageFailedNonZero < 500 {
		t.Fatalf("expected at least 500 non-zero cases failing stableSign, got %d", triageFailedNonZero)
	}
	rate := float64(ddResolved) / float64(triageFailedNonZero)
	t.Logf("ddSign resolved %d / %d (%.3f%%) of non-zero stableSign failures", ddResolved, triageFailedNonZero, rate*100)
	if rate < 0.99 {
		t.Errorf("ddSign resolution rate = %.4f, want >= 0.99", rate)
	}
}

func TestDDCompareDistancesAdversarial(t *testing.T) {
	rng := rand.New(rand.NewPCG(303, 404))
	const totalTrials = 25000

	var triageFailedNonZero, ddResolved int
	check := func(x, a, b Point) {
		gotDD := ddCompareDistances(x, a, b)
		exact := exactCompareDistances(
			r3.PreciseVectorFromVector(x.Vector),
			r3.PreciseVectorFromVector(a.Vector),
			r3.PreciseVectorFromVector(b.Vector),
		)
		if gotDD != 0 && gotDD != exact {
			t.Fatalf("ddCompareDistances disagreement: x=%v a=%v b=%v dd=%d exact=%d", x, a, b, gotDD, exact)
		}
		want := exact
		if want == 0 {
			want = symbolicCompareDistances(x, a, b)
		}
		if got := CompareDistances(x, a, b); got != want {
			t.Fatalf("CompareDistances disagreement: x=%v a=%v b=%v got=%d want=%d", x, a, b, got, want)
		}

		// Determine if float64 triage alone failed.
		tri := triageCompareCosDistances(x, a, b)
		if tri == 0 && a != b {
			cosAX := a.Dot(x.Vector)
			if cosAX > 1/math.Sqrt2 {
				tri = triageCompareSin2Distances(x, a, b)
			} else if cosAX < -1/math.Sqrt2 {
				tri = -triageCompareSin2Distances(x, a, b)
			}
		}
		if tri == 0 && a != b && exact != 0 {
			triageFailedNonZero++
			if gotDD != 0 {
				ddResolved++
			}
		}
	}

	for i := range totalTrials {
		x, d1, d2 := randFrame(rng)
		var r float64
		switch i % 5 {
		case 0:
			// Near 0° (small angles 1e-12 to 0.5 rad).
			r = math.Pow(10, -rng.Float64()*12) * 0.5
		case 1:
			// Near 45° boundary.
			r = math.Pi/4 + (rng.Float64()-0.5)*1e-6
		case 2:
			// Near 90° (equator of x).
			r = math.Pi/2 + (rng.Float64()-0.5)*math.Pow(10, -8-rng.Float64()*8)
		case 3:
			// Near 135° to 180° (antipodal region).
			r = math.Pi - math.Pow(10, -rng.Float64()*10)*0.5
		case 4:
			// General angle in (0, pi).
			r = rng.Float64() * math.Pi
		}

		// Perturb b relative to a by 1e-15..1e-17 (so float64 triage fails!).
		delta := math.Pow(10, -14.5-rng.Float64()*3)
		if rng.IntN(2) == 0 {
			delta = -delta
		}
		if i%25 == 0 {
			delta = 0 // exact tie test
		}
		a := Point{x.Mul(math.Cos(r)).Add(d1.Mul(math.Sin(r))).Normalize()}
		rb := r + delta
		if rb < 0 {
			rb = 0
		}
		if rb > math.Pi {
			rb = math.Pi
		}
		b := Point{x.Mul(math.Cos(rb)).Add(d2.Mul(math.Sin(rb))).Normalize()}
		check(x, a, b)
	}

	// Non-unit sqrt(2) and proportional vectors.
	check(Point{r3.Vector{X: 1, Y: 1, Z: 0}}, Point{r3.Vector{X: 1, Y: 0, Z: 1}}, Point{r3.Vector{X: 1, Y: 0, Z: 1 + 1e-16}})
	check(PointFromCoords(1, 0, 0), x3, x4)

	// Exact regression test for small-vector ea*ea underflow counterexample (and a/b swap).
	{
		rx := Point{r3.Vector{X: math.Ldexp(1+math.Ldexp(1, -52), -400), Y: math.Ldexp(1, -400), Z: math.Ldexp(1, -506)}}
		ra := Point{r3.Vector{X: math.Ldexp(1-math.Ldexp(1, -52), -40), Y: -math.Ldexp(1, -40), Z: 0}}
		rb := Point{r3.Vector{X: 0, Y: 0, Z: -math.Ldexp(1, 19)}}
		if got := ddCompareDistances(rx, ra, rb); got != 0 && got != 1 {
			t.Fatalf("regression ddCompareDistances(rx, ra, rb) = %d, want 0 or +1", got)
		}
		if got := ddCompareDistances(rx, rb, ra); got != 0 && got != -1 {
			t.Fatalf("regression ddCompareDistances(rx, rb, ra) = %d, want 0 or -1", got)
		}
		if got := CompareDistances(rx, ra, rb); got != 1 {
			t.Fatalf("regression CompareDistances(rx, ra, rb) = %d, want +1", got)
		}
		if got := CompareDistances(rx, rb, ra); got != -1 {
			t.Fatalf("regression CompareDistances(rx, rb, ra) = %d, want -1", got)
		}
	}

	// Randomized multi-scale non-unit vectors (2^-500 to 2^19): ddCompareDistances
	// must never disagree with exactCompareDistances regardless of scale mismatch.
	for range 3000 {
		u, v, w := randFrame(rng)
		sx := math.Ldexp(1, rng.IntN(520)-500)
		sa := math.Ldexp(1, rng.IntN(520)-500)
		sb := math.Ldexp(1, rng.IntN(520)-500)
		mx := Point{u.Mul(sx)}
		// Mix near-orthogonal and near-tie vectors across huge scale ratios.
		epsA := math.Pow(10, -rng.Float64()*20)
		epsB := math.Pow(10, -rng.Float64()*20)
		if rng.IntN(2) == 0 {
			epsA = -epsA
		}
		if rng.IntN(2) == 0 {
			epsB = -epsB
		}
		ma := Point{v.Add(u.Mul(epsA)).Mul(sa)}
		mb := Point{w.Add(u.Mul(epsB)).Mul(sb)}
		if got := ddCompareDistances(mx, ma, mb); got != 0 {
			exact := exactCompareDistances(
				r3.PreciseVectorFromVector(mx.Vector),
				r3.PreciseVectorFromVector(ma.Vector),
				r3.PreciseVectorFromVector(mb.Vector),
			)
			if got != exact {
				t.Fatalf("multi-scale ddCompareDistances disagreement: x=%v a=%v b=%v dd=%d exact=%d", mx, ma, mb, got, exact)
			}
		}
	}

	// Subnormal, huge, NaN, Inf guards.
	subA := Point{r3.Vector{X: 1, Y: 1e-310, Z: 0}}
	subB := Point{r3.Vector{X: 1, Y: 2e-310, Z: 0}}
	check(PointFromCoords(1, 0, 0), subA, subB)

	p := PointFromCoords(1, 0, 0)
	for _, bad := range []Point{
		{r3.Vector{X: math.NaN(), Y: 0, Z: 1}},
		{r3.Vector{X: math.Inf(1), Y: 0, Z: 1}},
		{r3.Vector{X: math.Inf(-1), Y: 0, Z: 1}},
		{r3.Vector{X: 1e100, Y: 0, Z: 1}},
	} {
		if got := ddCompareDistances(bad, p, p); got != 0 {
			t.Errorf("ddCompareDistances(bad, p, p) = %d, want 0", got)
		}
		if got := ddCompareDistances(p, bad, p); got != 0 {
			t.Errorf("ddCompareDistances(p, bad, p) = %d, want 0", got)
		}
		if got := ddCompareDistances(p, p, bad); got != 0 {
			t.Errorf("ddCompareDistances(p, p, bad) = %d, want 0", got)
		}
	}

	if triageFailedNonZero < 500 {
		t.Fatalf("expected at least 500 non-zero cases failing triage, got %d", triageFailedNonZero)
	}
	rate := float64(ddResolved) / float64(triageFailedNonZero)
	t.Logf("ddCompareDistances resolved %d / %d (%.3f%%) of non-zero triage failures", ddResolved, triageFailedNonZero, rate*100)
	if rate < 0.99 {
		t.Errorf("ddCompareDistances resolution rate = %.4f, want >= 0.99", rate)
	}
}

func TestDDCompareDistanceAdversarial(t *testing.T) {
	rng := rand.New(rand.NewPCG(505, 606))
	const totalTrials = 25000

	var triageFailedNonZero, ddResolved int
	check := func(x, y Point, r s1.ChordAngle) {
		gotDD := ddCompareDistance(x, y, float64(r))
		exact := exactCompareDistance(
			r3.PreciseVectorFromVector(x.Vector),
			r3.PreciseVectorFromVector(y.Vector),
			big.NewFloat(float64(r)).SetPrec(big.MaxPrec),
		)
		if gotDD != 0 && gotDD != exact {
			t.Fatalf("ddCompareDistance disagreement: x=%v y=%v r=%g dd=%d exact=%d", x, y, float64(r), gotDD, exact)
		}
		if got := CompareDistance(x, y, r); got != exact {
			t.Fatalf("CompareDistance disagreement: x=%v y=%v r=%g got=%d exact=%d", x, y, float64(r), got, exact)
		}

		tri := triageCompareCosDistance(x, y, float64(r))
		if tri == 0 && r < ca45Degrees {
			tri = triageCompareSin2Distance(x, y, float64(r))
		}
		if tri == 0 && !(r == 0 && x == y) && exact != 0 {
			triageFailedNonZero++
			if gotDD != 0 {
				ddResolved++
			}
		}
	}

	for i := range totalTrials {
		x, d1, _ := randFrame(rng)
		var theta float64
		switch i % 5 {
		case 0:
			theta = math.Pow(10, -rng.Float64()*12) * 0.5
		case 1:
			theta = math.Pi/4 + (rng.Float64()-0.5)*1e-6
		case 2:
			theta = math.Pi/2 + (rng.Float64()-0.5)*math.Pow(10, -8-rng.Float64()*8)
		case 3:
			theta = math.Pi - math.Pow(10, -rng.Float64()*7)*0.5
		case 4:
			theta = rng.Float64() * math.Pi
		}
		y := Point{x.Mul(math.Cos(theta)).Add(d1.Mul(math.Sin(theta))).Normalize()}
		r := s1.ChordAngleFromAngle(s1.Angle(theta))
		// Perturb r by a few ULPs or keep exact to trigger float64 triage failure.
		if i%3 == 0 {
			r = s1.ChordAngle(math.Nextafter(float64(r), 4.0))
		} else if i%3 == 1 && float64(r) > 0 {
			r = s1.ChordAngle(math.Nextafter(float64(r), 0.0))
		}
		check(x, y, r)
	}

	// Special edge cases: r == 0 && x == y, zero vector, negative r, r > 4,
	// r == 2, r == 4 (antipodal and near-antipodal), subnormal, non-unit, NaN/Inf.
	p := PointFromCoords(1, 2, 3)
	check(p, p, 0)
	check(Point{}, Point{}, 0) // Zero vector with r == 0 must match exactCompareDistance (returns 1).
	check(p, p, s1.NegativeChordAngle)
	check(p, p, s1.ChordAngle(-math.SmallestNonzeroFloat64))
	check(PointFromCoords(1, 0, 0), PointFromCoords(-1, 0, 0), s1.ChordAngle(4.5))
	check(PointFromCoords(1, 0, 0), PointFromCoords(-1, 1e-10, 0), s1.ChordAngle(10.0))
	check(PointFromCoords(1, 0, 0), PointFromCoords(-1, 0, 0), s1.StraightChordAngle)
	check(PointFromCoords(1, 0, 0), PointFromCoords(-1, 1e-16, 0), s1.StraightChordAngle)
	check(PointFromCoords(1, 0, 0), PointFromCoords(-1, 1e-20, 0), s1.ChordAngle(math.Nextafter(4.0, 0.0)))
	check(PointFromCoords(1, 0, 0), PointFromCoords(0, 1, 0), s1.RightChordAngle)
	check(Point{r3.Vector{X: 1, Y: 1, Z: 0}}, Point{r3.Vector{X: 1, Y: -1 - 1e-16, Z: 0}}, s1.RightChordAngle)
	check(PointFromCoords(1, 0, 0), Point{r3.Vector{X: 1, Y: 1e-310, Z: 0}}, s1.ChordAngle(1e-310))

	// Randomized multi-scale non-unit vectors (2^-500 to 2^19): ddCompareDistance
	// must never disagree with exactCompareDistance regardless of scale mismatch.
	for i := range 3000 {
		u, v, _ := randFrame(rng)
		sx := math.Ldexp(1, rng.IntN(520)-500)
		sy := math.Ldexp(1, rng.IntN(520)-500)
		eps := math.Pow(10, -rng.Float64()*20)
		if rng.IntN(2) == 0 {
			eps = -eps
		}
		mx := Point{u.Mul(sx)}
		my := Point{v.Add(u.Mul(eps)).Mul(sy)}
		var r2 float64
		switch i % 4 {
		case 0:
			r2 = 2.0 + math.Pow(10, -rng.Float64()*18)*(float64(rng.IntN(2)*2-1))
		case 1:
			r2 = rng.Float64() * 4.0
		case 2:
			r2 = 4.0 + rng.Float64()*2.0
		case 3:
			r2 = -math.Pow(10, -rng.Float64()*20)
		}
		if got := ddCompareDistance(mx, my, r2); got != 0 {
			exact := exactCompareDistance(
				r3.PreciseVectorFromVector(mx.Vector),
				r3.PreciseVectorFromVector(my.Vector),
				big.NewFloat(r2).SetPrec(big.MaxPrec),
			)
			if got != exact {
				t.Fatalf("multi-scale ddCompareDistance disagreement: x=%v y=%v r2=%g dd=%d exact=%d", mx, my, r2, got, exact)
			}
		}
	}

	for _, bad := range []Point{
		{r3.Vector{X: math.NaN(), Y: 0, Z: 1}},
		{r3.Vector{X: math.Inf(1), Y: 0, Z: 1}},
		{r3.Vector{X: 1e100, Y: 0, Z: 1}},
	} {
		if got := ddCompareDistance(bad, p, 1.0); got != 0 {
			t.Errorf("ddCompareDistance(bad, p, 1) = %d, want 0", got)
		}
		if got := ddCompareDistance(p, bad, 1.0); got != 0 {
			t.Errorf("ddCompareDistance(p, bad, 1) = %d, want 0", got)
		}
	}
	for _, badR := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1e100} {
		if got := ddCompareDistance(p, p, badR); got != 0 {
			t.Errorf("ddCompareDistance(p, p, %g) = %d, want 0", badR, got)
		}
	}

	if triageFailedNonZero < 500 {
		t.Fatalf("expected at least 500 non-zero cases failing triage, got %d", triageFailedNonZero)
	}
	rate := float64(ddResolved) / float64(triageFailedNonZero)
	t.Logf("ddCompareDistance resolved %d / %d (%.3f%%) of non-zero triage failures", ddResolved, triageFailedNonZero, rate*100)
	if rate < 0.99 {
		t.Errorf("ddCompareDistance resolution rate = %.4f, want >= 0.99", rate)
	}
}

func TestDDSignDotProdAdversarial(t *testing.T) {
	rng := rand.New(rand.NewPCG(707, 808))
	const totalTrials = 25000

	var triageFailedNonZero, ddResolved int
	check := func(a, b Point) {
		gotDD := ddSignDotProd(a, b)
		exact := r3.PreciseVectorFromVector(a.Vector).Dot(r3.PreciseVectorFromVector(b.Vector)).Sign()
		if gotDD != 0 && gotDD != exact {
			t.Fatalf("ddSignDotProd disagreement: a=%v b=%v dd=%d exact=%d", a, b, gotDD, exact)
		}
		if got := SignDotProd(a, b); got != exact {
			t.Fatalf("SignDotProd disagreement: a=%v b=%v got=%d exact=%d", a, b, got, exact)
		}
		if triageSignDotProd(a, b) == 0 && exact != 0 {
			triageFailedNonZero++
			if gotDD != 0 {
				ddResolved++
			}
		}
	}

	for i := range totalTrials {
		u, v, _ := randFrame(rng)
		// Perturb v slightly towards ±u so u . v is within 1e-15..1e-25 (triage fails).
		eps := math.Pow(10, -15-rng.Float64()*10)
		if rng.IntN(2) == 0 {
			eps = -eps
		}
		if i%25 == 0 {
			eps = 0
		}
		// Scale up to sqrt(2) to cover unnormalized cell-edge normals.
		sa := 1.0
		sb := 1.0
		if i%2 == 0 {
			sa = 1.0 + rng.Float64()*0.414
			sb = 1.0 + rng.Float64()*0.414
		}
		a := Point{u.Mul(sa)}
		b := Point{v.Add(u.Mul(eps)).Mul(sb)}
		check(a, b)
	}

	// Exact orthogonal, subnormal, cell-edge normals, NaN/Inf, huge.
	check(PointFromCoords(1, 0, 0), PointFromCoords(0, 1, 0))
	check(Point{r3.Vector{X: 1, Y: 1, Z: 0}}, Point{r3.Vector{X: -1, Y: 1, Z: 0}})
	check(Point{r3.Vector{X: 1, Y: 1, Z: 0}}, Point{r3.Vector{X: -1, Y: 1 + 1e-16, Z: 0}})
	check(Point{r3.Vector{X: 1e-200, Y: 1e-200, Z: 0}}, Point{r3.Vector{X: -1e-200, Y: 1e-200, Z: 0}})
	check(Point{r3.Vector{X: 1, Y: 1e-310, Z: 0}}, Point{r3.Vector{X: 1e-310, Y: -1, Z: 0}})

	p := PointFromCoords(1, 0, 0)
	for _, bad := range []Point{
		{r3.Vector{X: math.NaN(), Y: 0, Z: 1}},
		{r3.Vector{X: math.Inf(1), Y: 0, Z: 1}},
		{r3.Vector{X: 1e100, Y: 0, Z: 1}},
	} {
		if got := ddSignDotProd(bad, p); got != 0 {
			t.Errorf("ddSignDotProd(bad, p) = %d, want 0", got)
		}
		if got := ddSignDotProd(p, bad); got != 0 {
			t.Errorf("ddSignDotProd(p, bad) = %d, want 0", got)
		}
	}

	if triageFailedNonZero < 500 {
		t.Fatalf("expected at least 500 non-zero cases failing triage, got %d", triageFailedNonZero)
	}
	rate := float64(ddResolved) / float64(triageFailedNonZero)
	t.Logf("ddSignDotProd resolved %d / %d (%.3f%%) of non-zero triage failures", ddResolved, triageFailedNonZero, rate*100)
	if rate < 0.99 {
		t.Errorf("ddSignDotProd resolution rate = %.4f, want >= 0.99", rate)
	}
}

func TestDDIntersectionOrderingAdversarial(t *testing.T) {
	rng := rand.New(rand.NewPCG(909, 1010))
	const totalTrials = 25000

	var triageFailedNonZero, ddResolved int
	check := func(a, b, c, d, m, n Point) {
		gotDD := ddIntersectionOrdering(a, b, c, d, m, n)
		exact := exactIntersectionOrdering(
			r3.PreciseVectorFromVector(a.Vector), r3.PreciseVectorFromVector(b.Vector),
			r3.PreciseVectorFromVector(c.Vector), r3.PreciseVectorFromVector(d.Vector),
			r3.PreciseVectorFromVector(m.Vector), r3.PreciseVectorFromVector(n.Vector),
		)
		if gotDD != 0 && gotDD != exact {
			t.Fatalf("ddIntersectionOrdering disagreement: dd=%d exact=%d", gotDD, exact)
		}
		if got := CircleEdgeIntersectionOrdering(a, b, c, d, m, n); got != exact {
			t.Fatalf("CircleEdgeIntersectionOrdering disagreement: got=%d exact=%d", got, exact)
		}
		if triageIntersectionOrdering(a, b, c, d, m, n) == 0 && !((a == c && b == d) || (a == d && b == c)) && exact != 0 {
			triageFailedNonZero++
			if gotDD != 0 {
				ddResolved++
			}
		}
	}

	cell1 := CellFromCellID(CellIDFromToken("1ac"))
	cellb := CellFromCellID(CellIDFromToken("104"))
	e1 := cell1.EdgeRaw(1) // unnormalized cell-edge normal (|e1| <= sqrt(2))
	e2 := cell1.EdgeRaw(2)
	c1 := cell1.Center()
	cb := cellb.Center()

	for i := range totalTrials {
		if i%2 == 0 {
			// Perturbed cell-edge crossings with unnormalized EdgeRaw normals.
			eps := math.Pow(10, -14-rng.Float64()*8)
			if rng.IntN(2) == 0 {
				eps = -eps
			}
			dir := randUnitPoint(rng)
			b := Point{cb.Add(dir.Mul(eps)).Normalize()}
			check(c1, b, c1, cb, e2, e1)
		} else {
			// Random orthonormal frame with unnormalized m, n up to sqrt(2).
			m0, n0, k0 := randFrame(rng)
			m := Point{m0.Mul(1.0 + rng.Float64()*0.414)}
			n := Point{n0.Mul(1.0 + rng.Float64()*0.414)}
			// Construct a, b crossing m (m.a > 0, m.b < 0) with intersection in positive n half-space.
			a := Point{n0.Mul(0.7).Add(m0.Mul(0.5)).Add(k0.Mul(rng.Float64()*0.5 - 0.25)).Normalize()}
			b := Point{n0.Mul(0.7).Sub(m0.Mul(0.5)).Add(k0.Mul(rng.Float64()*0.5 - 0.25)).Normalize()}
			eps := math.Pow(10, -14-rng.Float64()*8)
			if rng.IntN(2) == 0 {
				eps = -eps
			}
			d := Point{b.Add(n0.Mul(eps)).Normalize()}
			check(a, b, a, d, m, n)
		}
	}

	// Subnormal, huge, NaN, Inf guards.
	p := PointFromCoords(1, 0, 0)
	for _, bad := range []Point{
		{r3.Vector{X: math.NaN(), Y: 0, Z: 1}},
		{r3.Vector{X: math.Inf(1), Y: 0, Z: 1}},
		{r3.Vector{X: 1e100, Y: 0, Z: 1}},
	} {
		if got := ddIntersectionOrdering(bad, p, p, p, e2, e1); got != 0 {
			t.Errorf("ddIntersectionOrdering(bad, ...) = %d, want 0", got)
		}
		if got := ddIntersectionOrdering(c1, cb, c1, cb, bad, e1); got != 0 {
			t.Errorf("ddIntersectionOrdering(..., bad, e1) = %d, want 0", got)
		}
	}

	if triageFailedNonZero < 500 {
		t.Fatalf("expected at least 500 non-zero cases failing triage, got %d", triageFailedNonZero)
	}
	rate := float64(ddResolved) / float64(triageFailedNonZero)
	t.Logf("ddIntersectionOrdering resolved %d / %d (%.3f%%) of non-zero triage failures", ddResolved, triageFailedNonZero, rate*100)
	if rate < 0.99 {
		t.Errorf("ddIntersectionOrdering resolution rate = %.4f, want >= 0.99", rate)
	}
}

// Near-tie / near-collinear test fixtures that strictly fail float64 triage
// and previously fell through to heap-allocating big.Float arithmetic.
var (
	// Nearly collinear triple on a great circle where both triageSign and
	// stableSign return Indeterminate, while the exact determinant is non-zero (~1e-17).
	ddBenchSignA = PointFromCoords(1, 0.2, 0.3)
	ddBenchSignB = PointFromCoords(-0.4, 1, 0.5)
	ddBenchSignC = Point{ddBenchSignA.Add(ddBenchSignB.Vector).Add(r3.Vector{X: 0, Y: 0, Z: 1e-17}).Normalize()}

	// Nearly equidistant points (near 90° and near 0°) where float64 triage fails
	// and both dot products are strictly positive (exercising the full dd path).
	ddBenchDistX = PointFromCoords(1, 1, 1)
	ddBenchDistA = PointFromCoords(1, -1, 0.2)
	ddBenchDistB = PointFromCoords(-1, 1, 0.2+1e-16)

	ddBenchDistSmallX = PointFromCoords(1, 0, 0)
	ddBenchDistSmallA = PointFromCoords(1, 0.1, 0)
	ddBenchDistSmallB = PointFromCoords(1, -0.1, 1e-10)

	// Distance near threshold (near 60° cos path and 45° sin2 path) where float64
	// triage fails and xySign == rSign == +1 (exercising the full dd path).
	ddBenchDist1X = PointFromCoords(1, 1, 0)
	ddBenchDist1Y = PointFromCoords(0, 1, 1+machineEpsilon64)
	ddBenchDist1R = s1.ChordAngleFromSquaredLength(1) // 60 degrees

	// Strictly < 45° angle so ddCompareDistance takes the sin^2 branch.
	ddBenchDistSmall1X = PointFromCoords(1, 0, 0)
	ddBenchDistSmall1Y = PointFromCoords(1, 0.1, 0)
	ddBenchDistSmall1R = s1.ChordAngleFromAngle(s1.Angle(math.Atan(0.1)))

	// Nearly orthogonal vectors where triageSignDotProd returns 0.
	ddBenchDotA = PointFromCoords(1, 0, 0)
	ddBenchDotB = PointFromCoords(machineEpsilon64, 1, 0)
)

func ddBenchIntersectionFixtures() (a, b, c, d, m, n Point) {
	cell1 := CellFromCellID(CellIDFromToken("1ac"))
	cellb := CellFromCellID(CellIDFromToken("104"))
	c1 := cell1.Center()
	cb := cellb.Center()
	yeps := r3.Vector{X: 0, Y: epsilon, Z: 0}
	return c1, Point{cb.Add(yeps)}, c1, cb, cell1.EdgeRaw(2), cell1.EdgeRaw(1)
}

func TestDDZeroAllocs(t *testing.T) {
	// Verify each fixture genuinely fails float64 triage so the dd tier is exercised.
	if s := triageSign(ddBenchSignA, ddBenchSignB, ddBenchSignC); s != Indeterminate {
		t.Fatalf("expected triageSign == Indeterminate, got %v", s)
	}
	if s := stableSign(ddBenchSignA, ddBenchSignB, ddBenchSignC); s != Indeterminate {
		t.Fatalf("expected stableSign == Indeterminate, got %v", s)
	}
	if s := ddSign(ddBenchSignA, ddBenchSignB, ddBenchSignC); s == Indeterminate {
		t.Fatalf("expected ddSign != Indeterminate")
	}

	if s := triageCompareCosDistances(ddBenchDistX, ddBenchDistA, ddBenchDistB); s != 0 {
		t.Fatalf("expected triageCompareCosDistances == 0, got %d", s)
	}
	if s := ddCompareDistances(ddBenchDistX, ddBenchDistA, ddBenchDistB); s == 0 {
		t.Fatalf("expected ddCompareDistances != 0")
	}

	if s := triageCompareCosDistances(ddBenchDistSmallX, ddBenchDistSmallA, ddBenchDistSmallB); s != 0 {
		t.Fatalf("expected triageCompareCosDistances(small) == 0, got %d", s)
	}
	if s := triageCompareSin2Distances(ddBenchDistSmallX, ddBenchDistSmallA, ddBenchDistSmallB); s != 0 {
		t.Fatalf("expected triageCompareSin2Distances(small) == 0, got %d", s)
	}
	if s := ddCompareDistances(ddBenchDistSmallX, ddBenchDistSmallA, ddBenchDistSmallB); s == 0 {
		t.Fatalf("expected ddCompareDistances(small) != 0")
	}

	if s := triageCompareCosDistance(ddBenchDist1X, ddBenchDist1Y, float64(ddBenchDist1R)); s != 0 {
		t.Fatalf("expected triageCompareCosDistance == 0, got %d", s)
	}
	if s := ddCompareDistance(ddBenchDist1X, ddBenchDist1Y, float64(ddBenchDist1R)); s == 0 {
		t.Fatalf("expected ddCompareDistance != 0")
	}

	if ddBenchDistSmall1R >= ca45Degrees {
		t.Fatalf("expected ddBenchDistSmall1R (%g) < ca45Degrees (%g) to hit sin^2 branch", float64(ddBenchDistSmall1R), float64(ca45Degrees))
	}
	if s := triageCompareCosDistance(ddBenchDistSmall1X, ddBenchDistSmall1Y, float64(ddBenchDistSmall1R)); s != 0 {
		t.Fatalf("expected triageCompareCosDistance(small) == 0, got %d", s)
	}
	if s := triageCompareSin2Distance(ddBenchDistSmall1X, ddBenchDistSmall1Y, float64(ddBenchDistSmall1R)); s != 0 {
		t.Fatalf("expected triageCompareSin2Distance(small) == 0, got %d", s)
	}
	if s := ddCompareDistance(ddBenchDistSmall1X, ddBenchDistSmall1Y, float64(ddBenchDistSmall1R)); s == 0 {
		t.Fatalf("expected ddCompareDistance(small) != 0")
	}

	if s := triageSignDotProd(ddBenchDotA, ddBenchDotB); s != 0 {
		t.Fatalf("expected triageSignDotProd == 0, got %d", s)
	}
	if s := ddSignDotProd(ddBenchDotA, ddBenchDotB); s == 0 {
		t.Fatalf("expected ddSignDotProd != 0")
	}

	ia, ib, ic, id, im, in := ddBenchIntersectionFixtures()
	if s := triageIntersectionOrdering(ia, ib, ic, id, im, in); s != 0 {
		t.Fatalf("expected triageIntersectionOrdering == 0, got %d", s)
	}
	if s := ddIntersectionOrdering(ia, ib, ic, id, im, in); s == 0 {
		t.Fatalf("expected ddIntersectionOrdering != 0")
	}

	cases := []struct {
		name string
		fn   func()
	}{
		{"RobustSign", func() { _ = RobustSign(ddBenchSignA, ddBenchSignB, ddBenchSignC) }},
		{"CompareDistances_Cos", func() { _ = CompareDistances(ddBenchDistX, ddBenchDistA, ddBenchDistB) }},
		{"CompareDistances_Sin2", func() { _ = CompareDistances(ddBenchDistSmallX, ddBenchDistSmallA, ddBenchDistSmallB) }},
		{"CompareDistance_Cos", func() { _ = CompareDistance(ddBenchDist1X, ddBenchDist1Y, ddBenchDist1R) }},
		{"CompareDistance_Sin2", func() { _ = CompareDistance(ddBenchDistSmall1X, ddBenchDistSmall1Y, ddBenchDistSmall1R) }},
		{"CompareDistance_ZeroSame", func() { _ = CompareDistance(ddBenchDist1X, ddBenchDist1X, 0) }},
		{"SignDotProd", func() { _ = SignDotProd(ddBenchDotA, ddBenchDotB) }},
		{"CircleEdgeIntersectionOrdering", func() { _ = CircleEdgeIntersectionOrdering(ia, ib, ic, id, im, in) }},
	}

	for _, tc := range cases {
		allocs := testing.AllocsPerRun(100, tc.fn)
		if allocs != 0 {
			t.Errorf("%s: got %v allocs/op, want 0", tc.name, allocs)
		}
	}
}

// TestDDBoundaryErrorBounds probes the ~2^-106 double-double precision cliff
// (perturbations from 1e-28 down to 1e-36) across all five predicates to verify
// that the conservative error bounds never produce a false non-zero sign.
func TestDDBoundaryErrorBounds(t *testing.T) {
	rng := rand.New(rand.NewPCG(2026, 9999))
	const trials = 5000

	for i := range trials {
		u, v, w := randFrame(rng)
		eps := math.Pow(10, -28-rng.Float64()*8)
		if rng.IntN(2) == 0 {
			eps = -eps
		}

		// 1. ddSign at precision cliff: construct c = u + v + eps*w (unnormalized so eps is preserved).
		c := Point{u.Add(v.Vector).Add(w.Mul(eps))}
		if got := ddSign(u, v, c); got != Indeterminate {
			if want := exactSign(u, v, c, false); got != want {
				t.Fatalf("boundary ddSign disagreement at eps=%g: got=%v want=%v", eps, got, want)
			}
		}

		// 2. ddCompareDistances at precision cliff (both near 0° and near 90°).
		var a, b Point
		if i%2 == 0 {
			a = Point{u.Add(v.Mul(0.2))}
			b = Point{u.Sub(v.Mul(0.2)).Add(w.Mul(math.Sqrt(math.Abs(eps))))}
		} else {
			a = Point{v.Add(u.Mul(1e-16))}
			b = Point{w.Add(u.Mul(1e-16 + eps))}
		}
		if got := ddCompareDistances(u, a, b); got != 0 {
			want := exactCompareDistances(
				r3.PreciseVectorFromVector(u.Vector),
				r3.PreciseVectorFromVector(a.Vector),
				r3.PreciseVectorFromVector(b.Vector),
			)
			if got != want {
				t.Fatalf("boundary ddCompareDistances disagreement at eps=%g: got=%d want=%d", eps, got, want)
			}
		}

		// 3. ddCompareDistance at precision cliff.
		y := Point{v.Add(u.Mul(eps))}
		r2 := 2.0 // exact 90 degrees
		if i%2 == 0 {
			y = Point{u.Add(v.Mul(0.5)).Add(w.Mul(math.Sqrt(math.Abs(eps))))}
			r2 = 0.4 // small angle
		}
		if got := ddCompareDistance(u, y, r2); got != 0 {
			want := exactCompareDistance(
				r3.PreciseVectorFromVector(u.Vector),
				r3.PreciseVectorFromVector(y.Vector),
				big.NewFloat(r2).SetPrec(big.MaxPrec),
			)
			if got != want {
				t.Fatalf("boundary ddCompareDistance disagreement at eps=%g: got=%d want=%d", eps, got, want)
			}
		}

		// 4. ddSignDotProd at precision cliff.
		bd := Point{v.Add(u.Mul(eps))}
		if got := ddSignDotProd(u, bd); got != 0 {
			want := r3.PreciseVectorFromVector(u.Vector).Dot(r3.PreciseVectorFromVector(bd.Vector)).Sign()
			if got != want {
				t.Fatalf("boundary ddSignDotProd disagreement at eps=%g: got=%d want=%d", eps, got, want)
			}
		}

		// 5. ddIntersectionOrdering at precision cliff.
		m := Point{u.Mul(1.2)}
		n := Point{v.Mul(1.3)}
		ia := Point{v.Mul(0.7).Add(u.Mul(0.5))}
		ib := Point{v.Mul(0.7).Sub(u.Mul(0.5))}
		id := Point{ib.Add(v.Mul(eps))}
		if got := ddIntersectionOrdering(ia, ib, ia, id, m, n); got != 0 {
			want := exactIntersectionOrdering(
				r3.PreciseVectorFromVector(ia.Vector), r3.PreciseVectorFromVector(ib.Vector),
				r3.PreciseVectorFromVector(ia.Vector), r3.PreciseVectorFromVector(id.Vector),
				r3.PreciseVectorFromVector(m.Vector), r3.PreciseVectorFromVector(n.Vector),
			)
			if got != want {
				t.Fatalf("boundary ddIntersectionOrdering disagreement at eps=%g: got=%d want=%d", eps, got, want)
			}
		}
	}
}

// ---------------------------------- Benchmarks ---------------------------

func BenchmarkRobustSignAlmostCollinear(b *testing.B) {
	b.ReportAllocs()
	var sink Direction
	for b.Loop() {
		sink = RobustSign(ddBenchSignA, ddBenchSignB, ddBenchSignC)
	}
	_ = sink
}

func BenchmarkCompareDistancesNearTie(b *testing.B) {
	b.ReportAllocs()
	var sink int
	for b.Loop() {
		sink = CompareDistances(ddBenchDistX, ddBenchDistA, ddBenchDistB)
	}
	_ = sink
}

func BenchmarkCompareDistanceNearTie(b *testing.B) {
	b.ReportAllocs()
	var sink int
	for b.Loop() {
		sink = CompareDistance(ddBenchDist1X, ddBenchDist1Y, ddBenchDist1R)
	}
	_ = sink
}

func BenchmarkSignDotProdNearOrthogonal(b *testing.B) {
	b.ReportAllocs()
	var sink int
	for b.Loop() {
		sink = SignDotProd(ddBenchDotA, ddBenchDotB)
	}
	_ = sink
}

func BenchmarkCircleEdgeIntersectionOrderingNearTie(b *testing.B) {
	ia, ib, ic, id, im, in := ddBenchIntersectionFixtures()
	b.ReportAllocs()
	var sink int
	for b.Loop() {
		sink = CircleEdgeIntersectionOrdering(ia, ib, ic, id, im, in)
	}
	_ = sink
}
