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
	"math/rand"
	"testing"

	"github.com/golang/geo/s1"
)

func TestClosestCellQueryEmptyAndBasic(t *testing.T) {
	idx := &CellIndex{}
	idx.Build()

	target := NewMinDistanceToPointTarget(PointFromLatLng(LatLngFromDegrees(0, 0)))
	q := NewClosestCellQuery(idx, nil)
	if res := q.FindClosestCell(target); !res.IsEmpty() || !res.Distance().IsInfinity() || res.Label() != -1 {
		t.Errorf("empty index FindClosestCell = %+v, want empty/Inf/label=-1", res)
	}
	if got := q.FindClosestCells(target); len(got) != 0 {
		t.Errorf("empty index FindClosestCells len = %d, want 0", len(got))
	}
	if q.IsDistanceLess(target, s1.StraightChordAngle) {
		t.Errorf("empty index IsDistanceLess = true, want false")
	}

	// Add cells including duplicate CellID with distinct labels.
	c0 := cellIDFromPoint(PointFromLatLng(LatLngFromDegrees(0, 0))).Parent(12)
	c1 := cellIDFromPoint(PointFromLatLng(LatLngFromDegrees(0, 5))).Parent(12)
	c2 := cellIDFromPoint(PointFromLatLng(LatLngFromDegrees(0, 10))).Parent(12)
	idx.Add(c0, 100)
	idx.Add(c0, 200)
	idx.Add(c1, 300)
	idx.Add(c2, 400)
	idx.Build()
	q.ReInit()

	got := q.FindClosestCells(target)
	if len(got) != 4 {
		t.Fatalf("FindClosestCells len = %d, want 4", len(got))
	}
	if got[0].CellID() != c0 || got[0].Label() != 100 || got[0].Distance() != 0 {
		t.Errorf("got[0] = %+v, want (c0, 100, 0)", got[0])
	}
	if got[1].CellID() != c0 || got[1].Label() != 200 || got[1].Distance() != 0 {
		t.Errorf("got[1] = %+v, want (c0, 200, 0)", got[1])
	}

	// Predicate checks must not mutate options.
	q.Options().MaxResults(2)
	if !q.IsDistanceLess(target, s1.ChordAngleFromAngle(1*s1.Degree)) {
		t.Errorf("IsDistanceLess(1deg) = false, want true")
	}
	if !q.IsDistanceLessOrEqual(target, 0) {
		t.Errorf("IsDistanceLessOrEqual(0) = false, want true")
	}
	if !q.IsConservativeDistanceLessOrEqual(target, 0) {
		t.Errorf("IsConservativeDistanceLessOrEqual(0) = false, want true")
	}
	if got2 := q.FindClosestCells(target); len(got2) != 2 {
		t.Errorf("after predicates FindClosestCells len = %d, want 2 (options preserved)", len(got2))
	}

	// Non-positive MaxResults returns empty safely.
	for _, k := range []int{0, -1} {
		qk := NewClosestCellQuery(idx, NewClosestCellQueryOptions().MaxResults(k))
		if res := qk.FindClosestCells(target); len(res) != 0 {
			t.Errorf("MaxResults(%d) len = %d, want 0", k, len(res))
		}
	}
}

func TestClosestCellQueryMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(12345))

	// Test both single-face and multi-face indexes of varying sizes (>200 cells so
	// optimized PQ search is definitely exercised).
	indexes := []struct {
		name  string
		build func() *CellIndex
	}{
		{
			name: "multi_face_random",
			build: func() *CellIndex {
				idx := &CellIndex{}
				for i := range 400 {
					level := rng.Intn(MaxLevel + 1)
					id := randomCellIDForLevel(level, rng)
					idx.Add(id, int32(i))
					if i%10 == 0 {
						// Duplicate CellID with a second label.
						idx.Add(id, int32(i+1000))
					}
				}
				idx.Build()
				return idx
			},
		},
		{
			name: "single_face_cluster",
			build: func() *CellIndex {
				idx := &CellIndex{}
				center := PointFromLatLng(LatLngFromDegrees(20, 20))
				cap := CapFromCenterAngle(center, 8*s1.Degree)
				for i := range 300 {
					pt := samplePointFromCap(cap, rng)
					level := 6 + rng.Intn(14)
					idx.Add(cellIDFromPoint(pt).Parent(level), int32(i))
				}
				idx.Build()
				return idx
			},
		},
	}

	verify := func(t *testing.T, label string, got, want []ClosestCellQueryResult) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s: len=%d, want %d", label, len(got), len(want))
		}
		if len(got) == 0 {
			return
		}
		boundaryDist := want[len(want)-1].Distance()
		seen := make(map[LabelledCell]struct{}, len(got))
		for i := range got {
			if i > 0 && !got[i-1].Less(got[i]) {
				t.Fatalf("%s: unsorted at %d: %+v vs %+v", label, i, got[i-1], got[i])
			}
			key := LabelledCell{CellID: got[i].CellID(), Label: got[i].Label()}
			if _, dup := seen[key]; dup {
				t.Fatalf("%s: duplicate result %+v", label, key)
			}
			seen[key] = struct{}{}
			if got[i].Distance() != want[i].Distance() {
				t.Fatalf("%s[%d]: dist=%v, want %v", label, i, got[i].Distance(), want[i].Distance())
			}
			if got[i].Distance() != boundaryDist && got[i] != want[i] {
				t.Fatalf("%s[%d] = %+v, want %+v", label, i, got[i], want[i])
			}
		}
	}

	for _, tc := range indexes {
		t.Run(tc.name, func(t *testing.T) {
			idx := tc.build()
			region := RectFromCenterSize(LatLngFromDegrees(20, 20), LatLngFromDegrees(30, 30))

			// Build a small ShapeIndex target too.
			shapeIdx := NewShapeIndex()
			shapeIdx.Add(RegularLoop(PointFromLatLng(LatLngFromDegrees(22, 18)), 3*s1.Degree, 16))
			shapeIdx.Build()

			// Build a CellUnion target.
			cu := (&RegionCoverer{MaxCells: 6, MaxLevel: 10}).Covering(
				CapFromCenterAngle(PointFromLatLng(LatLngFromDegrees(18, 22)), 4*s1.Degree))

			targets := []struct {
				name   string
				target distanceTarget
			}{
				{"point_cluster", NewMinDistanceToPointTarget(PointFromLatLng(LatLngFromDegrees(20, 20)))},
				{"point_far", NewMinDistanceToPointTarget(PointFromLatLng(LatLngFromDegrees(-40, -100)))},
				{"edge", NewMinDistanceToEdgeTarget(Edge{
					PointFromLatLng(LatLngFromDegrees(19, 19)),
					PointFromLatLng(LatLngFromDegrees(21, 21)),
				})},
				{"cell", NewMinDistanceToCellTarget(CellFromCellID(cellIDFromPoint(PointFromLatLng(LatLngFromDegrees(20, 20))).Parent(8)))},
				{"cell_union", NewMinDistanceToCellUnionTarget(cu)},
				{"shape_index", NewMinDistanceToShapeIndexTarget(shapeIdx)},
			}

			kValues := []int{1, 3, 15, maxQueryResults}
			limits := []s1.ChordAngle{s1.InfChordAngle(), s1.ChordAngleFromAngle(10 * s1.Degree)}
			regions := []Region{nil, region}

			for _, tg := range targets {
				for _, k := range kValues {
					for _, lim := range limits {
						for _, reg := range regions {
							optQ := NewClosestCellQuery(idx, NewClosestCellQueryOptions().
								MaxResults(k).DistanceLimit(lim).Region(reg))
							bfQ := NewClosestCellQuery(idx, NewClosestCellQueryOptions().
								MaxResults(k).DistanceLimit(lim).Region(reg).UseBruteForce(true))

							got := optQ.FindClosestCells(tg.target)
							want := bfQ.FindClosestCells(tg.target)
							verify(t, fmt.Sprintf("%s/k=%d/lim=%v/reg=%v", tg.name, k, lim, reg != nil), got, want)
						}
					}
				}
			}

			// Verify ReInit after Clear + Rebuild works cleanly in optimized mode (>30 cells).
			reinitQ := NewClosestCellQuery(idx, NewClosestCellQueryOptions().MaxResults(5))
			_ = reinitQ.FindClosestCells(NewMinDistanceToPointTarget(PointFromLatLng(LatLngFromDegrees(20, 20))))

			idx.Clear()
			newCenter := PointFromLatLng(LatLngFromDegrees(-10, -10))
			newID := cellIDFromPoint(newCenter).Parent(10)
			idx.Add(newID, 999)
			for i := range 200 {
				pt := samplePointFromCap(CapFromCenterAngle(newCenter, 5*s1.Degree), rng)
				idx.Add(cellIDFromPoint(pt).Parent(14), int32(i+1))
			}
			idx.Build()
			reinitQ.ReInit()

			res := reinitQ.FindClosestCell(NewMinDistanceToPointTarget(newCenter))
			if res.IsEmpty() || res.CellID() != newID || res.Label() != 999 || res.Distance() != 0 {
				t.Errorf("after ReInit FindClosestCell = %+v, want (%v, 999, 0)", res, newID)
			}
		})
	}
}

func TestClosestCellQueryCoarseOverlapLimitsMaxErrorAndCellUnionTarget(t *testing.T) {
	// 1. Coarse cell spanning multiple LCA children plus finer subcells
	// (tests initCovering normalization before CellUnionFromIntersection).
	idx := &CellIndex{}
	coarse := CellIDFromFace(0).ChildBeginAtLevel(1) // 0/0
	idx.Add(coarse, 1)
	child0 := coarse.ChildBeginAtLevel(2) // 0/00
	child1 := child0.Next()               // 0/01
	child2 := child1.Next().ChildBeginAtLevel(3)
	idx.Add(child0, 2)
	idx.Add(child1, 3)
	idx.Add(child2, 4)
	for c := child0.ChildBeginAtLevel(6); c < child0.ChildEndAtLevel(6); c = c.Next() {
		idx.Add(c, 10)
	}
	idx.Build()

	targetPt := NewMinDistanceToPointTarget(child1.Point())
	optQ := NewClosestCellQuery(idx, NewClosestCellQueryOptions().
		MaxResults(10).DistanceLimit(s1.ChordAngleFromAngle(30*s1.Degree)))
	bfQ := NewClosestCellQuery(idx, NewClosestCellQueryOptions().
		MaxResults(10).DistanceLimit(s1.ChordAngleFromAngle(30*s1.Degree)).UseBruteForce(true))
	got := optQ.FindClosestCells(targetPt)
	want := bfQ.FindClosestCells(targetPt)
	if len(got) != len(want) {
		t.Fatalf("coarse overlap len=%d, want %d", len(got), len(want))
	}

	// 2. InclusiveDistanceLimit & ConservativeDistanceLimit at exact distance
	// and at StraightChordAngle (antipodal).
	antipode := Point{coarse.Point().Mul(-1)}
	antiTarget := NewMinDistanceToPointTarget(antipode)
	if !optQ.IsConservativeDistanceLessOrEqual(antiTarget, s1.StraightChordAngle) {
		t.Errorf("IsConservativeDistanceLessOrEqual(antipode, StraightChordAngle) = false, want true")
	}
	exactDist := optQ.Distance(NewMinDistanceToPointTarget(PointFromLatLng(LatLngFromDegrees(-60, 0))))
	if !optQ.IsDistanceLessOrEqual(NewMinDistanceToPointTarget(PointFromLatLng(LatLngFromDegrees(-60, 0))), exactDist) {
		t.Errorf("IsDistanceLessOrEqual at exact distance = false, want true")
	}
	incQ := NewClosestCellQuery(idx, NewClosestCellQueryOptions().InclusiveDistanceLimit(exactDist))
	if res := incQ.FindClosestCells(NewMinDistanceToPointTarget(PointFromLatLng(LatLngFromDegrees(-60, 0)))); len(res) == 0 {
		t.Errorf("InclusiveDistanceLimit at exact distance returned 0 results")
	}
	consQ := NewClosestCellQuery(idx, NewClosestCellQueryOptions().ConservativeDistanceLimit(s1.StraightChordAngle))
	if res := consQ.FindClosestCell(antiTarget); res.IsEmpty() {
		t.Errorf("ConservativeDistanceLimit(StraightChordAngle) returned empty")
	}

	// 3. Empty targets (CellUnion{} and empty ShapeIndex) in optimized mode.
	if got := optQ.FindClosestCells(NewMinDistanceToCellUnionTarget(CellUnion{})); len(got) != 0 {
		t.Errorf("empty CellUnionTarget returned %d results, want 0", len(got))
	}
	if got := optQ.FindClosestCells(NewMinDistanceToShapeIndexTarget(NewShapeIndex())); len(got) != 0 {
		t.Errorf("empty ShapeIndexTarget returned %d results, want 0", len(got))
	}

	// 4. MaxError > 0 with CellUnionTarget and ShapeIndexTarget (conservative cell dist).
	cu := CellUnion{child1}
	maxErr := s1.ChordAngleFromAngle(1 * s1.Degree)
	errQ := NewClosestCellQuery(idx, NewClosestCellQueryOptions().MaxResults(3).MaxError(maxErr))
	errRes := errQ.FindClosestCells(NewMinDistanceToCellUnionTarget(cu))
	if len(errRes) != 3 {
		t.Errorf("MaxError CellUnionTarget len = %d, want 3", len(errRes))
	}

	// 5. ClosestEdgeQuery with MinDistanceToCellUnionTarget exercises
	// updateDistanceToPoint, updateDistanceToEdge, and visitContainingShapes.
	shapeIdx := NewShapeIndex()
	poly := PolygonFromLoops([]*Loop{RegularLoop(child1.Point(), 5*s1.Degree, 16)})
	pts := PointVector{PointFromLatLng(LatLngFromDegrees(-20, -20))}
	shapeIdx.Add(poly)
	shapeIdx.Add(&pts)
	shapeIdx.Build()

	cuTarget := NewMinDistanceToCellUnionTarget(cu)
	eq := NewClosestEdgeQuery(shapeIdx, NewClosestEdgeQueryOptions().MaxResults(1).IncludeInteriors(true))
	if d := eq.Distance(cuTarget); d != 0 {
		t.Errorf("ClosestEdgeQuery(MinDistanceToCellUnionTarget) inside polygon = %v, want 0", d)
	}
	farCU := CellUnion{cellIDFromPoint(PointFromLatLng(LatLngFromDegrees(-20, -20))).Parent(12)}
	eqNoInt := NewClosestEdgeQuery(shapeIdx, NewClosestEdgeQueryOptions().MaxResults(1).IncludeInteriors(false))
	if d := eqNoInt.Distance(NewMinDistanceToCellUnionTarget(farCU)); d != 0 {
		t.Errorf("ClosestEdgeQuery(MinDistanceToCellUnionTarget) on PointVector = %v, want 0", d)
	}
}
