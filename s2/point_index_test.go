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
	"sort"
	"testing"
)

func verifyPointIndex[T comparable](t *testing.T, index *PointIndex[T], want []PointIndexEntry[T]) {
	t.Helper()
	if got := index.NumPoints(); got != len(want) {
		t.Fatalf("NumPoints() = %d, want %d", got, len(want))
	}

	// Forward iteration check.
	var got []PointIndexEntry[T]
	it := index.Iterator()
	for it.Begin(); !it.Done(); it.Next() {
		if it.CellID() != it.Entry().CellID || it.Point() != it.Entry().Point || it.Data() != it.Entry().Data {
			t.Fatalf("iterator accessor mismatch: got (%v,%v,%v), entry %+v", it.CellID(), it.Point(), it.Data(), it.Entry())
		}
		got = append(got, it.Entry())
	}
	if len(got) != len(want) {
		t.Fatalf("forward iteration yielded %d entries, want %d", len(got), len(want))
	}
	for i := 1; i < len(got); i++ {
		if got[i].CellID < got[i-1].CellID {
			t.Fatalf("entries out of CellID order at %d: %v < %v", i, got[i].CellID, got[i-1].CellID)
		}
	}

	// Backward iteration check.
	var rev []PointIndexEntry[T]
	it.Finish()
	for it.Prev() {
		rev = append(rev, it.Entry())
	}
	if len(rev) != len(got) {
		t.Fatalf("reverse iteration yielded %d entries, want %d", len(rev), len(got))
	}
	for i := range got {
		if rev[len(rev)-1-i] != got[i] {
			t.Fatalf("reverse mismatch at %d: got %+v, want %+v", i, rev[len(rev)-1-i], got[i])
		}
	}

	// Compare multiset of entries by sorting on (CellID, Point, Data) via count map.
	gotCounts := make(map[PointIndexEntry[T]]int, len(got))
	for _, e := range got {
		gotCounts[e]++
	}
	wantCounts := make(map[PointIndexEntry[T]]int, len(want))
	for _, e := range want {
		wantCounts[e]++
	}
	if len(gotCounts) != len(wantCounts) {
		t.Fatalf("distinct entry count = %d, want %d", len(gotCounts), len(wantCounts))
	}
	for k, c := range wantCounts {
		if gotCounts[k] != c {
			t.Fatalf("entry %+v count = %d, want %d", k, gotCounts[k], c)
		}
	}
}

func TestPointIndexEmpty(t *testing.T) {
	var idx PointIndex[int]
	verifyPointIndex(t, &idx, nil)

	it := idx.Iterator()
	if !it.Done() {
		t.Errorf("empty iterator Done() = false, want true")
	}
	if it.Prev() {
		t.Errorf("empty iterator Prev() = true, want false")
	}
	if it.LocatePoint(PointFromCoords(1, 0, 0)) {
		t.Errorf("empty LocatePoint = true, want false")
	}
	if got := it.LocateCellID(CellIDFromFace(0)); got != Disjoint {
		t.Errorf("empty LocateCellID = %v, want Disjoint", got)
	}
	if idx.Remove(PointFromCoords(1, 0, 0), 1) {
		t.Errorf("empty Remove = true, want false")
	}
}

func TestPointIndexDuplicatePointsAndBlockBoundaries(t *testing.T) {
	idx := NewPointIndex[int]()
	p := PointFromCoords(1, 0, 0)
	var want []PointIndexEntry[int]

	// Add more than pointIndexMaxBlockSize copies of the same point to span blocks.
	const n = 200
	for i := range n {
		idx.Add(p, i)
		want = append(want, PointIndexEntry[int]{CellID: cellIDFromPoint(p), Point: p, Data: i})
	}
	verifyPointIndex(t, idx, want)

	// Remove entries from the middle, end, and beginning across blocks.
	for _, rm := range []int{199, 100, 0, 128, 63, 64} {
		if !idx.Remove(p, rm) {
			t.Fatalf("Remove(%d) = false, want true", rm)
		}
		if idx.Remove(p, rm) {
			t.Fatalf("second Remove(%d) = true, want false", rm)
		}
		for i, e := range want {
			if e.Data == rm {
				want = append(want[:i], want[i+1:]...)
				break
			}
		}
	}
	verifyPointIndex(t, idx, want)

	idx.Clear()
	verifyPointIndex(t, idx, nil)
}

func TestPointIndexRandomAddRemoveAndLocate(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	idx := NewPointIndex[int]()
	var entries []PointIndexEntry[int]

	// Build 500 points (causing multiple block splits).
	for i := range 500 {
		pt := PointFromCoords(rng.NormFloat64(), rng.NormFloat64(), rng.NormFloat64())
		idx.Add(pt, i)
		entries = append(entries, PointIndexEntry[int]{CellID: cellIDFromPoint(pt), Point: pt, Data: i})
	}
	verifyPointIndex(t, idx, entries)

	// Test LocatePoint, Seek, and LocateCellID.
	it := idx.Iterator()
	for _, e := range entries[:50] {
		if !it.LocatePoint(e.Point) {
			t.Fatalf("LocatePoint(%v) = false, want true", e.Point)
		}
		if it.CellID() != e.CellID {
			t.Fatalf("LocatePoint CellID = %v, want %v", it.CellID(), e.CellID)
		}
		if got := it.LocateCellID(e.CellID); got != Indexed {
			t.Fatalf("LocateCellID(leaf) = %v, want Indexed", got)
		}
		parent := e.CellID.Parent(5)
		if got := it.LocateCellID(parent); got != Subdivided {
			t.Fatalf("LocateCellID(parent=%v) = %v, want Subdivided", parent, got)
		}
		if it.CellID() < parent.RangeMin() || it.CellID() > parent.RangeMax() {
			t.Fatalf("LocateCellID(parent) positioned at %v outside [%v, %v]", it.CellID(), parent.RangeMin(), parent.RangeMax())
		}
	}

	// Remove half the entries randomly, verifying after batches.
	for i := 0; i < 250; i++ {
		k := rng.Intn(len(entries))
		e := entries[k]
		if !idx.Remove(e.Point, e.Data) {
			t.Fatalf("Remove(%+v) = false, want true", e)
		}
		entries = append(entries[:k], entries[k+1:]...)
	}
	verifyPointIndex(t, idx, entries)

	// Verify Seek on sorted CellIDs.
	sortedIDs := make([]CellID, len(entries))
	for i, e := range entries {
		sortedIDs[i] = e.CellID
	}
	sort.Slice(sortedIDs, func(i, j int) bool { return sortedIDs[i] < sortedIDs[j] })
	for _, id := range sortedIDs {
		it.Seek(id)
		if it.Done() || it.CellID() != id {
			t.Fatalf("Seek(%v): done=%v id=%v", id, it.Done(), it.CellID())
		}
	}
	it.Seek(SentinelCellID)
	if !it.Done() {
		t.Fatalf("Seek(SentinelCellID) Done() = false, want true")
	}
}
