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

func FuzzPredicates(f *testing.F) {
	f.Add(1.0, 0.0, 0.0, 0.0, 1.0, 0.0, 0.0, 0.0, 1.0)
	f.Add(1.0, 0.0, 0.0, 1.0, 1e-12, 0.0, 1.0, 2e-12, 0.0)
	f.Add(1.0, 0.0, 0.0, -1.0, 0.0, 0.0, 0.0, 1.0, 0.0)

	f.Fuzz(func(t *testing.T, x1, y1, z1, x2, y2, z2, x3, y3, z3 float64) {
		a, ok1 := fuzzPoint(x1, y1, z1)
		b, ok2 := fuzzPoint(x2, y2, z2)
		c, ok3 := fuzzPoint(x3, y3, z3)
		if !ok1 || !ok2 || !ok3 {
			return
		}

		// RobustSign antisymmetry and cyclic invariance.
		sABC := RobustSign(a, b, c)
		if got, want := RobustSign(b, a, c), -sABC; got != want {
			t.Fatalf("RobustSign(%v, %v, %v) = %v, want %v (negation of RobustSign(a,b,c))", b, a, c, got, want)
		}
		if got, want := RobustSign(b, c, a), sABC; got != want {
			t.Fatalf("RobustSign(%v, %v, %v) = %v, want %v (cyclic shift of RobustSign(a,b,c))", b, c, a, got, want)
		}
		if a == b || b == c || c == a {
			if sABC != Indeterminate {
				t.Fatalf("RobustSign(%v, %v, %v) = %v, want %v", a, b, c, sABC, Indeterminate)
			}
		} else if sABC == Indeterminate {
			t.Fatalf("RobustSign(%v, %v, %v) = %v, want non-Indeterminate for distinct points", a, b, c, sABC)
		}

		// CompareDistances antisymmetry and reflexivity.
		dAB := CompareDistances(a, b, c)
		if got, want := CompareDistances(a, c, b), -dAB; got != want {
			t.Fatalf("CompareDistances(%v, %v, %v) = %d, want %d (negation of CompareDistances(a,b,c))", a, c, b, got, want)
		}
		if got := CompareDistances(a, b, b); got != 0 {
			t.Fatalf("CompareDistances(%v, %v, %v) = %d, want 0", a, b, b, got)
		}
	})
}

func FuzzEdgeCrossings(f *testing.F) {
	f.Add(0.0, -1.0, 0.0, 1.0, -1.0, 0.0, 1.0, 0.0)
	f.Add(0.0, 0.0, 10.0, 10.0, 0.0, 10.0, 10.0, 0.0)
	f.Add(0.0, 0.0, 0.0, 1.0, 0.0, 2.0, 0.0, 3.0)

	f.Fuzz(func(t *testing.T, lat1, lng1, lat2, lng2, lat3, lng3, lat4, lng4 float64) {
		ll1, ok1 := fuzzLatLng(lat1, lng1)
		ll2, ok2 := fuzzLatLng(lat2, lng2)
		ll3, ok3 := fuzzLatLng(lat3, lng3)
		ll4, ok4 := fuzzLatLng(lat4, lng4)
		if !ok1 || !ok2 || !ok3 || !ok4 {
			return
		}
		a, b := PointFromLatLng(ll1), PointFromLatLng(ll2)
		c, d := PointFromLatLng(ll3), PointFromLatLng(ll4)
		// Edges with exact antipodal endpoints do not define a unique geodesic.
		if a == (Point{b.Mul(-1)}) || c == (Point{d.Mul(-1)}) {
			return
		}

		cs := CrossingSign(a, b, c, d)
		if got := CrossingSign(b, a, c, d); got != cs {
			t.Fatalf("CrossingSign(%v, %v, %v, %v) = %v, want %v", b, a, c, d, got, cs)
		}
		if got := CrossingSign(c, d, a, b); got != cs {
			t.Fatalf("CrossingSign(%v, %v, %v, %v) = %v, want %v", c, d, a, b, got, cs)
		}
		switch cs {
		case Cross:
			if got := EdgeOrVertexCrossing(a, b, c, d); !got {
				t.Fatalf("EdgeOrVertexCrossing(%v, %v, %v, %v) = %v, want true (CrossingSign == Cross)", a, b, c, d, got)
			}
			if pt := Intersection(a, b, c, d); !pt.IsUnit() {
				t.Fatalf("Intersection(%v, %v, %v, %v) = %v, want unit point", a, b, c, d, pt)
			}
		case DoNotCross:
			if got := EdgeOrVertexCrossing(a, b, c, d); got {
				t.Fatalf("EdgeOrVertexCrossing(%v, %v, %v, %v) = %v, want false (CrossingSign == DoNotCross)", a, b, c, d, got)
			}
		case MaybeCross:
			// Shared vertex or collinear endpoint; EdgeOrVertexCrossing decides.
		}
	})
}

func FuzzEdgeDistances(f *testing.F) {
	f.Add(0.5, 0.5, 0.0, 0.0, 0.0, 10.0)
	f.Add(5.0, 5.0, -10.0, -10.0, 10.0, 10.0)
	f.Add(0.0, 0.0, 0.0, 0.0, 0.0, 0.0)

	f.Fuzz(func(t *testing.T, xLat, xLng, aLat, aLng, bLat, bLng float64) {
		llX, ok1 := fuzzLatLng(xLat, xLng)
		llA, ok2 := fuzzLatLng(aLat, aLng)
		llB, ok3 := fuzzLatLng(bLat, bLng)
		if !ok1 || !ok2 || !ok3 {
			return
		}
		x, a, b := PointFromLatLng(llX), PointFromLatLng(llA), PointFromLatLng(llB)

		dist := DistanceFromSegment(x, a, b)
		if math.IsNaN(float64(dist)) || dist < 0 {
			t.Fatalf("DistanceFromSegment(%v, %v, %v) = %v, want >= 0", x, a, b, dist)
		}
		// Allow 1e-7 rad slack because s1.ChordAngle rounding reaches ~2.1e-8 rad near pi.
		if endMin := min(x.Distance(a), x.Distance(b)); dist > endMin+1e-7 {
			t.Fatalf("DistanceFromSegment(%v, %v, %v) = %v, want <= %v", x, a, b, dist, endMin)
		}

		// Avoid degenerate/antipodal edges and the poles of AB where projection
		// onto the great circle is ill-conditioned.
		edgeLen := a.Distance(b)
		wellConditioned := a != b && edgeLen > s1.Angle(1e-6) && edgeLen < s1.Angle(math.Pi-1e-3)
		if wellConditioned && math.Abs(float64(dist)-math.Pi/2) > 1e-3 {
			proj := Project(x, a, b)
			if !proj.IsUnit() {
				t.Fatalf("Project(%v, %v, %v) = %v, want unit point", x, a, b, proj)
			}
			tol := 1e-9
			if dist > math.Pi-1e-5 {
				tol = 1e-7 // s1.ChordAngle loses precision near pi.
			}
			if got := x.Distance(proj); math.Abs(float64(got-dist)) > tol {
				t.Fatalf("x.Distance(Project(%v, %v, %v)) = %v, want %v (tol %g)", x, a, b, got, dist, tol)
			}
		}

		if got := Interpolate(0, a, b); got != a {
			t.Fatalf("Interpolate(0, %v, %v) = %v, want %v", a, b, got, a)
		}
		if got := Interpolate(1, a, b); got != b {
			t.Fatalf("Interpolate(1, %v, %v) = %v, want %v", a, b, got, b)
		}
	})
}

func FuzzEdgeTessellator(f *testing.F) {
	f.Add(0.0, 0.0, 10.0, 20.0, 0.01, false)
	f.Add(-30.0, 170.0, 30.0, -170.0, 0.05, true)
	f.Add(45.0, -120.0, 46.0, -119.0, 0.001, false)

	f.Fuzz(func(t *testing.T, lat1, lng1, lat2, lng2, tol float64, useMercator bool) {
		if !isFinite(tol) || tol < 1e-4 || tol > 1.0 {
			return
		}
		ll1, ok1 := fuzzLatLng(lat1, lng1)
		ll2, ok2 := fuzzLatLng(lat2, lng2)
		if !ok1 || !ok2 {
			return
		}
		// Keep away from poles for Mercator (and avoid near-180-deg longitude spans
		// whose geodesic midpoint passes over a pole where Mercator Y -> +/-Inf).
		if math.Abs(ll1.Lat.Degrees()) > 80 || math.Abs(ll2.Lat.Degrees()) > 80 {
			return
		}
		if math.Abs(math.Remainder(ll1.Lng.Degrees()-ll2.Lng.Degrees(), 360)) > 170 {
			return
		}
		a, b := PointFromLatLng(ll1), PointFromLatLng(ll2)
		if a.Distance(b) > s1.Angle(math.Pi-0.1) {
			return
		}

		var proj Projection
		if useMercator {
			proj = NewMercatorProjection(180)
		} else {
			proj = NewPlateCarreeProjection(180)
		}
		tess := NewEdgeTessellator(proj, s1.Angle(tol))

		pts2 := tess.AppendProjected(a, b, nil)
		if len(pts2) < 2 {
			t.Fatalf("AppendProjected(%v, %v) len = %d, want >= 2", a, b, len(pts2))
		}
		for i, p := range pts2 {
			if !isFinite(p.X, p.Y) {
				t.Fatalf("AppendProjected(%v, %v)[%d] = %v, want finite coordinates", a, b, i, p)
			}
		}
		pa := proj.Project(a)
		wantEnd := proj.WrapDestination(pa, proj.Project(b))
		if math.Abs(pts2[0].X-pa.X) > 1e-9 || math.Abs(pts2[0].Y-pa.Y) > 1e-9 {
			t.Fatalf("AppendProjected(%v, %v)[0] = %v, want %v", a, b, pts2[0], pa)
		}
		end2 := pts2[len(pts2)-1]
		if math.Abs(end2.X-wantEnd.X) > 1e-9 || math.Abs(end2.Y-wantEnd.Y) > 1e-9 {
			t.Fatalf("AppendProjected(%v, %v)[%d] = %v, want %v", a, b, len(pts2)-1, end2, wantEnd)
		}

		pts3 := tess.AppendUnprojected(pa, wantEnd, nil)
		if len(pts3) < 2 {
			t.Fatalf("AppendUnprojected(%v, %v) len = %d, want >= 2", pa, wantEnd, len(pts3))
		}
		for i, p := range pts3 {
			if !p.IsUnit() {
				t.Fatalf("AppendUnprojected(%v, %v)[%d] = %v, want unit point", pa, wantEnd, i, p)
			}
		}
		if d := pts3[0].Distance(a); d > 1e-9 {
			t.Fatalf("AppendUnprojected(%v, %v)[0] = %v (dist %v), want %v", pa, wantEnd, pts3[0], d, a)
		}
		if d := pts3[len(pts3)-1].Distance(b); d > 1e-9 {
			t.Fatalf("AppendUnprojected(%v, %v)[%d] = %v (dist %v), want %v", pa, wantEnd, len(pts3)-1, pts3[len(pts3)-1], d, b)
		}
	})
}

func FuzzRegionCoverer(f *testing.F) {
	f.Add(10.0, 20.0, 0.1, uint8(0), uint8(12), uint8(1), uint8(8))
	f.Add(-45.0, 179.0, 0.5, uint8(2), uint8(10), uint8(2), uint8(16))
	f.Add(89.0, 0.0, 0.01, uint8(0), uint8(16), uint8(3), uint8(4))

	f.Fuzz(func(t *testing.T, lat, lng, rad float64, minL, maxL, mod, maxCells uint8) {
		if !isFinite(rad) || rad < 0 || rad > math.Pi {
			return
		}
		ll, ok := fuzzLatLng(lat, lng)
		if !ok {
			return
		}
		minLevel := int(minL % 15)
		maxLevel := minLevel + int(maxL%(16-uint8(minLevel)))
		levelMod := 1 + int(mod%3)
		rc := &RegionCoverer{
			MinLevel: minLevel,
			MaxLevel: maxLevel,
			LevelMod: levelMod,
			MaxCells: 1 + int(maxCells%32),
		}
		center := PointFromLatLng(ll)
		c := CapFromCenterAngle(center, s1.Angle(rad))
		// Guard against MinLevel + LevelMod forcing huge Denormalize expansions
		// (up to 6 * 4^(minLevel+levelMod-1) cells on a full cap).
		if c.Area()/(4*math.Pi)*6*math.Exp2(2*float64(minLevel+levelMod-1)) > 1024 {
			return
		}

		cov := rc.Covering(c)
		if got := rc.IsCanonical(cov); !got {
			t.Fatalf("IsCanonical(Covering(%v)) for %+v = %v, want true", c, rc, got)
		}
		if got := cov.ContainsPoint(center); !got {
			t.Fatalf("Covering(%v).ContainsPoint(%v) = %v, want true", c, center, got)
		}

		intCov := rc.InteriorCovering(c)
		if got := rc.IsCanonical(intCov); !got {
			t.Fatalf("IsCanonical(InteriorCovering(%v)) for %+v = %v, want true", c, rc, got)
		}
		for _, id := range intCov {
			if got := c.ContainsCell(CellFromCellID(id)); !got {
				t.Fatalf("Cap(%v).ContainsCell(%v) from InteriorCovering = %v, want true", c, id, got)
			}
		}
	})
}

func FuzzClosestEdgeQuery(f *testing.F) {
	f.Add(uint8(1), 0.0, 0.0, 0.0, 10.0, 10.0, 10.0, 10.0, 0.0, 5.0, 5.0)
	f.Add(uint8(2), -20.0, 170.0, -20.0, -170.0, 20.0, -170.0, 20.0, 170.0, 0.0, 180.0)

	f.Fuzz(func(t *testing.T, maxResRaw uint8, lat1, lng1, lat2, lng2, lat3, lng3, lat4, lng4, qLat, qLng float64) {
		ll1, ok1 := fuzzLatLng(lat1, lng1)
		ll2, ok2 := fuzzLatLng(lat2, lng2)
		ll3, ok3 := fuzzLatLng(lat3, lng3)
		ll4, ok4 := fuzzLatLng(lat4, lng4)
		llQ, okQ := fuzzLatLng(qLat, qLng)
		if !ok1 || !ok2 || !ok3 || !ok4 || !okQ {
			return
		}
		p1, p2, p3, p4, q := PointFromLatLng(ll1), PointFromLatLng(ll2), PointFromLatLng(ll3), PointFromLatLng(ll4), PointFromLatLng(llQ)
		if p1 == p2 || p2 == p3 || p3 == p4 {
			return
		}
		// Include a 32-edge RegularLoop so the index exceeds the brute-force
		// threshold (30 edges) and opt.FindEdges exercises findEdgesOptimized.
		base := RegularLoop(p1, s1.Angle(0.2), 32)
		pl := Polyline{p1, p2, p3, p4}
		idx := NewShapeIndex()
		idx.Add(base)
		idx.Add(&pl)

		maxResults := 1 + int(maxResRaw%3)
		target := NewMinDistanceToPointTarget(q)
		opt := NewClosestEdgeQuery(idx, NewClosestEdgeQueryOptions().MaxResults(maxResults))
		bf := NewClosestEdgeQuery(idx, NewClosestEdgeQueryOptions().MaxResults(maxResults).UseBruteForce(true))

		got := opt.FindEdges(target)
		want := bf.FindEdges(target)
		if len(got) != len(want) {
			t.Fatalf("ClosestEdgeQuery.FindEdges(q=%v, maxResults=%d) len = %d, want %d", q, maxResults, len(got), len(want))
		}
		for i := range got {
			if got[i].Distance() != want[i].Distance() {
				t.Fatalf("ClosestEdgeQuery.FindEdges(q=%v, maxResults=%d)[%d].Distance() = %v, want %v", q, maxResults, i, got[i].Distance(), want[i].Distance())
			}
		}
	})
}
