// Copyright 2018 Google Inc. All rights reserved.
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
	"testing"

	"github.com/golang/geo/r2"
	"github.com/golang/geo/r3"
	"github.com/golang/geo/s1"
)

func TestEdgeTessellatorProjectedNoTessellation(t *testing.T) {
	proj := NewPlateCarreeProjection(180)
	tess := NewEdgeTessellator(proj, 0.01*s1.Degree)

	var vertices []r2.Point
	vertices = tess.AppendProjected(PointFromCoords(1, 0, 0), PointFromCoords(0, 1, 0), vertices)

	if len(vertices) != 2 {
		t.Errorf("2 points which don't need tessellation should only end with 2 points. got %d points", len(vertices))
	}
}

func TestEdgeTessellatorUnprojectedNoTessellation(t *testing.T) {
	proj := NewPlateCarreeProjection(180)
	tess := NewEdgeTessellator(proj, 0.01*s1.Degree)

	var vertices []Point
	vertices = tess.AppendUnprojected(r2.Point{X: 0, Y: 30}, r2.Point{X: 0, Y: 50}, vertices)

	if len(vertices) != 2 {
		t.Errorf("2 points which don't need tessellation should only end with 2 points. got %d points", len(vertices))
	}
}

func TestEdgeTessellatorUnprojectedWrapping(t *testing.T) {
	// This tests that a projected edge that crosses the 180 degree meridian
	// goes the "short way" around the sphere.
	proj := NewPlateCarreeProjection(180)
	tess := NewEdgeTessellator(proj, 0.01*s1.Degree)

	var vertices []Point
	vertices = tess.AppendUnprojected(r2.Point{X: -170, Y: 0}, r2.Point{X: 170, Y: 80}, vertices)
	for i, v := range vertices {
		if got := math.Abs(longitude(v).Degrees()); got < 170 {
			t.Errorf("unprojected segment %d should be close to the meridian. got %v, want >= 170", i, got)
		}
	}
}

func TestEdgeTessellatorProjectedWrapping(t *testing.T) {
	// This tests projecting a geodesic edge that crosses the 180 degree
	// meridian.  This results in a set of vertices that may be non-canonical
	// (i.e., absolute longitudes greater than 180 degrees) but that don't have
	// any sudden jumps in value, which is convenient for interpolating them.
	proj := NewPlateCarreeProjection(180)
	tess := NewEdgeTessellator(proj, 0.01*s1.Degree)

	var vertices []r2.Point
	vertices = tess.AppendProjected(PointFromLatLng(LatLngFromDegrees(0, -170)), PointFromLatLng(LatLngFromDegrees(0, 170)), vertices)
	for i, v := range vertices {
		if v.X > -170 {
			t.Errorf("projected vertex %d should be close to the meridian, got %v, want <= -170 ", i, v.X)
		}
	}
}

func TestEdgeTessellatorUnprojectedWrappingMultipleCrossings(t *testing.T) {
	// Tests an edge chain that crosses the 180 degree meridian multiple times.
	// Note that due to coordinate wrapping, the last vertex of one edge may not
	// exactly match the first edge of the next edge after unprojection.
	proj := NewPlateCarreeProjection(180)
	tess := NewEdgeTessellator(proj, 0.01*s1.Degree)

	var vertices []Point
	for lat := 1.0; lat <= 60; lat += 1.0 {
		vertices = tess.AppendUnprojected(r2.Point{X: 180 - 0.03*lat, Y: lat},
			r2.Point{X: -180 + 0.07*lat, Y: lat}, vertices)
		vertices = tess.AppendUnprojected(r2.Point{X: -180 + 0.07*lat, Y: lat},
			r2.Point{X: 180 - 0.03*(lat+1), Y: lat + 1}, vertices)
	}

	for i, v := range vertices {
		if got := math.Abs(longitude(v).Degrees()); got < 175 {
			t.Errorf("vertex %d should be close to the meridian, got %v", i, got)
		}
	}
}

func TestEdgeTessellatorProjectedWrappingMultipleCrossings(t *testing.T) {
	// The following loop crosses the 180 degree meridian four times (twice in
	// each direction).
	loop := parsePoints("0:160, 0:-40, 0:120, 0:-80, 10:120, 10:-40, 0:160")
	proj := NewPlateCarreeProjection(180)
	tess := NewEdgeTessellator(proj, 1e-7*s1.Degree)

	var vertices []r2.Point
	for i := 0; i+1 < len(loop); i++ {
		vertices = tess.AppendProjected(loop[i], loop[i+1], vertices)
	}
	if got, want := vertices[0], vertices[len(vertices)-1]; got != want {
		t.Errorf("the first and last vertices should be the same. got %v, want %v", got, want)
	}

	// Note that the r2.Point coordinates are in (lng, lat) order.
	minLng := vertices[0].X
	maxLng := vertices[0].X
	for _, v := range vertices {
		minLng = math.Min(minLng, v.X)
		maxLng = math.Max(maxLng, v.X)
	}
	if minLng != 160 {
		t.Errorf("minLng = %v, want %v", minLng, 160)
	}
	if maxLng != 640 {
		t.Errorf("maxLng = %v, want %v", maxLng, 640)
	}
}

// maxProjectedEdgeDistance returns the maximum distance from the projected edge
// between px and py to the geodesic edge XY.
func maxProjectedEdgeDistance(proj Projection, px r2.Point, x Point, py r2.Point, y Point) s1.Angle {
	// Step along the projected edge at a fine resolution and keep track of the
	// maximum distance of any point to the geodesic edge.
	const numSteps = 100
	maxDist := s1.ChordAngle(0)
	for i := range numSteps {
		p := proj.Unproject(proj.Interpolate((float64(i)+0.5)/numSteps, px, py))
		dist, _ := UpdateMinDistance(p, x, y, s1.InfChordAngle())
		maxDist = max(maxDist, dist)
	}
	// Return a lower bound rather than an upper bound, since the tests should
	// only fail if the tolerance is definitely exceeded.
	return maxDist.Expanded(-minUpdateDistanceMaxError(maxDist)).Angle()
}

// maxUnprojectedError converts a projected edge to a chain of geodesic edges and
// returns the maximum distance between the two.
func maxUnprojectedError(proj Projection, tolerance s1.Angle, pa, pb r2.Point) s1.Angle {
	vertices := NewEdgeTessellator(proj, tolerance).AppendUnprojected(pa, pb, nil)
	var maxDist s1.Angle
	x, px := vertices[0], proj.Project(vertices[0])
	for _, y := range vertices[1:] {
		py := proj.WrapDestination(px, proj.Project(y))
		maxDist = max(maxDist, maxProjectedEdgeDistance(proj, px, x, py, y))
		x, px = y, py
	}
	return maxDist
}

// maxProjectedError converts a geodesic edge to a chain of projected edges and
// returns the maximum distance between the two.
func maxProjectedError(proj Projection, tolerance s1.Angle, a, b Point) s1.Angle {
	vertices := NewEdgeTessellator(proj, tolerance).AppendProjected(a, b, nil)
	var maxDist s1.Angle
	x, px := proj.Unproject(vertices[0]), vertices[0]
	for _, py := range vertices[1:] {
		y := proj.Unproject(py)
		maxDist = max(maxDist, maxProjectedEdgeDistance(proj, px, x, py, y))
		x, px = y, py
	}
	return maxDist
}

func TestEdgeTessellatorUnprojectedAccuracy(t *testing.T) {
	tests := []struct {
		desc      string
		proj      Projection
		tolerance s1.Angle
		a, b      r2.Point
	}{
		{"long edge", NewMercatorProjection(180), 1e-5 * s1.Degree, r2.Point{X: 0, Y: 0}, r2.Point{X: 89.999999, Y: 179}},
		{"cross equator", NewMercatorProjection(180), 1e-5 * s1.Degree, r2.Point{X: -10, Y: -10}, r2.Point{X: 10, Y: 10}},
		{"midpoint on equator", NewPlateCarreeProjection(180), kmToAngle(0.001), r2.Point{X: 80, Y: 50}, r2.Point{X: -80, Y: -50}},
	}
	for _, test := range tests {
		if got := maxUnprojectedError(test.proj, test.tolerance, test.a, test.b); got > test.tolerance {
			t.Errorf("%s: max distance = %v, want <= %v", test.desc, got.Radians(), test.tolerance.Radians())
		}
	}
}

func TestEdgeTessellatorProjectedAccuracy(t *testing.T) {
	tests := []struct {
		desc      string
		tolerance s1.Angle
		a, b      LatLng
	}{
		{"near pole", 1e-7 * s1.Degree, LatLngFromDegrees(-89.999, -170), LatLngFromDegrees(50, 100)},
		{"midpoint on equator", kmToAngle(0.001), LatLngFromDegrees(50, 80), LatLngFromDegrees(-50, -80)},
		{"cross equator", 1e-7 * s1.Degree, LatLngFromDegrees(-20, -20), LatLngFromDegrees(20, 20)},
		{"Seattle to New York", kmToAngle(0.001), LatLngFromDegrees(47.6062, -122.3321), LatLngFromDegrees(40.7128, -74.0059)},
	}
	proj := NewPlateCarreeProjection(180)
	for _, test := range tests {
		if got := maxProjectedError(proj, test.tolerance, PointFromLatLng(test.a), PointFromLatLng(test.b)); got > test.tolerance {
			t.Errorf("%s: max distance = %v, want <= %v", test.desc, got.Radians(), test.tolerance.Radians())
		}
	}
}

func TestEdgeTessellatorInfiniteRecursionBug(t *testing.T) {
	tess := NewEdgeTessellator(NewPlateCarreeProjection(180), s1.Angle(1e-6/6371.0))
	vertices := tess.AppendProjected(PointFromLatLng(LatLngFromDegrees(3, 21)),
		PointFromLatLng(LatLngFromDegrees(1, -159)), nil)
	if got, want := len(vertices), 36; got != want {
		t.Errorf("len(vertices) = %d, want %d", got, want)
	}
}

func TestEdgeTessellatorNaNTolerance(t *testing.T) {
	// NaN tolerance must clamp to minTessellationTolerance and still tessellate
	// a curved geodesic without recursing forever.
	proj := NewPlateCarreeProjection(180)
	tess := NewEdgeTessellator(proj, s1.Angle(math.NaN()))
	a := PointFromLatLng(LatLngFromDegrees(45, 0))
	b := PointFromLatLng(LatLngFromDegrees(45, 1))
	pts := tess.AppendProjected(a, b, nil)
	if len(pts) <= 2 {
		t.Errorf("AppendProjected(%v, %v) with NaN tolerance returned %d points, want > 2", a, b, len(pts))
	}
}

func TestEdgeTessellatorNearAntipodal(t *testing.T) {
	// Antipodal and nearly antipodal points must not underflow (a+b).Normalize()
	// to (0,0,0) or produce NaN vertices.
	proj := NewPlateCarreeProjection(180)
	tess := NewEdgeTessellator(proj, 1e-3*s1.Degree)
	a := Point{r3.Vector{X: 1, Y: 0, Z: 0}}
	tests := []struct {
		name    string
		b       Point
		minVert int
	}{
		{name: "exact_antipodal", b: Point{r3.Vector{X: -1, Y: 0, Z: 0}}, minVert: 3},
		{name: "near_antipodal_1e-10", b: PointFromCoords(-1, 1e-10, 0), minVert: 3},
		{name: "near_antipodal_1e-200", b: Point{r3.Vector{X: -1, Y: 1e-200, Z: 0}}, minVert: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pts := tess.AppendProjected(a, tc.b, nil)
			if len(pts) < tc.minVert {
				t.Errorf("AppendProjected(%v, %v) returned %d points, want >= %d", a, tc.b, len(pts), tc.minVert)
			}
			for i, p := range pts {
				if math.IsNaN(p.X) || math.IsNaN(p.Y) {
					t.Errorf("AppendProjected(%v, %v)[%d] = %v, want finite point", a, tc.b, i, p)
				}
			}
		})
	}
}

func TestEdgeTessellatorMercatorPoleCrossing(t *testing.T) {
	// A finite Mercator edge whose geodesic passes directly over the north pole
	// produces an infinite midpoint y; it must tessellate accurately and terminate
	// rather than bailing out to a single segment with 45-degree error.
	merc := NewMercatorProjection(180)
	tess := NewEdgeTessellator(merc, 1e-3*s1.Degree)
	a := PointFromLatLng(LatLngFromDegrees(45, 0))
	b := PointFromLatLng(LatLngFromDegrees(45, 180))
	pts := tess.AppendProjected(a, b, nil)
	if len(pts) <= 3 {
		t.Errorf("Mercator AppendProjected(%v, %v) returned %d points, want > 3", a, b, len(pts))
	}
	for i, p := range pts {
		if math.IsNaN(p.X) || math.IsNaN(p.Y) {
			t.Errorf("Mercator AppendProjected(%v, %v)[%d] = %v, want non-NaN", a, b, i, p)
		}
	}
}

func TestEdgeTessellatorWrappedLargeCoordinates(t *testing.T) {
	// Large wrapped x coordinates (where 1e15 + 10 != 1e15) must reduce into
	// [-180, 180] and match the reduced edge within tolerance.
	proj := NewPlateCarreeProjection(180)
	tess := NewEdgeTessellator(proj, 1e-3*s1.Degree)
	pa := r2.Point{X: 1e15, Y: 10}
	pb := r2.Point{X: 1e15 + 10, Y: 10}
	got := tess.AppendUnprojected(pa, pb, nil)
	reducedA := reduceWrapped(pa, proj.WrapDistance())
	reducedB := reduceWrapped(pb, proj.WrapDistance())
	want := tess.AppendUnprojected(reducedA, reducedB, nil)

	if len(got) < 2 {
		t.Fatalf("AppendUnprojected(%v, %v) returned %d points, want >= 2", pa, pb, len(got))
	}
	if len(got) != len(want) {
		t.Fatalf("len(AppendUnprojected(%v, %v)) = %d, want %d (reduced %v -> %v)",
			pa, pb, len(got), len(want), reducedA, reducedB)
	}
	for i := range got {
		if d := got[i].Distance(want[i]); d > 1e-12*s1.Radian {
			t.Errorf("AppendUnprojected(%v, %v)[%d] = %v, want %v (distance %v)",
				pa, pb, i, got[i], want[i], d)
		}
	}
	if span := got[0].Distance(got[len(got)-1]).Degrees(); span < 9.0 {
		t.Errorf("AppendUnprojected(%v, %v) endpoint span = %v deg, want ~10 deg", pa, pb, span)
	}
}

func TestEdgeTessellatorTermination(t *testing.T) {
	plate := NewPlateCarreeProjection(180)
	merc := NewMercatorProjection(180)
	tessPlate := NewEdgeTessellator(plate, 1e-3*s1.Degree)
	tessMerc := NewEdgeTessellator(merc, 1e-3*s1.Degree)

	unprojectedTests := []struct {
		name   string
		tess   *EdgeTessellator
		pa, pb r2.Point
	}{
		{
			name: "mercator_inf_endpoints",
			tess: tessMerc,
			pa:   r2.Point{X: 0, Y: math.Inf(1)},
			pb:   r2.Point{X: 0, Y: math.Inf(-1)},
		},
		{
			name: "mercator_deep_stack_max_float",
			tess: tessMerc,
			pa:   r2.Point{X: -1, Y: -1},
			pb:   r2.Point{X: -1, Y: math.MaxFloat64},
		},
		{
			name: "adjacent_ulp_large_y",
			tess: tessPlate,
			pa:   r2.Point{X: 0, Y: 1e18},
			pb:   r2.Point{X: 0, Y: math.Nextafter(1e18, math.Inf(1))},
		},
	}
	for _, tc := range unprojectedTests {
		t.Run(tc.name, func(t *testing.T) {
			buf := make([]Point, 0, 8)
			got := tc.tess.AppendUnprojected(tc.pa, tc.pb, buf)
			if len(got) < 2 {
				t.Errorf("AppendUnprojected(%v, %v) returned %d points, want >= 2", tc.pa, tc.pb, len(got))
			}
			if cap(got) < 8 {
				t.Errorf("AppendUnprojected(%v, %v) cap = %d, want >= 8 (caller buffer capacity preserved)", tc.pa, tc.pb, cap(got))
			}
		})
	}

	unit := PointFromCoords(1, 0, 0)
	projectedTests := []struct {
		name string
		tess *EdgeTessellator
		a, b Point
	}{
		{
			name: "mercator_north_pole_endpoint",
			tess: tessMerc,
			a:    Point{r3.Vector{X: 0, Y: 0, Z: 1}},
			b:    unit,
		},
		{
			name: "nan_endpoint",
			tess: tessPlate,
			a:    Point{r3.Vector{X: math.NaN(), Y: 0, Z: 0}},
			b:    unit,
		},
		{
			name: "inf_endpoint",
			tess: tessPlate,
			a:    Point{r3.Vector{X: math.Inf(1), Y: 0, Z: 0}},
			b:    unit,
		},
	}
	for _, tc := range projectedTests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.tess.AppendProjected(tc.a, tc.b, nil)
			if len(got) < 2 {
				t.Errorf("AppendProjected(%v, %v) returned %d points, want >= 2", tc.a, tc.b, len(got))
			}
		})
	}
}

func TestEdgeTessellatorRandomEdges(t *testing.T) {
	const numIters = 50
	tolerance := kmToAngle(0.1)
	tests := []struct {
		desc string
		proj Projection
	}{
		{"plate carree", NewPlateCarreeProjection(180)},
		{"mercator", NewMercatorProjection(180)},
	}
	for _, test := range tests {
		for range numIters {
			a, b := randomPoint(), randomPoint()
			if got := maxProjectedError(test.proj, tolerance, a, b); got > tolerance {
				t.Errorf("%s: projecting %v to %v: max distance = %v, want <= %v", test.desc,
					LatLngFromPoint(a), LatLngFromPoint(b), got.Radians(), tolerance.Radians())
			}
			pa, pb := test.proj.Project(a), test.proj.Project(b)
			if got := maxUnprojectedError(test.proj, tolerance, pa, pb); got > tolerance {
				t.Errorf("%s: unprojecting %v to %v: max distance = %v, want <= %v", test.desc,
					pa, pb, got.Radians(), tolerance.Radians())
			}
		}
	}
}

// TODO(roberts): Differences from C++
// The MaxEdgeError test cases.
