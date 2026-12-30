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
	"slices"
	"testing"

	"github.com/golang/geo/s1"
)

// graphCaptureLayer captures the built BuilderGraph for verification in tests.
type graphCaptureLayer struct {
	opts     BuilderGraphOptions
	vertices []Point
	edges    []BuilderGraphEdge
	labels   [][]int32
	isFull   bool
}

func (l *graphCaptureLayer) GraphOptions() BuilderGraphOptions { return l.opts }
func (l *graphCaptureLayer) Build(g *BuilderGraph) error {
	l.vertices = append([]Point(nil), g.Vertices()...)
	l.edges = append([]BuilderGraphEdge(nil), g.Edges()...)
	fetcher := NewBuilderLabelFetcher(g, g.Options().EdgeType)
	l.labels = make([][]int32, g.NumEdges())
	for e := int32(0); e < g.NumEdges(); e++ {
		l.labels[e] = fetcher.Fetch(e)
	}
	full, err := g.IsFullPolygon()
	l.isFull = full
	return err
}

func TestBuilderIdentityNoSnappingAndLabels(t *testing.T) {
	b := NewBuilder(NewBuilderOptions())
	layer := &graphCaptureLayer{
		opts: NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsKeep),
	}
	b.StartLayer(layer)

	a := PointFromLatLng(LatLngFromDegrees(0, 0))
	c := PointFromLatLng(LatLngFromDegrees(0, 1))
	d := PointFromLatLng(LatLngFromDegrees(1, 1))

	b.PushLabel(7)
	b.AddEdge(a, c)
	b.PushLabel(42)
	b.AddEdge(c, d)
	b.PopLabel()
	b.AddEdge(d, a)

	if err := b.Build(); err != nil {
		t.Fatalf("Build() err = %v", err)
	}
	if len(layer.vertices) != 3 || len(layer.edges) != 3 {
		t.Fatalf("got %d vertices, %d edges; want 3, 3", len(layer.vertices), len(layer.edges))
	}

	// Verify labels survived snapping & sorting.
	var labelSets [][]int32
	for _, ls := range layer.labels {
		labelSets = append(labelSets, ls)
	}
	found742 := false
	for _, ls := range labelSets {
		if slices.Equal(ls, []int32{7, 42}) {
			found742 = true
		}
	}
	if !found742 {
		t.Errorf("expected edge with labels [7 42], got %v", labelSets)
	}
}

func TestBuilderVertexMergingAndIdempotency(t *testing.T) {
	snapRadius := 2 * s1.Degree
	b := NewBuilder(NewBuilderOptionsWithSnapper(NewIdentitySnapper(snapRadius)))
	layer := &graphCaptureLayer{
		opts: NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesMerge, SiblingPairsKeep),
	}
	b.StartLayer(layer)

	// Two points within 0.5 degrees of each other should snap to the same site.
	p0 := PointFromLatLng(LatLngFromDegrees(0, 0))
	p1 := PointFromLatLng(LatLngFromDegrees(0, 0.5))
	p2 := PointFromLatLng(LatLngFromDegrees(0, 10))
	p3 := PointFromLatLng(LatLngFromDegrees(10, 5))

	b.AddEdge(p0, p1) // collapses to degenerate edge and is discarded
	b.AddEdge(p1, p2)
	b.AddEdge(p2, p3)
	b.AddEdge(p3, p0)

	if err := b.Build(); err != nil {
		t.Fatalf("Build() err = %v", err)
	}
	if len(layer.vertices) != 3 {
		t.Fatalf("merged vertices = %d, want 3", len(layer.vertices))
	}
	if len(layer.edges) != 3 {
		t.Fatalf("merged edges = %d, want 3", len(layer.edges))
	}

	// Verify idempotency: rebuilding the already-snapped edges changes nothing.
	layer2 := &graphCaptureLayer{opts: layer.opts}
	b.StartLayer(layer2)
	for _, e := range layer.edges {
		b.AddEdge(layer.vertices[e.Src], layer.vertices[e.Dst])
	}
	if err := b.Build(); err != nil {
		t.Fatalf("second Build() err = %v", err)
	}
	if !slices.Equal(layer2.vertices, layer.vertices) || !slices.Equal(layer2.edges, layer.edges) {
		t.Errorf("idempotency failed: vertices/edges changed on second build")
	}
}

func TestBuilderSplitCrossingEdges(t *testing.T) {
	opts := NewBuilderOptions().SetSplitCrossingEdges(true)
	b := NewBuilder(opts)
	layer := &graphCaptureLayer{
		opts: NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsKeep),
	}
	b.StartLayer(layer)

	// Two crossing edges forming an X centered at (0, 0).
	a0 := PointFromLatLng(LatLngFromDegrees(-1, -1))
	a1 := PointFromLatLng(LatLngFromDegrees(1, 1))
	b0 := PointFromLatLng(LatLngFromDegrees(-1, 1))
	b1 := PointFromLatLng(LatLngFromDegrees(1, -1))
	b.AddEdge(a0, a1)
	b.AddEdge(b0, b1)

	if err := b.Build(); err != nil {
		t.Fatalf("Build() err = %v", err)
	}
	// Each crossing edge is split into 2 edges -> 4 edges and 5 vertices total.
	if len(layer.vertices) != 5 {
		t.Fatalf("vertices = %d, want 5 (4 endpoints + 1 crossing)", len(layer.vertices))
	}
	if len(layer.edges) != 4 {
		t.Fatalf("edges = %d, want 4", len(layer.edges))
	}
	center := PointFromLatLng(LatLngFromDegrees(0, 0))
	foundCenter := false
	for _, v := range layer.vertices {
		if v.Distance(center) < 1e-12 {
			foundCenter = true
		}
	}
	if !foundCenter {
		t.Errorf("expected intersection vertex near (0,0), got %v", layer.vertices)
	}
}

func TestBuilderEdgeSnapsToNearbySiteAndSeparationSite(t *testing.T) {
	// Place a vertex 0.5 degrees from an edge with snapRadius = 1 degree:
	// the edge must detour through the nearby site.
	snapRadius := 1 * s1.Degree
	b := NewBuilder(NewBuilderOptionsWithSnapper(NewIdentitySnapper(snapRadius)))
	layer := &graphCaptureLayer{
		opts: NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsKeep),
	}
	b.StartLayer(layer)

	a := PointFromLatLng(LatLngFromDegrees(0, 0))
	c := PointFromLatLng(LatLngFromDegrees(0, 10))
	near := PointFromLatLng(LatLngFromDegrees(0.5, 5))
	b.AddEdge(a, c)
	b.ForceVertex(near)

	if err := b.Build(); err != nil {
		t.Fatalf("Build() err = %v", err)
	}
	if len(layer.edges) != 2 {
		t.Fatalf("expected edge to snap through nearby site (2 edges), got %d edges", len(layer.edges))
	}

	// Test CellIDSnapper at level 10 on a regular loop: every output vertex
	// must lie on a level-10 cell center and be separated by MinVertexSeparation.
	sf := CellIDSnapperForLevel(10)
	b2 := NewBuilder(NewBuilderOptionsWithSnapper(sf))
	layer2 := &graphCaptureLayer{
		opts: NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsDiscard),
	}
	b2.StartLayer(layer2)
	b2.AddLoop(RegularLoop(PointFromLatLng(LatLngFromDegrees(37.4, -122.1)), 5*s1.Degree, 32))
	if err := b2.Build(); err != nil {
		t.Fatalf("CellIDSnapper Build() err = %v", err)
	}
	if len(layer2.edges) == 0 {
		t.Fatal("expected non-empty snapped loop edges")
	}
	minSep := sf.MinVertexSeparation()
	for i, v := range layer2.vertices {
		if got := sf.SnapPoint(v); got.Distance(v) > 1e-14 {
			t.Errorf("vertex %d not on level-10 cell center: dist=%v", i, got.Distance(v))
		}
		for j := i + 1; j < len(layer2.vertices); j++ {
			if d := v.Distance(layer2.vertices[j]); d < minSep-1e-12 {
				t.Errorf("vertices %d and %d too close: %v < %v", i, j, d, minSep)
			}
		}
	}
}

func TestBuilderSnapRadiusTooSmallError(t *testing.T) {
	// Custom snapper that violates its declared SnapRadius.
	bad := badSnapper{}
	b := NewBuilder(NewBuilderOptionsWithSnapper(bad))
	layer := &graphCaptureLayer{
		opts: NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsKeep),
	}
	b.StartLayer(layer)
	b.AddEdge(PointFromCoords(1, 0, 0), PointFromCoords(0, 1, 0))
	if err := b.Build(); !errors.Is(err, ErrBuilderSnapRadiusTooSmall) {
		t.Fatalf("Build() err = %v, want ErrBuilderSnapRadiusTooSmall", err)
	}
}

type badSnapper struct{}

func (badSnapper) SnapRadius() s1.Angle              { return 1 * s1.Degree }
func (badSnapper) MinVertexSeparation() s1.Angle     { return 0.5 * s1.Degree }
func (badSnapper) MinEdgeVertexSeparation() s1.Angle { return 0.25 * s1.Degree }
func (badSnapper) SnapPoint(_ Point) Point           { return PointFromCoords(0, 0, 1) }

func TestBuilderLongEdgeSplittingAndIsFullPredicate(t *testing.T) {
	// A 120-degree edge whose endpoints move by 10 degrees exceeds MaxEdgeDeviation
	// (11 degrees) at its midpoint, triggering automatic edge splitting.
	sf := NewIdentitySnapper(10 * s1.Degree)
	b := NewBuilder(NewBuilderOptionsWithSnapper(sf))
	layer := &graphCaptureLayer{
		opts: NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsKeep),
	}
	b.StartLayer(layer)
	b.AddIsFullPolygonPredicate(IsFullPolygon(true))

	// Force two sites 9 degrees north of the endpoints of a 120-degree equatorial edge.
	b.ForceVertex(PointFromLatLng(LatLngFromDegrees(9, -60)))
	b.ForceVertex(PointFromLatLng(LatLngFromDegrees(9, 60)))
	b.AddEdge(PointFromLatLng(LatLngFromDegrees(0, -60)), PointFromLatLng(LatLngFromDegrees(0, 60)))

	if err := b.Build(); err != nil {
		t.Fatalf("Build() err = %v", err)
	}
	if !layer.isFull {
		t.Errorf("layer.isFull = false, want true")
	}
	if len(layer.edges) < 2 {
		t.Errorf("expected long edge to split due to MaxEdgeDeviation, got %d edge(s)", len(layer.edges))
	}
}

func TestBuilderSplitCrossingWithZeroToleranceAndForcedVertex(t *testing.T) {
	// SetIntersectionTolerance(0) after SetSplitCrossingEdges(true) must still
	// keep effective IntersectionTolerance >= intersectionError (no panic).
	opts := NewBuilderOptions().SetSplitCrossingEdges(true).SetIntersectionTolerance(0)
	if opts.IntersectionTolerance() < intersectionError {
		t.Fatalf("IntersectionTolerance() = %v, want >= %v", opts.IntersectionTolerance(), intersectionError)
	}
	b := NewBuilder(opts)
	layer := &graphCaptureLayer{
		opts: NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsKeep),
	}
	b.StartLayer(layer)

	a0 := PointFromLatLng(LatLngFromDegrees(-1, -1))
	a1 := PointFromLatLng(LatLngFromDegrees(1, 1))
	b0 := PointFromLatLng(LatLngFromDegrees(-1, 1))
	b1 := PointFromLatLng(LatLngFromDegrees(1, -1))
	// Force multiple vertices matching input endpoints when siteSnapRadiusCA == 0;
	// must NOT produce duplicate site IDs with identical coordinates.
	b.ForceVertex(a0)
	b.ForceVertex(a1)
	b.ForceVertex(b0)
	b.AddEdge(a0, a1)
	b.AddEdge(b0, b1)

	if err := b.Build(); err != nil {
		t.Fatalf("Build() err = %v", err)
	}
	if len(layer.vertices) != 5 {
		t.Fatalf("vertices = %d, want 5 (no duplicate forced sites)", len(layer.vertices))
	}
	if len(layer.edges) != 4 {
		t.Fatalf("edges = %d, want 4", len(layer.edges))
	}
	for _, e := range layer.edges {
		if layer.vertices[e.Src] == layer.vertices[e.Dst] {
			t.Errorf("zero-length edge (%d -> %d) emitted for identical coordinates", e.Src, e.Dst)
		}
	}
}
