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
)

var (
	// ErrBuilderEdgesDoNotFormPolyline is returned by PolylineLayer when the input
	// edges cannot be assembled into a single unbroken polyline.
	ErrBuilderEdgesDoNotFormPolyline = errors.New("s2builder: input edges cannot be assembled into a single polyline")

	// ErrBuilderNonDegenerateEdges is returned by IndexedPointVectorLayer when
	// non-degenerate edges are present in its graph.
	ErrBuilderNonDegenerateEdges = errors.New("s2builder: found non-degenerate edges in point vector layer")
)

// PolygonLayerOptions configures PolygonLayer and IndexedPolygonLayer.
type PolygonLayerOptions struct {
	// EdgeType indicates whether the input edges are directed or undirected.
	// Defaults to BuilderEdgeTypeDirected.
	EdgeType BuilderEdgeType

	// Validate runs Polygon.Validate on the assembled polygon and returns any
	// validation error from Build.
	Validate bool

	// CollectLabels controls whether per-loop, per-edge label sets are captured
	// and accessible via PolygonLayer.EdgeLabels after Build.
	CollectLabels bool
}

// PolygonLayer is a BuilderLayer that assembles edges into a Polygon.
type PolygonLayer struct {
	opts       PolygonLayerOptions
	polygon    *Polygon
	edgeLabels [][][]int32
}

// NewPolygonLayer creates a PolygonLayer with the given options (or defaults
// if opts is nil).
func NewPolygonLayer(opts *PolygonLayerOptions) *PolygonLayer {
	var o PolygonLayerOptions
	if opts != nil {
		o = *opts
	}
	return &PolygonLayer{opts: o}
}

// Polygon returns the Polygon assembled by Build (nil before Build is called).
func (l *PolygonLayer) Polygon() *Polygon { return l.polygon }

// EdgeLabels returns the per-loop, per-edge sorted labels collected during Build
// when PolygonLayerOptions.CollectLabels is true. EdgeLabels()[i][j] holds the
// labels for edge j of Polygon().Loop(i).
func (l *PolygonLayer) EdgeLabels() [][][]int32 { return l.edgeLabels }

// GraphOptions implements BuilderLayer.
func (l *PolygonLayer) GraphOptions() BuilderGraphOptions {
	return NewBuilderGraphOptions(
		l.opts.EdgeType,
		DegenerateEdgesDiscard,
		DuplicateEdgesKeep,
		SiblingPairsDiscard,
	)
}

func appendLoopsFromGraph(g *BuilderGraph, edgeLoops [][]int32) []*Loop {
	loops := make([]*Loop, 0, len(edgeLoops))
	for _, edgeLoop := range edgeLoops {
		verts := make([]Point, len(edgeLoop))
		for i, e := range edgeLoop {
			verts[i] = g.Vertex(g.Edge(e).Src)
		}
		loops = append(loops, LoopFromPoints(verts))
	}
	return loops
}

func collectLoopEdgeLabels(fetcher *BuilderLabelFetcher, edgeLoops [][]int32) [][][]int32 {
	out := make([][][]int32, len(edgeLoops))
	for i, edgeLoop := range edgeLoops {
		loopLabels := make([][]int32, len(edgeLoop))
		for j, e := range edgeLoop {
			loopLabels[j] = fetcher.Fetch(e)
		}
		out[i] = loopLabels
	}
	return out
}

// Build implements BuilderLayer.
func (l *PolygonLayer) Build(g *BuilderGraph) error {
	l.polygon = nil
	l.edgeLabels = nil
	if g.NumEdges() == 0 {
		isFull, err := g.IsFullPolygon()
		if err != nil {
			l.polygon = PolygonFromLoops(nil)
			return err
		}
		if isFull {
			l.polygon = FullPolygon()
		} else {
			l.polygon = PolygonFromLoops(nil)
		}
		return nil
	}

	type loopOrig struct {
		idx            int
		containsOrigin bool
	}
	var loopMap map[*Loop]loopOrig
	var rawLabels [][][]int32

	if g.Options().EdgeType == BuilderEdgeTypeDirected {
		edgeLoops, err := g.DirectedLoops(BuilderLoopTypeSimple)
		if err != nil {
			return err
		}
		loops := appendLoopsFromGraph(g, edgeLoops)
		if l.opts.CollectLabels {
			fetcher := NewBuilderLabelFetcher(g, l.opts.EdgeType)
			rawLabels = collectLoopEdgeLabels(fetcher, edgeLoops)
			loopMap = make(map[*Loop]loopOrig, len(loops))
			for i, lp := range loops {
				loopMap[lp] = loopOrig{idx: i, containsOrigin: lp.ContainsOrigin()}
			}
		}
		l.polygon = PolygonFromOrientedLoops(loops)
	} else {
		comps, err := g.UndirectedComponents(BuilderLoopTypeSimple)
		if err != nil {
			return err
		}
		var fetcher *BuilderLabelFetcher
		if l.opts.CollectLabels {
			fetcher = NewBuilderLabelFetcher(g, l.opts.EdgeType)
		}
		var loops []*Loop
		for _, comp := range comps {
			loops = append(loops, appendLoopsFromGraph(g, comp[0])...)
			if fetcher != nil {
				rawLabels = append(rawLabels, collectLoopEdgeLabels(fetcher, comp[0])...)
			}
		}
		if l.opts.CollectLabels {
			loopMap = make(map[*Loop]loopOrig, len(loops))
			for i, lp := range loops {
				loopMap[lp] = loopOrig{idx: i, containsOrigin: lp.ContainsOrigin()}
			}
		}
		for _, lp := range loops {
			lp.Normalize()
		}
		l.polygon = PolygonFromLoops(loops)
	}

	if l.opts.CollectLabels && loopMap != nil {
		reordered := make([][][]int32, l.polygon.NumLoops())
		for i := range l.polygon.NumLoops() {
			lp := l.polygon.Loop(i)
			orig := loopMap[lp]
			labels := rawLabels[orig.idx]
			if lp.ContainsOrigin() != orig.containsOrigin && len(labels) > 1 {
				// Loop.Invert reverses vertices, which reverses edges 0..n-2 while
				// keeping edge n-1 (the closing edge) in the last slot.
				slices.Reverse(labels[:len(labels)-1])
			}
			reordered[i] = labels
		}
		l.edgeLabels = reordered
	}

	if l.opts.Validate {
		return l.polygon.Validate()
	}
	return nil
}

// IndexedPolygonLayer is a BuilderLayer that builds a Polygon and adds it to
// a ShapeIndex if non-empty.
type IndexedPolygonLayer struct {
	index *ShapeIndex
	layer *PolygonLayer
}

// NewIndexedPolygonLayer creates an IndexedPolygonLayer targeting index.
func NewIndexedPolygonLayer(index *ShapeIndex, opts *PolygonLayerOptions) *IndexedPolygonLayer {
	return &IndexedPolygonLayer{
		index: index,
		layer: NewPolygonLayer(opts),
	}
}

// GraphOptions implements BuilderLayer.
func (l *IndexedPolygonLayer) GraphOptions() BuilderGraphOptions {
	return l.layer.GraphOptions()
}

// Build implements BuilderLayer.
func (l *IndexedPolygonLayer) Build(g *BuilderGraph) error {
	if err := l.layer.Build(g); err != nil {
		return err
	}
	if p := l.layer.Polygon(); p != nil && !p.IsEmpty() {
		l.index.Add(p)
	}
	return nil
}

// PolylineLayerOptions configures PolylineLayer and IndexedPolylineLayer.
type PolylineLayerOptions struct {
	EdgeType      BuilderEdgeType
	Validate      bool
	CollectLabels bool
}

// PolylineLayer is a BuilderLayer that assembles edges into a single Polyline.
type PolylineLayer struct {
	opts       PolylineLayerOptions
	polyline   *Polyline
	edgeLabels [][]int32
}

// NewPolylineLayer creates a PolylineLayer with the given options (or defaults
// if opts is nil).
func NewPolylineLayer(opts *PolylineLayerOptions) *PolylineLayer {
	var o PolylineLayerOptions
	if opts != nil {
		o = *opts
	}
	return &PolylineLayer{opts: o}
}

// Polyline returns the assembled Polyline (nil before Build is called).
func (l *PolylineLayer) Polyline() *Polyline { return l.polyline }

// EdgeLabels returns per-edge sorted labels collected when CollectLabels is true.
func (l *PolylineLayer) EdgeLabels() [][]int32 { return l.edgeLabels }

// GraphOptions implements BuilderLayer.
func (l *PolylineLayer) GraphOptions() BuilderGraphOptions {
	return NewBuilderGraphOptions(
		l.opts.EdgeType,
		DegenerateEdgesDiscard,
		DuplicateEdgesKeep,
		SiblingPairsKeep,
	)
}

// Build implements BuilderLayer.
func (l *PolylineLayer) Build(g *BuilderGraph) error {
	l.polyline = nil
	l.edgeLabels = nil
	if g.NumEdges() == 0 {
		pl := Polyline{}
		l.polyline = &pl
		return nil
	}
	edgePolylines := g.Polylines(BuilderPolylineTypeWalk)
	if len(edgePolylines) != 1 {
		return ErrBuilderEdgesDoNotFormPolyline
	}
	ep := edgePolylines[0]
	verts := make([]Point, 0, len(ep)+1)
	verts = append(verts, g.Vertex(g.Edge(ep[0]).Src))
	for _, e := range ep {
		verts = append(verts, g.Vertex(g.Edge(e).Dst))
	}
	if l.opts.CollectLabels {
		fetcher := NewBuilderLabelFetcher(g, l.opts.EdgeType)
		l.edgeLabels = make([][]int32, len(ep))
		for i, e := range ep {
			l.edgeLabels[i] = fetcher.Fetch(e)
		}
	}
	pl := Polyline(verts)
	l.polyline = &pl
	if l.opts.Validate {
		return l.polyline.Validate()
	}
	return nil
}

// IndexedPolylineLayer is a BuilderLayer that builds a Polyline and adds it to
// a ShapeIndex if non-empty.
type IndexedPolylineLayer struct {
	index *ShapeIndex
	layer *PolylineLayer
}

// NewIndexedPolylineLayer creates an IndexedPolylineLayer targeting index.
func NewIndexedPolylineLayer(index *ShapeIndex, opts *PolylineLayerOptions) *IndexedPolylineLayer {
	return &IndexedPolylineLayer{
		index: index,
		layer: NewPolylineLayer(opts),
	}
}

// GraphOptions implements BuilderLayer.
func (l *IndexedPolylineLayer) GraphOptions() BuilderGraphOptions {
	return l.layer.GraphOptions()
}

// Build implements BuilderLayer.
func (l *IndexedPolylineLayer) Build(g *BuilderGraph) error {
	if err := l.layer.Build(g); err != nil {
		return err
	}
	if pl := l.layer.Polyline(); pl != nil && len(*pl) > 0 {
		l.index.Add(pl)
	}
	return nil
}

// PolylineVectorLayerOptions configures PolylineVectorLayer and
// IndexedPolylineVectorLayer. Always start from NewPolylineVectorLayerOptions
// so DuplicateEdges and SiblingPairs default to Keep rather than their zero
// values (Merge / Discard). SiblingPairs must be SiblingPairsDiscard,
// SiblingPairsDiscardExcess, or SiblingPairsKeep.
type PolylineVectorLayerOptions struct {
	EdgeType       BuilderEdgeType
	PolylineType   BuilderPolylineType
	DuplicateEdges DuplicateEdges
	SiblingPairs   SiblingPairs
	Validate       bool
	CollectLabels  bool
}

// NewPolylineVectorLayerOptions returns default options (Directed, Path,
// Keep duplicates, Keep sibling pairs).
func NewPolylineVectorLayerOptions() *PolylineVectorLayerOptions {
	return &PolylineVectorLayerOptions{
		EdgeType:       BuilderEdgeTypeDirected,
		PolylineType:   BuilderPolylineTypePath,
		DuplicateEdges: DuplicateEdgesKeep,
		SiblingPairs:   SiblingPairsKeep,
	}
}

// PolylineVectorLayer is a BuilderLayer that assembles edges into zero or more
// Polylines.
type PolylineVectorLayer struct {
	opts       PolylineVectorLayerOptions
	polylines  []*Polyline
	edgeLabels [][][]int32
}

// NewPolylineVectorLayer creates a PolylineVectorLayer with the given options
// (or defaults if opts is nil). Panics if SiblingPairs is Require or Create.
func NewPolylineVectorLayer(opts *PolylineVectorLayerOptions) *PolylineVectorLayer {
	if opts == nil {
		opts = NewPolylineVectorLayerOptions()
	}
	if opts.SiblingPairs == SiblingPairsRequire || opts.SiblingPairs == SiblingPairsCreate {
		panic("s2builder: PolylineVectorLayer does not support SiblingPairsRequire or SiblingPairsCreate")
	}
	return &PolylineVectorLayer{opts: *opts}
}

// Polylines returns the slice of assembled Polylines.
func (l *PolylineVectorLayer) Polylines() []*Polyline { return l.polylines }

// EdgeLabels returns per-polyline, per-edge sorted labels collected when
// CollectLabels is true.
func (l *PolylineVectorLayer) EdgeLabels() [][][]int32 { return l.edgeLabels }

// GraphOptions implements BuilderLayer.
func (l *PolylineVectorLayer) GraphOptions() BuilderGraphOptions {
	return NewBuilderGraphOptions(
		l.opts.EdgeType,
		DegenerateEdgesDiscard,
		l.opts.DuplicateEdges,
		l.opts.SiblingPairs,
	)
}

// Build implements BuilderLayer.
func (l *PolylineVectorLayer) Build(g *BuilderGraph) error {
	l.polylines = nil
	l.edgeLabels = nil
	edgePolylines := g.Polylines(l.opts.PolylineType)
	l.polylines = make([]*Polyline, 0, len(edgePolylines))

	var fetcher *BuilderLabelFetcher
	if l.opts.CollectLabels {
		fetcher = NewBuilderLabelFetcher(g, l.opts.EdgeType)
		l.edgeLabels = make([][][]int32, 0, len(edgePolylines))
	}

	var firstErr error
	for _, ep := range edgePolylines {
		verts := make([]Point, 0, len(ep)+1)
		verts = append(verts, g.Vertex(g.Edge(ep[0]).Src))
		for _, e := range ep {
			verts = append(verts, g.Vertex(g.Edge(e).Dst))
		}
		pl := Polyline(verts)
		if l.opts.Validate {
			if err := pl.Validate(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		l.polylines = append(l.polylines, &pl)
		if fetcher != nil {
			labels := make([][]int32, len(ep))
			for i, e := range ep {
				labels[i] = fetcher.Fetch(e)
			}
			l.edgeLabels = append(l.edgeLabels, labels)
		}
	}
	return firstErr
}

// IndexedPolylineVectorLayer is a BuilderLayer that builds polylines and adds
// each to a ShapeIndex.
type IndexedPolylineVectorLayer struct {
	index *ShapeIndex
	layer *PolylineVectorLayer
}

// NewIndexedPolylineVectorLayer creates an IndexedPolylineVectorLayer targeting index.
func NewIndexedPolylineVectorLayer(index *ShapeIndex, opts *PolylineVectorLayerOptions) *IndexedPolylineVectorLayer {
	return &IndexedPolylineVectorLayer{
		index: index,
		layer: NewPolylineVectorLayer(opts),
	}
}

// GraphOptions implements BuilderLayer.
func (l *IndexedPolylineVectorLayer) GraphOptions() BuilderGraphOptions {
	return l.layer.GraphOptions()
}

// Build implements BuilderLayer.
func (l *IndexedPolylineVectorLayer) Build(g *BuilderGraph) error {
	if err := l.layer.Build(g); err != nil {
		return err
	}
	for _, pl := range l.layer.Polylines() {
		if len(*pl) > 0 {
			l.index.Add(pl)
		}
	}
	return nil
}

// IndexedPointVectorLayer is a BuilderLayer that collects degenerate point
// edges into a PointVector and adds it to a ShapeIndex if non-empty.
type IndexedPointVectorLayer struct {
	index          *ShapeIndex
	duplicateEdges DuplicateEdges
}

// NewIndexedPointVectorLayer creates an IndexedPointVectorLayer targeting index.
func NewIndexedPointVectorLayer(index *ShapeIndex, duplicateEdges DuplicateEdges) *IndexedPointVectorLayer {
	return &IndexedPointVectorLayer{
		index:          index,
		duplicateEdges: duplicateEdges,
	}
}

// GraphOptions implements BuilderLayer.
func (l *IndexedPointVectorLayer) GraphOptions() BuilderGraphOptions {
	return NewBuilderGraphOptions(
		BuilderEdgeTypeDirected,
		DegenerateEdgesKeep,
		l.duplicateEdges,
		SiblingPairsKeep,
	)
}

// Build implements BuilderLayer. Returns ErrBuilderNonDegenerateEdges if any
// edge in the graph is non-degenerate.
func (l *IndexedPointVectorLayer) Build(g *BuilderGraph) error {
	var pts PointVector
	for e := int32(0); e < g.NumEdges(); e++ {
		ed := g.Edge(e)
		if ed.Src != ed.Dst {
			return ErrBuilderNonDegenerateEdges
		}
		pts = append(pts, g.Vertex(ed.Src))
	}
	if len(pts) > 0 {
		l.index.Add(&pts)
	}
	return nil
}
