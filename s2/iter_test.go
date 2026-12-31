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
	"slices"
	"sync"
	"testing"

	"github.com/golang/geo/s1"
)

func makeMultiCellShapeIndex() *ShapeIndex {
	idx := makeShapeIndex("1:1|7:2#1:1,2:2,3:3|2:2,1:7#10:10,10:0,0:0;20:20,20:10,10:10")
	idx.Add(RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 0)), 20*s1.Degree, 32))
	idx.Add(RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 90)), 20*s1.Degree, 32))
	idx.Add(RegularLoop(PointFromLatLng(LatLngFromDegrees(60, -120)), 15*s1.Degree, 24))
	return idx
}

func TestShapeIndexCellsIter(t *testing.T) {
	// Nil and empty indexes yield nothing.
	var nilIdx *ShapeIndex
	for range nilIdx.Cells() {
		t.Fatal("nil ShapeIndex.Cells() yielded an element")
	}
	for range NewShapeIndex().Cells() {
		t.Fatal("empty NewShapeIndex().Cells() yielded an element")
	}
	for range (&ShapeIndex{}).Cells() {
		t.Fatal("zero-value ShapeIndex.Cells() yielded an element")
	}

	// Unbuilt index with multiple shapes across multiple cells is built automatically and matches ShapeIndexIterator.
	idx := makeMultiCellShapeIndex()
	if idx.IsFresh() {
		t.Fatalf("expected unbuilt ShapeIndex before Cells()")
	}

	type cellPair struct {
		id   CellID
		cell *ShapeIndexCell
	}
	var got []cellPair
	for id, cell := range idx.Cells() {
		got = append(got, cellPair{id: id, cell: cell})
	}
	if !idx.IsFresh() {
		t.Errorf("expected ShapeIndex to be built after Cells()")
	}

	var want []cellPair
	for it := NewShapeIndexIterator(idx, IteratorBegin); !it.Done(); it.Next() {
		want = append(want, cellPair{id: it.CellID(), cell: it.IndexCell()})
	}
	if len(got) < 5 {
		t.Fatalf("expected multi-cell ShapeIndex, got %d cells", len(got))
	}
	if !slices.Equal(got, want) {
		t.Errorf("ShapeIndex.Cells() = %v, want %v", got, want)
	}

	// Verify ascending order.
	for i := 1; i < len(got); i++ {
		if got[i-1].id >= got[i].id {
			t.Errorf("cells not strictly ascending at %d: %v >= %v", i, got[i-1].id, got[i].id)
		}
	}

	// Early break at 0, 1, and k elements.
	for _, limit := range []int{0, 1, len(want) / 2} {
		var partial []cellPair
		for id, cell := range idx.Cells() {
			if len(partial) == limit {
				break
			}
			partial = append(partial, cellPair{id: id, cell: cell})
		}
		if !slices.Equal(partial, want[:limit]) {
			t.Errorf("ShapeIndex.Cells() break at %d = %v, want %v", limit, partial, want[:limit])
		}
	}
}

func TestShapeIndexShapesIter(t *testing.T) {
	var nilIdx *ShapeIndex
	for range nilIdx.Shapes() {
		t.Fatal("nil ShapeIndex.Shapes() yielded an element")
	}
	for range NewShapeIndex().Shapes() {
		t.Fatal("empty ShapeIndex.Shapes() yielded an element")
	}

	idx := NewShapeIndex()
	s0 := makePolyline("0:0, 1:1")
	s1 := makePolyline("2:2, 3:3")
	s2 := makePolyline("4:4, 5:5")
	s3 := makePolyline("6:6, 7:7")
	id0 := idx.Add(s0)
	id1 := idx.Add(s1)
	id2 := idx.Add(s2)
	id3 := idx.Add(s3)

	// Remove first and middle shapes to leave gaps in IDs (s3 now has id3 >= len(idx.shapes)).
	idx.Remove(s0)
	idx.Remove(s2)

	type shapeEntry struct {
		id    int32
		shape Shape
	}
	want := []shapeEntry{
		{id: id1, shape: s1},
		{id: id3, shape: s3},
	}

	var got []shapeEntry
	for id, sh := range idx.Shapes() {
		got = append(got, shapeEntry{id: id, shape: sh})
	}
	if !slices.Equal(got, want) {
		t.Errorf("ShapeIndex.Shapes() after removals = %v, want %v (id0=%d, id2=%d)", got, want, id0, id2)
	}

	// Early break at 0 and 1 elements.
	for _, limit := range []int{0, 1} {
		var partial []shapeEntry
		for id, sh := range idx.Shapes() {
			if len(partial) == limit {
				break
			}
			partial = append(partial, shapeEntry{id: id, shape: sh})
		}
		if !slices.Equal(partial, want[:limit]) {
			t.Errorf("ShapeIndex.Shapes() break at %d = %v, want %v", limit, partial, want[:limit])
		}
	}

	// Removing all remaining shapes yields nothing.
	idx.Remove(s1)
	idx.Remove(s3)
	for range idx.Shapes() {
		t.Fatal("ShapeIndex.Shapes() after removing all shapes yielded an element")
	}
}

func TestShapeIndexEdgesIter(t *testing.T) {
	var nilIdx *ShapeIndex
	for range nilIdx.Edges() {
		t.Fatal("nil ShapeIndex.Edges() yielded an element")
	}
	for range NewShapeIndex().Edges() {
		t.Fatal("empty ShapeIndex.Edges() yielded an element")
	}

	idx := NewShapeIndex()
	s0 := makePolyline("0:0, 1:1")
	s1 := EmptyLoop() // 0 edges
	s2 := makePolyline("2:2, 3:3, 4:4")
	s3 := makePolyline("5:5, 6:6")
	s4 := makePolygon("10:10, 10:0, 0:0", false)
	id0 := idx.Add(s0)
	_ = idx.Add(s1)
	id2 := idx.Add(s2)
	id3 := idx.Add(s3)
	id4 := idx.Add(s4)

	// Remove s0 and s3 so IDs have gaps and id4 >= len(idx.shapes).
	idx.Remove(s0)
	idx.Remove(s3)
	_ = id0
	_ = id3

	type edgeEntry struct {
		id   ShapeEdgeID
		edge Edge
	}
	var want []edgeEntry
	for _, pair := range []struct {
		id int32
		sh Shape
	}{
		{id2, s2},
		{id4, s4},
	} {
		for e := range pair.sh.NumEdges() {
			want = append(want, edgeEntry{
				id:   ShapeEdgeID{ShapeID: pair.id, EdgeID: int32(e)},
				edge: pair.sh.Edge(e),
			})
		}
	}

	var got []edgeEntry
	for id, edge := range idx.Edges() {
		got = append(got, edgeEntry{id: id, edge: edge})
	}
	if !slices.Equal(got, want) {
		t.Errorf("ShapeIndex.Edges() = %v, want %v", got, want)
	}

	// Early break at 0, 1, and mid elements.
	for _, limit := range []int{0, 1, len(want) / 2} {
		var partial []edgeEntry
		for id, edge := range idx.Edges() {
			if len(partial) == limit {
				break
			}
			partial = append(partial, edgeEntry{id: id, edge: edge})
		}
		if !slices.Equal(partial, want[:limit]) {
			t.Errorf("ShapeIndex.Edges() break at %d = %v, want %v", limit, partial, want[:limit])
		}
	}
}

func TestShapeIndexIteratorAll(t *testing.T) {
	// Nil, zero-value, unpositioned, and end iterators yield nothing.
	var nilIter *ShapeIndexIterator
	for range nilIter.All() {
		t.Fatal("nil ShapeIndexIterator.All() yielded an element")
	}
	for range (&ShapeIndexIterator{}).All() {
		t.Fatal("zero-value ShapeIndexIterator.All() yielded an element")
	}

	idx := makeMultiCellShapeIndex()
	idx.Build()

	unpositioned := NewShapeIndexIterator(idx)
	for range unpositioned.All() {
		t.Fatal("unpositioned ShapeIndexIterator.All() yielded an element")
	}

	endIter := NewShapeIndexIterator(idx, IteratorEnd)
	for range endIter.All() {
		t.Fatal("end ShapeIndexIterator.All() yielded an element")
	}

	type cellPair struct {
		id   CellID
		cell *ShapeIndexCell
	}
	var want []cellPair
	for id, cell := range idx.Cells() {
		want = append(want, cellPair{id: id, cell: cell})
	}
	if len(want) < 3 {
		t.Fatalf("expected at least 3 cells, got %d", len(want))
	}

	// Full iteration from begin advances iterator to Done().
	it := NewShapeIndexIterator(idx, IteratorBegin)
	var got []cellPair
	for id, cell := range it.All() {
		got = append(got, cellPair{id: id, cell: cell})
	}
	if !it.Done() {
		t.Errorf("expected iterator to be Done() after exhausting All()")
	}
	if !slices.Equal(got, want) {
		t.Errorf("ShapeIndexIterator.All() = %v, want %v", got, want)
	}

	// Starting from a mid position yields remaining cells only.
	mid := NewShapeIndexIterator(idx, IteratorBegin)
	mid.Next()
	mid.Next()
	var gotMid []cellPair
	for id, cell := range mid.All() {
		gotMid = append(gotMid, cellPair{id: id, cell: cell})
	}
	if !slices.Equal(gotMid, want[2:]) {
		t.Errorf("mid ShapeIndexIterator.All() = %v, want %v", gotMid, want[2:])
	}

	// Early break at 0, 1, and k elements leaves iterator at the breaking element.
	for _, limit := range []int{0, 1, len(want) / 2} {
		breakIt := NewShapeIndexIterator(idx, IteratorBegin)
		var partial []cellPair
		for id, cell := range breakIt.All() {
			if len(partial) == limit {
				break
			}
			partial = append(partial, cellPair{id: id, cell: cell})
		}
		if !slices.Equal(partial, want[:limit]) {
			t.Errorf("ShapeIndexIterator.All() break at %d = %v, want %v", limit, partial, want[:limit])
		}
		if breakIt.CellID() != want[limit].id {
			t.Errorf("iterator position after break at %d = %v, want %v", limit, breakIt.CellID(), want[limit].id)
		}
	}
}

func TestEdgeIteratorAll(t *testing.T) {
	var nilIter *EdgeIterator
	for range nilIter.All() {
		t.Fatal("nil EdgeIterator.All() yielded an element")
	}
	for range (&EdgeIterator{}).All() {
		t.Fatal("zero-value EdgeIterator.All() yielded an element")
	}

	idx := makeShapeIndex("1:1|7:2#1:1,2:2,3:3|2:2,1:7#10:10,10:0,0:0")
	type edgeEntry struct {
		id   ShapeEdgeID
		edge Edge
	}
	var want []edgeEntry
	for it := NewEdgeIterator(idx); !it.Done(); it.Next() {
		want = append(want, edgeEntry{id: it.ShapeEdgeID(), edge: it.Edge()})
	}
	if len(want) < 4 {
		t.Fatalf("expected at least 4 edges, got %d", len(want))
	}

	// Full traversal matches manual EdgeIterator.
	it := NewEdgeIterator(idx)
	var got []edgeEntry
	for id, edge := range it.All() {
		got = append(got, edgeEntry{id: id, edge: edge})
	}
	if !it.Done() {
		t.Errorf("expected EdgeIterator to be Done() after exhausting All()")
	}
	if !slices.Equal(got, want) {
		t.Errorf("EdgeIterator.All() = %v, want %v", got, want)
	}

	// Already done iterator yields nothing.
	for range it.All() {
		t.Fatal("done EdgeIterator.All() yielded an element")
	}

	// Mid-position traversal.
	mid := NewEdgeIterator(idx)
	mid.Next()
	mid.Next()
	var gotMid []edgeEntry
	for id, edge := range mid.All() {
		gotMid = append(gotMid, edgeEntry{id: id, edge: edge})
	}
	if !slices.Equal(gotMid, want[2:]) {
		t.Errorf("mid EdgeIterator.All() = %v, want %v", gotMid, want[2:])
	}

	// Early break at 0, 1, and k elements.
	for _, limit := range []int{0, 1, len(want) / 2} {
		breakIt := NewEdgeIterator(idx)
		var partial []edgeEntry
		for id, edge := range breakIt.All() {
			if len(partial) == limit {
				break
			}
			partial = append(partial, edgeEntry{id: id, edge: edge})
		}
		if !slices.Equal(partial, want[:limit]) {
			t.Errorf("EdgeIterator.All() break at %d = %v, want %v", limit, partial, want[:limit])
		}
		if breakIt.ShapeEdgeID() != want[limit].id {
			t.Errorf("EdgeIterator position after break at %d = %v, want %v", limit, breakIt.ShapeEdgeID(), want[limit].id)
		}
	}
}

func TestCellIndexIteratorsNilAndUnbuilt(t *testing.T) {
	var nilIdx *CellIndex
	unbuiltEmpty := &CellIndex{}
	unbuiltPopulated := &CellIndex{}
	unbuiltPopulated.Add(CellIDFromString("0/"), 1)
	unbuiltPopulated.Add(CellIDFromString("1/0"), 2)

	query := CellUnion{CellIDFromFace(0), CellIDFromFace(1)}

	for _, tc := range []struct {
		name string
		idx  *CellIndex
	}{
		{"nil", nilIdx},
		{"unbuilt_empty", unbuiltEmpty},
		{"unbuilt_populated", unbuiltPopulated},
	} {
		for range tc.idx.Ranges() {
			t.Errorf("%s: Ranges() should yield nothing", tc.name)
		}
		for range tc.idx.NonEmptyRanges() {
			t.Errorf("%s: NonEmptyRanges() should yield nothing", tc.name)
		}
		for range tc.idx.RangeContents(CellIDFromFace(0).RangeMin()) {
			t.Errorf("%s: RangeContents() should yield nothing", tc.name)
		}
		for range tc.idx.IntersectingCells(query) {
			t.Errorf("%s: IntersectingCells() should yield nothing", tc.name)
		}
	}

	// nil and empty Cells() yield nothing, while unbuiltPopulated yields its added cells.
	for range nilIdx.Cells() {
		t.Errorf("nil CellIndex.Cells() should yield nothing")
	}
	for range unbuiltEmpty.Cells() {
		t.Errorf("empty CellIndex.Cells() should yield nothing")
	}
	count := 0
	for range unbuiltPopulated.Cells() {
		count++
	}
	if count != 2 {
		t.Errorf("unbuiltPopulated.Cells() count = %d, want 2", count)
	}
}

func TestCellIndexRangesAndContentsIter(t *testing.T) {
	// Built empty index: 1 empty range covering entire sphere, 0 non-empty ranges.
	emptyBuilt := &CellIndex{}
	emptyBuilt.Build()
	var emptyRanges []CellIndexRange
	for r := range emptyBuilt.Ranges() {
		emptyRanges = append(emptyRanges, r)
	}
	if len(emptyRanges) != 1 || !emptyRanges[0].IsEmpty {
		t.Errorf("empty built CellIndex.Ranges() = %+v, want 1 empty range", emptyRanges)
	}
	for range emptyBuilt.NonEmptyRanges() {
		t.Errorf("empty built CellIndex.NonEmptyRanges() should yield nothing")
	}

	// Populated index with overlapping, nested, and duplicate entries.
	idx := &CellIndex{}
	inputs := []struct {
		id    CellID
		label int32
	}{
		{CellIDFromString("1/"), 3},
		{CellIDFromString("1/0"), 15},
		{CellIDFromString("1/000"), 9},
		{CellIDFromString("1/012"), 6},
		{CellIDFromString("1/012"), 6}, // duplicate
		{CellIDFromString("1/312"), 17},
		{CellIDFromString("5/"), 3},
		{CellIDFromString("5/3333"), 27},
	}
	for _, in := range inputs {
		idx.Add(in.id, in.label)
	}
	idx.Build()

	// Verify Ranges() parity against CellIndexRangeIterator.
	var gotRanges, wantRanges []CellIndexRange
	for r := range idx.Ranges() {
		gotRanges = append(gotRanges, r)
	}
	it := NewCellIndexRangeIterator(idx)
	for it.Begin(); !it.Done(); it.Next() {
		wantRanges = append(wantRanges, CellIndexRange{
			StartID: it.StartID(),
			LimitID: it.LimitID(),
			IsEmpty: it.IsEmpty(),
		})
	}
	if !slices.Equal(gotRanges, wantRanges) {
		t.Errorf("CellIndex.Ranges() = %+v, want %+v", gotRanges, wantRanges)
	}

	// Verify NonEmptyRanges() parity against CellIndexNonEmptyRangeIterator.
	var gotNonEmpty, wantNonEmpty []CellIndexRange
	for r := range idx.NonEmptyRanges() {
		gotNonEmpty = append(gotNonEmpty, r)
	}
	ne := NewCellIndexNonEmptyRangeIterator(idx)
	for ne.Begin(); !ne.Done(); ne.Next() {
		wantNonEmpty = append(wantNonEmpty, CellIndexRange{
			StartID: ne.StartID(),
			LimitID: ne.LimitID(),
			IsEmpty: ne.IsEmpty(),
		})
	}
	if !slices.Equal(gotNonEmpty, wantNonEmpty) {
		t.Errorf("CellIndex.NonEmptyRanges() = %+v, want %+v", gotNonEmpty, wantNonEmpty)
	}

	// Verify Cells() returns exact multiset of added entries.
	type cellLabel struct {
		id    CellID
		label int32
	}
	sortCellLabels := func(s []cellLabel) {
		slices.SortFunc(s, func(a, b cellLabel) int {
			if a.id != b.id {
				if a.id < b.id {
					return -1
				}
				return 1
			}
			if a.label < b.label {
				return -1
			}
			if a.label > b.label {
				return 1
			}
			return 0
		})
	}

	var gotCells, wantCells []cellLabel
	for id, label := range idx.Cells() {
		gotCells = append(gotCells, cellLabel{id: id, label: label})
	}
	for _, in := range inputs {
		wantCells = append(wantCells, cellLabel{id: in.id, label: in.label})
	}
	sortCellLabels(gotCells)
	sortCellLabels(wantCells)
	if !slices.Equal(gotCells, wantCells) {
		t.Errorf("CellIndex.Cells() = %+v, want %+v", gotCells, wantCells)
	}

	// Verify RangeContents(r.StartID) and RangeContents(r.LimitID.Prev()) match ContentsIterator.
	rIt := NewCellIndexRangeIterator(idx)
	for r := range idx.Ranges() {
		rIt.Seek(r.StartID)
		var want []cellLabel
		cIt := NewCellIndexContentsIterator(idx)
		for cIt.StartUnion(rIt); !cIt.Done(); cIt.Next() {
			want = append(want, cellLabel{id: cIt.CellID(), label: cIt.Label()})
		}
		var gotStart, gotLast []cellLabel
		for id, label := range idx.RangeContents(r.StartID) {
			gotStart = append(gotStart, cellLabel{id: id, label: label})
		}
		for id, label := range idx.RangeContents(r.LimitID.Prev()) {
			gotLast = append(gotLast, cellLabel{id: id, label: label})
		}
		if !slices.Equal(gotStart, want) {
			t.Errorf("RangeContents(%v) = %+v, want %+v", r.StartID, gotStart, want)
		}
		if !slices.Equal(gotLast, want) {
			t.Errorf("RangeContents(%v) = %+v, want %+v", r.LimitID.Prev(), gotLast, want)
		}
	}

	// Invalid and non-leaf startIDs yield nothing.
	for _, bad := range []CellID{
		CellID(0),
		CellID(2),
		SentinelCellID,
		CellIDFromFace(6),
		CellIDFromFace(1),
		CellIDFromString("1/0"),
		CellIDFromString("1/000"),
	} {
		for range idx.RangeContents(bad) {
			t.Errorf("RangeContents(%v) yielded an element for invalid/non-leaf CellID", bad)
		}
	}

	// Early break tests for Ranges, NonEmptyRanges, Cells, and RangeContents.
	for _, limit := range []int{0, 1, 2} {
		n := 0
		for range idx.Ranges() {
			if n == limit {
				break
			}
			n++
		}
		if n != limit {
			t.Errorf("Ranges() early break count = %d, want %d", n, limit)
		}

		n = 0
		for range idx.NonEmptyRanges() {
			if n == limit {
				break
			}
			n++
		}
		if n != limit {
			t.Errorf("NonEmptyRanges() early break count = %d, want %d", n, limit)
		}

		n = 0
		for range idx.Cells() {
			if n == limit {
				break
			}
			n++
		}
		if n != limit {
			t.Errorf("Cells() early break count = %d, want %d", n, limit)
		}

		// Find a range with at least 3 entries (1/000 has 1/, 1/0, 1/000).
		n = 0
		for range idx.RangeContents(CellIDFromString("1/000").RangeMin()) {
			if n == limit {
				break
			}
			n++
		}
		if n != limit {
			t.Errorf("RangeContents() early break count = %d, want %d", n, limit)
		}
	}
}

func TestCellIndexIntersectingCellsIter(t *testing.T) {
	type cellLabel struct {
		id    CellID
		label int32
	}
	sortCellLabels := func(s []cellLabel) {
		slices.SortFunc(s, func(a, b cellLabel) int {
			if a.id != b.id {
				if a.id < b.id {
					return -1
				}
				return 1
			}
			if a.label < b.label {
				return -1
			}
			if a.label > b.label {
				return 1
			}
			return 0
		})
	}

	bruteForceIntersecting := func(idx *CellIndex, cu CellUnion) []cellLabel {
		var want []cellLabel
		for _, node := range idx.cellTree {
			for _, q := range cu {
				if q.IsValid() && node.cellID.Intersects(q) {
					want = append(want, cellLabel{id: node.cellID, label: node.label})
					break
				}
			}
		}
		sortCellLabels(want)
		return want
	}

	idx := &CellIndex{}
	entries := []cellLabel{
		{CellIDFromString("0/"), 1},
		{CellIDFromString("0/"), 1}, // exact duplicate entry
		{CellIDFromString("0/"), 2},
		{CellIDFromString("1/"), 3},
		{CellIDFromString("1/0"), 4},
		{CellIDFromString("1/000"), 5},
		{CellIDFromString("1/012"), 6},
		{CellIDFromString("1/312"), 7},
		{CellIDFromString("2/1"), 8},
		{CellIDFromString("2/10"), 9},
		{CellIDFromString("2/102"), 10},
		{CellIDFromString("2/1023"), 11},
		{CellIDFromString("5/"), 12},
		{CellIDFromString("5/3333"), 13},
		{CellIDFromFace(5).RangeMax(), 14}, // very last leaf cell on sphere
	}
	for _, e := range entries {
		idx.Add(e.id, e.label)
	}
	idx.Build()

	queries := []struct {
		name string
		cu   CellUnion
	}{
		{"empty", nil},
		{"only_invalid", CellUnion{CellID(0), SentinelCellID}},
		{"disjoint_face3", CellUnion{CellIDFromFace(3)}},
		{"single_leaf_in_face0", CellUnion{CellIDFromString("0/123").RangeMin()}},
		{"multiple_subcells_same_range", CellUnion{
			CellIDFromString("0/0"),
			CellIDFromString("0/1"),
			CellIDFromString("0/3"),
		}},
		{"unsorted_overlapping_and_invalid", CellUnion{
			CellIDFromString("5/3333"),
			CellID(0),
			CellIDFromString("1/012"),
			CellIDFromString("1/0"),
			CellIDFromString("2/1023"),
			CellIDFromString("2/10"),
			SentinelCellID,
		}},
		{"last_leaf_on_face5", CellUnion{CellIDFromFace(5).RangeMax()}},
		{"all_faces", CellUnion{
			CellIDFromFace(0),
			CellIDFromFace(1),
			CellIDFromFace(2),
			CellIDFromFace(3),
			CellIDFromFace(4),
			CellIDFromFace(5),
		}},
	}

	for _, q := range queries {
		origCopy := slices.Clone(q.cu)
		var got []cellLabel
		for id, label := range idx.IntersectingCells(q.cu) {
			got = append(got, cellLabel{id: id, label: label})
		}
		// Ensure caller's CellUnion slice was never mutated.
		if !slices.Equal(q.cu, origCopy) {
			t.Errorf("%s: IntersectingCells mutated input CellUnion: got %v, want %v", q.name, q.cu, origCopy)
		}
		sortCellLabels(got)
		want := bruteForceIntersecting(idx, q.cu)
		if !slices.Equal(got, want) {
			t.Errorf("%s: IntersectingCells() = %+v, want %+v", q.name, got, want)
		}
	}

	// Randomized stress test against brute force oracle.
	randIdx := &CellIndex{}
	for i := range int32(40) {
		randIdx.AddCellUnion(randomCellUnion(8), i)
	}
	randIdx.Build()
	for i := range 20 {
		q := randomCellUnion(6)
		var got []cellLabel
		for id, label := range randIdx.IntersectingCells(q) {
			got = append(got, cellLabel{id: id, label: label})
		}
		sortCellLabels(got)
		want := bruteForceIntersecting(randIdx, q)
		if !slices.Equal(got, want) {
			t.Fatalf("random query %d: IntersectingCells() mismatch: got %d items, want %d items", i, len(got), len(want))
		}
	}

	// Early break at 0, 1, and mid elements.
	allQuery := CellUnion{CellIDFromFace(1), CellIDFromFace(2)}
	var full []cellLabel
	for id, label := range idx.IntersectingCells(allQuery) {
		full = append(full, cellLabel{id: id, label: label})
	}
	for _, limit := range []int{0, 1, len(full) / 2} {
		var partial []cellLabel
		for id, label := range idx.IntersectingCells(allQuery) {
			if len(partial) == limit {
				break
			}
			partial = append(partial, cellLabel{id: id, label: label})
		}
		if !slices.Equal(partial, full[:limit]) {
			t.Errorf("IntersectingCells() break at %d = %+v, want %+v", limit, partial, full[:limit])
		}
	}
}

func TestCellIDAllChildrenIter(t *testing.T) {
	// Invalid CellIDs (including odd-LSB CellID(2)) yield nothing.
	for _, bad := range []CellID{CellID(0), CellID(2), SentinelCellID, CellIDFromFace(6)} {
		for range bad.AllChildren(0) {
			t.Errorf("invalid CellID(%v).AllChildren(0) yielded an element", bad)
		}
	}

	// Out-of-range levels yield nothing.
	c := CellIDFromString("2/13") // level 2
	for _, badLevel := range []int{-1, 0, 1, MaxLevel + 1} {
		for range c.AllChildren(badLevel) {
			t.Errorf("%v.AllChildren(%d) yielded an element", c, badLevel)
		}
	}

	// Same level yields just the cell itself.
	gotSame := slices.Collect(c.AllChildren(c.Level()))
	if !slices.Equal(gotSame, []CellID{c}) {
		t.Errorf("%v.AllChildren(%d) = %v, want [%v]", c, c.Level(), gotSame, c)
	}

	// Next level matches Children().
	ch := c.Children()
	gotNext := slices.Collect(c.AllChildren(c.Level() + 1))
	if !slices.Equal(gotNext, ch[:]) {
		t.Errorf("%v.AllChildren(%d) = %v, want %v", c, c.Level()+1, gotNext, ch)
	}

	// Multi-level descendants match ChildBeginAtLevel..ChildEndAtLevel in Hilbert order.
	targetLevel := c.Level() + 3
	gotDeep := slices.Collect(c.AllChildren(targetLevel))
	var wantDeep []CellID
	for id := c.ChildBeginAtLevel(targetLevel); id != c.ChildEndAtLevel(targetLevel); id = id.Next() {
		wantDeep = append(wantDeep, id)
	}
	if len(gotDeep) != 64 || !slices.Equal(gotDeep, wantDeep) {
		t.Errorf("%v.AllChildren(%d) len=%d, equal=%v", c, targetLevel, len(gotDeep), slices.Equal(gotDeep, wantDeep))
	}

	// Face 5 boundary at MaxLevel (no uint64 overflow).
	lastLeaf := CellIDFromFace(5).RangeMax()
	gotLast := slices.Collect(lastLeaf.AllChildren(MaxLevel))
	if !slices.Equal(gotLast, []CellID{lastLeaf}) {
		t.Errorf("lastLeaf.AllChildren(MaxLevel) = %v, want [%v]", gotLast, lastLeaf)
	}
	lastParent := lastLeaf.Parent(MaxLevel - 2)
	gotLastSub := slices.Collect(lastParent.AllChildren(MaxLevel))
	if len(gotLastSub) != 16 || gotLastSub[len(gotLastSub)-1] != lastLeaf {
		t.Errorf("lastParent.AllChildren(MaxLevel) len=%d, last=%v, want 16 and %v", len(gotLastSub), gotLastSub[len(gotLastSub)-1], lastLeaf)
	}

	// Early break at 0, 1, and k elements.
	for _, limit := range []int{0, 1, 10} {
		var partial []CellID
		for id := range c.AllChildren(targetLevel) {
			if len(partial) == limit {
				break
			}
			partial = append(partial, id)
		}
		if !slices.Equal(partial, wantDeep[:limit]) {
			t.Errorf("AllChildren() break at %d = %v, want %v", limit, partial, wantDeep[:limit])
		}
	}
}

func TestIteratorsConcurrentRead(t *testing.T) {
	shapeIdx := makeMultiCellShapeIndex()
	shapeIdx.Build()

	cellIdx := &CellIndex{}
	for i := range int32(25) {
		cellIdx.AddCellUnion(randomCellUnion(6), i)
	}
	cellIdx.Build()
	query := CellUnion{CellIDFromFace(0), CellIDFromFace(1), CellIDFromFace(2)}

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				cellCount := 0
				for range shapeIdx.Cells() {
					cellCount++
				}
				if cellCount == 0 {
					t.Errorf("concurrent ShapeIndex.Cells() returned 0 cells")
				}

				shapeCount := 0
				for range shapeIdx.Shapes() {
					shapeCount++
				}
				if shapeCount == 0 {
					t.Errorf("concurrent ShapeIndex.Shapes() returned 0 shapes")
				}

				edgeCount := 0
				for range shapeIdx.Edges() {
					edgeCount++
				}
				if edgeCount == 0 {
					t.Errorf("concurrent ShapeIndex.Edges() returned 0 edges")
				}

				for r := range cellIdx.NonEmptyRanges() {
					for range cellIdx.RangeContents(r.StartID) {
					}
				}
				for range cellIdx.Ranges() {
				}
				for range cellIdx.Cells() {
				}
				for range cellIdx.IntersectingCells(query) {
				}
			}
		}()
	}
	wg.Wait()
}
