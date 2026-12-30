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
	"math"
	"testing"

	"github.com/golang/geo/s1"
)

func TestLoopCloneIndependence(t *testing.T) {
	if (*Loop)(nil).Clone() != nil {
		t.Errorf("nil Loop.Clone() != nil")
	}

	orig := RegularLoop(PointFromLatLng(LatLngFromDegrees(10, 20)), 5*s1.Degree, 8)
	origInside := PointFromLatLng(LatLngFromDegrees(10, 20))
	clone := orig.Clone()

	if !clone.ContainsPoint(origInside) {
		t.Fatalf("clone should contain center point")
	}
	clone.Invert()
	if !orig.ContainsPoint(origInside) {
		t.Errorf("inverting clone mutated original loop")
	}
	if clone.ContainsPoint(origInside) {
		t.Errorf("inverted clone should not contain original center")
	}

	// EmptyLoop and FullLoop clone cleanly.
	if el := EmptyLoop().Clone(); !el.IsEmpty() {
		t.Errorf("EmptyLoop().Clone().IsEmpty() = false, want true")
	}
	if fl := FullLoop().Clone(); !fl.IsFull() {
		t.Errorf("FullLoop().Clone().IsFull() = false, want true")
	}
}

func TestPolygonCloneAndComplement(t *testing.T) {
	if (*Polygon)(nil).Clone() != nil {
		t.Errorf("nil Polygon.Clone() != nil")
	}
	if compNil := PolygonFromComplement(nil); !compNil.IsFull() {
		t.Errorf("PolygonFromComplement(nil).IsFull() = false, want true")
	}
	if compEmpty := PolygonFromComplement(&Polygon{}); !compEmpty.IsFull() {
		t.Errorf("PolygonFromComplement(empty).IsFull() = false, want true")
	}
	if compFull := PolygonFromComplement(FullPolygon()); !compFull.IsEmpty() {
		t.Errorf("PolygonFromComplement(full).IsEmpty() = false, want true")
	}

	// Shell with a hole + disjoint second shell.
	c1 := PointFromLatLng(LatLngFromDegrees(0, 0))
	c2 := PointFromLatLng(LatLngFromDegrees(40, 40))
	outer := RegularLoop(c1, 10*s1.Degree, 16)
	hole := RegularLoop(c1, 3*s1.Degree, 12)
	shell2 := RegularLoop(c2, 5*s1.Degree, 12)
	orig := PolygonFromLoops([]*Loop{outer, hole, shell2})
	origArea := orig.Area()

	// Direct Polygon.Clone independence.
	cloned := orig.Clone()
	cloned.Invert()
	if !float64Near(orig.Area(), origArea, 1e-12) {
		t.Errorf("inverting Polygon.Clone mutated original")
	}

	comp := PolygonFromComplement(orig)
	// Original must remain unchanged.
	if !float64Near(orig.Area(), origArea, 1e-12) {
		t.Errorf("PolygonFromComplement mutated original area: got %v, want %v", orig.Area(), origArea)
	}
	// Complement area + original area == 4*Pi.
	if !float64Near(orig.Area()+comp.Area(), 4*math.Pi, 1e-11) {
		t.Errorf("orig.Area() + comp.Area() = %v, want 4*Pi (%v)", orig.Area()+comp.Area(), 4*math.Pi)
	}

	testPts := []Point{
		c1,                                       // inside hole -> outside orig, inside comp
		PointFromLatLng(LatLngFromDegrees(0, 6)), // inside shell1 -> inside orig, outside comp
		c2,                                       // inside shell2 -> inside orig, outside comp
		PointFromLatLng(LatLngFromDegrees(-40, 0)), // outside both -> outside orig, inside comp
	}
	for i, pt := range testPts {
		if orig.ContainsPoint(pt) == comp.ContainsPoint(pt) {
			t.Errorf("point %d: orig.ContainsPoint == comp.ContainsPoint == %v", i, orig.ContainsPoint(pt))
		}
	}

	// Double complement restores containment and area.
	doubleComp := PolygonFromComplement(comp)
	if !float64Near(doubleComp.Area(), origArea, 1e-11) {
		t.Errorf("double complement area = %v, want %v", doubleComp.Area(), origArea)
	}
	for i, pt := range testPts {
		if doubleComp.ContainsPoint(pt) != orig.ContainsPoint(pt) {
			t.Errorf("point %d: doubleComp.ContainsPoint = %v, want %v", i, doubleComp.ContainsPoint(pt), orig.ContainsPoint(pt))
		}
	}
}

func TestPolygonDistanceAndProject(t *testing.T) {
	center := PointFromLatLng(LatLngFromDegrees(0, 0))

	// Nil polygon.
	var nilPoly *Polygon
	if d := nilPoly.DistanceToPoint(center); !math.IsInf(d.Radians(), 1) {
		t.Errorf("nil.DistanceToPoint() = %v, want +Inf", d)
	}
	if d := nilPoly.DistanceToBoundary(center); !math.IsInf(d.Radians(), 1) {
		t.Errorf("nil.DistanceToBoundary() = %v, want +Inf", d)
	}
	if p := nilPoly.Project(center); p != center {
		t.Errorf("nil.Project() = %v, want %v", p, center)
	}
	if p := nilPoly.ProjectToBoundary(center); p != center {
		t.Errorf("nil.ProjectToBoundary() = %v, want %v", p, center)
	}

	// Empty polygon.
	empty := &Polygon{}
	if d := empty.DistanceToPoint(center); !math.IsInf(d.Radians(), 1) {
		t.Errorf("empty.DistanceToPoint() = %v, want +Inf", d)
	}
	if d := empty.DistanceToBoundary(center); !math.IsInf(d.Radians(), 1) {
		t.Errorf("empty.DistanceToBoundary() = %v, want +Inf", d)
	}
	if p := empty.Project(center); p != center {
		t.Errorf("empty.Project() = %v, want %v", p, center)
	}
	if p := empty.ProjectToBoundary(center); p != center {
		t.Errorf("empty.ProjectToBoundary() = %v, want %v", p, center)
	}

	// Full polygon.
	full := FullPolygon()
	if d := full.DistanceToPoint(center); d != 0 {
		t.Errorf("full.DistanceToPoint() = %v, want 0", d)
	}
	if d := full.DistanceToBoundary(center); !math.IsInf(d.Radians(), 1) {
		t.Errorf("full.DistanceToBoundary() = %v, want +Inf", d)
	}
	if p := full.Project(center); p != center {
		t.Errorf("full.Project() = %v, want %v", p, center)
	}
	if p := full.ProjectToBoundary(center); p != center {
		t.Errorf("full.ProjectToBoundary() = %v, want %v", p, center)
	}

	// Small polygon (< 30 edges) exercises brute-force ClosestEdgeQuery path,
	// and point on boundary vertex has DistanceToBoundary == 0.
	small := PolygonFromLoops([]*Loop{RegularLoop(center, 5*s1.Degree, 8)})
	v0 := small.Loop(0).Vertex(0)
	if d := small.DistanceToBoundary(v0); d > 1e-15 {
		t.Errorf("vertex DistanceToBoundary = %v, want 0", d)
	}
	if p := small.ProjectToBoundary(v0); p.Distance(v0) > 1e-15 {
		t.Errorf("vertex ProjectToBoundary dist = %v, want 0", p.Distance(v0))
	}

	// Polygon with shell (radius 10 deg) and hole (radius 3 deg) around (0:0).
	outer := RegularLoop(center, 10*s1.Degree, 64)
	hole := RegularLoop(center, 3*s1.Degree, 64)
	poly := PolygonFromLoops([]*Loop{outer, hole})

	// Point inside shell (not in hole): DistanceToPoint == 0, Project == x,
	// DistanceToBoundary > 0 (~3 deg to hole or ~4 deg to outer).
	insidePt := PointFromLatLng(LatLngFromDegrees(0, 6))
	if d := poly.DistanceToPoint(insidePt); d != 0 {
		t.Errorf("inside DistanceToPoint = %v, want 0", d)
	}
	if p := poly.Project(insidePt); p != insidePt {
		t.Errorf("inside Project = %v, want %v", p, insidePt)
	}
	bDist := poly.DistanceToBoundary(insidePt)
	bProj := poly.ProjectToBoundary(insidePt)
	if !float64Near(bDist.Radians(), insidePt.Distance(bProj).Radians(), 1e-12) {
		t.Errorf("inside DistanceToBoundary = %v, dist(x, ProjectToBoundary) = %v", bDist, insidePt.Distance(bProj))
	}
	if !float64Near(bDist.Degrees(), 3.0, 0.05) {
		t.Errorf("inside DistanceToBoundary = %v deg, want ~3.0 deg", bDist.Degrees())
	}

	// Point inside hole: outside polygon, closest boundary is hole (~3 deg away).
	holeDist := poly.DistanceToPoint(center)
	holeProj := poly.Project(center)
	if !float64Near(holeDist.Radians(), center.Distance(holeProj).Radians(), 1e-12) {
		t.Errorf("hole DistanceToPoint = %v, dist(x, Project) = %v", holeDist, center.Distance(holeProj))
	}
	if !float64Near(holeDist.Degrees(), 3.0, 0.05) {
		t.Errorf("hole DistanceToPoint = %v deg, want ~3.0 deg", holeDist.Degrees())
	}

	// Point outside outer shell at (0:15): ~5 deg from outer boundary.
	outPt := PointFromLatLng(LatLngFromDegrees(0, 15))
	outDist := poly.DistanceToPoint(outPt)
	outProj := poly.Project(outPt)
	if !float64Near(outDist.Radians(), outPt.Distance(outProj).Radians(), 1e-12) {
		t.Errorf("outside DistanceToPoint = %v, dist(x, Project) = %v", outDist, outPt.Distance(outProj))
	}
	if !float64Near(outDist.Degrees(), 5.0, 0.05) {
		t.Errorf("outside DistanceToPoint = %v deg, want ~5.0 deg", outDist.Degrees())
	}
	if outProj != poly.ProjectToBoundary(outPt) {
		t.Errorf("outside Project != ProjectToBoundary")
	}
}
