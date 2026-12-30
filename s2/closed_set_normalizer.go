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

import "math"

// ClosedSetNormalizerOptions configures ClosedSetNormalizer and NormalizeClosedSet.
type ClosedSetNormalizerOptions struct {
	// SuppressLowerDimensions discards lower-dimensional edges that coincide
	// with higher-dimensional edges (polyline edges on polygon boundaries and
	// points on polyline/polygon vertices). Defaults to true.
	SuppressLowerDimensions bool
}

// NewClosedSetNormalizerOptions returns default ClosedSetNormalizerOptions
// with SuppressLowerDimensions enabled.
func NewClosedSetNormalizerOptions() *ClosedSetNormalizerOptions {
	return &ClosedSetNormalizerOptions{SuppressLowerDimensions: true}
}

// ClosedSetNormalizer transforms three BuilderGraphs (dimensions 0, 1, 2) under
// closed-set semantics:
//   - Polygon degenerate holes are discarded.
//   - Polygon sibling-pair shells are demoted to dimension 1 (polylines).
//   - Polygon single-vertex shells and degenerate polyline edges are demoted to dimension 0 (points).
//   - When SuppressLowerDimensions is true, lower-dimensional edges coinciding
//     with higher-dimensional edges are discarded.
type ClosedSetNormalizer struct {
	opts         ClosedSetNormalizerOptions
	graphOptsOut [3]BuilderGraphOptions
	graphOptsIn  [3]BuilderGraphOptions
	sentinel     BuilderGraphEdge
	isSuppressed []bool
	inEdges2     []int32
	newEdges     [3][]BuilderGraphEdge
	newInputIDs  [3][]int32
	newLex       *idSetLexicon
}

// NewClosedSetNormalizer constructs a ClosedSetNormalizer producing three
// graphs satisfying graphOptsOut (dimensions 0, 1, 2).
func NewClosedSetNormalizer(opts *ClosedSetNormalizerOptions, graphOptsOut [3]BuilderGraphOptions) *ClosedSetNormalizer {
	o := *NewClosedSetNormalizerOptions()
	if opts != nil {
		o = *opts
	}
	in := graphOptsOut
	for dim := range 3 {
		in[dim].AllowVertexFiltering = false
	}
	in[1].DegenerateEdges = DegenerateEdgesDiscardExcess
	in[2].DegenerateEdges = DegenerateEdgesDiscardExcess
	in[2].SiblingPairs = SiblingPairsDiscardExcess

	return &ClosedSetNormalizer{
		opts:         o,
		graphOptsOut: graphOptsOut,
		graphOptsIn:  in,
		sentinel:     BuilderGraphEdge{Src: math.MaxInt32, Dst: math.MaxInt32},
	}
}

// GraphOptions returns the BuilderGraphOptions required for the three input
// graphs passed to Run.
func (n *ClosedSetNormalizer) GraphOptions() [3]BuilderGraphOptions {
	return n.graphOptsIn
}

// Run normalizes the three input graphs (dimensions 0, 1, 2) and returns the
// three normalized output graphs.
func (n *ClosedSetNormalizer) Run(g [3]*BuilderGraph) ([3]*BuilderGraph, error) {
	var out [3]*BuilderGraph
	for dim := range 3 {
		n.newEdges[dim] = nil
		n.newInputIDs[dim] = nil
	}
	n.inEdges2 = nil
	n.isSuppressed = nil

	if n.opts.SuppressLowerDimensions {
		n.inEdges2 = g[2].InEdgeIDs()
		n.isSuppressed = make([]bool, g[0].NumVertices())
		for dim := 1; dim <= 2; dim++ {
			for e := int32(0); e < g[dim].NumEdges(); e++ {
				ed := g[dim].Edge(e)
				if ed.Src != ed.Dst {
					n.isSuppressed[ed.Src] = true
					n.isSuppressed[ed.Dst] = true
				}
			}
		}
	}

	if err := n.normalizeEdges(g); err != nil {
		return out, err
	}

	var modified [3]bool
	anyModified := false
	for dim := 2; dim >= 0; dim-- {
		if len(n.newEdges[dim]) != int(g[dim].NumEdges()) {
			anyModified = true
		}
		modified[dim] = anyModified
	}

	if !anyModified {
		for dim := range 3 {
			out[dim] = newBuilderGraph(
				n.graphOptsOut[dim],
				g[dim].vertices,
				g[dim].edges,
				g[dim].inputEdgeIDSetIDs,
				g[dim].inputEdgeIDSetLexicon,
				g[dim].labelSetIDs,
				g[dim].labelSetLexicon,
				g[dim].isFullPolygon,
			)
		}
		return out, nil
	}

	// Build a fresh lexicon copying the referenced input edge ID sets so
	// processBuilderGraphEdges can safely merge sets without mutating inputs.
	n.newLex = newIDSetLexicon()
	for dim := range 3 {
		lex := g[dim].inputEdgeIDSetLexicon
		if lex == nil {
			lex = g[0].inputEdgeIDSetLexicon
		}
		remapped := make([]int32, len(n.newInputIDs[dim]))
		for i, setID := range n.newInputIDs[dim] {
			if lex != nil {
				remapped[i] = n.newLex.add(lex.idSet(setID)...)
			} else {
				remapped[i] = emptySetID
			}
		}
		n.newInputIDs[dim] = remapped
	}

	for dim := range 3 {
		opts := n.graphOptsOut[dim]
		if modified[dim] {
			if err := processBuilderGraphEdges(&opts, &n.newEdges[dim], &n.newInputIDs[dim], n.newLex); err != nil {
				return out, err
			}
		}
		out[dim] = newBuilderGraph(
			opts,
			g[dim].vertices,
			n.newEdges[dim],
			n.newInputIDs[dim],
			n.newLex,
			g[dim].labelSetIDs,
			g[dim].labelSetLexicon,
			g[dim].isFullPolygon,
		)
	}
	return out, nil
}

func (n *ClosedSetNormalizer) advance(g *BuilderGraph, e *int32) BuilderGraphEdge {
	*e++
	if *e >= g.NumEdges() {
		return n.sentinel
	}
	return g.Edge(*e)
}

func (n *ClosedSetNormalizer) advanceIncoming(g *BuilderGraph, inEdges []int32, i *int) BuilderGraphEdge {
	*i++
	if *i >= len(inEdges) {
		return n.sentinel
	}
	return g.Edge(inEdges[*i]).Reverse()
}

func graphEdgeLessOrEq(a, b BuilderGraphEdge) bool {
	return a == b || graphEdgeLess(a, b)
}

func (n *ClosedSetNormalizer) normalizeEdges(g [3]*BuilderGraph) error {
	degeneracies, err := FindPolygonDegeneracies(g[2])
	if err != nil {
		return err
	}
	degIdx := 0

	e0, e1, e2 := int32(-1), int32(-1), int32(-1)
	inE2 := -1
	edge0 := n.advance(g[0], &e0)
	edge1 := n.advance(g[1], &e1)
	edge2 := n.advance(g[2], &e2)
	inEdge2 := n.advanceIncoming(g[2], n.inEdges2, &inE2)

	for {
		if graphEdgeLessOrEq(edge2, edge1) && graphEdgeLessOrEq(edge2, edge0) {
			if edge2 == n.sentinel {
				break
			}
			if degIdx >= len(degeneracies) || degeneracies[degIdx].EdgeID != e2 {
				n.addEdge(2, g[2], e2)
				for n.opts.SuppressLowerDimensions && edge1 == edge2 {
					edge1 = n.advance(g[1], &e1)
				}
			} else {
				isHole := degeneracies[degIdx].IsHole
				degIdx++
				if !isHole {
					if edge2.Src != edge2.Dst {
						n.addEdge(1, g[2], e2)
						for edge1 == edge2 {
							n.addEdge(1, g[1], e1)
							edge1 = n.advance(g[1], &e1)
						}
					} else if !n.suppressed(edge2.Src) {
						n.addEdge(0, g[2], e2)
					}
				}
			}
			edge2 = n.advance(g[2], &e2)
		} else if graphEdgeLessOrEq(edge1, edge0) {
			if edge1.Src != edge1.Dst {
				for graphEdgeLess(inEdge2, edge1) {
					inEdge2 = n.advanceIncoming(g[2], n.inEdges2, &inE2)
				}
				if edge1 != inEdge2 {
					n.addEdge(1, g[1], e1)
				}
			} else {
				if !n.suppressed(edge1.Src) {
					n.addEdge(0, g[1], e1)
				}
				if g[1].Options().EdgeType == BuilderEdgeTypeUndirected {
					e1++
				}
			}
			edge1 = n.advance(g[1], &e1)
		} else {
			if !n.suppressed(edge0.Src) {
				n.addEdge(0, g[0], e0)
			}
			edge0 = n.advance(g[0], &e0)
		}
	}
	return nil
}

func (n *ClosedSetNormalizer) addEdge(newDim int, g *BuilderGraph, e int32) {
	n.newEdges[newDim] = append(n.newEdges[newDim], g.Edge(e))
	n.newInputIDs[newDim] = append(n.newInputIDs[newDim], g.inputEdgeIDSetIDs[e])
}

func (n *ClosedSetNormalizer) suppressed(v int32) bool {
	return n.opts.SuppressLowerDimensions && n.isSuppressed[v]
}

type normalizeClosedSetShared struct {
	outputLayers [3]BuilderLayer
	normalizer   *ClosedSetNormalizer
	graphs       [3]*BuilderGraph
	graphsLeft   int
}

func (s *normalizeClosedSetShared) build(dim int, g *BuilderGraph) error {
	s.graphs[dim] = g
	s.graphsLeft--
	if s.graphsLeft > 0 {
		return nil
	}
	outGraphs, err := s.normalizer.Run(s.graphs)
	if err != nil {
		return err
	}
	for d := range 3 {
		if err := s.outputLayers[d].Build(outGraphs[d]); err != nil {
			return err
		}
	}
	return nil
}

type normalizeClosedSetDimLayer struct {
	dim    int
	opts   BuilderGraphOptions
	shared *normalizeClosedSetShared
}

func (l *normalizeClosedSetDimLayer) GraphOptions() BuilderGraphOptions { return l.opts }
func (l *normalizeClosedSetDimLayer) Build(g *BuilderGraph) error       { return l.shared.build(l.dim, g) }

// NormalizeClosedSet wraps three output layers (dimensions 0, 1, 2) with a
// ClosedSetNormalizer so that polygon/polyline degeneracies are normalized
// before each output layer's Build is invoked.
func NormalizeClosedSet(outputLayers [3]BuilderLayer, opts *ClosedSetNormalizerOptions) [3]BuilderLayer {
	var outOpts [3]BuilderGraphOptions
	for d := range 3 {
		outOpts[d] = outputLayers[d].GraphOptions()
	}
	shared := &normalizeClosedSetShared{
		outputLayers: outputLayers,
		normalizer:   NewClosedSetNormalizer(opts, outOpts),
		graphsLeft:   3,
	}
	inOpts := shared.normalizer.GraphOptions()
	var layers [3]BuilderLayer
	for d := range 3 {
		layers[d] = &normalizeClosedSetDimLayer{
			dim:    d,
			opts:   inOpts[d],
			shared: shared,
		}
	}
	return layers
}
