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
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
)

// Compile-time interface assertions for standard library binary marshaling.
var (
	_ encoding.BinaryMarshaler   = CellID(0)
	_ encoding.BinaryUnmarshaler = (*CellID)(nil)
	_ encoding.BinaryAppender    = CellID(0)

	_ encoding.BinaryMarshaler   = Cell{}
	_ encoding.BinaryUnmarshaler = (*Cell)(nil)
	_ encoding.BinaryAppender    = Cell{}

	_ encoding.BinaryMarshaler   = CellUnion(nil)
	_ encoding.BinaryUnmarshaler = (*CellUnion)(nil)
	_ encoding.BinaryAppender    = CellUnion(nil)

	_ encoding.BinaryMarshaler   = Cap{}
	_ encoding.BinaryUnmarshaler = (*Cap)(nil)
	_ encoding.BinaryAppender    = Cap{}

	_ encoding.BinaryMarshaler   = Rect{}
	_ encoding.BinaryUnmarshaler = (*Rect)(nil)
	_ encoding.BinaryAppender    = Rect{}

	_ encoding.BinaryMarshaler   = Point{}
	_ encoding.BinaryUnmarshaler = (*Point)(nil)
	_ encoding.BinaryAppender    = Point{}

	_ encoding.BinaryMarshaler   = (*Loop)(nil)
	_ encoding.BinaryUnmarshaler = (*Loop)(nil)
	_ encoding.BinaryAppender    = (*Loop)(nil)

	_ encoding.BinaryMarshaler   = (*Polygon)(nil)
	_ encoding.BinaryUnmarshaler = (*Polygon)(nil)
	_ encoding.BinaryAppender    = (*Polygon)(nil)

	_ encoding.BinaryMarshaler   = Polyline(nil)
	_ encoding.BinaryUnmarshaler = (*Polyline)(nil)
	_ encoding.BinaryAppender    = Polyline(nil)
)

func appendEncoded(b []byte, encode func(io.Writer) error) ([]byte, error) {
	buf := bytes.NewBuffer(b)
	if err := encode(buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func unmarshalBinary(data []byte, typeName string, decode func(io.Reader) error) error {
	r := bytes.NewReader(data)
	if err := decode(r); err != nil {
		return err
	}
	if r.Len() != 0 {
		return fmt.Errorf("s2: %d trailing bytes after decoding %s", r.Len(), typeName)
	}
	return nil
}

// AppendBinary appends the binary representation of the CellID to b.
// The wire format is identical to CellID.Encode.
func (ci CellID) AppendBinary(b []byte) ([]byte, error) {
	return binary.LittleEndian.AppendUint64(b, uint64(ci)), nil
}

// MarshalBinary implements encoding.BinaryMarshaler using the same wire format
// as CellID.Encode.
func (ci CellID) MarshalBinary() ([]byte, error) {
	return ci.AppendBinary(make([]byte, 0, 8))
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler using the same wire
// format as CellID.Decode, rejecting any trailing bytes. The receiver is left
// unchanged if an error is returned.
func (ci *CellID) UnmarshalBinary(data []byte) error {
	if ci == nil {
		return errors.New("s2: UnmarshalBinary on nil *CellID")
	}
	var tmp CellID
	if err := unmarshalBinary(data, "CellID", tmp.Decode); err != nil {
		return err
	}
	*ci = tmp
	return nil
}

// AppendBinary appends the binary representation of the Cell to b.
// The wire format is identical to Cell.Encode.
func (c Cell) AppendBinary(b []byte) ([]byte, error) {
	return c.id.AppendBinary(b)
}

// MarshalBinary implements encoding.BinaryMarshaler using the same wire format
// as Cell.Encode.
func (c Cell) MarshalBinary() ([]byte, error) {
	return c.AppendBinary(make([]byte, 0, 8))
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler using the same wire
// format as Cell.Decode, rejecting any trailing bytes. The receiver is left
// unchanged if an error is returned.
func (c *Cell) UnmarshalBinary(data []byte) error {
	if c == nil {
		return errors.New("s2: UnmarshalBinary on nil *Cell")
	}
	var tmp Cell
	if err := unmarshalBinary(data, "Cell", tmp.Decode); err != nil {
		return err
	}
	*c = tmp
	return nil
}

// AppendBinary appends the binary representation of the CellUnion to b.
// The wire format is identical to CellUnion.Encode.
func (cu CellUnion) AppendBinary(b []byte) ([]byte, error) {
	b = slices.Grow(b, 1+8+8*len(cu))
	b = append(b, byte(encodingVersion))
	b = binary.LittleEndian.AppendUint64(b, uint64(len(cu)))
	for _, ci := range cu {
		b = binary.LittleEndian.AppendUint64(b, uint64(ci))
	}
	return b, nil
}

// MarshalBinary implements encoding.BinaryMarshaler using the same wire format
// as CellUnion.Encode.
func (cu CellUnion) MarshalBinary() ([]byte, error) {
	return cu.AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler using the same wire
// format as CellUnion.Decode, rejecting any trailing bytes. The receiver is
// left unchanged if an error is returned.
func (cu *CellUnion) UnmarshalBinary(data []byte) error {
	if cu == nil {
		return errors.New("s2: UnmarshalBinary on nil *CellUnion")
	}
	var tmp CellUnion
	if err := unmarshalBinary(data, "CellUnion", tmp.Decode); err != nil {
		return err
	}
	*cu = tmp
	return nil
}

// AppendBinary appends the binary representation of the Cap to b.
// The wire format is identical to Cap.Encode.
func (c Cap) AppendBinary(b []byte) ([]byte, error) {
	b = slices.Grow(b, 32)
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(c.center.X))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(c.center.Y))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(c.center.Z))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(float64(c.radius)))
	return b, nil
}

// MarshalBinary implements encoding.BinaryMarshaler using the same wire format
// as Cap.Encode.
func (c Cap) MarshalBinary() ([]byte, error) {
	return c.AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler using the same wire
// format as Cap.Decode, rejecting any trailing bytes. The receiver is left
// unchanged if an error is returned.
func (c *Cap) UnmarshalBinary(data []byte) error {
	if c == nil {
		return errors.New("s2: UnmarshalBinary on nil *Cap")
	}
	var tmp Cap
	if err := unmarshalBinary(data, "Cap", tmp.Decode); err != nil {
		return err
	}
	*c = tmp
	return nil
}

// AppendBinary appends the binary representation of the Rect to b.
// The wire format is identical to Rect.Encode.
func (r Rect) AppendBinary(b []byte) ([]byte, error) {
	b = slices.Grow(b, 33)
	b = append(b, byte(encodingVersion))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(r.Lat.Lo))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(r.Lat.Hi))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(r.Lng.Lo))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(r.Lng.Hi))
	return b, nil
}

// MarshalBinary implements encoding.BinaryMarshaler using the same wire format
// as Rect.Encode.
func (r Rect) MarshalBinary() ([]byte, error) {
	return r.AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler using the same wire
// format as Rect.Decode, rejecting any trailing bytes. The receiver is left
// unchanged if an error is returned.
func (r *Rect) UnmarshalBinary(data []byte) error {
	if r == nil {
		return errors.New("s2: UnmarshalBinary on nil *Rect")
	}
	var tmp Rect
	if err := unmarshalBinary(data, "Rect", tmp.Decode); err != nil {
		return err
	}
	*r = tmp
	return nil
}

// AppendBinary appends the binary representation of the Point to b.
// The wire format is identical to Point.Encode.
func (p Point) AppendBinary(b []byte) ([]byte, error) {
	b = slices.Grow(b, 25)
	b = append(b, byte(encodingVersion))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(p.X))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(p.Y))
	b = binary.LittleEndian.AppendUint64(b, math.Float64bits(p.Z))
	return b, nil
}

// MarshalBinary implements encoding.BinaryMarshaler using the same wire format
// as Point.Encode.
func (p Point) MarshalBinary() ([]byte, error) {
	return p.AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler using the same wire
// format as Point.Decode, rejecting any trailing bytes. The receiver is left
// unchanged if an error is returned.
func (p *Point) UnmarshalBinary(data []byte) error {
	if p == nil {
		return errors.New("s2: UnmarshalBinary on nil *Point")
	}
	var tmp Point
	if err := unmarshalBinary(data, "Point", tmp.Decode); err != nil {
		return err
	}
	*p = tmp
	return nil
}

// AppendBinary appends the binary representation of the Loop to b.
// A nil receiver is encoded as EmptyLoop().
// The wire format is identical to Loop.Encode.
func (l *Loop) AppendBinary(b []byte) ([]byte, error) {
	if l == nil {
		l = EmptyLoop()
	}
	return appendEncoded(b, l.Encode)
}

// MarshalBinary implements encoding.BinaryMarshaler using the same wire format
// as Loop.Encode. A nil receiver is encoded as EmptyLoop().
func (l *Loop) MarshalBinary() ([]byte, error) {
	return l.AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler using the same wire
// format as Loop.Decode, rejecting any trailing bytes. The receiver is left
// unchanged if an error is returned.
func (l *Loop) UnmarshalBinary(data []byte) error {
	if l == nil {
		return errors.New("s2: UnmarshalBinary on nil *Loop")
	}
	var tmp Loop
	if err := unmarshalBinary(data, "Loop", tmp.Decode); err != nil {
		return err
	}
	*l = tmp
	// Re-initialize the internal ShapeIndex so it references l rather than &tmp.
	l.index = NewShapeIndex()
	l.index.Add(l)
	return nil
}

// AppendBinary appends the binary representation of the Polygon to b.
// A nil receiver is encoded as an empty Polygon.
// The wire format is identical to Polygon.Encode.
func (p *Polygon) AppendBinary(b []byte) ([]byte, error) {
	if p == nil {
		p = &Polygon{}
	}
	return appendEncoded(b, p.Encode)
}

// MarshalBinary implements encoding.BinaryMarshaler using the same wire format
// as Polygon.Encode. A nil receiver is encoded as an empty Polygon.
func (p *Polygon) MarshalBinary() ([]byte, error) {
	return p.AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler using the same wire
// format as Polygon.Decode, rejecting any trailing bytes. The receiver is left
// unchanged if an error is returned.
func (p *Polygon) UnmarshalBinary(data []byte) error {
	if p == nil {
		return errors.New("s2: UnmarshalBinary on nil *Polygon")
	}
	var tmp Polygon
	if err := unmarshalBinary(data, "Polygon", tmp.Decode); err != nil {
		return err
	}
	*p = tmp
	// Re-initialize the internal ShapeIndex so it references p rather than &tmp.
	p.index = NewShapeIndex()
	p.index.Add(p)
	return nil
}

// AppendBinary appends the binary representation of the Polyline to b.
// The wire format is identical to Polyline.Encode.
func (p Polyline) AppendBinary(b []byte) ([]byte, error) {
	b = slices.Grow(b, 1+4+24*len(p))
	b = append(b, byte(encodingVersion))
	b = binary.LittleEndian.AppendUint32(b, uint32(len(p)))
	for _, v := range p {
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(v.X))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(v.Y))
		b = binary.LittleEndian.AppendUint64(b, math.Float64bits(v.Z))
	}
	return b, nil
}

// MarshalBinary implements encoding.BinaryMarshaler using the same wire format
// as Polyline.Encode.
func (p Polyline) MarshalBinary() ([]byte, error) {
	return p.AppendBinary(nil)
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler using the same wire
// format as Polyline.Decode, rejecting any trailing bytes. The receiver is left
// unchanged if an error is returned.
func (p *Polyline) UnmarshalBinary(data []byte) error {
	if p == nil {
		return errors.New("s2: UnmarshalBinary on nil *Polyline")
	}
	var tmp Polyline
	if err := unmarshalBinary(data, "Polyline", tmp.Decode); err != nil {
		return err
	}
	*p = tmp
	return nil
}
