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
	"math/rand"
	"testing"

	"github.com/golang/geo/s1"
)

func TestClosestPointQueryEmptyIndex(t *testing.T) {
	idx := NewPointIndex[int]()
	q := NewClosestPointQuery(idx, nil)
	target := NewMinDistanceToPointTarget(PointFromCoords(1, 0, 0))

	if res := q.FindClosestPoints(target); len(res) != 0 {
		t.Errorf("empty FindClosestPoints = %d results, want 0", len(res))
	}
	if res := q.FindClosestPoint(target); !res.IsEmpty() || res.Distance() != s1.InfChordAngle() {
		t.Errorf("empty FindClosestPoint = %+v, want empty/Inf", res)
	}
	if d := q.Distance(target); d != s1.InfChordAngle() {
		t.Errorf("empty Distance = %v, want Inf", d)
	}
	if q.IsDistanceLess(target, s1.StraightChordAngle) {
		t.Errorf("empty IsDistanceLess = true, want false")
	}
}

func TestClosestPointQueryVsBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(12345))
	randPt := func() Point {
		return PointFromCoords(rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64())
	}

	idx := NewPointIndex[int]()
	// Exceed closestPointMaxBruteForceSize so the indexed path is exercised.
	const numPts = 600
	for i := range numPts {
		idx.Add(randPt(), i)
	}

	checkEqual := func(t *testing.T, label string, opts *ClosestPointQueryOptions, target distanceTarget) {
		t.Helper()
		qOpt := NewClosestPointQuery(idx, opts)
		bfOpts := *opts
		bfOpts.UseBruteForce(true)
		qBF := NewClosestPointQuery(idx, &bfOpts)

		got := qOpt.FindClosestPoints(target)
		want := qBF.FindClosestPoints(target)
		if len(got) != len(want) {
			t.Fatalf("%s: got %d results, want %d", label, len(got), len(want))
		}
		if len(got) == 0 {
			return
		}
		kthDist := want[len(want)-1].Distance()
		for i := range got {
			if got[i].Distance() != want[i].Distance() {
				t.Fatalf("%s[%d]: distance = %v, want %v", label, i, got[i].Distance(), want[i].Distance())
			}
			// Results strictly closer than the k-th distance must match identically;
			// ties at the k-th distance may select any tied point depending on visit order.
			if got[i].Distance() < kthDist {
				if got[i].Point() != want[i].Point() || got[i].Data() != want[i].Data() {
					t.Fatalf("%s[%d]: got (%v, %v, %d), want (%v, %v, %d)",
						label, i, got[i].Distance(), got[i].Point(), got[i].Data(),
						want[i].Distance(), want[i].Point(), want[i].Data())
				}
			}
		}
	}

	// Point targets with varying MaxResults, MaxDistance, and Region filters.
	for i := range 20 {
		pt := randPt()
		target := NewMinDistanceToPointTarget(pt)
		checkEqual(t, "Point/MaxResults=1", NewClosestPointQueryOptions().MaxResults(1), target)
		checkEqual(t, "Point/MaxResults=5", NewClosestPointQueryOptions().MaxResults(5), target)
		checkEqual(t, "Point/MaxDist=30deg", NewClosestPointQueryOptions().MaxDistance(s1.ChordAngleFromAngle(30*s1.Degree)), target)
		checkEqual(t, "Point/MaxResults=10+MaxDist=45deg", NewClosestPointQueryOptions().MaxResults(10).MaxDistance(s1.ChordAngleFromAngle(45*s1.Degree)), target)

		if i < 5 {
			reg := CapFromCenterAngle(pt, 40*s1.Degree)
			checkEqual(t, "Point/Region", NewClosestPointQueryOptions().MaxResults(5).Region(reg), target)
		}

		// Verify predicate helpers against exact closest distance.
		q := NewClosestPointQuery(idx, nil)
		best := q.FindClosestPoint(target)
		if best.IsEmpty() {
			t.Fatal("expected non-empty closest point")
		}
		if q.IsDistanceLess(target, best.Distance()) {
			t.Errorf("IsDistanceLess(best) = true, want false")
		}
		if !q.IsDistanceLessOrEqual(target, best.Distance()) {
			t.Errorf("IsDistanceLessOrEqual(best) = false, want true")
		}
		if !q.IsConservativeDistanceLessOrEqual(target, best.Distance()) {
			t.Errorf("IsConservativeDistanceLessOrEqual(best) = false, want true")
		}
	}

	// Edge targets.
	for range 10 {
		target := NewMinDistanceToEdgeTarget(Edge{randPt(), randPt()})
		checkEqual(t, "Edge/MaxResults=5", NewClosestPointQueryOptions().MaxResults(5), target)
		checkEqual(t, "Edge/ConservativeMaxDist", NewClosestPointQueryOptions().ConservativeMaxDistance(s1.ChordAngleFromAngle(15*s1.Degree)), target)
	}

	// Cell targets.
	for range 10 {
		cell := CellFromCellID(cellIDFromPoint(randPt()).Parent(4))
		target := NewMinDistanceToCellTarget(cell)
		checkEqual(t, "Cell/MaxResults=5", NewClosestPointQueryOptions().MaxResults(5), target)
	}

	// ShapeIndex target.
	si := NewShapeIndex()
	si.Add(RegularLoop(PointFromCoords(1, 0, 0), 10*s1.Degree, 16))
	si.Build()
	checkEqual(t, "ShapeIndex/MaxResults=5", NewClosestPointQueryOptions().MaxResults(5), NewMinDistanceToShapeIndexTarget(si))
}

func TestClosestPointQueryReInitAndMaxError(t *testing.T) {
	// Populate enough points to exercise the indexed path (> closestPointMaxBruteForceSize)
	// so ReInit's cached covering invalidation is genuinely tested.
	idx := NewPointIndex[int]()
	rng := rand.New(rand.NewSource(99))
	for i := range 250 {
		// Place all initial points on face 0 near (0, 0).
		pt := PointFromLatLng(LatLngFromDegrees(rng.Float64()*5-2.5, rng.Float64()*5-2.5))
		idx.Add(pt, i)
	}

	// Query a point on the opposite side of the sphere (face 3) before adding it.
	farPt := PointFromLatLng(LatLngFromDegrees(0, 180))
	q := NewClosestPointQuery(idx, NewClosestPointQueryOptions().MaxResults(1))
	target := NewMinDistanceToPointTarget(farPt)
	if got := q.FindClosestPoint(target); got.Distance() == 0 {
		t.Fatalf("before Add: unexpectedly found exact match")
	}

	idx.Add(farPt, 999)
	q.ReInit()
	if got := q.FindClosestPoint(target); got.Data() != 999 || got.Distance() != 0 {
		t.Fatalf("after Add+ReInit: got (%d, %v), want (999, 0)", got.Data(), got.Distance())
	}

	// Verify MaxDistance(0) returns nothing while InclusiveMaxDistance(0) finds the exact match.
	qZero := NewClosestPointQuery(idx, NewClosestPointQueryOptions().MaxDistance(0))
	if got := qZero.FindClosestPoints(target); len(got) != 0 {
		t.Errorf("MaxDistance(0) returned %d results, want 0", len(got))
	}
	qIncZero := NewClosestPointQuery(idx, NewClosestPointQueryOptions().InclusiveMaxDistance(0))
	if got := qIncZero.FindClosestPoints(target); len(got) != 1 || got[0].Data() != 999 {
		t.Errorf("InclusiveMaxDistance(0) = %v, want single match 999", got)
	}

	// Empty ShapeIndexTarget must return empty results immediately.
	emptySI := NewShapeIndex()
	if got := q.FindClosestPoints(NewMinDistanceToShapeIndexTarget(emptySI)); len(got) != 0 {
		t.Errorf("empty ShapeIndexTarget returned %d results, want 0", len(got))
	}

	// Verify MaxError with both PointTarget and ShapeIndexTarget (which sets
	// useConservativeCellDistance = true) and MaxResults > 1.
	idx2 := NewPointIndex[int]()
	for i := range 300 {
		idx2.Add(PointFromCoords(rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64()), i)
	}
	maxErr := s1.ChordAngleFromAngle(5 * s1.Degree)
	si := NewShapeIndex()
	si.Add(RegularLoop(PointFromCoords(0, 0, 1), 3*s1.Degree, 12))
	si.Build()
	for _, tc := range []struct {
		name   string
		target distanceTarget
	}{
		{"PointTarget", NewMinDistanceToPointTarget(PointFromCoords(0, 0, 1))},
		{"ShapeIndexTarget", NewMinDistanceToShapeIndexTarget(si)},
	} {
		qExact := NewClosestPointQuery(idx2, NewClosestPointQueryOptions().MaxResults(5))
		qApprox := NewClosestPointQuery(idx2, NewClosestPointQueryOptions().MaxResults(5).MaxError(maxErr))
		exact := qExact.FindClosestPoints(tc.target)
		approx := qApprox.FindClosestPoints(tc.target)
		if len(approx) != len(exact) {
			t.Fatalf("%s: approx len = %d, want %d", tc.name, len(approx), len(exact))
		}
		for i := range exact {
			bound := exact[i].Distance().Add(maxErr)
			if approx[i].Distance() > bound {
				t.Errorf("%s[%d]: approx dist %v exceeds exact %v + maxErr %v (%v)",
					tc.name, i, approx[i].Distance(), exact[i].Distance(), maxErr, bound)
			}
		}
	}
}
