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
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/golang/geo/s1"
)

func TestPolygonLayerDirectedWithHoleAndLabels(t *testing.T) {
	outer := RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 0)), 10*s1.Degree, 16)
	hole := RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 0)), 3*s1.Degree, 12)
	hole.Invert()
	input := PolygonFromOrientedLoops([]*Loop{outer, hole})

	b := NewBuilder(NewBuilderOptions())
	layer := NewPolygonLayer(&PolygonLayerOptions{
		EdgeType:      BuilderEdgeTypeDirected,
		Validate:      true,
		CollectLabels: true,
	})
	b.StartLayer(layer)
	b.SetLabel(1)
	b.AddLoop(input.Loop(0))
	b.SetLabel(2)
	b.AddLoop(input.Loop(1))

	if err := b.Build(); err != nil {
		t.Fatalf("Build() err = %v", err)
	}
	got := layer.Polygon()
	if got.NumLoops() != 2 {
		t.Fatalf("NumLoops() = %d, want 2", got.NumLoops())
	}
	if math.Abs(got.Area()-input.Area()) > 1e-12 {
		t.Errorf("Area() = %v, want %v", got.Area(), input.Area())
	}
	// Center is inside the hole, so polygon should NOT contain center.
	if got.ContainsPoint(PointFromLatLng(LatLngFromDegrees(0, 0))) {
		t.Errorf("polygon with hole unexpectedly contains center")
	}
	// Point at (0, 6) is in the shell outside the hole.
	if !got.ContainsPoint(PointFromLatLng(LatLngFromDegrees(0, 6))) {
		t.Errorf("polygon with hole does not contain ring point")
	}
	// Verify labels on shell and hole edges.
	labels := layer.EdgeLabels()
	if len(labels) != 2 {
		t.Fatalf("EdgeLabels len = %d, want 2", len(labels))
	}
	for i, wantLabel := range []int32{1, 2} {
		for j, ls := range labels[i] {
			if !slices.Equal(ls, []int32{wantLabel}) {
				t.Errorf("EdgeLabels[%d][%d] = %v, want [%d]", i, j, ls, wantLabel)
			}
		}
	}
}

func TestPolygonLayerUndirectedAndEmptyFull(t *testing.T) {
	// Undirected edges in clockwise order should still produce a valid normalized polygon.
	cw := RegularLoop(PointFromLatLng(LatLngFromDegrees(10, 20)), 5*s1.Degree, 8)
	cw.Invert()

	b := NewBuilder(NewBuilderOptions())
	layer := NewPolygonLayer(&PolygonLayerOptions{
		EdgeType: BuilderEdgeTypeUndirected,
		Validate: true,
	})
	b.StartLayer(layer)
	for i := range cw.NumVertices() {
		b.AddEdge(cw.Vertex(i), cw.Vertex(i+1))
	}
	if err := b.Build(); err != nil {
		t.Fatalf("undirected Build() err = %v", err)
	}
	if !layer.Polygon().ContainsPoint(PointFromLatLng(LatLngFromDegrees(10, 20))) {
		t.Errorf("undirected polygon does not contain center")
	}

	// Empty polygon.
	bEmpty := NewBuilder(NewBuilderOptions())
	lEmpty := NewPolygonLayer(nil)
	bEmpty.StartLayer(lEmpty)
	if err := bEmpty.Build(); err != nil {
		t.Fatalf("empty Build() err = %v", err)
	}
	if !lEmpty.Polygon().IsEmpty() {
		t.Errorf("expected empty polygon")
	}

	// Full polygon via predicate.
	bFull := NewBuilder(NewBuilderOptions())
	lFull := NewPolygonLayer(nil)
	bFull.StartLayer(lFull)
	bFull.AddIsFullPolygonPredicate(IsFullPolygon(true))
	if err := bFull.Build(); err != nil {
		t.Fatalf("full Build() err = %v", err)
	}
	if !lFull.Polygon().IsFull() {
		t.Errorf("expected full polygon")
	}
}

func TestPolygonLayerSnapUnionAdjacentCells(t *testing.T) {
	// Two adjacent cells at level 8 share an edge in opposite directions;
	// S2Builder with SiblingPairsDiscard cancels the shared edge and merges
	// them into a single valid polygon!
	parent := CellIDFromLatLng(LatLngFromDegrees(37.4, -122.1)).Parent(7)
	c0 := CellFromCellID(parent.ChildBegin())
	c1 := CellFromCellID(parent.ChildBegin().Next())

	b := NewBuilder(NewBuilderOptionsWithSnapper(CellIDSnapperForLevel(20)))
	layer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	b.StartLayer(layer)
	b.AddLoop(LoopFromCell(c0))
	b.AddLoop(LoopFromCell(c1))
	if err := b.Build(); err != nil {
		t.Fatalf("Build() err = %v", err)
	}
	got := layer.Polygon()
	if got.NumLoops() != 1 {
		t.Fatalf("merged adjacent cells NumLoops() = %d, want 1", got.NumLoops())
	}
	wantArea := c0.ExactArea() + c1.ExactArea()
	if math.Abs(got.Area()-wantArea) > 1e-6 {
		t.Errorf("merged area = %v, want ~%v", got.Area(), wantArea)
	}
}

func TestPolylineLayerAndPolylineVectorLayer(t *testing.T) {
	p0 := PointFromLatLng(LatLngFromDegrees(0, 0))
	p1 := PointFromLatLng(LatLngFromDegrees(0, 1))
	p2 := PointFromLatLng(LatLngFromDegrees(0, 2))
	p3 := PointFromLatLng(LatLngFromDegrees(1, 1))

	// Single polyline with labels.
	b := NewBuilder(NewBuilderOptions())
	plLayer := NewPolylineLayer(&PolylineLayerOptions{Validate: true, CollectLabels: true})
	b.StartLayer(plLayer)
	b.SetLabel(100)
	b.AddEdge(p0, p1)
	b.SetLabel(200)
	b.AddEdge(p1, p2)
	if err := b.Build(); err != nil {
		t.Fatalf("PolylineLayer Build() err = %v", err)
	}
	got := plLayer.Polyline()
	if len(*got) != 3 || (*got)[0] != p0 || (*got)[1] != p1 || (*got)[2] != p2 {
		t.Fatalf("Polyline() = %v, want [%v %v %v]", *got, p0, p1, p2)
	}
	if len(plLayer.EdgeLabels()) != 2 || !slices.Equal(plLayer.EdgeLabels()[0], []int32{100}) || !slices.Equal(plLayer.EdgeLabels()[1], []int32{200}) {
		t.Errorf("EdgeLabels() = %v, want [[100] [200]]", plLayer.EdgeLabels())
	}

	// Disconnected edges must fail PolylineLayer with ErrBuilderEdgesDoNotFormPolyline.
	bErr := NewBuilder(NewBuilderOptions())
	plErr := NewPolylineLayer(nil)
	bErr.StartLayer(plErr)
	bErr.AddEdge(p0, p1)
	bErr.AddEdge(p2, p3)
	if err := bErr.Build(); !errors.Is(err, ErrBuilderEdgesDoNotFormPolyline) {
		t.Fatalf("disconnected PolylineLayer err = %v, want ErrBuilderEdgesDoNotFormPolyline", err)
	}

	// PolylineVectorLayer splits Y-branch into 3 paths (Path) or 2 walks (Walk).
	bVec := NewBuilder(NewBuilderOptions())
	vecOpts := NewPolylineVectorLayerOptions()
	vecOpts.Validate = true
	vecOpts.CollectLabels = true
	vecLayer := NewPolylineVectorLayer(vecOpts)
	bVec.StartLayer(vecLayer)
	bVec.SetLabel(5)
	bVec.AddEdge(p0, p1)
	bVec.AddEdge(p1, p2)
	bVec.AddEdge(p1, p3)
	if err := bVec.Build(); err != nil {
		t.Fatalf("PolylineVectorLayer Build() err = %v", err)
	}
	if len(vecLayer.Polylines()) != 3 {
		t.Fatalf("PolylineVectorLayer(Path) count = %d, want 3", len(vecLayer.Polylines()))
	}
}

func TestIndexedBuilderLayers(t *testing.T) {
	index := NewShapeIndex()
	b := NewBuilder(NewBuilderOptionsWithSnapper(NewIntLatLngSnapper(5)))

	// Layer 0: polygon.
	b.StartLayer(NewIndexedPolygonLayer(index, &PolygonLayerOptions{Validate: true}))
	b.AddLoop(RegularLoop(PointFromLatLng(LatLngFromDegrees(0, 0)), 2*s1.Degree, 12))

	// Layer 1: polyline.
	b.StartLayer(NewIndexedPolylineLayer(index, &PolylineLayerOptions{Validate: true}))
	b.AddEdge(PointFromLatLng(LatLngFromDegrees(5, 0)), PointFromLatLng(LatLngFromDegrees(5, 3)))

	// Layer 2: polyline vector.
	b.StartLayer(NewIndexedPolylineVectorLayer(index, NewPolylineVectorLayerOptions()))
	b.AddEdge(PointFromLatLng(LatLngFromDegrees(-5, 0)), PointFromLatLng(LatLngFromDegrees(-5, 1)))
	b.AddEdge(PointFromLatLng(LatLngFromDegrees(-5, 2)), PointFromLatLng(LatLngFromDegrees(-5, 3)))

	// Layer 3: point vector.
	b.StartLayer(NewIndexedPointVectorLayer(index, DuplicateEdgesMerge))
	b.AddPoint(PointFromLatLng(LatLngFromDegrees(10, 10)))
	b.AddPoint(PointFromLatLng(LatLngFromDegrees(10, 10)))

	if err := b.Build(); err != nil {
		t.Fatalf("multi-layer indexed Build() err = %v", err)
	}
	index.Build()
	// Expect 1 polygon + 1 polyline + 2 polylines + 1 point vector = 5 shapes.
	if got := index.Len(); got != 5 {
		t.Fatalf("index.Len() = %d, want 5", got)
	}

	// Non-degenerate edge in IndexedPointVectorLayer must return ErrBuilderNonDegenerateEdges
	// without adding anything to the index.
	errIndex := NewShapeIndex()
	bErr := NewBuilder(NewBuilderOptions())
	bErr.StartLayer(NewIndexedPointVectorLayer(errIndex, DuplicateEdgesKeep))
	bErr.AddEdge(PointFromLatLng(LatLngFromDegrees(0, 0)), PointFromLatLng(LatLngFromDegrees(0, 1)))
	if err := bErr.Build(); !errors.Is(err, ErrBuilderNonDegenerateEdges) {
		t.Fatalf("non-degenerate IndexedPointVectorLayer err = %v, want ErrBuilderNonDegenerateEdges", err)
	}
	if got := errIndex.Len(); got != 0 {
		t.Errorf("errIndex.Len() = %d, want 0 after error", got)
	}
}
