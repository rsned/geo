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
	"sort"
)

func isGraphFullyDegenerate(g *BuilderGraph) bool {
	edges := g.Edges()
	for e := int32(0); e < g.NumEdges(); e++ {
		edge := edges[e]
		if edge.Src == edge.Dst {
			continue
		}
		rev := edge.Reverse()
		idx := sort.Search(len(edges), func(i int) bool {
			return !graphEdgeLess(edges[i], rev)
		})
		if idx >= len(edges) || edges[idx] != rev {
			return false
		}
	}
	return true
}

// LaxPolygonLayerOptions configures LaxPolygonLayer and IndexedLaxPolygonLayer.
type LaxPolygonLayerOptions struct {
	// EdgeType indicates whether the input edges are directed or undirected.
	// Defaults to BuilderEdgeTypeDirected.
	EdgeType BuilderEdgeType

	// DegenerateBoundaries controls whether degenerate boundaries (isolated
	// vertices and sibling edge pairs) are discarded or preserved in the output
	// LaxPolygon. Defaults to BuilderDegenerateBoundariesKeep.
	DegenerateBoundaries BuilderDegenerateBoundaries

	// CollectLabels controls whether per-loop, per-edge label sets are captured
	// and accessible via EdgeLabels after Build.
	CollectLabels bool
}

// NewLaxPolygonLayerOptions returns default LaxPolygonLayerOptions (directed,
// keeping degenerate boundaries).
func NewLaxPolygonLayerOptions() *LaxPolygonLayerOptions {
	return &LaxPolygonLayerOptions{
		EdgeType:             BuilderEdgeTypeDirected,
		DegenerateBoundaries: BuilderDegenerateBoundariesKeep,
	}
}

// LaxPolygonLayer is a BuilderLayer that assembles edges (including optional
// degenerate loops and sibling edge pairs) into a LaxPolygon.
type LaxPolygonLayer struct {
	opts       LaxPolygonLayerOptions
	polygon    *LaxPolygon
	edgeLabels [][][]int32
}

// NewLaxPolygonLayer creates a LaxPolygonLayer with the given options (or
// defaults if opts is nil).
func NewLaxPolygonLayer(opts *LaxPolygonLayerOptions) *LaxPolygonLayer {
	o := *NewLaxPolygonLayerOptions()
	if opts != nil {
		o = *opts
	}
	return &LaxPolygonLayer{opts: o}
}

// Polygon returns the LaxPolygon assembled by Build (nil before Build is called).
func (l *LaxPolygonLayer) Polygon() *LaxPolygon { return l.polygon }

// EdgeLabels returns the per-loop, per-edge sorted labels collected during Build
// when LaxPolygonLayerOptions.CollectLabels is true.
func (l *LaxPolygonLayer) EdgeLabels() [][][]int32 { return l.edgeLabels }

// GraphOptions implements BuilderLayer.
func (l *LaxPolygonLayer) GraphOptions() BuilderGraphOptions {
	if l.opts.DegenerateBoundaries == BuilderDegenerateBoundariesDiscard {
		return NewBuilderGraphOptions(
			l.opts.EdgeType,
			DegenerateEdgesDiscard,
			DuplicateEdgesKeep,
			SiblingPairsDiscard,
		)
	}
	return NewBuilderGraphOptions(
		l.opts.EdgeType,
		DegenerateEdgesDiscardExcess,
		DuplicateEdgesKeep,
		SiblingPairsDiscardExcess,
	)
}

// Build implements BuilderLayer.
func (l *LaxPolygonLayer) Build(g *BuilderGraph) error {
	l.polygon = nil
	l.edgeLabels = nil
	if g.NumEdges() == 0 {
		isFull, err := g.IsFullPolygon()
		if err != nil {
			l.polygon = LaxPolygonFromPoints(nil)
			return err
		}
		if isFull {
			l.polygon = LaxPolygonFromPoints([][]Point{{}})
		} else {
			l.polygon = LaxPolygonFromPoints(nil)
		}
		return nil
	}

	var edgeLoops [][]int32
	prependFullLoop := false
	if g.Options().EdgeType == BuilderEdgeTypeDirected {
		if l.opts.DegenerateBoundaries == BuilderDegenerateBoundariesKeep && isGraphFullyDegenerate(g) {
			isFull, err := g.IsFullPolygon()
			if err != nil {
				l.polygon = LaxPolygonFromPoints(nil)
				return err
			}
			prependFullLoop = isFull
		}
		loops, err := g.DirectedLoops(BuilderLoopTypeCircuit)
		if err != nil {
			l.polygon = LaxPolygonFromPoints(nil)
			return err
		}
		edgeLoops = loops
	} else {
		comps, err := g.UndirectedComponents(BuilderLoopTypeCircuit)
		if err != nil {
			l.polygon = LaxPolygonFromPoints(nil)
			return err
		}
		for _, comp := range comps {
			// Pick the orientation with smaller total area (<= 2*Pi) for each
			// undirected component (skipping <3-vertex degenerate loops for Area).
			var area0 float64
			for _, el := range comp[0] {
				if len(el) < 3 {
					continue
				}
				verts := make([]Point, len(el))
				for i, e := range el {
					verts[i] = g.Vertex(g.Edge(e).Src)
				}
				area0 += LoopFromPoints(verts).Area()
			}
			if area0 <= 2*math.Pi {
				edgeLoops = append(edgeLoops, comp[0]...)
			} else {
				edgeLoops = append(edgeLoops, comp[1]...)
			}
		}
	}

	offset := 0
	if prependFullLoop {
		offset = 1
	}
	loops := make([][]Point, len(edgeLoops)+offset)
	if prependFullLoop {
		loops[0] = []Point{}
	}
	for i, el := range edgeLoops {
		verts := make([]Point, len(el))
		for j, e := range el {
			verts[j] = g.Vertex(g.Edge(e).Src)
		}
		loops[i+offset] = verts
	}
	l.polygon = LaxPolygonFromPoints(loops)
	if l.opts.CollectLabels {
		fetcher := NewBuilderLabelFetcher(g, l.opts.EdgeType)
		collected := collectLoopEdgeLabels(fetcher, edgeLoops)
		if prependFullLoop {
			l.edgeLabels = make([][][]int32, len(collected)+1)
			copy(l.edgeLabels[1:], collected)
		} else {
			l.edgeLabels = collected
		}
	}
	return nil
}

// IndexedLaxPolygonLayer is a BuilderLayer that builds a LaxPolygon and adds it
// (if non-empty) to a ShapeIndex.
type IndexedLaxPolygonLayer struct {
	index *ShapeIndex
	layer *LaxPolygonLayer
}

// NewIndexedLaxPolygonLayer creates an IndexedLaxPolygonLayer targeting index.
func NewIndexedLaxPolygonLayer(index *ShapeIndex, opts *LaxPolygonLayerOptions) *IndexedLaxPolygonLayer {
	return &IndexedLaxPolygonLayer{
		index: index,
		layer: NewLaxPolygonLayer(opts),
	}
}

// Polygon returns the assembled LaxPolygon.
func (l *IndexedLaxPolygonLayer) Polygon() *LaxPolygon { return l.layer.Polygon() }

// EdgeLabels returns collected per-edge labels when CollectLabels is enabled.
func (l *IndexedLaxPolygonLayer) EdgeLabels() [][][]int32 { return l.layer.EdgeLabels() }

// GraphOptions implements BuilderLayer.
func (l *IndexedLaxPolygonLayer) GraphOptions() BuilderGraphOptions {
	return l.layer.GraphOptions()
}

// Build implements BuilderLayer.
func (l *IndexedLaxPolygonLayer) Build(g *BuilderGraph) error {
	if err := l.layer.Build(g); err != nil {
		return err
	}
	if poly := l.layer.Polygon(); poly != nil && !poly.IsEmpty() && l.index != nil {
		l.index.Add(poly)
	}
	return nil
}
