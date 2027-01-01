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
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/golang/geo/r3"
)

func TestEdgeCrosserCrossings(t *testing.T) {
	na1 := math.Nextafter(1, 0)
	na2 := math.Nextafter(1, 2)

	tests := []struct {
		msg          string
		a, b, c, d   Point
		robust       Crossing
		edgeOrVertex bool
	}{
		{
			msg:          "two regular edges that cross",
			a:            Point{r3.Vector{X: 1, Y: 2, Z: 1}},
			b:            Point{r3.Vector{X: 1, Y: -3, Z: 0.5}},
			c:            Point{r3.Vector{X: 1, Y: -0.5, Z: -3}},
			d:            Point{r3.Vector{X: 0.1, Y: 0.5, Z: 3}},
			robust:       Cross,
			edgeOrVertex: true,
		},
		{
			msg:          "two regular edges that intersect antipodal points",
			a:            Point{r3.Vector{X: 1, Y: 2, Z: 1}},
			b:            Point{r3.Vector{X: 1, Y: -3, Z: 0.5}},
			c:            Point{r3.Vector{X: -1, Y: 0.5, Z: 3}},
			d:            Point{r3.Vector{X: -0.1, Y: -0.5, Z: -3}},
			robust:       DoNotCross,
			edgeOrVertex: false,
		},
		{
			msg:          "two edges on the same great circle that start at antipodal points",
			a:            Point{r3.Vector{X: 0, Y: 0, Z: -1}},
			b:            Point{r3.Vector{X: 0, Y: 1, Z: 0}},
			c:            Point{r3.Vector{X: 0, Y: 0, Z: 1}},
			d:            Point{r3.Vector{X: 0, Y: 1, Z: 1}},
			robust:       DoNotCross,
			edgeOrVertex: false,
		},
		{
			msg:          "two edges that cross where one vertex is the OriginPoint",
			a:            Point{r3.Vector{X: 1, Y: 0, Z: 0}},
			b:            OriginPoint(),
			c:            Point{r3.Vector{X: 1, Y: -0.1, Z: 1}},
			d:            Point{r3.Vector{X: 1, Y: 1, Z: -0.1}},
			robust:       Cross,
			edgeOrVertex: true,
		},
		{
			msg:          "two edges that intersect antipodal points where one vertex is the OriginPoint",
			a:            Point{r3.Vector{X: 1, Y: 0, Z: 0}},
			b:            OriginPoint(),
			c:            Point{r3.Vector{X: 1, Y: 0.1, Z: -1}},
			d:            Point{r3.Vector{X: 1, Y: 1, Z: -0.1}},
			robust:       DoNotCross,
			edgeOrVertex: false,
		},
		{
			msg:          "two edges that cross antipodal points",
			a:            Point{r3.Vector{X: 1, Y: 0, Z: 0}},
			b:            Point{r3.Vector{X: 0, Y: 1, Z: 0}},
			c:            Point{r3.Vector{X: 0, Y: 0, Z: -1}},
			d:            Point{r3.Vector{X: -1, Y: -1, Z: 1}},
			robust:       DoNotCross,
			edgeOrVertex: false,
		},
		{
			// The Ortho() direction is (-4,0,2) and edge CD
			// is further CCW around (2,3,4) than AB.
			msg:          "two edges that share an endpoint",
			a:            Point{r3.Vector{X: 2, Y: 3, Z: 4}},
			b:            Point{r3.Vector{X: -1, Y: 2, Z: 5}},
			c:            Point{r3.Vector{X: 7, Y: -2, Z: 3}},
			d:            Point{r3.Vector{X: 2, Y: 3, Z: 4}},
			robust:       MaybeCross,
			edgeOrVertex: false,
		},
		{
			// The edge AB is approximately in the x=y plane, while CD is approximately
			// perpendicular to it and ends exactly at the x=y plane.
			msg:          "two edges that barely cross near the middle of one edge",
			a:            Point{r3.Vector{X: 1, Y: 1, Z: 1}},
			b:            Point{r3.Vector{X: 1, Y: na1, Z: -1}},
			c:            Point{r3.Vector{X: 11, Y: -12, Z: -1}},
			d:            Point{r3.Vector{X: 10, Y: 10, Z: 1}},
			robust:       Cross,
			edgeOrVertex: true,
		},
		{
			msg:          "two edges that barely cross near the middle separated by a distance of about 1e-15",
			a:            Point{r3.Vector{X: 1, Y: 1, Z: 1}},
			b:            Point{r3.Vector{X: 1, Y: na2, Z: -1}},
			c:            Point{r3.Vector{X: 1, Y: -1, Z: 0}},
			d:            Point{r3.Vector{X: 1, Y: 1, Z: 0}},
			robust:       DoNotCross,
			edgeOrVertex: false,
		},
		{
			// This example cannot be handled using regular float64
			// arithmetic due to floating-point underflow.
			msg:          "two edges that barely cross each other near the end of both edges",
			a:            Point{r3.Vector{X: 0, Y: 0, Z: 1}},
			b:            Point{r3.Vector{X: 2, Y: -1e-323, Z: 1}},
			c:            Point{r3.Vector{X: 1, Y: -1, Z: 1}},
			d:            Point{r3.Vector{X: 1e-323, Y: 0, Z: 1}},
			robust:       Cross,
			edgeOrVertex: true,
		},
		{
			msg:          "two edges that barely cross each other near the end separated by a distance of about 1e-640",
			a:            Point{r3.Vector{X: 0, Y: 0, Z: 1}},
			b:            Point{r3.Vector{X: 2, Y: 1e-323, Z: 1}},
			c:            Point{r3.Vector{X: 1, Y: -1, Z: 1}},
			d:            Point{r3.Vector{X: 1e-323, Y: 0, Z: 1}},
			robust:       DoNotCross,
			edgeOrVertex: false,
		},
		{
			msg: "two edges that barely cross each other near the middle of one edge",
			// Computing the exact determinant of some of the triangles in this test
			// requires more than 2000 bits of precision.
			a:            Point{r3.Vector{X: 1, Y: -1e-323, Z: -1e-323}},
			b:            Point{r3.Vector{X: 1e-323, Y: 1, Z: 1e-323}},
			c:            Point{r3.Vector{X: 1, Y: -1, Z: 1e-323}},
			d:            Point{r3.Vector{X: 1, Y: 1, Z: 0}},
			robust:       Cross,
			edgeOrVertex: true,
		},
		{
			msg:          "two edges that barely cross each other near the middle separated by a distance of about 1e-640",
			a:            Point{r3.Vector{X: 1, Y: 1e-323, Z: -1e-323}},
			b:            Point{r3.Vector{X: -1e-323, Y: 1, Z: 1e-323}},
			c:            Point{r3.Vector{X: 1, Y: -1, Z: 1e-323}},
			d:            Point{r3.Vector{X: 1, Y: 1, Z: 0}},
			robust:       DoNotCross,
			edgeOrVertex: false,
		},
	}

	for _, test := range tests {
		// just normalize them once
		a := Point{test.a.Normalize()}
		b := Point{test.b.Normalize()}
		c := Point{test.c.Normalize()}
		d := Point{test.d.Normalize()}
		testCrossing(t, test.msg, a, b, c, d, test.robust, test.edgeOrVertex)
		testCrossing(t, test.msg, b, a, c, d, test.robust, test.edgeOrVertex)
		testCrossing(t, test.msg, a, b, d, c, test.robust, test.edgeOrVertex)
		testCrossing(t, test.msg, b, a, d, c, test.robust, test.edgeOrVertex)

		// test degenerate cases
		testCrossing(t, test.msg, a, a, c, d, DoNotCross, false)
		testCrossing(t, test.msg, a, b, c, c, DoNotCross, false)
		testCrossing(t, test.msg, a, a, c, c, DoNotCross, false)

		testCrossing(t, test.msg, a, b, a, b, MaybeCross, true)
		testCrossing(t, test.msg, c, d, a, b, test.robust, test.edgeOrVertex != (test.robust == MaybeCross))
	}
}

func testCrossing(t *testing.T, msg string, a, b, c, d Point, robust Crossing, edgeOrVertex bool) {
	// Modify the expected result if two vertices from different edges match.
	if a == c || a == d || b == c || b == d {
		robust = MaybeCross
	}

	input := fmt.Sprintf("%s: a: %v, b: %v, c: %v, d: %v", msg, a, b, c, d)

	crosser := NewChainEdgeCrosser(a, b, c)
	if got, want := crosser.ChainCrossingSign(d), robust; got != want {
		t.Errorf("%v, ChainCrossingSign(d) = %d, want %d", input, got, want)
	}
	if got, want := crosser.ChainCrossingSign(c), robust; got != want {
		t.Errorf("%v, ChainCrossingSign(c) = %d, want %d", input, got, want)
	}
	if got, want := crosser.CrossingSign(d, c), robust; got != want {
		t.Errorf("%v, CrossingSign(d, c) = %d, want %d", input, got, want)
	}
	if got, want := crosser.CrossingSign(c, d), robust; got != want {
		t.Errorf("%v, CrossingSign(c, d) = %d, want %d", input, got, want)
	}

	crosser.RestartAt(c)
	if got, want := crosser.EdgeOrVertexChainCrossing(d), edgeOrVertex; got != want {
		t.Errorf("%v, EdgeOrVertexChainCrossing(d) = %t, want %t", input, got, want)
	}
	if got, want := crosser.EdgeOrVertexChainCrossing(c), edgeOrVertex; got != want {
		t.Errorf("%v, EdgeOrVertexChainCrossing(c) = %t, want %t", input, got, want)
	}
	if got, want := crosser.EdgeOrVertexCrossing(d, c), edgeOrVertex; got != want {
		t.Errorf("%v, EdgeOrVertexCrossing(d, c) = %t, want %t", input, got, want)
	}
	if got, want := crosser.EdgeOrVertexCrossing(c, d), edgeOrVertex; got != want {
		t.Errorf("%v, EdgeOrVertexCrossing(c, d) = %t, want %t", input, got, want)
	}
}

// TODO(roberts): Differences from C++:
// TestEdgeCrosserCollinearEdgesThatDontTouch
// TestEdgeCrosserCoincidentZeroLengthEdgesThatDontTouch

func BenchmarkCrossingSign(b *testing.B) {
	a, c := parsePoint("0:-1"), parsePoint("-1:0")
	bb, d := parsePoint("0:1"), parsePoint("1:0")
	b.ReportAllocs()
	for b.Loop() {
		CrossingSign(a, bb, c, d)
	}
}

func BenchmarkEdgeOrVertexCrossing(b *testing.B) {
	a, c := parsePoint("0:-1"), parsePoint("-1:0")
	bb, d := parsePoint("0:1"), parsePoint("1:0")
	b.ReportAllocs()
	for b.Loop() {
		EdgeOrVertexCrossing(a, bb, c, d)
	}
}

func BenchmarkEdgeCrosserChainCrossingSign(b *testing.B) {
	a, bb := parsePoint("0:-1"), parsePoint("0:1")
	chain := parsePoints("-1:0, 1:0, -1:0.5, 1:0.5, -1:-0.5, 1:-0.5")
	b.ReportAllocs()
	for b.Loop() {
		crosser := NewChainEdgeCrosser(a, bb, chain[0])
		for _, p := range chain[1:] {
			crosser.ChainCrossingSign(p)
		}
	}
}

func BenchmarkEdgeCrosserConstruct(b *testing.B) {
	const batchSize = 256
	rng := rand.New(rand.NewSource(1))
	pts := make([]Point, batchSize)
	for i := range pts {
		pts[i] = randomPoint(rng)
	}

	b.Run("case=EdgeCrosser", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			NewEdgeCrosser(pts[i&(batchSize-1)], pts[(i+1)&(batchSize-1)])
			i++
		}
	})

	b.Run("case=ChainEdgeCrosser", func(b *testing.B) {
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			NewChainEdgeCrosser(pts[i&(batchSize-1)], pts[(i+1)&(batchSize-1)], pts[(i+2)&(batchSize-1)])
			i++
		}
	})
}

func BenchmarkEdgeCrosserCrossingSign(b *testing.B) {
	// Ring buffer size matches C++ s2edge_crosser_test.cc (kNumPoints = 400).
	const numPoints = 400
	for _, kind := range []string{"0pct", "25pct", "collinear"} {
		b.Run("case="+kind, func(b *testing.B) {
			a, bb, pts := makeBenchmarkEdgeCrosserChain(kind, numPoints)
			crosser := NewEdgeCrosser(a, bb)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				next := i + 1
				if next == numPoints {
					next = 0
				}
				crosser.CrossingSign(pts[i], pts[next])
				i = next
			}
		})
	}

	b.Run("case=disconnected", func(b *testing.B) {
		// Disconnected edges (c != prev d) force RestartAt on every call.
		a, bb, pts := makeBenchmarkEdgeCrosserChain("25pct", numPoints)
		crosser := NewEdgeCrosser(a, bb)
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			c := pts[i]
			d := pts[(i+3)%numPoints]
			crosser.CrossingSign(c, d)
			i += 2
			if i >= numPoints {
				i -= numPoints
			}
		}
	})
}

func BenchmarkEdgeCrosserChain(b *testing.B) {
	const numPoints = 400
	for _, kind := range []string{"0pct", "25pct", "collinear"} {
		b.Run("case="+kind, func(b *testing.B) {
			a, bb, pts := makeBenchmarkEdgeCrosserChain(kind, numPoints)
			crosser := NewChainEdgeCrosser(a, bb, pts[0])
			b.ReportAllocs()
			i := 1
			for b.Loop() {
				crosser.ChainCrossingSign(pts[i])
				i++
				if i == numPoints {
					i = 0
				}
			}
		})
	}
}

func BenchmarkEdgeCrosserEdgeOrVertexChainCrossing(b *testing.B) {
	const numPoints = 400
	for _, kind := range []string{"0pct", "25pct", "sharedVertex"} {
		b.Run("case="+kind, func(b *testing.B) {
			a, bb, pts := makeBenchmarkEdgeCrosserChain(kind, numPoints)
			crosser := NewChainEdgeCrosser(a, bb, pts[0])
			b.ReportAllocs()
			i := 1
			for b.Loop() {
				crosser.EdgeOrVertexChainCrossing(pts[i])
				i++
				if i == numPoints {
					i = 0
				}
			}
		})
	}
}

func makeBenchmarkEdgeCrosserChain(kind string, n int) (a, b Point, pts []Point) {
	pts = make([]Point, n)
	switch kind {
	case "0pct":
		// Fixed edge near north pole; chain entirely in southern hemisphere.
		a = PointFromLatLng(LatLngFromDegrees(80, -10))
		b = PointFromLatLng(LatLngFromDegrees(80, 10))
		for i := range n {
			lat := -40 + 10*math.Sin(float64(i)*0.3)
			lng := -180 + 360*float64(i)/float64(n)
			pts[i] = PointFromLatLng(LatLngFromDegrees(lat, lng))
		}
	case "25pct":
		// Fixed edge along the equator; chain crosses back and forth across AB
		// roughly 25% of steps and stays on one side for the rest.
		a = PointFromLatLng(LatLngFromDegrees(0, -30))
		b = PointFromLatLng(LatLngFromDegrees(0, 30))
		for i := range n {
			lng := -25 + 50*float64(i%20)/19.0
			lat := 5.0
			if (i/4)%2 == 1 {
				lat = -5.0
			}
			pts[i] = PointFromLatLng(LatLngFromDegrees(lat, lng))
		}
	case "collinear":
		// Fixed edge and chain both on the equator, mostly disjoint so the
		// outward-tangent separation and exact fallback paths are exercised.
		a = PointFromLatLng(LatLngFromDegrees(0, -10))
		b = PointFromLatLng(LatLngFromDegrees(0, 10))
		for i := range n {
			lng := 20 + 60*float64(i)/float64(n)
			if i%8 == 0 {
				lng = -5 + 10*float64((i/8)%4)/3.0
			}
			pts[i] = PointFromLatLng(LatLngFromDegrees(0, lng))
		}
	case "sharedVertex":
		// Chain periodically visits endpoints A and B to trigger MaybeCross / VertexCrossing.
		a = PointFromLatLng(LatLngFromDegrees(0, -20))
		b = PointFromLatLng(LatLngFromDegrees(0, 20))
		for i := range n {
			switch i % 4 {
			case 0:
				pts[i] = a
			case 2:
				pts[i] = b
			default:
				lat := 10.0
				if i%8 > 4 {
					lat = -10.0
				}
				pts[i] = PointFromLatLng(LatLngFromDegrees(lat, -15+30*float64(i%16)/15.0))
			}
		}
	default:
		panic("unknown benchmark edge crosser chain kind: " + kind)
	}
	return a, b, pts
}
