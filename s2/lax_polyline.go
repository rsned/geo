// Copyright 2023 Google Inc. All rights reserved.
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

// Shape interface enforcement.
var (
	_ Shape = (*LaxPolyline)(nil)
	_ Shape = (*LaxClosedPolyline)(nil)
)

// LaxPolyline represents a polyline. It is similar to Polyline except
// that adjacent vertices are allowed to be identical or antipodal, and
// the representation is slightly more compact.
//
// Polylines may have any number of vertices, but note that polylines with
// fewer than 2 vertices do not define any edges. (To create a polyline
// consisting of a single degenerate edge, either repeat the same vertex twice
// or use LaxClosedPolyline.)
type LaxPolyline struct {
	vertices []Point
}

// LaxPolylineFromPoints constructs a LaxPolyline from the given points,
// copying the slice.
func LaxPolylineFromPoints(vertices []Point) *LaxPolyline {
	return &LaxPolyline{
		vertices: append([]Point(nil), vertices...),
	}
}

// LaxPolylineFromPolyline converts the given Polyline into a LaxPolyline,
// copying its vertices.
func LaxPolylineFromPolyline(p Polyline) *LaxPolyline {
	return LaxPolylineFromPoints(p)
}

// NumVertices returns the number of vertices in this polyline.
func (l *LaxPolyline) NumVertices() int { return len(l.vertices) }

// Vertex returns the i-th vertex of this polyline.
func (l *LaxPolyline) Vertex(i int) Point { return l.vertices[i] }

// NumEdges returns the number of edges in this shape.
func (l *LaxPolyline) NumEdges() int { return max(0, len(l.vertices)-1) }

// Edge returns endpoints for the given edge index.
func (l *LaxPolyline) Edge(e int) Edge { return Edge{l.vertices[e], l.vertices[e+1]} }

// ReferencePoint returns a non-contained reference point since polylines have no interior.
func (l *LaxPolyline) ReferencePoint() ReferencePoint { return OriginReferencePoint(false) }

// NumChains reports the number of contiguous edge chains in this polyline (0 or 1).
func (l *LaxPolyline) NumChains() int { return min(1, l.NumEdges()) }

// Chain returns the i-th edge chain in this shape.
func (l *LaxPolyline) Chain(i int) Chain { return Chain{0, l.NumEdges()} }

// ChainEdge returns the j-th edge of the i-th edge chain.
func (l *LaxPolyline) ChainEdge(i, j int) Edge { return Edge{l.vertices[j], l.vertices[j+1]} }

// ChainPosition returns the chain position for edge e.
func (l *LaxPolyline) ChainPosition(e int) ChainPosition { return ChainPosition{0, e} }

// Dimension returns 1 for polyline geometry.
func (l *LaxPolyline) Dimension() int { return 1 }

// IsEmpty reports whether this shape contains no edges.
func (l *LaxPolyline) IsEmpty() bool { return defaultShapeIsEmpty(l) }

// IsFull reports whether this shape contains all points on the sphere (always false).
func (l *LaxPolyline) IsFull() bool { return defaultShapeIsFull(l) }

func (l *LaxPolyline) typeTag() typeTag  { return typeTagLaxPolyline }
func (l *LaxPolyline) privateInterface() {}

// LaxClosedPolyline is like LaxPolyline except that the last vertex is
// implicitly joined to the first. It is also like LaxLoop except that it does
// not have an interior (which makes it more efficient to index).
//
// Closed polylines may have any number of vertices, including 0, 1, or 2.
// A one-vertex closed polyline defines a single degenerate edge consisting of
// that point. Adjacent vertices are allowed to be identical or antipodal.
type LaxClosedPolyline struct {
	vertices []Point
}

// LaxClosedPolylineFromPoints constructs a LaxClosedPolyline from the given
// points, copying the slice.
func LaxClosedPolylineFromPoints(vertices []Point) *LaxClosedPolyline {
	return &LaxClosedPolyline{
		vertices: append([]Point(nil), vertices...),
	}
}

// LaxClosedPolylineFromLoop constructs a LaxClosedPolyline from the given Loop,
// copying its vertices. A nil, empty, or full loop produces a closed polyline
// with 0 vertices and 0 edges.
func LaxClosedPolylineFromLoop(loop *Loop) *LaxClosedPolyline {
	if loop == nil || loop.IsEmpty() || loop.IsFull() {
		return &LaxClosedPolyline{}
	}
	return LaxClosedPolylineFromPoints(loop.vertices)
}

// NumVertices returns the number of vertices in this closed polyline.
func (l *LaxClosedPolyline) NumVertices() int { return len(l.vertices) }

// Vertex returns the i-th vertex of this closed polyline.
func (l *LaxClosedPolyline) Vertex(i int) Point { return l.vertices[i] }

// NumEdges returns the number of edges in this shape.
func (l *LaxClosedPolyline) NumEdges() int { return len(l.vertices) }

// Edge returns endpoints for the given edge index, wrapping the last vertex to the first.
func (l *LaxClosedPolyline) Edge(e int) Edge {
	e1 := e + 1
	if e1 == len(l.vertices) {
		e1 = 0
	}
	return Edge{l.vertices[e], l.vertices[e1]}
}

// ReferencePoint returns a non-contained reference point since closed polylines have no interior.
func (l *LaxClosedPolyline) ReferencePoint() ReferencePoint { return OriginReferencePoint(false) }

// NumChains reports the number of contiguous edge chains in this closed polyline (0 or 1).
func (l *LaxClosedPolyline) NumChains() int { return min(1, len(l.vertices)) }

// Chain returns the i-th edge chain in this shape.
func (l *LaxClosedPolyline) Chain(i int) Chain { return Chain{0, len(l.vertices)} }

// ChainEdge returns the j-th edge of the i-th edge chain.
func (l *LaxClosedPolyline) ChainEdge(i, j int) Edge {
	k := j + 1
	if k == len(l.vertices) {
		k = 0
	}
	return Edge{l.vertices[j], l.vertices[k]}
}

// ChainPosition returns the chain position for edge e.
func (l *LaxClosedPolyline) ChainPosition(e int) ChainPosition { return ChainPosition{0, e} }

// Dimension returns 1 for polyline geometry.
func (l *LaxClosedPolyline) Dimension() int { return 1 }

// IsEmpty reports whether this shape contains no edges.
func (l *LaxClosedPolyline) IsEmpty() bool { return defaultShapeIsEmpty(l) }

// IsFull reports whether this shape contains all points on the sphere (always false).
func (l *LaxClosedPolyline) IsFull() bool { return defaultShapeIsFull(l) }

func (l *LaxClosedPolyline) typeTag() typeTag  { return typeTagNone }
func (l *LaxClosedPolyline) privateInterface() {}

// TODO(roberts):
// Add Encode/Decode support
// Add EncodedLaxPolyline type
