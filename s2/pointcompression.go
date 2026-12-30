// Copyright 2017 Google Inc. All rights reserved.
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
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/golang/geo/r3"
)

// maxEncodedVertices is the maximum number of vertices, in a row, to be encoded or decoded.
// On decode, this defends against malicious encodings that try and have us exceed RAM.
const maxEncodedVertices = 50000000

func decodePointsLossless(d *decoder, n int) []Point {
	points := make([]Point, 0, min(n, maxInitialDecodeCap))
	for range n {
		v := d.readUnitPoint()
		if d.err != nil {
			return nil
		}
		points = append(points, v)
	}
	return points
}

// xyzFaceSiTi represents the The XYZ and face,si,ti coordinates of a Point
// and, if this point is equal to the center of a Cell, the level of this cell
// (-1 otherwise). This is used for Loops and Polygons to store data in a more
// compressed format.
type xyzFaceSiTi struct {
	xyz    Point
	face   int
	si, ti uint32
	level  int
}

func appendFace(faces []faceRun, face int) []faceRun {
	if len(faces) == 0 || faces[len(faces)-1].face != face {
		return append(faces, faceRun{face, 1})
	}
	faces[len(faces)-1].count++
	return faces
}

// encodePointsCompressed encodes points into e using the following method:
// - decompose the points into (face, si, ti) tuples.
// - run-length encode the faces, combining face number and count into a
//
//	varint32. See the faceRun struct.
//
// - right shift the (si, ti) to remove the part that's constant for all cells
//
//	of level-k. The result is called the (pi, qi) space.
//
// - 2nd derivative encode the pi and qi sequences (linear prediction)
// - zig-zag encode all derivative values but the first, which cannot be
//
//	negative
//
// - interleave the zig-zag encoded values
// - encode the first interleaved value in a fixed length encoding
//
//	(varint would make this value larger)
//
// - encode the remaining interleaved values as varint64s, as the
//
//	derivative encoding should make the values small.
//
// In addition, provides a lossless method to compress a sequence of points even
// if some points are not the center of level-k cells. These points are stored
// exactly, using 3 float64 values, after the above encoded string,
// together with their index in the sequence (this leads to some redundancy - it
// is expected that only a small fraction of the points are not cell centers).
//
// To encode leaf cells, this requires 8 bytes for the first vertex plus
// an average of 3.8 bytes for each additional vertex, when computed on
// Google's geographic repository.
func encodePointsCompressed(e *encoder, vertices []xyzFaceSiTi, level int) {
	var faces []faceRun
	for _, v := range vertices {
		faces = appendFace(faces, v.face)
	}
	encodeFaces(e, faces)

	if len(vertices) > 0 {
		// Batch varints into a stack buffer to avoid per-vertex io.Writer
		// calls and heap escapes of temporary varint buffers.
		var chunk [512]byte
		pos := 0
		flush := func() {
			if e.err == nil && pos > 0 {
				_, e.err = e.w.Write(chunk[:pos])
			}
			pos = 0
		}

		// 2nd-order derivative coding inlined on the stack.
		// First point is written fixed-length without zigzag encoding since it cannot be negative.
		pi0 := int32(siTitoPiQi(vertices[0].si, level))
		qi0 := int32(siTitoPiQi(vertices[0].ti, level))
		interleaved := interleaveUint32(uint32(pi0), uint32(qi0))
		bytesRequired := (level + 7) / 8 * 2
		for range bytesRequired {
			chunk[pos] = uint8(interleaved)
			pos++
			interleaved >>= 8
		}

		var pi1, qi1 int32
		if len(vertices) > 1 {
			// Second point: 1st-order derivative (m == 1).
			pi := int32(siTitoPiQi(vertices[1].si, level))
			qi := int32(siTitoPiQi(vertices[1].ti, level))
			pi1 = pi - pi0
			pi0 = pi
			qi1 = qi - qi0
			qi0 = qi
			pos += binary.PutUvarint(chunk[pos:], interleaveUint32(zigzagEncode(pi1), zigzagEncode(qi1)))

			// Remaining points: 2nd-order derivative (m == 2).
			for _, v := range vertices[2:] {
				if pos+binary.MaxVarintLen64 > len(chunk) {
					flush()
				}
				pi := int32(siTitoPiQi(v.si, level))
				qi := int32(siTitoPiQi(v.ti, level))
				dp1 := pi - pi0
				pi0 = pi
				dp2 := dp1 - pi1
				pi1 = dp1
				dq1 := qi - qi0
				qi0 = qi
				dq2 := dq1 - qi1
				qi1 = dq1
				pos += binary.PutUvarint(chunk[pos:], interleaveUint32(zigzagEncode(dp2), zigzagEncode(dq2)))
			}
		}
		flush()
	}

	var offCenter []int
	for i, v := range vertices {
		if v.level != level {
			offCenter = append(offCenter, i)
		}
	}
	e.writeUvarint(uint64(len(offCenter)))
	for _, idx := range offCenter {
		e.writeUvarint(uint64(idx))
		e.writeFloat64(vertices[idx].xyz.X)
		e.writeFloat64(vertices[idx].xyz.Y)
		e.writeFloat64(vertices[idx].xyz.Z)
	}
}

type faceRun struct {
	face, count int
}

// decodeFaceRun decodes a single faceRun with count in [1, maxCount].
// maxCount must be positive.
func decodeFaceRun(d *decoder, maxCount int) faceRun {
	faceAndCount := d.readUvarint()
	if d.err != nil {
		return faceRun{}
	}
	count := faceAndCount / NumFaces
	if count == 0 {
		d.err = errors.New("non-positive count for face run")
		return faceRun{}
	}
	if count > uint64(maxCount) {
		d.err = fmt.Errorf("face run count %d exceeds remaining vertices %d", count, maxCount)
		return faceRun{}
	}
	return faceRun{
		face:  int(faceAndCount % NumFaces),
		count: int(count),
	}
}

func decodeFaces(numVertices int, d *decoder) []faceRun {
	var frs []faceRun
	for nparsed := 0; nparsed < numVertices; {
		fr := decodeFaceRun(d, numVertices-nparsed)
		if d.err != nil {
			return nil
		}
		frs = append(frs, fr)
		nparsed += fr.count
	}
	return frs
}

// encodeFaceRun encodes each faceRun as a varint64 with value NumFaces * count + face.
func encodeFaceRun(e *encoder, fr faceRun) {
	// It isn't necessary to encode the number of faces left for the last run,
	// but since this would only help if there were more than 21 faces, it will
	// be a small overall savings, much smaller than the bound encoding.
	coded := NumFaces*uint64(fr.count) + uint64(fr.face)
	e.writeUvarint(coded)
}

func encodeFaces(e *encoder, frs []faceRun) {
	for _, fr := range frs {
		encodeFaceRun(e, fr)
	}
}

type facesIterator struct {
	faces []faceRun
	// How often have we yet shown the current face?
	numCurrentFaceShown int
	curFace             int
}

func (fi *facesIterator) next() (ok bool) {
	if len(fi.faces) == 0 {
		return false
	}
	fi.curFace = fi.faces[0].face
	fi.numCurrentFaceShown++

	// Advance fs if needed.
	if fi.faces[0].count <= fi.numCurrentFaceShown {
		fi.faces = fi.faces[1:]
		fi.numCurrentFaceShown = 0
	}

	return true
}

var errVarintOverflow = errors.New("binary: varint overflows a 64-bit integer")

// readUvarintBytesReader decodes an unsigned varint directly from a *bytes.Reader
// without io.ByteReader interface dispatch on every byte.
func readUvarintBytesReader(r *bytes.Reader) (uint64, error) {
	var x uint64
	var s uint
	for i := range binary.MaxVarintLen64 {
		b, err := r.ReadByte()
		if err != nil {
			if i > 0 && err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return x, err
		}
		if b < 0x80 {
			if i == binary.MaxVarintLen64-1 && b > 1 {
				return x, errVarintOverflow
			}
			return x | uint64(b)<<s, nil
		}
		x |= uint64(b&0x7f) << s
		s += 7
	}
	return x, errVarintOverflow
}

// readUvarintBytesBuffer decodes an unsigned varint directly from a *bytes.Buffer
// without io.ByteReader interface dispatch on every byte.
func readUvarintBytesBuffer(r *bytes.Buffer) (uint64, error) {
	var x uint64
	var s uint
	for i := range binary.MaxVarintLen64 {
		b, err := r.ReadByte()
		if err != nil {
			if i > 0 && err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return x, err
		}
		if b < 0x80 {
			if i == binary.MaxVarintLen64-1 && b > 1 {
				return x, errVarintOverflow
			}
			return x | uint64(b)<<s, nil
		}
		x |= uint64(b&0x7f) << s
		s += 7
	}
	return x, errVarintOverflow
}

// facePiQiToUnitPoint converts a (face, pi, qi) coordinate at the given level
// (with precomputed invScale = 1 / 2^level) directly to a unit-length Point.
func facePiQiToUnitPoint(face int, pi, qi uint32, invScale float64) Point {
	s := (float64(pi) + 0.5) * invScale
	var u float64
	if s >= 0.5 {
		u = (1.0 / 3.0) * (4*s*s - 1)
	} else {
		t := 1 - s
		u = (1.0 / 3.0) * (1 - 4*t*t)
	}
	st := (float64(qi) + 0.5) * invScale
	var v float64
	if st >= 0.5 {
		v = (1.0 / 3.0) * (4*st*st - 1)
	} else {
		t := 1 - st
		v = (1.0 / 3.0) * (1 - 4*t*t)
	}
	// Compute p in face (X, Y, Z) order so the squared-norm summation matches
	// r3.Vector.Normalize() bit-for-bit across all 6 faces (preserving exact
	// cell-center detection in xyzToFaceSiTi on re-encode).
	p := faceUVToXYZ(face, u, v)
	invNorm := 1.0 / math.Sqrt(p.X*p.X+p.Y*p.Y+p.Z*p.Z)
	return Point{r3.Vector{X: invNorm * p.X, Y: invNorm * p.Y, Z: invNorm * p.Z}}
}

func decodePointsCompressed(d *decoder, level int, n int) []Point {
	faces := decodeFaces(n, d)
	if d.err != nil {
		return nil
	}

	points := make([]Point, 0, min(n, maxInitialDecodeCap))
	if n > 0 {
		// 2^-level is an exact power of 2 in IEEE-754 float64, so multiplying
		// by invScale is bit-identical to dividing by 2^level.
		invScale := 1.0 / float64(uint64(1)<<uint(level))

		// Concrete reader fast paths avoid per-byte io.ByteReader interface calls.
		br, isBytesReader := d.r.(*bytes.Reader)
		bb, isBytesBuffer := d.r.(*bytes.Buffer)

		// Decode vertex 0 (fixed-length little-endian, no zigzag).
		bytesToRead := (level + 7) / 8 * 2
		var interleaved uint64
		for i := range bytesToRead {
			rr := d.readUint8()
			interleaved |= uint64(rr) << uint(i*8)
		}
		if d.err != nil {
			return nil
		}
		piCoded, qiCoded := deinterleaveUint32(interleaved)
		pi0 := int32(piCoded)
		qi0 := int32(qiCoded)
		var pi1, qi1 int32

		first := true
		for _, fr := range faces {
			count := fr.count
			face := fr.face
			if first {
				first = false
				points = append(points, facePiQiToUnitPoint(face, uint32(pi0), uint32(qi0), invScale))
				count--
			}
			for range count {
				var code uint64
				if isBytesReader {
					code, d.err = readUvarintBytesReader(br)
				} else if isBytesBuffer {
					code, d.err = readUvarintBytesBuffer(bb)
				} else {
					code = d.readUvarint()
				}
				if d.err != nil {
					return nil
				}
				piZigzag, qiZigzag := deinterleaveUint32(code)
				pi1 += zigzagDecode(piZigzag)
				pi0 += pi1
				qi1 += zigzagDecode(qiZigzag)
				qi0 += qi1
				points = append(points, facePiQiToUnitPoint(face, uint32(pi0), uint32(qi0), invScale))
			}
		}
	}

	numOffCenter := d.readUvarint()
	if d.err != nil {
		return nil
	}
	if numOffCenter > uint64(len(points)) {
		d.err = fmt.Errorf("numOffCenter = %d, should be at most len(target) = %d", numOffCenter, len(points))
		return nil
	}
	for range numOffCenter {
		idx := d.readUvarint()
		if d.err != nil {
			return nil
		}
		if idx >= uint64(len(points)) {
			d.err = fmt.Errorf("off center index = %d, should be < len(target) = %d", idx, len(points))
			return nil
		}
		v := d.readUnitPoint()
		if d.err != nil {
			return nil
		}
		points[idx] = v
	}
	return points
}

func zigzagEncode(x int32) uint32 {
	return (uint32(x) << 1) ^ uint32(x>>31)
}

func zigzagDecode(x uint32) int32 {
	return int32((x >> 1) ^ uint32((int32(x&1)<<31)>>31))
}

// We introduce a new coordinate system (pi, qi), which is (si, ti)
// with the bits that are constant for cells of that level shifted
// off to the right.
// si = round(s * 2^31)
// pi = si >> (31 - level)
//    = floor(s * 2^level)
// If the point has been snapped to the level, the bits that are
// shifted off will be a 1 in the msb, then 0s after that, so the
// fractional part discarded by the cast is (close to) 0.5.

// stToPiQi returns the value transformed to the PiQi coordinate space.
func stToPiQi(s float64, level uint) uint32 {
	return uint32(s * float64(int(1)<<level))
}

// siTitoPiQi returns the value transformed into the PiQi coordinate space.
// The first point is encoded using level bits per coordinate, so we clamp si
// to the range [0, 2**level - 1] before trying to encode it. This is okay
// because if si == maxSiTi, then it is not a cell center anyway and will be
// encoded separately as an off-center point.
func siTitoPiQi(siTi uint32, level int) uint32 {
	s := uint(siTi)
	const max = maxSiTi - 1
	if s > max {
		s = max
	}

	return uint32(s >> (MaxLevel + 1 - uint(level)))
}
