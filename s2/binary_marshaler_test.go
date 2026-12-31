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
	"bytes"
	"encoding"
	"encoding/binary"
	"encoding/gob"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/golang/geo/r1"
	"github.com/golang/geo/r3"
	"github.com/golang/geo/s1"
)

type binaryCodecCase struct {
	name      string
	encode    func(io.Writer) error
	marshaler encoding.BinaryMarshaler
	appender  encoding.BinaryAppender
	newTarget func() encoding.BinaryUnmarshaler
	equal     func(got any) bool
}

func TestBinaryMarshalerRoundTripAndParity(t *testing.T) {
	const cross1 = "-2:1, -1:1, 1:1, 2:1, 2:-1, 1:-1, -1:-1, -2:-1"
	const crossCenterHole = "-0.5:0.5, 0.5:0.5, 0.5:-0.5, -0.5:-0.5"

	emptyPoly := func() *Polygon {
		p := &Polygon{loops: []*Loop{}, bound: EmptyRect(), subregionBound: EmptyRect()}
		p.initEdgesAndIndex()
		return p
	}

	// Build a polygon with vertices snapped to cell centers so Encode chooses
	// the compressed wire format (version 4).
	snappedLoop := LoopFromPoints([]Point{
		CellIDFromLatLng(LatLngFromDegrees(0, 178)).Parent(20).Point(),
		CellIDFromLatLng(LatLngFromDegrees(-1, 180)).Parent(20).Point(),
		CellIDFromLatLng(LatLngFromDegrees(0, -179)).Parent(20).Point(),
		CellIDFromLatLng(LatLngFromDegrees(1, -180)).Parent(20).Point(),
	})
	compressedPoly := PolygonFromLoops([]*Loop{snappedLoop})

	cuNil := CellUnion(nil)
	cuEmpty := CellUnion{}
	cuMulti := CellUnion{
		CellIDFromFace(1),
		CellID(0x33),
		CellID(0x8e3748fab),
		CellID(0x91230abcdef83427),
	}

	plNil := Polyline(nil)
	plEmpty := Polyline{}
	plMulti := Polyline{
		PointFromLatLng(LatLngFromDegrees(0, 0)),
		PointFromLatLng(LatLngFromDegrees(0, 90)),
		PointFromLatLng(LatLngFromDegrees(10, 20)),
	}

	crossLoop := LoopFromPoints(parsePoints(cross1))
	poly1 := makePolygon(cross1, false)
	poly2 := makePolygon(cross1+";"+crossCenterHole, false)

	cases := []binaryCodecCase{
		// CellID
		{
			name:      "CellID/zero",
			encode:    CellID(0).Encode,
			marshaler: CellID(0),
			appender:  CellID(0),
			newTarget: func() encoding.BinaryUnmarshaler { return new(CellID) },
			equal:     func(got any) bool { return *got.(*CellID) == CellID(0) },
		},
		{
			name:      "CellID/sentinel",
			encode:    SentinelCellID.Encode,
			marshaler: SentinelCellID,
			appender:  SentinelCellID,
			newTarget: func() encoding.BinaryUnmarshaler { return new(CellID) },
			equal:     func(got any) bool { return *got.(*CellID) == SentinelCellID },
		},
		{
			name:      "CellID/face0",
			encode:    CellIDFromFace(0).Encode,
			marshaler: CellIDFromFace(0),
			appender:  CellIDFromFace(0),
			newTarget: func() encoding.BinaryUnmarshaler { return new(CellID) },
			equal:     func(got any) bool { return *got.(*CellID) == CellIDFromFace(0) },
		},
		{
			name:      "CellID/leaf",
			encode:    CellIDFromLatLng(LatLngFromDegrees(37.422, -122.084)).Encode,
			marshaler: CellIDFromLatLng(LatLngFromDegrees(37.422, -122.084)),
			appender:  CellIDFromLatLng(LatLngFromDegrees(37.422, -122.084)),
			newTarget: func() encoding.BinaryUnmarshaler { return new(CellID) },
			equal:     func(got any) bool { return *got.(*CellID) == CellIDFromLatLng(LatLngFromDegrees(37.422, -122.084)) },
		},

		// Cell
		{
			name:      "Cell/face0",
			encode:    CellFromCellID(CellIDFromFace(0)).Encode,
			marshaler: CellFromCellID(CellIDFromFace(0)),
			appender:  CellFromCellID(CellIDFromFace(0)),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Cell) },
			equal:     func(got any) bool { return reflect.DeepEqual(*got.(*Cell), CellFromCellID(CellIDFromFace(0))) },
		},
		{
			name:      "Cell/point",
			encode:    CellFromPoint(Point{r3.Vector{X: 1, Y: 2, Z: 3}}).Encode,
			marshaler: CellFromPoint(Point{r3.Vector{X: 1, Y: 2, Z: 3}}),
			appender:  CellFromPoint(Point{r3.Vector{X: 1, Y: 2, Z: 3}}),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Cell) },
			equal: func(got any) bool {
				return reflect.DeepEqual(*got.(*Cell), CellFromPoint(Point{r3.Vector{X: 1, Y: 2, Z: 3}}))
			},
		},

		// CellUnion
		{
			name:      "CellUnion/nil",
			encode:    (&cuNil).Encode,
			marshaler: cuNil,
			appender:  cuNil,
			newTarget: func() encoding.BinaryUnmarshaler { return new(CellUnion) },
			equal:     func(got any) bool { return len(*got.(*CellUnion)) == 0 },
		},
		{
			name:      "CellUnion/empty",
			encode:    (&cuEmpty).Encode,
			marshaler: cuEmpty,
			appender:  cuEmpty,
			newTarget: func() encoding.BinaryUnmarshaler { return new(CellUnion) },
			equal:     func(got any) bool { return reflect.DeepEqual(*got.(*CellUnion), cuEmpty) },
		},
		{
			name:      "CellUnion/multi",
			encode:    (&cuMulti).Encode,
			marshaler: cuMulti,
			appender:  cuMulti,
			newTarget: func() encoding.BinaryUnmarshaler { return new(CellUnion) },
			equal:     func(got any) bool { return reflect.DeepEqual(*got.(*CellUnion), cuMulti) },
		},

		// Cap
		{
			name:      "Cap/empty",
			encode:    EmptyCap().Encode,
			marshaler: EmptyCap(),
			appender:  EmptyCap(),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Cap) },
			equal:     func(got any) bool { return reflect.DeepEqual(*got.(*Cap), EmptyCap()) },
		},
		{
			name:      "Cap/full",
			encode:    FullCap().Encode,
			marshaler: FullCap(),
			appender:  FullCap(),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Cap) },
			equal:     func(got any) bool { return reflect.DeepEqual(*got.(*Cap), FullCap()) },
		},
		{
			name:      "Cap/centerHeight",
			encode:    CapFromCenterHeight(PointFromCoords(0, 0, 1), 0.5).Encode,
			marshaler: CapFromCenterHeight(PointFromCoords(0, 0, 1), 0.5),
			appender:  CapFromCenterHeight(PointFromCoords(0, 0, 1), 0.5),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Cap) },
			equal: func(got any) bool {
				return reflect.DeepEqual(*got.(*Cap), CapFromCenterHeight(PointFromCoords(0, 0, 1), 0.5))
			},
		},

		// Rect
		{
			name:      "Rect/empty",
			encode:    EmptyRect().Encode,
			marshaler: EmptyRect(),
			appender:  EmptyRect(),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Rect) },
			equal:     func(got any) bool { return reflect.DeepEqual(*got.(*Rect), EmptyRect()) },
		},
		{
			name:      "Rect/full",
			encode:    FullRect().Encode,
			marshaler: FullRect(),
			appender:  FullRect(),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Rect) },
			equal:     func(got any) bool { return reflect.DeepEqual(*got.(*Rect), FullRect()) },
		},
		{
			name:      "Rect/centerSize",
			encode:    RectFromCenterSize(LatLngFromDegrees(80, 170), LatLngFromDegrees(40, 60)).Encode,
			marshaler: RectFromCenterSize(LatLngFromDegrees(80, 170), LatLngFromDegrees(40, 60)),
			appender:  RectFromCenterSize(LatLngFromDegrees(80, 170), LatLngFromDegrees(40, 60)),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Rect) },
			equal: func(got any) bool {
				return reflect.DeepEqual(*got.(*Rect), RectFromCenterSize(LatLngFromDegrees(80, 170), LatLngFromDegrees(40, 60)))
			},
		},

		// Point
		{
			name:      "Point/origin",
			encode:    OriginPoint().Encode,
			marshaler: OriginPoint(),
			appender:  OriginPoint(),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Point) },
			equal:     func(got any) bool { return *got.(*Point) == OriginPoint() },
		},
		{
			name:      "Point/coords",
			encode:    PointFromCoords(12.34, 56.78, 9.1011).Encode,
			marshaler: PointFromCoords(12.34, 56.78, 9.1011),
			appender:  PointFromCoords(12.34, 56.78, 9.1011),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Point) },
			equal:     func(got any) bool { return *got.(*Point) == PointFromCoords(12.34, 56.78, 9.1011) },
		},

		// Loop
		{
			name:      "Loop/nil",
			encode:    EmptyLoop().Encode,
			marshaler: (*Loop)(nil),
			appender:  (*Loop)(nil),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Loop) },
			equal:     func(got any) bool { return reflect.DeepEqual(got.(*Loop), EmptyLoop()) },
		},
		{
			name:      "Loop/empty",
			encode:    EmptyLoop().Encode,
			marshaler: EmptyLoop(),
			appender:  EmptyLoop(),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Loop) },
			equal:     func(got any) bool { return reflect.DeepEqual(got.(*Loop), EmptyLoop()) },
		},
		{
			name:      "Loop/full",
			encode:    FullLoop().Encode,
			marshaler: FullLoop(),
			appender:  FullLoop(),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Loop) },
			equal:     func(got any) bool { return reflect.DeepEqual(got.(*Loop), FullLoop()) },
		},
		{
			name:      "Loop/cross",
			encode:    crossLoop.Encode,
			marshaler: crossLoop,
			appender:  crossLoop,
			newTarget: func() encoding.BinaryUnmarshaler { return new(Loop) },
			equal:     func(got any) bool { return reflect.DeepEqual(got.(*Loop), crossLoop) },
		},

		// Polygon
		{
			name:      "Polygon/nil",
			encode:    emptyPoly().Encode,
			marshaler: (*Polygon)(nil),
			appender:  (*Polygon)(nil),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Polygon) },
			equal:     func(got any) bool { return got.(*Polygon).IsEmpty() },
		},
		{
			name:      "Polygon/empty",
			encode:    emptyPoly().Encode,
			marshaler: emptyPoly(),
			appender:  emptyPoly(),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Polygon) },
			equal:     func(got any) bool { return reflect.DeepEqual(got.(*Polygon), emptyPoly()) },
		},
		{
			name:      "Polygon/full",
			encode:    FullPolygon().Encode,
			marshaler: FullPolygon(),
			appender:  FullPolygon(),
			newTarget: func() encoding.BinaryUnmarshaler { return new(Polygon) },
			equal:     func(got any) bool { return reflect.DeepEqual(got.(*Polygon), FullPolygon()) },
		},
		{
			name:      "Polygon/1loop",
			encode:    poly1.Encode,
			marshaler: poly1,
			appender:  poly1,
			newTarget: func() encoding.BinaryUnmarshaler { return new(Polygon) },
			equal:     func(got any) bool { return reflect.DeepEqual(got.(*Polygon), poly1) },
		},
		{
			name:      "Polygon/2loops_hole",
			encode:    poly2.Encode,
			marshaler: poly2,
			appender:  poly2,
			newTarget: func() encoding.BinaryUnmarshaler { return new(Polygon) },
			equal:     func(got any) bool { return reflect.DeepEqual(got.(*Polygon), poly2) },
		},
		{
			name:      "Polygon/compressed",
			encode:    compressedPoly.Encode,
			marshaler: compressedPoly,
			appender:  compressedPoly,
			newTarget: func() encoding.BinaryUnmarshaler { return new(Polygon) },
			equal: func(got any) bool {
				p := got.(*Polygon)
				return p.NumLoops() == compressedPoly.NumLoops() &&
					p.numVertices == compressedPoly.numVertices &&
					reflect.DeepEqual(p.Loop(0).Vertices(), compressedPoly.Loop(0).Vertices())
			},
		},

		// Polyline
		{
			name:      "Polyline/nil",
			encode:    plNil.Encode,
			marshaler: plNil,
			appender:  plNil,
			newTarget: func() encoding.BinaryUnmarshaler { return new(Polyline) },
			equal:     func(got any) bool { return len(*got.(*Polyline)) == 0 },
		},
		{
			name:      "Polyline/empty",
			encode:    plEmpty.Encode,
			marshaler: plEmpty,
			appender:  plEmpty,
			newTarget: func() encoding.BinaryUnmarshaler { return new(Polyline) },
			equal:     func(got any) bool { return reflect.DeepEqual(*got.(*Polyline), plEmpty) },
		},
		{
			name:      "Polyline/multi",
			encode:    plMulti.Encode,
			marshaler: plMulti,
			appender:  plMulti,
			newTarget: func() encoding.BinaryUnmarshaler { return new(Polyline) },
			equal:     func(got any) bool { return reflect.DeepEqual(*got.(*Polyline), plMulti) },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var wantBuf bytes.Buffer
			if err := tc.encode(&wantBuf); err != nil {
				t.Fatalf("Encode() error: %v", err)
			}
			wantBytes := wantBuf.Bytes()

			// MarshalBinary byte-for-byte parity with Encode.
			marshaled, err := tc.marshaler.MarshalBinary()
			if err != nil {
				t.Fatalf("MarshalBinary() error: %v", err)
			}
			if !bytes.Equal(marshaled, wantBytes) {
				t.Errorf("MarshalBinary() = %X, want %X", marshaled, wantBytes)
			}

			// AppendBinary with nil slice.
			appendedNil, err := tc.appender.AppendBinary(nil)
			if err != nil {
				t.Fatalf("AppendBinary(nil) error: %v", err)
			}
			if !bytes.Equal(appendedNil, wantBytes) {
				t.Errorf("AppendBinary(nil) = %X, want %X", appendedNil, wantBytes)
			}

			// AppendBinary with non-empty prefix (tight capacity).
			prefix := []byte("prefix:")
			appended, err := tc.appender.AppendBinary(append([]byte(nil), prefix...))
			if err != nil {
				t.Fatalf("AppendBinary(prefix) error: %v", err)
			}
			wantAppended := append(append([]byte(nil), prefix...), wantBytes...)
			if !bytes.Equal(appended, wantAppended) {
				t.Errorf("AppendBinary(prefix) = %X, want %X", appended, wantAppended)
			}

			// AppendBinary with non-empty prefix and preallocated extra capacity.
			bufWithCap := make([]byte, len(prefix), len(prefix)+len(wantBytes)+16)
			copy(bufWithCap, prefix)
			appendedCap, err := tc.appender.AppendBinary(bufWithCap)
			if err != nil {
				t.Fatalf("AppendBinary(prealloc) error: %v", err)
			}
			if !bytes.Equal(appendedCap, wantAppended) {
				t.Errorf("AppendBinary(prealloc) = %X, want %X", appendedCap, wantAppended)
			}

			// UnmarshalBinary round-trip.
			target := tc.newTarget()
			if err := target.UnmarshalBinary(marshaled); err != nil {
				t.Fatalf("UnmarshalBinary() error: %v", err)
			}
			if !tc.equal(target) {
				t.Errorf("UnmarshalBinary() round-trip mismatch: got %#v", target)
			}

			// UnmarshalBinary rejects empty input.
			if err := tc.newTarget().UnmarshalBinary(nil); err == nil {
				t.Errorf("UnmarshalBinary(nil) succeeded, want error")
			}
			if err := tc.newTarget().UnmarshalBinary([]byte{}); err == nil {
				t.Errorf("UnmarshalBinary(empty) succeeded, want error")
			}

			// UnmarshalBinary rejects truncated inputs.
			for cut := 1; cut < len(marshaled); cut++ {
				if err := tc.newTarget().UnmarshalBinary(marshaled[:cut]); err == nil {
					t.Errorf("UnmarshalBinary(data[:%d]) succeeded, want error", cut)
				}
			}

			// UnmarshalBinary rejects trailing garbage bytes.
			for _, extra := range [][]byte{{0x00}, {0x01, 0x02, 0x03}} {
				withTrailing := append(append([]byte(nil), marshaled...), extra...)
				err := tc.newTarget().UnmarshalBinary(withTrailing)
				if err == nil {
					t.Errorf("UnmarshalBinary(with %d trailing bytes) succeeded, want error", len(extra))
				} else if !strings.Contains(err.Error(), "trailing") {
					t.Errorf("UnmarshalBinary(with trailing bytes) error = %q, want mention of trailing bytes", err)
				}
			}
		})
	}
}

func TestBinaryUnmarshalerSelfPointerIndex(t *testing.T) {
	// Verify that Loop.UnmarshalBinary rebinds l.index to l (not a local temporary)
	// and that ContainsPoint works accurately after unmarshaling.
	origLoop := RegularLoop(PointFromLatLng(LatLngFromDegrees(10, 20)), 5*s1.Degree, 32)
	loopData, err := origLoop.MarshalBinary()
	if err != nil {
		t.Fatalf("Loop.MarshalBinary error: %v", err)
	}
	gotLoop := new(Loop)
	if err := gotLoop.UnmarshalBinary(loopData); err != nil {
		t.Fatalf("Loop.UnmarshalBinary error: %v", err)
	}
	if gotLoop.index == nil || gotLoop.index.Shape(0) != gotLoop {
		t.Fatalf("Loop.index.Shape(0) = %p, want %p", gotLoop.index.Shape(0), gotLoop)
	}
	insidePt := PointFromLatLng(LatLngFromDegrees(10, 20))
	outsidePt := PointFromLatLng(LatLngFromDegrees(-40, -60))
	if !gotLoop.ContainsPoint(insidePt) {
		t.Errorf("unmarshaled Loop.ContainsPoint(inside) = false, want true")
	}
	if gotLoop.ContainsPoint(outsidePt) {
		t.Errorf("unmarshaled Loop.ContainsPoint(outside) = true, want false")
	}

	// Verify Polygon.UnmarshalBinary rebinds p.index to p for both lossless and
	// compressed wire formats, and ContainsPoint works accurately (including holes).
	const shell = "-5:-5, -5:5, 5:5, 5:-5"
	const hole = "-1:-1, -1:1, 1:1, 1:-1"
	losslessPoly := makePolygon(shell+";"+hole, false)
	snappedLoop := LoopFromPoints([]Point{
		CellIDFromLatLng(LatLngFromDegrees(-5, -5)).Parent(20).Point(),
		CellIDFromLatLng(LatLngFromDegrees(-5, 5)).Parent(20).Point(),
		CellIDFromLatLng(LatLngFromDegrees(5, 5)).Parent(20).Point(),
		CellIDFromLatLng(LatLngFromDegrees(5, -5)).Parent(20).Point(),
	})
	compressedPoly := PolygonFromLoops([]*Loop{snappedLoop})

	for _, tc := range []struct {
		name      string
		poly      *Polygon
		inPt      Point
		outPt     Point
		holeCheck bool
	}{
		{
			name:      "lossless_with_hole",
			poly:      losslessPoly,
			inPt:      PointFromLatLng(LatLngFromDegrees(3, 3)),
			outPt:     PointFromLatLng(LatLngFromDegrees(30, 30)),
			holeCheck: true,
		},
		{
			name:  "compressed",
			poly:  compressedPoly,
			inPt:  PointFromLatLng(LatLngFromDegrees(0, 0)),
			outPt: PointFromLatLng(LatLngFromDegrees(30, 30)),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := tc.poly.MarshalBinary()
			if err != nil {
				t.Fatalf("Polygon.MarshalBinary error: %v", err)
			}
			got := new(Polygon)
			if err := got.UnmarshalBinary(data); err != nil {
				t.Fatalf("Polygon.UnmarshalBinary error: %v", err)
			}
			if got.index == nil || got.index.Shape(0) != got {
				t.Fatalf("Polygon.index.Shape(0) = %p, want %p", got.index.Shape(0), got)
			}
			if !got.ContainsPoint(tc.inPt) {
				t.Errorf("unmarshaled Polygon.ContainsPoint(in) = false, want true")
			}
			if got.ContainsPoint(tc.outPt) {
				t.Errorf("unmarshaled Polygon.ContainsPoint(out) = true, want false")
			}
			if tc.holeCheck && got.ContainsPoint(PointFromLatLng(LatLngFromDegrees(0, 0))) {
				t.Errorf("unmarshaled Polygon.ContainsPoint(hole center) = true, want false")
			}
		})
	}
}

func TestBinaryUnmarshalerReceiverImmutabilityAndCorruptPayloads(t *testing.T) {
	mustMarshal := func(t *testing.T, m encoding.BinaryMarshaler) []byte {
		t.Helper()
		b, err := m.MarshalBinary()
		if err != nil {
			t.Fatalf("MarshalBinary error: %v", err)
		}
		return b
	}

	rawPointBytes := func(version byte, x, y, z float64) []byte {
		var b []byte
		b = append(b, version)
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(x))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(y))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(z))
		return b
	}

	rawCapBytes := func(x, y, z, r float64) []byte {
		var b []byte
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(x))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(y))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(z))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(r))
		return b
	}

	rawRectBytes := func(version byte, latLo, latHi, lngLo, lngHi float64) []byte {
		var b []byte
		b = append(b, version)
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(latLo))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(latHi))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(lngLo))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(lngHi))
		return b
	}

	t.Run("CellID", func(t *testing.T) {
		orig := CellIDFromLatLng(LatLngFromDegrees(37.422, -122.084))
		other := mustMarshal(t, CellIDFromFace(3))
		badInputs := [][]byte{
			nil,
			other[:4],
			append(append([]byte(nil), other...), 0x42),
		}
		for i, in := range badInputs {
			dst := orig
			if err := dst.UnmarshalBinary(in); err == nil {
				t.Errorf("case %d: expected error", i)
			}
			if dst != orig {
				t.Errorf("case %d: receiver mutated to %v, want %v", i, dst, orig)
			}
		}
	})

	t.Run("Cell", func(t *testing.T) {
		orig := CellFromLatLng(LatLngFromDegrees(39.0, -120.0))
		other := mustMarshal(t, CellFromCellID(CellIDFromFace(2)))
		invalidZeroID := mustMarshal(t, CellID(0))
		invalidSentinelID := mustMarshal(t, SentinelCellID)
		badInputs := [][]byte{
			nil,
			other[:5],
			append(append([]byte(nil), other...), 0x00),
			invalidZeroID,
			invalidSentinelID,
		}
		for i, in := range badInputs {
			dst := orig
			if err := dst.UnmarshalBinary(in); err == nil {
				t.Errorf("case %d: expected error", i)
			}
			if !reflect.DeepEqual(dst, orig) {
				t.Errorf("case %d: receiver mutated to %#v, want %#v", i, dst, orig)
			}
		}
	})

	t.Run("CellUnion", func(t *testing.T) {
		orig := CellUnion{CellIDFromFace(0), CellIDFromFace(4)}
		other := mustMarshal(t, CellUnion{CellIDFromFace(1)})
		badVersion := append([]byte(nil), other...)
		badVersion[0] = 0x7f
		oversized := append([]byte{byte(encodingVersion)}, binary.LittleEndian.AppendUint64(nil, maxEncodedCells+1)...)
		badInputs := [][]byte{
			nil,
			other[:5],
			append(append([]byte(nil), other...), 0x99),
			badVersion,
			oversized,
		}
		for i, in := range badInputs {
			dst := append(CellUnion(nil), orig...)
			if err := dst.UnmarshalBinary(in); err == nil {
				t.Errorf("case %d: expected error", i)
			}
			if !reflect.DeepEqual(dst, orig) {
				t.Errorf("case %d: receiver mutated to %v, want %v", i, dst, orig)
			}
		}
	})

	t.Run("Cap", func(t *testing.T) {
		orig := CapFromCenterHeight(PointFromCoords(0, 0, 1), 0.5)
		other := mustMarshal(t, FullCap())
		badInputs := [][]byte{
			nil,
			other[:16],
			append(append([]byte(nil), other...), 0x01),
			rawCapBytes(math.NaN(), 0, 1, 0.5),
			rawCapBytes(math.Inf(1), 0, 0, 0.5),
			rawCapBytes(2, 0, 0, 0.5), // non-unit center
			rawCapBytes(1, 0, 0, 5.0), // radius > MaxChordAngle (4)
		}
		for i, in := range badInputs {
			dst := orig
			if err := dst.UnmarshalBinary(in); err == nil {
				t.Errorf("case %d: expected error", i)
			}
			if !reflect.DeepEqual(dst, orig) {
				t.Errorf("case %d: receiver mutated to %#v, want %#v", i, dst, orig)
			}
		}
	})

	t.Run("Rect", func(t *testing.T) {
		orig := RectFromCenterSize(LatLngFromDegrees(10, 20), LatLngFromDegrees(4, 6))
		other := mustMarshal(t, FullRect())
		badVersion := append([]byte(nil), other...)
		badVersion[0] = 0x09
		outOfRangeLat := rawRectBytes(byte(encodingVersion), -10.0, 10.0, -1.0, 1.0)
		badNaN := rawRectBytes(byte(encodingVersion), math.NaN(), 0.5, 0, 1)
		badInputs := [][]byte{
			nil,
			other[:10],
			append(append([]byte(nil), other...), 0x00),
			badVersion,
			outOfRangeLat,
			badNaN,
		}
		for i, in := range badInputs {
			dst := orig
			if err := dst.UnmarshalBinary(in); err == nil {
				t.Errorf("case %d: expected error", i)
			}
			if !reflect.DeepEqual(dst, orig) {
				t.Errorf("case %d: receiver mutated to %#v, want %#v", i, dst, orig)
			}
		}
	})

	t.Run("Point", func(t *testing.T) {
		orig := PointFromCoords(12.34, 56.78, 9.1011)
		other := mustMarshal(t, OriginPoint())
		badVersion := append([]byte(nil), other...)
		badVersion[0] = 0x02
		badInputs := [][]byte{
			nil,
			other[:12],
			append(append([]byte(nil), other...), 0x01),
			badVersion,
			rawPointBytes(byte(encodingVersion), 2, 0, 0),
			rawPointBytes(byte(encodingVersion), math.NaN(), 0, 1),
			rawPointBytes(byte(encodingVersion), math.Inf(1), 0, 0),
		}
		for i, in := range badInputs {
			dst := orig
			if err := dst.UnmarshalBinary(in); err == nil {
				t.Errorf("case %d: expected error", i)
			}
			if dst != orig {
				t.Errorf("case %d: receiver mutated to %v, want %v", i, dst, orig)
			}
		}
	})

	t.Run("Loop", func(t *testing.T) {
		orig := LoopFromPoints(parsePoints("0:0, 0:10, 10:10, 10:0"))
		origSnapshot := mustMarshal(t, orig)
		other := mustMarshal(t, FullLoop())
		badVersion := append([]byte(nil), other...)
		badVersion[0] = 0x09
		oversizedVerts := append([]byte{byte(encodingVersion)}, binary.LittleEndian.AppendUint32(nil, maxEncodedVertices+1)...)
		// Loop with 1 non-unit vertex + originInside + depth + valid rect.
		badNonUnitLoop := Loop{
			vertices: []Point{{r3.Vector{X: 2, Y: 0, Z: 0}}},
			bound:    Rect{Lat: r1.Interval{Lo: 0, Hi: 1}, Lng: s1.Interval{Lo: 0, Hi: 1}},
		}
		badNonUnitBytes := mustMarshal(t, &badNonUnitLoop)
		badInputs := [][]byte{
			nil,
			other[:10],
			append(append([]byte(nil), other...), 0x00),
			badVersion,
			oversizedVerts,
			badNonUnitBytes,
		}
		for i, in := range badInputs {
			dst := new(Loop)
			if err := dst.UnmarshalBinary(origSnapshot); err != nil {
				t.Fatalf("setup UnmarshalBinary error: %v", err)
			}
			if err := dst.UnmarshalBinary(in); err == nil {
				t.Errorf("case %d: expected error", i)
			}
			gotAfter := mustMarshal(t, dst)
			if !bytes.Equal(gotAfter, origSnapshot) {
				t.Errorf("case %d: Loop receiver mutated", i)
			}
			if dst.index.Shape(0) != dst {
				t.Errorf("case %d: Loop.index self-pointer corrupted", i)
			}
		}
	})

	t.Run("Polygon", func(t *testing.T) {
		orig := makePolygon("-2:1, -1:1, 1:1, 2:1, 2:-1, 1:-1, -1:-1, -2:-1", false)
		origSnapshot := mustMarshal(t, orig)
		other := mustMarshal(t, FullPolygon())
		badVersion := append([]byte(nil), other...)
		badVersion[0] = 0x09
		badSnapLevel := []byte{byte(encodingPolygonCompressedVersion), byte(MaxLevel + 1), 0}
		oversizedLoops := []byte{byte(encodingVersion), 1, 0}
		oversizedLoops = binary.LittleEndian.AppendUint32(oversizedLoops, maxEncodedLoops+1)
		badInputs := [][]byte{
			nil,
			other[:2],
			append(append([]byte(nil), other...), 0x00),
			badVersion,
			badSnapLevel,
			oversizedLoops,
		}
		for i, in := range badInputs {
			dst := new(Polygon)
			if err := dst.UnmarshalBinary(origSnapshot); err != nil {
				t.Fatalf("setup UnmarshalBinary error: %v", err)
			}
			if err := dst.UnmarshalBinary(in); err == nil {
				t.Errorf("case %d: expected error", i)
			}
			gotAfter := mustMarshal(t, dst)
			if !bytes.Equal(gotAfter, origSnapshot) {
				t.Errorf("case %d: Polygon receiver mutated", i)
			}
			if dst.index.Shape(0) != dst {
				t.Errorf("case %d: Polygon.index self-pointer corrupted", i)
			}
		}
	})

	t.Run("Polyline", func(t *testing.T) {
		orig := Polyline{
			PointFromLatLng(LatLngFromDegrees(0, 0)),
			PointFromLatLng(LatLngFromDegrees(5, 10)),
		}
		other := mustMarshal(t, Polyline{PointFromLatLng(LatLngFromDegrees(1, 2))})
		badVersion := append([]byte(nil), other...)
		badVersion[0] = 0x09
		oversizedVerts := append([]byte{byte(encodingVersion)}, binary.LittleEndian.AppendUint32(nil, maxEncodedVertices+1)...)
		badSnapLevel := []byte{byte(encodingPolylineCompressedVersion), byte(MaxLevel + 1), 0}
		badNonUnit := mustMarshal(t, Polyline{{r3.Vector{X: 2, Y: 0, Z: 0}}})
		badInputs := [][]byte{
			nil,
			other[:10],
			append(append([]byte(nil), other...), 0x00),
			badVersion,
			oversizedVerts,
			badSnapLevel,
			badNonUnit,
		}
		for i, in := range badInputs {
			dst := append(Polyline(nil), orig...)
			if err := dst.UnmarshalBinary(in); err == nil {
				t.Errorf("case %d: expected error", i)
			}
			if !reflect.DeepEqual(dst, orig) {
				t.Errorf("case %d: receiver mutated to %v, want %v", i, dst, orig)
			}
		}
	})
}

func TestBinaryUnmarshalerCompressedPolyline(t *testing.T) {
	pl := Polyline{
		CellIDFromLatLng(LatLngFromDegrees(0, 0)).Parent(20).Point(),
		CellIDFromLatLng(LatLngFromDegrees(0, 10)).Parent(20).Point(),
		CellIDFromLatLng(LatLngFromDegrees(10, 20)).Parent(20).Point(),
	}
	var buf bytes.Buffer
	e := &encoder{w: &buf}
	pl.encodeCompressed(e, 20)
	if e.err != nil {
		t.Fatalf("encodeCompressed error: %v", e.err)
	}
	raw := buf.Bytes()

	var got Polyline
	if err := got.UnmarshalBinary(raw); err != nil {
		t.Fatalf("Polyline.UnmarshalBinary(compressed) error: %v", err)
	}
	if !reflect.DeepEqual(got, pl) {
		t.Errorf("Polyline.UnmarshalBinary(compressed) = %v, want %v", got, pl)
	}

	// Trailing byte after compressed polyline is rejected without mutating receiver.
	before := append(Polyline(nil), got...)
	if err := got.UnmarshalBinary(append(append([]byte(nil), raw...), 0xff)); err == nil {
		t.Errorf("Polyline.UnmarshalBinary(compressed + trailing) succeeded, want error")
	}
	if !reflect.DeepEqual(got, before) {
		t.Errorf("Polyline receiver mutated on trailing-bytes error")
	}
}

func TestBinaryUnmarshalerNilReceivers(t *testing.T) {
	if err := (*CellID)(nil).UnmarshalBinary([]byte{1, 2, 3, 4, 5, 6, 7, 8}); err == nil {
		t.Errorf("(*CellID)(nil).UnmarshalBinary succeeded, want error")
	}
	if err := (*Cell)(nil).UnmarshalBinary([]byte{1, 2, 3, 4, 5, 6, 7, 8}); err == nil {
		t.Errorf("(*Cell)(nil).UnmarshalBinary succeeded, want error")
	}
	if err := (*CellUnion)(nil).UnmarshalBinary([]byte{1}); err == nil {
		t.Errorf("(*CellUnion)(nil).UnmarshalBinary succeeded, want error")
	}
	if err := (*Cap)(nil).UnmarshalBinary([]byte{1}); err == nil {
		t.Errorf("(*Cap)(nil).UnmarshalBinary succeeded, want error")
	}
	if err := (*Rect)(nil).UnmarshalBinary([]byte{1}); err == nil {
		t.Errorf("(*Rect)(nil).UnmarshalBinary succeeded, want error")
	}
	if err := (*Point)(nil).UnmarshalBinary([]byte{1}); err == nil {
		t.Errorf("(*Point)(nil).UnmarshalBinary succeeded, want error")
	}
	if err := (*Loop)(nil).UnmarshalBinary([]byte{1}); err == nil {
		t.Errorf("(*Loop)(nil).UnmarshalBinary succeeded, want error")
	}
	if err := (*Polygon)(nil).UnmarshalBinary([]byte{1}); err == nil {
		t.Errorf("(*Polygon)(nil).UnmarshalBinary succeeded, want error")
	}
	if err := (*Polyline)(nil).UnmarshalBinary([]byte{1}); err == nil {
		t.Errorf("(*Polyline)(nil).UnmarshalBinary succeeded, want error")
	}
}

func TestBinaryMarshalerGobRoundTrip(t *testing.T) {
	type s2Bundle struct {
		CellID    CellID
		Cell      Cell
		CellUnion CellUnion
		Cap       Cap
		Rect      Rect
		Point     Point
		Loop      Loop
		LoopPtr   *Loop
		Polygon   *Polygon
		Polyline  Polyline
	}

	const cross1 = "-2:1, -1:1, 1:1, 2:1, 2:-1, 1:-1, -1:-1, -2:-1"
	const crossHole = "-0.5:0.5, 0.5:0.5, 0.5:-0.5, -0.5:-0.5"

	want := s2Bundle{
		CellID: CellIDFromLatLng(LatLngFromDegrees(37.422, -122.084)),
		Cell:   CellFromLatLng(LatLngFromDegrees(39.0, -120.0)),
		CellUnion: CellUnion{
			CellIDFromFace(0),
			CellIDFromFace(2),
		},
		Cap:      CapFromCenterHeight(PointFromCoords(0, 0, 1), 0.5),
		Rect:     RectFromCenterSize(LatLngFromDegrees(80, 170), LatLngFromDegrees(40, 60)),
		Point:    PointFromCoords(12.34, 56.78, 9.1011),
		Loop:     *LoopFromPoints(parsePoints(cross1)),
		LoopPtr:  FullLoop(),
		Polygon:  makePolygon(cross1+";"+crossHole, false),
		Polyline: Polyline{PointFromLatLng(LatLngFromDegrees(0, 0)), PointFromLatLng(LatLngFromDegrees(10, 20))},
	}

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(&want); err != nil {
		t.Fatalf("gob.Encode() error: %v", err)
	}

	var got s2Bundle
	if err := gob.NewDecoder(&buf).Decode(&got); err != nil {
		t.Fatalf("gob.Decode() error: %v", err)
	}

	if got.CellID != want.CellID {
		t.Errorf("CellID = %v, want %v", got.CellID, want.CellID)
	}
	if !reflect.DeepEqual(got.Cell, want.Cell) {
		t.Errorf("Cell = %#v, want %#v", got.Cell, want.Cell)
	}
	if !reflect.DeepEqual(got.CellUnion, want.CellUnion) {
		t.Errorf("CellUnion = %v, want %v", got.CellUnion, want.CellUnion)
	}
	if !reflect.DeepEqual(got.Cap, want.Cap) {
		t.Errorf("Cap = %#v, want %#v", got.Cap, want.Cap)
	}
	if !reflect.DeepEqual(got.Rect, want.Rect) {
		t.Errorf("Rect = %#v, want %#v", got.Rect, want.Rect)
	}
	if got.Point != want.Point {
		t.Errorf("Point = %v, want %v", got.Point, want.Point)
	}
	if !reflect.DeepEqual(got.Loop.Vertices(), want.Loop.Vertices()) || got.Loop.RectBound() != want.Loop.RectBound() {
		t.Errorf("Loop = %#v, want %#v", got.Loop, want.Loop)
	}
	if got.Loop.index.Shape(0) != &got.Loop {
		t.Errorf("gob Loop.index.Shape(0) = %p, want %p", got.Loop.index.Shape(0), &got.Loop)
	}
	if !reflect.DeepEqual(got.LoopPtr, want.LoopPtr) {
		t.Errorf("LoopPtr = %#v, want %#v", got.LoopPtr, want.LoopPtr)
	}
	if !reflect.DeepEqual(got.Polygon, want.Polygon) {
		t.Errorf("Polygon = %#v, want %#v", got.Polygon, want.Polygon)
	}
	if got.Polygon.index.Shape(0) != got.Polygon {
		t.Errorf("gob Polygon.index.Shape(0) = %p, want %p", got.Polygon.index.Shape(0), got.Polygon)
	}
	if !reflect.DeepEqual(got.Polyline, want.Polyline) {
		t.Errorf("Polyline = %#v, want %#v", got.Polyline, want.Polyline)
	}
}
