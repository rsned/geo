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
)

func makeTestGraph(
	t *testing.T,
	opts BuilderGraphOptions,
	vertices []Point,
	rawEdges []BuilderGraphEdge,
	edgeLabels [][]int32,
) (*BuilderGraph, error) {
	t.Helper()
	inputLex := newIDSetLexicon()
	labelLex := newIDSetLexicon()

	edges := make([]BuilderGraphEdge, 0, len(rawEdges)*2)
	inputIDs := make([]int32, 0, len(rawEdges)*2)
	var labelSetIDs []int32
	if edgeLabels != nil {
		labelSetIDs = make([]int32, len(rawEdges))
		for i, ls := range edgeLabels {
			labelSetIDs[i] = labelLex.add(ls...)
		}
	}
	for i, e := range rawEdges {
		edges = append(edges, e)
		inputIDs = append(inputIDs, inputLex.add(int32(i)))
		if opts.EdgeType == BuilderEdgeTypeUndirected {
			edges = append(edges, e.Reverse())
			inputIDs = append(inputIDs, emptySetID)
		}
	}
	err := processBuilderGraphEdges(&opts, &edges, &inputIDs, inputLex)
	return newBuilderGraph(opts, vertices, edges, inputIDs, inputLex, labelSetIDs, labelLex, nil), err
}

func TestBuilderGraphProcessEdgesOptions(t *testing.T) {
	pts := []Point{
		PointFromLatLng(LatLngFromDegrees(0, 0)),
		PointFromLatLng(LatLngFromDegrees(0, 1)),
		PointFromLatLng(LatLngFromDegrees(1, 1)),
	}

	t.Run("discard degenerates and merge duplicates", func(t *testing.T) {
		opts := NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesMerge, SiblingPairsKeep)
		g, err := makeTestGraph(t, opts, pts, []BuilderGraphEdge{
			{0, 0}, {0, 1}, {0, 1}, {1, 2}, {2, 2},
		}, nil)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		want := []BuilderGraphEdge{{0, 1}, {1, 2}}
		if !slices.Equal(g.Edges(), want) {
			t.Fatalf("Edges() = %v, want %v", g.Edges(), want)
		}
		if got := g.InputEdgeIDs(0); !slices.Equal(got, []int32{1, 2}) {
			t.Errorf("InputEdgeIDs(0) = %v, want [1 2]", got)
		}
	})

	t.Run("discard excess degenerates", func(t *testing.T) {
		opts := NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscardExcess, DuplicateEdgesKeep, SiblingPairsKeep)
		g, err := makeTestGraph(t, opts, pts, []BuilderGraphEdge{
			{0, 0}, {0, 1}, {2, 2}, {2, 2},
		}, nil)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		// Vertex 0 has non-degenerate edge {0,1} so {0,0} is discarded; vertex 2 keeps one merged {2,2}.
		want := []BuilderGraphEdge{{0, 1}, {2, 2}}
		if !slices.Equal(g.Edges(), want) {
			t.Fatalf("Edges() = %v, want %v", g.Edges(), want)
		}
	})

	t.Run("sibling pairs discard", func(t *testing.T) {
		opts := NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsDiscard)
		g, err := makeTestGraph(t, opts, pts, []BuilderGraphEdge{
			{0, 1}, {1, 0}, {1, 2}, {1, 2}, {2, 1},
		}, nil)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		want := []BuilderGraphEdge{{1, 2}}
		if !slices.Equal(g.Edges(), want) {
			t.Fatalf("Edges() = %v, want %v", g.Edges(), want)
		}
	})

	t.Run("sibling pairs require error and create", func(t *testing.T) {
		reqOpts := NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsRequire)
		_, err := makeTestGraph(t, reqOpts, pts, []BuilderGraphEdge{{0, 1}}, nil)
		if !errors.Is(err, ErrBuilderMissingSiblingEdges) {
			t.Fatalf("SiblingPairsRequire err = %v, want ErrBuilderMissingSiblingEdges", err)
		}

		createOpts := NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsCreate)
		g, err := makeTestGraph(t, createOpts, pts, []BuilderGraphEdge{{0, 1}}, nil)
		if err != nil {
			t.Fatalf("SiblingPairsCreate err = %v", err)
		}
		want := []BuilderGraphEdge{{0, 1}, {1, 0}}
		if !slices.Equal(g.Edges(), want) {
			t.Fatalf("Edges() = %v, want %v", g.Edges(), want)
		}
	})
}

func TestBuilderGraphDirectedLoopsSimpleAndCircuit(t *testing.T) {
	// Figure-8 sharing vertex 1: loop A = 0->1->2->0, loop B = 1->3->4->1.
	pts := []Point{
		PointFromLatLng(LatLngFromDegrees(0, 0)),   // 0
		PointFromLatLng(LatLngFromDegrees(0, 1)),   // 1 (shared)
		PointFromLatLng(LatLngFromDegrees(1, 0.5)), // 2
		PointFromLatLng(LatLngFromDegrees(0, 2)),   // 3
		PointFromLatLng(LatLngFromDegrees(1, 1.5)), // 4
	}
	opts := NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsDiscard)
	g, err := makeTestGraph(t, opts, pts, []BuilderGraphEdge{
		{0, 1}, {1, 2}, {2, 0},
		{1, 3}, {3, 4}, {4, 1},
	}, nil)
	if err != nil {
		t.Fatalf("makeTestGraph: %v", err)
	}

	simpleLoops, err := g.DirectedLoops(BuilderLoopTypeSimple)
	if err != nil {
		t.Fatalf("DirectedLoops(Simple): %v", err)
	}
	if len(simpleLoops) != 2 {
		t.Fatalf("Simple loops count = %d, want 2: %v", len(simpleLoops), simpleLoops)
	}
	for i, loop := range simpleLoops {
		if len(loop) != 3 {
			t.Errorf("Simple loop %d len = %d, want 3", i, len(loop))
		}
	}

	// Unbalanced edges must fail with ErrBuilderEdgesDoNotFormLoops.
	gBad, _ := makeTestGraph(t, opts, pts, []BuilderGraphEdge{{0, 1}, {1, 2}}, nil)
	if _, err := gBad.DirectedLoops(BuilderLoopTypeSimple); !errors.Is(err, ErrBuilderEdgesDoNotFormLoops) {
		t.Errorf("unbalanced DirectedLoops err = %v, want ErrBuilderEdgesDoNotFormLoops", err)
	}
}

func TestBuilderGraphUndirectedComponentsAndLabels(t *testing.T) {
	// Square 0-1-2-3-0 with labels on each edge.
	pts := []Point{
		PointFromLatLng(LatLngFromDegrees(0, 0)),
		PointFromLatLng(LatLngFromDegrees(0, 1)),
		PointFromLatLng(LatLngFromDegrees(1, 1)),
		PointFromLatLng(LatLngFromDegrees(1, 0)),
	}
	opts := NewBuilderGraphOptions(BuilderEdgeTypeUndirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsDiscard)
	g, err := makeTestGraph(t, opts, pts, []BuilderGraphEdge{
		{0, 1}, {1, 2}, {2, 3}, {3, 0},
	}, [][]int32{{10}, {20}, {30}, {40}})
	if err != nil {
		t.Fatalf("makeTestGraph: %v", err)
	}

	comps, err := g.UndirectedComponents(BuilderLoopTypeSimple)
	if err != nil {
		t.Fatalf("UndirectedComponents: %v", err)
	}
	if len(comps) != 1 || len(comps[0][0]) != 1 || len(comps[0][1]) != 1 {
		t.Fatalf("unexpected UndirectedComponents: %v", comps)
	}
	if len(comps[0][0][0]) != 4 || len(comps[0][1][0]) != 4 {
		t.Fatalf("expected 4 edges in each complement, got %d and %d", len(comps[0][0][0]), len(comps[0][1][0]))
	}

	// Verify LabelFetcher returns original labels even on reversed sibling edges.
	fetcher := NewBuilderLabelFetcher(g, BuilderEdgeTypeUndirected)
	for _, e := range comps[0][1][0] {
		ls := fetcher.Fetch(e)
		if len(ls) != 1 {
			t.Errorf("Fetch(%d) = %v, want 1 label", e, ls)
		}
	}
}

func TestBuilderGraphDirectedComponentsDiscardFilament(t *testing.T) {
	// Triangle 0-1-2-0 with a filament spur 2->3 and 3->2.
	pts := []Point{
		PointFromLatLng(LatLngFromDegrees(0, 0)),
		PointFromLatLng(LatLngFromDegrees(0, 1)),
		PointFromLatLng(LatLngFromDegrees(1, 0.5)),
		PointFromLatLng(LatLngFromDegrees(2, 0.5)),
	}
	opts := NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesMerge, SiblingPairsCreate)
	g, err := makeTestGraph(t, opts, pts, []BuilderGraphEdge{
		{0, 1}, {1, 2}, {2, 0}, {2, 3}, {3, 2},
	}, nil)
	if err != nil {
		t.Fatalf("makeTestGraph: %v", err)
	}

	comps, err := g.DirectedComponents(BuilderDegenerateBoundariesDiscard)
	if err != nil {
		t.Fatalf("DirectedComponents: %v", err)
	}
	if len(comps) != 1 || len(comps[0]) != 2 {
		t.Fatalf("expected 1 component with 2 non-degenerate loops (interior + exterior), got %v", comps)
	}
	for i, loop := range comps[0] {
		if len(loop) != 3 {
			t.Errorf("component loop %d len = %d, want 3 (filament should be stripped)", i, len(loop))
		}
	}
	// Verify degenerate edge with BuilderDegenerateBoundariesDiscard does not panic.
	degOpts := NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscardExcess, DuplicateEdgesMerge, SiblingPairsCreate)
	gDeg, err := makeTestGraph(t, degOpts, pts, []BuilderGraphEdge{{0, 0}}, nil)
	if err != nil {
		t.Fatalf("makeTestGraph deg: %v", err)
	}
	degComps, err := gDeg.DirectedComponents(BuilderDegenerateBoundariesDiscard)
	if err != nil {
		t.Fatalf("DirectedComponents(deg) err: %v", err)
	}
	if len(degComps) != 0 {
		t.Errorf("expected degenerate edge component discarded, got %v", degComps)
	}
}

func TestBuilderGraphPolylinesPathAndWalk(t *testing.T) {
	pts := []Point{
		PointFromLatLng(LatLngFromDegrees(0, 0)),
		PointFromLatLng(LatLngFromDegrees(0, 1)),
		PointFromLatLng(LatLngFromDegrees(0, 2)),
		PointFromLatLng(LatLngFromDegrees(1, 1)),
	}
	// Y-branch: 0->1->2 and 1->3.
	opts := NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsKeep)
	g, err := makeTestGraph(t, opts, pts, []BuilderGraphEdge{
		{0, 1}, {1, 2}, {1, 3},
	}, nil)
	if err != nil {
		t.Fatalf("makeTestGraph: %v", err)
	}

	paths := g.Polylines(BuilderPolylineTypePath)
	if len(paths) != 3 {
		t.Errorf("Polylines(Path) = %d polylines, want 3 (split at branch vertex 1)", len(paths))
	}

	walks := g.Polylines(BuilderPolylineTypeWalk)
	if len(walks) != 2 {
		t.Errorf("Polylines(Walk) = %d polylines, want 2", len(walks))
	}

	// Single chain 0->1->2->3 with loop back to 1 (revisiting vertex 1).
	g2, err := makeTestGraph(t, opts, pts, []BuilderGraphEdge{
		{0, 1}, {1, 2}, {2, 3}, {3, 1},
	}, nil)
	if err != nil {
		t.Fatalf("makeTestGraph g2: %v", err)
	}
	walks2 := g2.Polylines(BuilderPolylineTypeWalk)
	if len(walks2) != 1 || len(walks2[0]) != 4 {
		t.Errorf("Polylines(Walk) with loop = %v, want 1 walk of 4 edges", walks2)
	}
}

func TestBuilderGraphFilterVerticesAndMaps(t *testing.T) {
	pts := []Point{
		PointFromLatLng(LatLngFromDegrees(0, 0)),
		PointFromLatLng(LatLngFromDegrees(0, 1)),
		PointFromLatLng(LatLngFromDegrees(1, 1)),
		PointFromLatLng(LatLngFromDegrees(1, 0)),
	}
	edges := []BuilderGraphEdge{{1, 3}, {3, 1}}
	filtered := FilterBuilderVertices(pts, edges)
	if len(filtered) != 2 || filtered[0] != pts[1] || filtered[1] != pts[3] {
		t.Fatalf("FilterBuilderVertices = %v, want [%v, %v]", filtered, pts[1], pts[3])
	}
	if !slices.Equal(edges, []BuilderGraphEdge{{0, 1}, {1, 0}}) {
		t.Fatalf("renumbered edges = %v, want [{0 1} {1 0}]", edges)
	}

	opts := NewBuilderGraphOptions(BuilderEdgeTypeDirected, DegenerateEdgesDiscard, DuplicateEdgesKeep, SiblingPairsKeep)
	g, err := makeTestGraph(t, opts, filtered, edges, nil)
	if err != nil {
		t.Fatalf("makeTestGraph: %v", err)
	}
	outMap := NewVertexOutMap(g)
	inMap := NewVertexInMap(g)
	if outMap.Degree(0) != 1 || inMap.Degree(0) != 1 {
		t.Errorf("vertex 0 out/in degree = %d/%d, want 1/1", outMap.Degree(0), inMap.Degree(0))
	}
	b, e := outMap.EdgeIDRangeBetween(0, 1)
	if b != 0 || e != 1 {
		t.Errorf("EdgeIDRangeBetween(0,1) = [%d,%d), want [0,1)", b, e)
	}

	// Verify IsFullPolygonUnspecified error.
	gEmpty := newBuilderGraph(opts, nil, nil, nil, nil, nil, nil, IsFullPolygonUnspecified)
	if _, err := gEmpty.IsFullPolygon(); !errors.Is(err, ErrBuilderIsFullPredicateNotSpecified) {
		t.Errorf("IsFullPolygonUnspecified err = %v, want ErrBuilderIsFullPredicateNotSpecified", err)
	}
}
