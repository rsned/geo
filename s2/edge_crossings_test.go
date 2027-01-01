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
	"math"
	"math/rand"
	"testing"

	"github.com/golang/geo/s1"
)

// The various Crossing methods are tested via s2edge_crosser_test

// testIntersectionExact is a helper for the tests to return a positively
// oriented intersection Point of the two line segments (a0,a1) and (b0,b1).
func testIntersectionExact(a0, a1, b0, b1 Point) Point {
	x := intersectionExact(a0, a1, b0, b1)
	if x.Dot((a0.Add(a1.Vector)).Add(b0.Add(b1.Vector))) < 0 {
		x = Point{x.Mul(-1)}
	}
	return x
}

var distanceAbsError = s1.Angle(3 * machineEpsilon64)

func TestEdgeutilIntersectionError(t *testing.T) {
	// We repeatedly construct two edges that cross near a random point "p", and
	// measure the distance from the actual intersection point "x" to the
	// exact intersection point and also to the edges.

	var maxPointDist, maxEdgeDist s1.Angle
	for range 5000 {
		// We construct two edges AB and CD that intersect near "p".  The angle
		// between AB and CD (expressed as a slope) is chosen randomly between
		// 1e-15 and 1e15 such that its logarithm is uniformly distributed.
		// Similarly, two edge lengths approximately between 1e-15 and 1 are
		// chosen.  The edge endpoints are chosen such that they are often very
		// close to the other edge (i.e., barely crossing).  Taken together this
		// ensures that we test both long and very short edges that intersect at
		// both large and very small angles.
		//
		// Sometimes the edges we generate will not actually cross, in which case
		// we simply try again.
		f := randomFrame()
		p := f.col(0)
		d1 := f.col(1)
		d2 := f.col(2)

		slope := 1e-15 * math.Pow(1e30, randomFloat64())
		d2 = Point{d1.Add(d2.Mul(slope)).Normalize()}
		var a, b, c, d Point

		// Find a pair of segments that cross.
		for {
			abLen := math.Pow(1e-15, randomFloat64())
			cdLen := math.Pow(1e-15, randomFloat64())
			aFraction := math.Pow(1e-5, randomFloat64())
			if oneIn(2) {
				aFraction = 1 - aFraction
			}
			cFraction := math.Pow(1e-5, randomFloat64())
			if oneIn(2) {
				cFraction = 1 - cFraction
			}
			a = Point{p.Sub(d1.Mul(aFraction * abLen)).Normalize()}
			b = Point{p.Add(d1.Mul((1 - aFraction) * abLen)).Normalize()}
			c = Point{p.Sub(d2.Mul(cFraction * cdLen)).Normalize()}
			d = Point{p.Add(d2.Mul((1 - cFraction) * cdLen)).Normalize()}
			if NewEdgeCrosser(a, b).CrossingSign(c, d) == Cross {
				break
			}
		}

		// Each constructed edge should be at most 1.5 * machineEpsilon64 away from the
		// original point P.
		if got, want := DistanceFromSegment(p, a, b), s1.Angle(1.5*machineEpsilon64)+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v, want %v", p, a, b, got, want)
		}
		if got, want := DistanceFromSegment(p, c, d), s1.Angle(1.5*machineEpsilon64)+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v, want %v", p, c, d, got, want)
		}

		// Verify that the expected intersection point is close to both edges and
		// also close to the original point P. (It might not be very close to P
		// if the angle between the edges is very small.)
		expected := testIntersectionExact(a, b, c, d)
		if got, want := DistanceFromSegment(expected, a, b), s1.Angle(3*machineEpsilon64)+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v, want %v", expected, a, b, got, want)
		}
		if got, want := DistanceFromSegment(expected, c, d), s1.Angle(3*machineEpsilon64)+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v, want %v", expected, c, d, got, want)
		}
		if got, want := expected.Distance(p), s1.Angle(3*machineEpsilon64/slope)+intersectionError; got > want {
			t.Errorf("%v.Distance(%v) = %v, want %v", expected, p, got, want)
		}

		// Now we actually test the Intersection() method.
		actual := Intersection(a, b, c, d)
		distAB := DistanceFromSegment(actual, a, b)
		distCD := DistanceFromSegment(actual, c, d)
		pointDist := expected.Distance(actual)
		if got, want := distAB, intersectionError+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v want <= %v", actual, a, b, got, want)
		}
		if got, want := distCD, intersectionError+distanceAbsError; got > want {
			t.Errorf("DistanceFromSegment(%v, %v, %v) = %v want <= %v", actual, c, d, got, want)
		}
		if got, want := pointDist, intersectionError; got > want {
			t.Errorf("%v.Distance(%v) = %v want <= %v", expected, actual, got, want)
		}
		maxEdgeDist = max(maxEdgeDist, distAB, distCD)
		maxPointDist = max(maxPointDist, pointDist)
	}
}

func TestAngleContainsVertex(t *testing.T) {
	a := PointFromCoords(1, 0, 0)
	b := PointFromCoords(0, 1, 0)
	refB := b.referenceDir()

	// Degenerate angle ABA.
	if AngleContainsVertex(a, b, a) {
		t.Errorf("AngleContainsVertex(%v, %v, %v = true, want false", a, b, a)
	}

	// An angle where A == referenceDir(B).
	if !AngleContainsVertex(refB, b, a) {
		t.Errorf("AngleContainsVertex(%v, %v, %v = false, want true", refB, b, a)
	}

	// An angle where C == referenceDir(B).
	if AngleContainsVertex(a, b, refB) {
		t.Errorf("AngleContainsVertex(%v, %v, %v = true, want false", a, b, refB)
	}

	// Verify that when a set of polygons tile the region around the vertex,
	// exactly one of those polygons contains the vertex.
	loop := RegularLoop(b, s1.Angle(10)*s1.Degree, 10)
	count := 0
	for i, v := range loop.Vertices() {
		if AngleContainsVertex(loop.Vertex(i+1), b, v) {
			count++
		}
	}
	if count != 1 {
		t.Errorf("with a set of polygons tiled around a vertex, only one should contain the vertex, got %d", count)
	}
}

// TODO(roberts): Differences from C++:
// func TestEdgeCrossingsRobustCrossProdCoverage(t* testing.T)
// func TestEdgeCrossingsSymbolicCrossProdConsistentWithSign(t* testing.T)
// func TestEdgeCrossingsRobustCrossProdMagnitude(t* testing.T)
// func TestEdgeCrossingsRobustCrossProdError(t* testing.T)
// func TestEdgeCrossingsIntersectionError(t* testing.T)
// func TestEdgeCrossingsGrazingIntersections(t* testing.T)
// func TestEdgeCrossingsExactIntersectionUnderflow(t* testing.T)
// func TestEdgeCrossingsExactIntersectionSign(t* testing.T)
// func TestEdgeCrossingsIntersectionInvariants(t* testing.T)

func BenchmarkIntersection(b *testing.B) {
	const batchSize = 256
	const maxAttempts = batchSize * 100

	b.Run("angle=90deg", func(b *testing.B) {
		rng := rand.New(rand.NewSource(1))
		edges := makeBenchmarkCrossingEdges(b, batchSize, 1.0, rng)
		if _, ok := intersectionStable(edges[0][0], edges[0][1], edges[0][2], edges[0][3]); !ok {
			b.Fatalf("BenchmarkIntersection/angle=90deg: intersectionStable = %v, want true", ok)
		}
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			e := edges[i&(batchSize-1)]
			Intersection(e[0], e[1], e[2], e[3])
			i++
		}
	})

	b.Run("angle=1e-4rad", func(b *testing.B) {
		rng := rand.New(rand.NewSource(2))
		edges := makeBenchmarkCrossingEdges(b, batchSize, 1e-4, rng)
		if _, ok := intersectionStable(edges[0][0], edges[0][1], edges[0][2], edges[0][3]); !ok {
			b.Fatalf("BenchmarkIntersection/angle=1e-4rad: intersectionStable = %v, want true", ok)
		}
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			e := edges[i&(batchSize-1)]
			Intersection(e[0], e[1], e[2], e[3])
			i++
		}
	})

	b.Run("angle=nearParallelExact", func(b *testing.B) {
		// Asymmetric crossing edges at a tiny angle: endpoints are far from
		// each other so projection() cannot cancel the error, forcing
		// intersectionStable to fail and fall back to intersectionExact.
		rng := rand.New(rand.NewSource(3))
		edges := make([][4]Point, 0, batchSize)
		for attempts := 0; len(edges) < batchSize && attempts < maxAttempts; attempts++ {
			f := randomFrameAtPoint(randomPoint(rng), rng)
			p := f.col(0)
			d1 := f.col(1)
			d2 := Point{d1.Add(f.col(2).Mul(1e-13)).Normalize()}
			a := Point{p.Sub(d1.Mul(0.5)).Normalize()}
			bb := Point{p.Add(d1.Mul(0.5)).Normalize()}
			c := Point{p.Sub(d2.Mul(0.05)).Normalize()}
			d := Point{p.Add(d2.Mul(0.05)).Normalize()}
			if _, ok := intersectionStable(a, bb, c, d); !ok && CrossingSign(a, bb, c, d) == Cross {
				edges = append(edges, [4]Point{a, bb, c, d})
			}
		}
		if len(edges) < batchSize {
			b.Fatalf("BenchmarkIntersection/angle=nearParallelExact: generated %d/%d edges", len(edges), batchSize)
		}
		b.ReportAllocs()
		i := 0
		for b.Loop() {
			e := edges[i&(batchSize-1)]
			Intersection(e[0], e[1], e[2], e[3])
			i++
		}
	})

	b.Run("angle=collinearSymbolic", func(b *testing.B) {
		// Overlapping collinear edges on the equator have zero exact cross
		// product between their normals, triggering the symbolic endpoint pick.
		a0 := PointFromCoords(1, 0, 0)
		a1 := PointFromCoords(math.Cos(0.4), math.Sin(0.4), 0)
		b0 := PointFromCoords(math.Cos(0.2), math.Sin(0.2), 0)
		b1 := PointFromCoords(math.Cos(0.6), math.Sin(0.6), 0)
		if _, ok := intersectionStable(a0, a1, b0, b1); ok {
			b.Fatalf("BenchmarkIntersection/angle=collinearSymbolic: intersectionStable = %v, want false", ok)
		}
		b.ReportAllocs()
		for b.Loop() {
			Intersection(a0, a1, b0, b1)
		}
	})
}

func BenchmarkAngleContainsVertex(b *testing.B) {
	const batchSize = 256
	rng := rand.New(rand.NewSource(1))
	pts := make([]Point, batchSize)
	for i := range pts {
		pts[i] = randomPoint(rng)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		AngleContainsVertex(pts[i&(batchSize-1)], pts[(i+1)&(batchSize-1)], pts[(i+2)&(batchSize-1)])
		i++
	}
}

func makeBenchmarkCrossingEdges(b *testing.B, n int, slope float64, rng *rand.Rand) [][4]Point {
	b.Helper()
	maxAttempts := n * 100
	edges := make([][4]Point, 0, n)
	for attempts := 0; len(edges) < n && attempts < maxAttempts; attempts++ {
		f := randomFrameAtPoint(randomPoint(rng), rng)
		p := f.col(0)
		d1 := f.col(1)
		d2 := Point{d1.Add(f.col(2).Mul(slope)).Normalize()}
		a := Point{p.Sub(d1.Mul(0.1)).Normalize()}
		bb := Point{p.Add(d1.Mul(0.1)).Normalize()}
		c := Point{p.Sub(d2.Mul(0.1)).Normalize()}
		d := Point{p.Add(d2.Mul(0.1)).Normalize()}
		if CrossingSign(a, bb, c, d) == Cross {
			edges = append(edges, [4]Point{a, bb, c, d})
		}
	}
	if len(edges) < n {
		b.Fatalf("makeBenchmarkCrossingEdges(n=%d, slope=%g): generated %d/%d edges", n, slope, len(edges), n)
	}
	return edges
}
