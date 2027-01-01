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
	"math/rand"
	"testing"

	"github.com/golang/geo/r2"
	"github.com/golang/geo/s1"
)

func bruteForceDistanceToCell(a, b Cell) s1.ChordAngle {
	if a.face == b.face && a.uv.Intersects(b.uv) {
		return 0
	}
	var va, vb [4]Point
	for i := range 4 {
		va[i] = a.Vertex(i)
		vb[i] = b.Vertex(i)
	}
	minDist := s1.InfChordAngle()
	for i := range 4 {
		for j := range 4 {
			minDist, _ = UpdateMinDistance(va[i], vb[j], vb[(j+1)&3], minDist)
			minDist, _ = UpdateMinDistance(vb[i], va[j], va[(j+1)&3], minDist)
		}
	}
	return minDist
}

func bruteForceMaxDistanceToCell(a, b Cell) s1.ChordAngle {
	antipodalUV := r2.Rect{X: b.uv.Y, Y: b.uv.X}
	if int(a.face) == oppositeFace(int(b.face)) && a.uv.Intersects(antipodalUV) {
		return s1.StraightChordAngle
	}
	var va, vb [4]Point
	for i := range 4 {
		va[i] = a.Vertex(i)
		vb[i] = b.Vertex(i)
	}
	maxDist := s1.NegativeChordAngle
	for i := range 4 {
		for j := range 4 {
			maxDist, _ = UpdateMaxDistance(va[i], vb[j], vb[(j+1)&3], maxDist)
			maxDist, _ = UpdateMaxDistance(vb[i], va[j], va[(j+1)&3], maxDist)
		}
	}
	return maxDist
}

func verifyCellDistanceParity(a, b Cell) error {
	gotMin, wantMin := a.DistanceToCell(b), bruteForceDistanceToCell(a, b)
	if wantMin == 0 {
		if gotMin != 0 {
			return fmt.Errorf("DistanceToCell(%v, %v) = %v, want 0", a.ID(), b.ID(), gotMin)
		}
	} else if diff := math.Abs((gotMin.Angle() - wantMin.Angle()).Radians()); diff > 1e-15 {
		return fmt.Errorf("DistanceToCell(%v, %v) = %v (%v rad), want %v (%v rad), diff = %v rad",
			a.ID(), b.ID(), gotMin, gotMin.Angle().Radians(), wantMin, wantMin.Angle().Radians(), diff)
	}
	gotMax, wantMax := a.MaxDistanceToCell(b), bruteForceMaxDistanceToCell(a, b)
	if wantMax == s1.StraightChordAngle {
		if gotMax != s1.StraightChordAngle {
			return fmt.Errorf("MaxDistanceToCell(%v, %v) = %v, want %v", a.ID(), b.ID(), gotMax, s1.StraightChordAngle)
		}
	} else if diff := math.Abs((gotMax.Angle() - wantMax.Angle()).Radians()); diff > 1e-14 {
		return fmt.Errorf("MaxDistanceToCell(%v, %v) = %v (%v rad), want %v (%v rad), diff = %v rad",
			a.ID(), b.ID(), gotMax, gotMax.Angle().Radians(), wantMax, wantMax.Angle().Radians(), diff)
	}
	return nil
}

func TestCellDistanceToCellDeterministicBoundaries(t *testing.T) {
	// Construct deterministic same-face cells at low and high levels using
	// faceIJ to hit every UV separation regime cleanly.
	cellAtIJ := func(face, i, j, level int) Cell {
		return CellFromCellID(cellIDFromFaceIJ(face, i, j).Parent(level))
	}

	// 1. All 4 single-axis separation directions (sepU == 0 or sepV == 0) and
	// all 4 diagonal quadrants at levels 4, 15, and 25.
	for _, level := range []int{4, 15, 25} {
		size := sizeIJ(level)
		baseI := (MaxSize / 2) &^ (size - 1)
		baseJ := (MaxSize / 2) &^ (size - 1)
		base := cellAtIJ(0, baseI, baseJ, level)

		offsets := []struct {
			name     string
			di, dj   int
			wantZero bool
		}{
			{"+u 1D separated", 3, 0, false},
			{"-u 1D separated", -3, 0, false},
			{"+v 1D separated", 0, 3, false},
			{"-v 1D separated", 0, -3, false},
			{"+u/+v diagonal", 3, 4, false},
			{"+u/-v diagonal", 3, -4, false},
			{"-u/+v diagonal", -3, 4, false},
			{"-u/-v diagonal", -3, -4, false},
			{"full edge touch +u", 1, 0, true},
			{"full edge touch -v", 0, -1, true},
			{"corner touch +u/+v", 1, 1, true},
			{"corner touch -u/-v", -1, -1, true},
		}
		for _, off := range offsets {
			other := cellAtIJ(0, baseI+off.di*size, baseJ+off.dj*size, level)
			if err := verifyCellDistanceParity(base, other); err != nil {
				t.Errorf("level %d %s: %v", level, off.name, err)
			}
			if err := verifyCellDistanceParity(other, base); err != nil {
				t.Errorf("level %d %s swapped: %v", level, off.name, err)
			}
			if off.wantZero {
				if got := base.DistanceToCell(other); got != 0 {
					t.Errorf("level %d %s: DistanceToCell = %v, want 0", level, off.name, got)
				}
			}
		}

		// Partial-edge touch (level vs level+1 adjacent cell).
		if level < MaxLevel {
			childSize := sizeIJ(level + 1)
			partialNeighbor := cellAtIJ(0, baseI+size, baseJ, level+1)
			partialNeighbor2 := cellAtIJ(0, baseI+size, baseJ+childSize, level+1)
			for _, pn := range []struct {
				name string
				cell Cell
			}{
				{"partial edge touch lower", partialNeighbor},
				{"partial edge touch upper", partialNeighbor2},
			} {
				if got := base.DistanceToCell(pn.cell); got != 0 {
					t.Errorf("level %d %s: DistanceToCell = %v, want 0", level, pn.name, got)
				}
				if err := verifyCellDistanceParity(base, pn.cell); err != nil {
					t.Errorf("level %d %s: %v", level, pn.name, err)
				}
				if err := verifyCellDistanceParity(pn.cell, base); err != nil {
					t.Errorf("level %d %s swapped: %v", level, pn.name, err)
				}
			}
		}
	}

	// 2. Same cell, parent-child containment, and adjacent-face edge/corner touches.
	p := CellFromCellID(CellIDFromString("2/0123"))
	c := CellFromCellID(CellIDFromString("2/012301"))
	touchPairs := []struct {
		name string
		a, b Cell
	}{
		{"identical", p, p},
		{"parent-child", p, c},
		{"child-parent", c, p},
		{"adjacent-face whole faces", CellFromCellID(CellIDFromFace(0)), CellFromCellID(CellIDFromFace(1))},
		{"adjacent-face shared edge", CellFromCellID(CellIDFromString("0/3")), CellFromCellID(CellIDFromString("1/0"))},
		{"adjacent-face shared corner", CellFromCellID(CellIDFromString("0/2")), CellFromCellID(CellIDFromString("1/0"))},
		{"adjacent-face high-level shared edge", cellAtIJ(0, MaxSize-1, MaxSize/2, 12), cellAtIJ(1, 0, MaxSize/2, 12)},
		{"adjacent-face high-level shared corner", cellAtIJ(0, MaxSize-1, MaxSize/2-1, 12), cellAtIJ(1, 0, MaxSize/2, 12)},
	}
	for _, tc := range touchPairs {
		if got := tc.a.DistanceToCell(tc.b); got != 0 {
			t.Errorf("%s: DistanceToCell = %v, want 0", tc.name, got)
		}
		if got := tc.b.DistanceToCell(tc.a); got != 0 {
			t.Errorf("%s swapped: DistanceToCell = %v, want 0", tc.name, got)
		}
		if err := verifyCellDistanceParity(tc.a, tc.b); err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
		if err := verifyCellDistanceParity(tc.b, tc.a); err != nil {
			t.Errorf("%s swapped: %v", tc.name, err)
		}
	}

	// 3. MaxDistanceToCell around s1.RightChordAngle (90 deg) and antipodal
	// face / edge / corner touches.
	rightAnglePairs := []struct {
		name         string
		a, b         Cell
		wantStraight bool
	}{
		// Adjacent faces spanning slightly < 90 deg and > 90 deg.
		{"adjacent face <90 deg", CellFromCellID(CellIDFromString("0/0")), CellFromCellID(CellIDFromString("1/0")), false},
		{"adjacent face near 90 deg A", CellFromCellID(CellIDFromString("0/1")), CellFromCellID(CellIDFromString("1/2")), false},
		{"adjacent face >90 deg", CellFromCellID(CellIDFromString("0/3")), CellFromCellID(CellIDFromString("1/1")), false},
		{"face0-face1 whole faces", CellFromCellID(CellIDFromFace(0)), CellFromCellID(CellIDFromFace(1)), false},
		// Opposite faces: exact antipodal overlap, antipodal edge touch, antipodal corner touch.
		{"opposite whole faces", CellFromCellID(CellIDFromFace(0)), CellFromCellID(CellIDFromFace(3)), true},
		{"antipodal overlap", CellFromCellID(CellIDFromString("0/0")), CellFromCellID(CellIDFromString("3/0")), true},
		{"antipodal edge touch", CellFromCellID(CellIDFromString("0/0")), CellFromCellID(CellIDFromString("3/1")), true},
		{"antipodal corner touch", CellFromCellID(CellIDFromString("0/0")), CellFromCellID(CellIDFromString("3/2")), true},
		// High-level antipodal overlap and near-90 deg boundaries.
		{"high-level antipodal overlap", CellFromPoint(PointFromCoords(1, 0.25, 0.5)), CellFromPoint(PointFromCoords(-1, -0.25, -0.5)), true},
		{"near-90 deg high-level <pi/2", CellFromPoint(PointFromCoords(1, 0, 0)), CellFromPoint(PointFromCoords(0.01, 1, 0)), false},
		{"near-90 deg high-level >pi/2", CellFromPoint(PointFromCoords(1, 0, 0)), CellFromPoint(PointFromCoords(-0.01, 1, 0)), false},
	}
	for _, tc := range rightAnglePairs {
		if tc.wantStraight {
			if got := tc.a.MaxDistanceToCell(tc.b); got != s1.StraightChordAngle {
				t.Errorf("%s: MaxDistanceToCell = %v, want %v", tc.name, got, s1.StraightChordAngle)
			}
			if got := tc.b.MaxDistanceToCell(tc.a); got != s1.StraightChordAngle {
				t.Errorf("%s swapped: MaxDistanceToCell = %v, want %v", tc.name, got, s1.StraightChordAngle)
			}
		}
		if err := verifyCellDistanceParity(tc.a, tc.b); err != nil {
			t.Errorf("%s: %v", tc.name, err)
		}
		if err := verifyCellDistanceParity(tc.b, tc.a); err != nil {
			t.Errorf("%s swapped: %v", tc.name, err)
		}
	}
}

func TestCellDistanceToCellParityWithBruteForce(t *testing.T) {
	rng := rand.New(rand.NewSource(12345))

	// 1. Same-face pairs covering all 4 1D-separated and 4 diagonal quadrants.
	for i := range 5000 {
		face := randomUniformInt(NumFaces, rng)
		lvlA := 1 + randomUniformInt(MaxLevel, rng)
		lvlB := 1 + randomUniformInt(MaxLevel, rng)
		a := CellFromCellID(CellIDFromFacePosLevel(face, randomUint64(rng)&((1<<PosBits)-1), lvlA))
		b := CellFromCellID(CellIDFromFacePosLevel(face, randomUint64(rng)&((1<<PosBits)-1), lvlB))

		if err := verifyCellDistanceParity(a, b); err != nil {
			t.Errorf("same-face iter %d: %v", i, err)
			break
		}
	}

	// 2. Arbitrary cross-face and opposite-face pairs.
	for i := range 5000 {
		a := CellFromCellID(randomCellIDForLevel(rng.Intn(MaxLevel+1), rng))
		b := CellFromCellID(randomCellIDForLevel(rng.Intn(MaxLevel+1), rng))

		if err := verifyCellDistanceParity(a, b); err != nil {
			t.Errorf("any-face iter %d: %v", i, err)
			break
		}
	}
}
