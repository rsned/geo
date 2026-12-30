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
	"sort"
)

// BuilderEdgeType indicates whether input edges are directed or undirected.
type BuilderEdgeType int

const (
	// BuilderEdgeTypeDirected indicates directed input edges (preferred).
	BuilderEdgeTypeDirected BuilderEdgeType = iota
	// BuilderEdgeTypeUndirected indicates undirected input edges.
	BuilderEdgeTypeUndirected
)

// DegenerateEdges controls how degenerate edges (edges from a vertex to itself)
// are handled when building a BuilderGraph.
type DegenerateEdges int

const (
	// DegenerateEdgesDiscard discards all degenerate edges.
	DegenerateEdgesDiscard DegenerateEdges = iota
	// DegenerateEdgesDiscardExcess discards all degenerate edges connected to
	// non-degenerate edges, and merges any remaining duplicate degenerate edges.
	DegenerateEdgesDiscardExcess
	// DegenerateEdgesKeep keeps all degenerate edges (subject to DuplicateEdges).
	DegenerateEdgesKeep
)

// DuplicateEdges controls how duplicate edges are handled.
type DuplicateEdges int

const (
	// DuplicateEdgesMerge merges duplicate edges into a single edge.
	DuplicateEdgesMerge DuplicateEdges = iota
	// DuplicateEdgesKeep keeps all duplicate edges.
	DuplicateEdgesKeep
)

// SiblingPairs controls how sibling edge pairs (edges AB and BA) are handled.
type SiblingPairs int

const (
	// SiblingPairsDiscard discards all sibling edge pairs.
	SiblingPairsDiscard SiblingPairs = iota
	// SiblingPairsDiscardExcess discards sibling pairs except keeps one pair
	// when all copies of an edge are paired.
	SiblingPairsDiscardExcess
	// SiblingPairsKeep keeps all sibling pairs unchanged.
	SiblingPairsKeep
	// SiblingPairsRequire requires every edge to have a sibling (returning an
	// error if any are missing); converts undirected edges to directed.
	SiblingPairsRequire
	// SiblingPairsCreate creates missing sibling edges so every edge has a
	// sibling; converts undirected edges to directed.
	SiblingPairsCreate
)

// BuilderLoopType controls whether loops are simple cycles or circuits.
type BuilderLoopType int

const (
	// BuilderLoopTypeSimple closes loops at the first repeated vertex.
	BuilderLoopTypeSimple BuilderLoopType = iota
	// BuilderLoopTypeCircuit closes loops at the first repeated edge.
	BuilderLoopTypeCircuit
)

// BuilderDegenerateBoundaries controls whether degenerate filament loops
// (composed of sibling edge pairs) are discarded or kept in DirectedComponents.
type BuilderDegenerateBoundaries int

const (
	// BuilderDegenerateBoundariesDiscard discards degenerate boundaries (filaments).
	BuilderDegenerateBoundariesDiscard BuilderDegenerateBoundaries = iota
	// BuilderDegenerateBoundariesKeep keeps degenerate boundaries.
	BuilderDegenerateBoundariesKeep
)

// BuilderPolylineType controls whether polylines are paths or walks.
type BuilderPolylineType int

const (
	// BuilderPolylineTypePath restricts interior vertices to indegree=outdegree=1
	// (or undirected degree 2), breaking polylines at branches or crossings.
	BuilderPolylineTypePath BuilderPolylineType = iota
	// BuilderPolylineTypeWalk builds maximal-length walks that may revisit
	// vertices or duplicate edges.
	BuilderPolylineTypeWalk
)

const (
	// maxInputEdgeID is larger than any valid input edge ID.
	maxInputEdgeID = int32(math.MaxInt32)
	// noInputEdgeID indicates an edge that does not correspond to any input edge
	// (such as an automatically generated sibling edge).
	noInputEdgeID = maxInputEdgeID - 1
)

var (
	// ErrBuilderEdgesDoNotFormLoops is returned when graph edges cannot be
	// assembled into closed loops (e.g., indegree != outdegree).
	ErrBuilderEdgesDoNotFormLoops = errors.New("s2builder: given edges do not form loops")

	// ErrBuilderMissingSiblingEdges is returned when SiblingPairsRequire is set
	// and at least one edge lacks a matching sibling.
	ErrBuilderMissingSiblingEdges = errors.New("s2builder: expected all input edges to have siblings, but some were missing")

	// ErrBuilderIsFullPredicateNotSpecified is returned when a degenerate polygon
	// needs an IsFullPolygonPredicate and none was provided.
	ErrBuilderIsFullPredicateNotSpecified = errors.New("s2builder: degenerate polygon has no IsFullPolygonPredicate specified")
)

// BuilderGraphOptions specifies how snapped edges should be processed into a
// BuilderGraph for a BuilderLayer.
type BuilderGraphOptions struct {
	EdgeType             BuilderEdgeType
	DegenerateEdges      DegenerateEdges
	DuplicateEdges       DuplicateEdges
	SiblingPairs         SiblingPairs
	AllowVertexFiltering bool
}

// NewBuilderGraphOptions returns BuilderGraphOptions with the given settings
// and AllowVertexFiltering enabled.
func NewBuilderGraphOptions(edgeType BuilderEdgeType, degenerateEdges DegenerateEdges, duplicateEdges DuplicateEdges, siblingPairs SiblingPairs) BuilderGraphOptions {
	return BuilderGraphOptions{
		EdgeType:             edgeType,
		DegenerateEdges:      degenerateEdges,
		DuplicateEdges:       duplicateEdges,
		SiblingPairs:         siblingPairs,
		AllowVertexFiltering: true,
	}
}

// BuilderGraphEdge represents a directed edge (Src -> Dst) in a BuilderGraph
// by vertex indices.
type BuilderGraphEdge struct {
	Src int32
	Dst int32
}

// Reverse returns the reversed edge (Dst -> Src).
func (e BuilderGraphEdge) Reverse() BuilderGraphEdge {
	return BuilderGraphEdge{Src: e.Dst, Dst: e.Src}
}

func graphEdgeLess(a, b BuilderGraphEdge) bool {
	if a.Src != b.Src {
		return a.Src < b.Src
	}
	return a.Dst < b.Dst
}

func graphEdgeStableLess(a, b BuilderGraphEdge, ai, bi int32) bool {
	if a.Src != b.Src {
		return a.Src < b.Src
	}
	if a.Dst != b.Dst {
		return a.Dst < b.Dst
	}
	return ai < bi
}

// IsFullPolygonPredicate determines whether a degenerate polygon graph (with no
// non-degenerate boundary edges) represents the full sphere or the empty polygon.
type IsFullPolygonPredicate func(g *BuilderGraph) (bool, error)

// IsFullPolygon returns a constant IsFullPolygonPredicate.
func IsFullPolygon(isFull bool) IsFullPolygonPredicate {
	return func(_ *BuilderGraph) (bool, error) {
		return isFull, nil
	}
}

// IsFullPolygonUnspecified is a predicate that returns
// ErrBuilderIsFullPredicateNotSpecified when invoked.
func IsFullPolygonUnspecified(_ *BuilderGraph) (bool, error) {
	return false, ErrBuilderIsFullPredicateNotSpecified
}

// BuilderLayer is implemented by output geometry builders consumed by Builder.
type BuilderLayer interface {
	// GraphOptions returns the options specifying how edges should be processed
	// into the BuilderGraph passed to Build.
	GraphOptions() BuilderGraphOptions

	// Build assembles the snapped edge graph into the layer's output geometry.
	Build(g *BuilderGraph) error
}

// BuilderGraph represents a collection of snapped vertices and lexicographically
// sorted directed edges passed to a BuilderLayer for assembly.
type BuilderGraph struct {
	options               BuilderGraphOptions
	vertices              []Point
	edges                 []BuilderGraphEdge
	inputEdgeIDSetIDs     []int32
	inputEdgeIDSetLexicon *idSetLexicon
	labelSetIDs           []int32
	labelSetLexicon       *idSetLexicon
	isFullPolygon         IsFullPolygonPredicate
}

// newBuilderGraph constructs a BuilderGraph from pre-sorted edges and metadata.
func newBuilderGraph(
	opts BuilderGraphOptions,
	vertices []Point,
	edges []BuilderGraphEdge,
	inputEdgeIDSetIDs []int32,
	inputEdgeIDSetLexicon *idSetLexicon,
	labelSetIDs []int32,
	labelSetLexicon *idSetLexicon,
	isFullPolygon IsFullPolygonPredicate,
) *BuilderGraph {
	if isFullPolygon == nil {
		isFullPolygon = IsFullPolygon(false)
	}
	return &BuilderGraph{
		options:               opts,
		vertices:              vertices,
		edges:                 edges,
		inputEdgeIDSetIDs:     inputEdgeIDSetIDs,
		inputEdgeIDSetLexicon: inputEdgeIDSetLexicon,
		labelSetIDs:           labelSetIDs,
		labelSetLexicon:       labelSetLexicon,
		isFullPolygon:         isFullPolygon,
	}
}

// Options returns the BuilderGraphOptions used to construct this graph.
func (g *BuilderGraph) Options() BuilderGraphOptions { return g.options }

// NumVertices returns the number of vertices in the graph.
func (g *BuilderGraph) NumVertices() int32 { return int32(len(g.vertices)) }

// Vertex returns the vertex at index v.
func (g *BuilderGraph) Vertex(v int32) Point { return g.vertices[v] }

// Vertices returns the slice of all vertices in the graph.
func (g *BuilderGraph) Vertices() []Point { return g.vertices }

// NumEdges returns the number of edges in the graph.
func (g *BuilderGraph) NumEdges() int32 { return int32(len(g.edges)) }

// Edge returns the endpoints of edge e.
func (g *BuilderGraph) Edge(e int32) BuilderGraphEdge { return g.edges[e] }

// Edges returns the slice of all edges in the graph.
func (g *BuilderGraph) Edges() []BuilderGraphEdge { return g.edges }

// InputEdgeIDs returns the sorted set of input edge IDs snapped to graph edge e.
func (g *BuilderGraph) InputEdgeIDs(e int32) []int32 {
	if g.inputEdgeIDSetLexicon == nil || int(e) >= len(g.inputEdgeIDSetIDs) {
		return nil
	}
	return g.inputEdgeIDSetLexicon.idSet(g.inputEdgeIDSetIDs[e])
}

// Labels returns the sorted set of labels attached to input edge inputEdgeID.
func (g *BuilderGraph) Labels(inputEdgeID int32) []int32 {
	if g.labelSetLexicon == nil || len(g.labelSetIDs) == 0 || int(inputEdgeID) >= len(g.labelSetIDs) {
		return nil
	}
	return g.labelSetLexicon.idSet(g.labelSetIDs[inputEdgeID])
}

// IsFullPolygon invokes the graph's IsFullPolygonPredicate.
func (g *BuilderGraph) IsFullPolygon() (bool, error) {
	return g.isFullPolygon(g)
}

// MinInputEdgeID returns the minimum input edge ID snapped to edge e, or
// noInputEdgeID if no input edge was snapped to e.
func (g *BuilderGraph) MinInputEdgeID(e int32) int32 {
	ids := g.InputEdgeIDs(e)
	if len(ids) == 0 {
		return noInputEdgeID
	}
	return ids[0]
}

// MinInputEdgeIDs returns the minimum input edge ID for every edge in the graph.
func (g *BuilderGraph) MinInputEdgeIDs() []int32 {
	minIDs := make([]int32, len(g.edges))
	for e := range g.edges {
		minIDs[e] = g.MinInputEdgeID(int32(e))
	}
	return minIDs
}

// InputEdgeOrder returns edge IDs sorted stably by their minimum input edge ID.
func (g *BuilderGraph) InputEdgeOrder(minInputIDs []int32) []int32 {
	order := make([]int32, len(minInputIDs))
	for i := range order {
		order[i] = int32(i)
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if minInputIDs[a] != minInputIDs[b] {
			return minInputIDs[a] < minInputIDs[b]
		}
		return a < b
	})
	return order
}

// InEdgeIDs returns edge IDs sorted lexicographically by (Dst, Src), breaking
// ties stably by edge ID.
func (g *BuilderGraph) InEdgeIDs() []int32 {
	inEdgeIDs := make([]int32, len(g.edges))
	for i := range inEdgeIDs {
		inEdgeIDs[i] = int32(i)
	}
	sort.Slice(inEdgeIDs, func(i, j int) bool {
		ai, bi := inEdgeIDs[i], inEdgeIDs[j]
		return graphEdgeStableLess(g.edges[ai].Reverse(), g.edges[bi].Reverse(), ai, bi)
	})
	return inEdgeIDs
}

// SiblingMap maps each edge ID to its sibling edge ID. Requires that every
// edge in the graph has a sibling (SiblingPairsRequire/Create or Undirected).
func (g *BuilderGraph) SiblingMap() []int32 {
	inEdgeIDs := g.InEdgeIDs()
	g.MakeSiblingMap(inEdgeIDs)
	return inEdgeIDs
}

// MakeSiblingMap converts inEdgeIDs (from InEdgeIDs) into a sibling map in
// place by pairing undirected degenerate edges.
func (g *BuilderGraph) MakeSiblingMap(inEdgeIDs []int32) {
	if g.options.EdgeType == BuilderEdgeTypeDirected {
		return
	}
	if g.options.DegenerateEdges == DegenerateEdgesDiscard {
		return
	}
	for e := int32(0); e < g.NumEdges(); e++ {
		if g.edges[e].Src == g.edges[e].Dst {
			inEdgeIDs[e] = e + 1
			inEdgeIDs[e+1] = e
			e++
		}
	}
}

// VertexOutMap maps each vertex to its contiguous range of outgoing edges.
type VertexOutMap struct {
	edges      []BuilderGraphEdge
	edgeBegins []int32
}

// NewVertexOutMap builds a VertexOutMap for g.
func NewVertexOutMap(g *BuilderGraph) *VertexOutMap {
	begins := make([]int32, g.NumVertices()+1)
	var e int32
	for v := int32(0); v <= g.NumVertices(); v++ {
		for e < g.NumEdges() && g.edges[e].Src < v {
			e++
		}
		begins[v] = e
	}
	return &VertexOutMap{
		edges:      g.edges,
		edgeBegins: begins,
	}
}

// Degree returns the out-degree of vertex v.
func (m *VertexOutMap) Degree(v int32) int {
	return int(m.edgeBegins[v+1] - m.edgeBegins[v])
}

// Edges returns the outgoing edges of vertex v.
func (m *VertexOutMap) Edges(v int32) []BuilderGraphEdge {
	return m.edges[m.edgeBegins[v]:m.edgeBegins[v+1]]
}

// EdgeIDRange returns the half-open range [begin, end) of outgoing edge IDs from v.
func (m *VertexOutMap) EdgeIDRange(v int32) (begin, end int32) {
	return m.edgeBegins[v], m.edgeBegins[v+1]
}

// EdgeIDRangeBetween returns the half-open range [begin, end) of edge IDs from v0 to v1.
func (m *VertexOutMap) EdgeIDRangeBetween(v0, v1 int32) (begin, end int32) {
	lo, hi := m.edgeBegins[v0], m.edgeBegins[v0+1]
	sub := m.edges[lo:hi]
	first := sort.Search(len(sub), func(i int) bool { return sub[i].Dst >= v1 })
	last := sort.Search(len(sub), func(i int) bool { return sub[i].Dst > v1 })
	return lo + int32(first), lo + int32(last)
}

// VertexInMap maps each vertex to its incoming edge IDs.
type VertexInMap struct {
	inEdgeIDs    []int32
	inEdgeBegins []int32
}

// NewVertexInMap builds a VertexInMap for g.
func NewVertexInMap(g *BuilderGraph) *VertexInMap {
	inEdgeIDs := g.InEdgeIDs()
	begins := make([]int32, g.NumVertices()+1)
	var e int32
	for v := int32(0); v <= g.NumVertices(); v++ {
		for e < g.NumEdges() && g.edges[inEdgeIDs[e]].Dst < v {
			e++
		}
		begins[v] = e
	}
	return &VertexInMap{
		inEdgeIDs:    inEdgeIDs,
		inEdgeBegins: begins,
	}
}

// Degree returns the in-degree of vertex v.
func (m *VertexInMap) Degree(v int32) int {
	return int(m.inEdgeBegins[v+1] - m.inEdgeBegins[v])
}

// EdgeIDs returns the slice of incoming edge IDs for vertex v.
func (m *VertexInMap) EdgeIDs(v int32) []int32 {
	return m.inEdgeIDs[m.inEdgeBegins[v]:m.inEdgeBegins[v+1]]
}

// InEdgeIDs returns all incoming edge IDs sorted by (Dst, Src).
func (m *VertexInMap) InEdgeIDs() []int32 {
	return m.inEdgeIDs
}

// BuilderLabelFetcher retrieves the sorted, deduplicated labels associated with
// each graph edge (combining both siblings for undirected edges).
type BuilderLabelFetcher struct {
	g          *BuilderGraph
	edgeType   BuilderEdgeType
	siblingMap []int32
}

// NewBuilderLabelFetcher initializes a label fetcher for g and edgeType.
func NewBuilderLabelFetcher(g *BuilderGraph, edgeType BuilderEdgeType) *BuilderLabelFetcher {
	f := &BuilderLabelFetcher{
		g:        g,
		edgeType: edgeType,
	}
	if edgeType == BuilderEdgeTypeUndirected {
		f.siblingMap = g.SiblingMap()
	}
	return f
}

// Fetch returns the sorted, deduplicated labels associated with edge e.
func (f *BuilderLabelFetcher) Fetch(e int32) []int32 {
	var labels []int32
	for _, inputID := range f.g.InputEdgeIDs(e) {
		labels = append(labels, f.g.Labels(inputID)...)
	}
	if f.edgeType == BuilderEdgeTypeUndirected {
		for _, inputID := range f.g.InputEdgeIDs(f.siblingMap[e]) {
			labels = append(labels, f.g.Labels(inputID)...)
		}
	}
	if len(labels) > 1 {
		slices.Sort(labels)
		labels = slices.Compact(labels)
	}
	return labels
}

type vertexEdge struct {
	incoming bool
	index    int32
	endpoint int32
	rank     int32
}

func addVertexEdges(outBegin, outEnd, inBegin, inEnd, v1 int32, v0Edges *[]vertexEdge) {
	var rank int32
	for inEnd-inBegin > outEnd-outBegin {
		inEnd--
		*v0Edges = append(*v0Edges, vertexEdge{incoming: true, index: inEnd, endpoint: v1, rank: rank})
		rank++
	}
	for inEnd > inBegin {
		*v0Edges = append(*v0Edges, vertexEdge{incoming: false, index: outBegin, endpoint: v1, rank: rank})
		outBegin++
		rank++
		inEnd--
		*v0Edges = append(*v0Edges, vertexEdge{incoming: true, index: inEnd, endpoint: v1, rank: rank})
		rank++
	}
	for outEnd > outBegin {
		*v0Edges = append(*v0Edges, vertexEdge{incoming: false, index: outBegin, endpoint: v1, rank: rank})
		outBegin++
		rank++
	}
}

// LeftTurnMap maps each edge e=(v0,v1) to the next outgoing edge around v1 in
// clockwise order (making a left turn). If some incoming edges cannot be
// matched, their entries are -1 and ErrBuilderEdgesDoNotFormLoops is returned.
func (g *BuilderGraph) LeftTurnMap(inEdgeIDs []int32) ([]int32, error) {
	numEdges := g.NumEdges()
	leftTurnMap := make([]int32, numEdges)
	for i := range leftTurnMap {
		leftTurnMap[i] = -1
	}
	if numEdges == 0 {
		return leftTurnMap, nil
	}

	var v0Edges []vertexEdge
	var eIn, eOut []int32
	var retErr error

	sentinel := BuilderGraphEdge{Src: g.NumVertices(), Dst: g.NumVertices()}
	minEdgeOf := func(a, b BuilderGraphEdge) BuilderGraphEdge {
		if graphEdgeLess(a, b) {
			return a
		}
		return b
	}

	var out, in int32
	outEdge := g.edges[out]
	inEdge := g.edges[inEdgeIDs[in]]
	minEdge := minEdgeOf(outEdge, inEdge.Reverse())
	for minEdge != sentinel {
		v0 := minEdge.Src
		for ; minEdge.Src == v0; minEdge = minEdgeOf(outEdge, inEdge.Reverse()) {
			v1 := minEdge.Dst
			outBegin, inBegin := out, in
			for outEdge == minEdge {
				out++
				if out == numEdges {
					outEdge = sentinel
				} else {
					outEdge = g.edges[out]
				}
			}
			for inEdge.Reverse() == minEdge {
				in++
				if in == numEdges {
					inEdge = sentinel
				} else {
					inEdge = g.edges[inEdgeIDs[in]]
				}
			}
			if v0 != v1 {
				addVertexEdges(outBegin, out, inBegin, in, v1, &v0Edges)
			} else {
				for ; inBegin < in; inBegin++ {
					e := inEdgeIDs[inBegin]
					leftTurnMap[e] = e
				}
			}
		}
		if len(v0Edges) == 0 {
			continue
		}

		// Sort edges in clockwise order around v0 starting from v0Edges[0].endpoint.
		minEndpoint := v0Edges[0].endpoint
		v0Pt := g.vertices[v0]
		minPt := g.vertices[minEndpoint]
		tail := v0Edges[1:]
		sort.Slice(tail, func(i, j int) bool {
			a, b := tail[i], tail[j]
			if a.endpoint == b.endpoint {
				return a.rank < b.rank
			}
			if a.endpoint == minEndpoint {
				return true
			}
			if b.endpoint == minEndpoint {
				return false
			}
			return !OrderedCCW(g.vertices[a.endpoint], g.vertices[b.endpoint], minPt, v0Pt)
		})

		// Match incoming with outgoing edges using parenthesis matching.
		for _, e := range v0Edges {
			if e.incoming {
				eIn = append(eIn, inEdgeIDs[e.index])
			} else if len(eIn) > 0 {
				leftTurnMap[eIn[len(eIn)-1]] = e.index
				eIn = eIn[:len(eIn)-1]
			} else {
				eOut = append(eOut, e.index)
			}
		}
		slices.Reverse(eOut)
		for len(eOut) > 0 && len(eIn) > 0 {
			leftTurnMap[eIn[len(eIn)-1]] = eOut[len(eOut)-1]
			eOut = eOut[:len(eOut)-1]
			eIn = eIn[:len(eIn)-1]
		}
		if len(eIn) > 0 && retErr == nil {
			retErr = ErrBuilderEdgesDoNotFormLoops
		}
		eIn = eIn[:0]
		eOut = eOut[:0]
		v0Edges = v0Edges[:0]
	}
	return leftTurnMap, retErr
}

// CanonicalizeLoopOrder rotates loop in place so that the edge(s) with the
// largest minimum input edge ID are last, preserving cyclic input order.
func CanonicalizeLoopOrder(minInputIDs []int32, loop []int32) {
	if len(loop) == 0 {
		return
	}
	pos := 0
	sawGap := false
	for i := 1; i < len(loop); i++ {
		a, b := minInputIDs[loop[i]], minInputIDs[loop[pos]]
		if a < b {
			sawGap = true
		} else if a > b || !sawGap {
			pos = i
			sawGap = false
		}
	}
	pos++
	if pos == len(loop) {
		return
	}
	// Rotate left by pos.
	slices.Reverse(loop[:pos])
	slices.Reverse(loop[pos:])
	slices.Reverse(loop)
}

// CanonicalizeVectorOrder sorts edge chains stably by the minimum input edge
// ID of each chain's first edge.
func CanonicalizeVectorOrder(minInputIDs []int32, chains [][]int32) {
	sort.Slice(chains, func(i, j int) bool {
		ai, bi := chains[i][0], chains[j][0]
		if minInputIDs[ai] != minInputIDs[bi] {
			return minInputIDs[ai] < minInputIDs[bi]
		}
		return ai < bi
	})
}

// DirectedLoops assembles directed graph edges into loops by turning left at
// each vertex until a repeated vertex (BuilderLoopTypeSimple) or repeated edge
// (BuilderLoopTypeCircuit) is encountered.
func (g *BuilderGraph) DirectedLoops(loopType BuilderLoopType) ([][]int32, error) {
	leftTurnMap, err := g.LeftTurnMap(g.InEdgeIDs())
	if err != nil {
		return nil, err
	}
	minInputIDs := g.MinInputEdgeIDs()

	var pathIndex []int
	if loopType == BuilderLoopTypeSimple {
		pathIndex = make([]int, g.NumVertices())
		for i := range pathIndex {
			pathIndex[i] = -1
		}
	}

	var loops [][]int32
	var path []int32
	for start := int32(0); start < g.NumEdges(); start++ {
		if leftTurnMap[start] < 0 {
			continue
		}
		for e := start; leftTurnMap[e] >= 0; {
			path = append(path, e)
			next := leftTurnMap[e]
			leftTurnMap[e] = -1
			if loopType == BuilderLoopTypeSimple {
				pathIndex[g.edges[e].Src] = len(path) - 1
				loopStart := pathIndex[g.edges[e].Dst]
				if loopStart >= 0 {
					loop := append([]int32(nil), path[loopStart:]...)
					path = path[:loopStart]
					for _, e2 := range loop {
						pathIndex[g.edges[e2].Src] = -1
					}
					CanonicalizeLoopOrder(minInputIDs, loop)
					loops = append(loops, loop)
				}
			}
			e = next
		}
		if loopType == BuilderLoopTypeCircuit {
			loop := append([]int32(nil), path...)
			path = path[:0]
			CanonicalizeLoopOrder(minInputIDs, loop)
			loops = append(loops, loop)
		}
	}
	CanonicalizeVectorOrder(minInputIDs, loops)
	return loops, nil
}

// DirectedComponents builds directed circuit loops grouped into connected
// components. Requires every edge to have a sibling (SiblingPairsRequire or
// SiblingPairsCreate).
func (g *BuilderGraph) DirectedComponents(degenerateBoundaries BuilderDegenerateBoundaries) ([][][]int32, error) {
	siblingMap := g.SiblingMap()
	leftTurnMap, err := g.LeftTurnMap(siblingMap)
	if err != nil {
		return nil, err
	}
	minInputIDs := g.MinInputEdgeIDs()

	var pathIndex []int
	if degenerateBoundaries == BuilderDegenerateBoundariesDiscard {
		pathIndex = make([]int, g.NumEdges())
		for i := range pathIndex {
			pathIndex[i] = -1
		}
	}

	var components [][][]int32
	var frontier []int32
	for start := int32(0); start < g.NumEdges(); start++ {
		if leftTurnMap[start] < 0 {
			continue
		}
		var component [][]int32
		frontier = append(frontier, start)
		for len(frontier) > 0 {
			e := frontier[len(frontier)-1]
			frontier = frontier[:len(frontier)-1]
			if leftTurnMap[e] < 0 {
				continue
			}
			var path []int32
			for leftTurnMap[e] >= 0 {
				path = append(path, e)
				next := leftTurnMap[e]
				leftTurnMap[e] = -1
				sibling := siblingMap[e]
				if leftTurnMap[sibling] >= 0 {
					frontier = append(frontier, sibling)
				}
				if degenerateBoundaries == BuilderDegenerateBoundariesDiscard {
					if sibling == e {
						// Directed degenerate edge (v, v) is its own sibling; discard it.
						path = path[:len(path)-1]
						e = next
						continue
					}
					pathIndex[e] = len(path) - 1
					siblingIdx := pathIndex[sibling]
					if siblingIdx >= 0 {
						if siblingIdx == len(path)-2 {
							path = path[:siblingIdx]
						} else {
							loop := append([]int32(nil), path[siblingIdx+1:len(path)-1]...)
							path = path[:siblingIdx]
							for _, e2 := range loop {
								pathIndex[e2] = -1
							}
							CanonicalizeLoopOrder(minInputIDs, loop)
							component = append(component, loop)
						}
					}
				}
				e = next
			}
			if degenerateBoundaries == BuilderDegenerateBoundariesDiscard {
				for _, e2 := range path {
					pathIndex[e2] = -1
				}
			}
			if len(path) > 0 {
				CanonicalizeLoopOrder(minInputIDs, path)
				component = append(component, path)
			}
		}
		if len(component) > 0 {
			CanonicalizeVectorOrder(minInputIDs, component)
			components = append(components, component)
		}
	}
	sort.Slice(components, func(i, j int) bool {
		ai, bi := components[i][0][0], components[j][0][0]
		if minInputIDs[ai] != minInputIDs[bi] {
			return minInputIDs[ai] < minInputIDs[bi]
		}
		return ai < bi
	})
	return components, nil
}

// UndirectedComponents builds loops from undirected edges, grouped into
// connected components and split into their two complementary orientations.
func (g *BuilderGraph) UndirectedComponents(loopType BuilderLoopType) ([][2][][]int32, error) {
	siblingMap := g.InEdgeIDs()
	leftTurnMap, err := g.LeftTurnMap(siblingMap)
	if err != nil {
		return nil, err
	}
	g.MakeSiblingMap(siblingMap)
	minInputIDs := g.MinInputEdgeIDs()

	markUsed := func(slot int) int32 { return -1 - int32(slot) }

	type frontierItem struct {
		edge int32
		slot int
	}
	var frontier []frontierItem
	var pathIndex []int
	if loopType == BuilderLoopTypeSimple {
		pathIndex = make([]int, g.NumVertices())
		for i := range pathIndex {
			pathIndex[i] = -1
		}
	}

	var components [][2][][]int32
	for minStart := int32(0); minStart < g.NumEdges(); minStart++ {
		if leftTurnMap[minStart] < 0 {
			continue
		}
		var component [2][][]int32
		frontier = append(frontier, frontierItem{edge: minStart, slot: 0})
		for len(frontier) > 0 {
			item := frontier[len(frontier)-1]
			frontier = frontier[:len(frontier)-1]
			if leftTurnMap[item.edge] < 0 {
				continue
			}
			slot := item.slot
			var path []int32
			for e := item.edge; leftTurnMap[e] >= 0; {
				path = append(path, e)
				next := leftTurnMap[e]
				leftTurnMap[e] = markUsed(slot)
				sibling := siblingMap[e]
				if leftTurnMap[sibling] >= 0 {
					frontier = append(frontier, frontierItem{edge: sibling, slot: 1 - slot})
				} else if leftTurnMap[sibling] != markUsed(1-slot) {
					return nil, ErrBuilderEdgesDoNotFormLoops
				}
				if loopType == BuilderLoopTypeSimple {
					pathIndex[g.edges[e].Src] = len(path) - 1
					loopStart := pathIndex[g.edges[e].Dst]
					if loopStart >= 0 {
						loop := append([]int32(nil), path[loopStart:]...)
						path = path[:loopStart]
						for _, e2 := range loop {
							pathIndex[g.edges[e2].Src] = -1
						}
						CanonicalizeLoopOrder(minInputIDs, loop)
						component[slot] = append(component[slot], loop)
					}
				}
				e = next
			}
			if loopType == BuilderLoopTypeCircuit {
				CanonicalizeLoopOrder(minInputIDs, path)
				component[slot] = append(component[slot], path)
			}
		}
		CanonicalizeVectorOrder(minInputIDs, component[0])
		CanonicalizeVectorOrder(minInputIDs, component[1])
		if minInputIDs[component[0][0][0]] > minInputIDs[component[1][0][0]] {
			component[0], component[1] = component[1], component[0]
		}
		components = append(components, component)
	}
	sort.Slice(components, func(i, j int) bool {
		ai, bi := components[i][0][0][0], components[j][0][0][0]
		if minInputIDs[ai] != minInputIDs[bi] {
			return minInputIDs[ai] < minInputIDs[bi]
		}
		return ai < bi
	})
	return components, nil
}

// Polylines assembles the graph's edges into polylines as paths or maximal walks.
func (g *BuilderGraph) Polylines(polylineType BuilderPolylineType) [][]int32 {
	b := newBuilderPolylineBuilder(g)
	if polylineType == BuilderPolylineTypePath {
		return b.buildPaths()
	}
	return b.buildWalks()
}

type builderPolylineBuilder struct {
	g           *BuilderGraph
	in          *VertexInMap
	out         *VertexOutMap
	siblingMap  []int32
	minInputIDs []int32
	directed    bool
	edgesLeft   int
	used        []bool
	excessUsed  map[int32]int
}

func newBuilderPolylineBuilder(g *BuilderGraph) *builderPolylineBuilder {
	directed := g.options.EdgeType == BuilderEdgeTypeDirected
	in := NewVertexInMap(g)
	out := NewVertexOutMap(g)
	edgesLeft := int(g.NumEdges())
	var siblingMap []int32
	if !directed {
		edgesLeft /= 2
		siblingMap = append([]int32(nil), in.InEdgeIDs()...)
		g.MakeSiblingMap(siblingMap)
	}
	return &builderPolylineBuilder{
		g:           g,
		in:          in,
		out:         out,
		siblingMap:  siblingMap,
		minInputIDs: g.MinInputEdgeIDs(),
		directed:    directed,
		edgesLeft:   edgesLeft,
		used:        make([]bool, g.NumEdges()),
		excessUsed:  make(map[int32]int),
	}
}

func (b *builderPolylineBuilder) isInterior(v int32) bool {
	if b.directed {
		return b.in.Degree(v) == 1 && b.out.Degree(v) == 1
	}
	return b.out.Degree(v) == 2
}

func (b *builderPolylineBuilder) excessDegree(v int32) int {
	if b.directed {
		return b.out.Degree(v) - b.in.Degree(v)
	}
	return b.out.Degree(v) % 2
}

func (b *builderPolylineBuilder) buildPaths() [][]int32 {
	var polylines [][]int32
	edges := b.g.InputEdgeOrder(b.minInputIDs)
	for _, e := range edges {
		if !b.used[e] && !b.isInterior(b.g.edges[e].Src) {
			polylines = append(polylines, b.buildPath(e))
		}
	}
	for _, e := range edges {
		if b.edgesLeft == 0 {
			break
		}
		if b.used[e] {
			continue
		}
		pl := b.buildPath(e)
		CanonicalizeLoopOrder(b.minInputIDs, pl)
		polylines = append(polylines, pl)
	}
	CanonicalizeVectorOrder(b.minInputIDs, polylines)
	return polylines
}

func (b *builderPolylineBuilder) buildPath(e int32) []int32 {
	var pl []int32
	start := b.g.edges[e].Src
	for {
		pl = append(pl, e)
		b.used[e] = true
		if !b.directed {
			b.used[b.siblingMap[e]] = true
		}
		b.edgesLeft--
		v := b.g.edges[e].Dst
		if !b.isInterior(v) || v == start {
			break
		}
		lo, hi := b.out.EdgeIDRange(v)
		if b.directed {
			e = lo
		} else {
			for e2 := lo; e2 < hi; e2++ {
				if !b.used[e2] {
					e = e2
					break
				}
			}
		}
	}
	return pl
}

func (b *builderPolylineBuilder) buildWalks() [][]int32 {
	var polylines [][]int32
	edges := b.g.InputEdgeOrder(b.minInputIDs)
	for _, e := range edges {
		if b.used[e] {
			continue
		}
		v := b.g.edges[e].Src
		excess := b.excessDegree(v)
		if excess <= 0 {
			continue
		}
		excess -= b.excessUsed[v]
		if b.directed {
			if excess <= 0 {
				continue
			}
		} else if excess%2 == 0 {
			continue
		}
		b.excessUsed[v]++
		pl := b.buildWalk(v)
		polylines = append(polylines, pl)
		b.excessUsed[b.g.edges[pl[len(pl)-1]].Dst]--
	}
	if b.edgesLeft > 0 {
		for i := range polylines {
			b.maximizeWalk(&polylines[i])
		}
	}
	for i := 0; i < len(edges) && b.edgesLeft > 0; i++ {
		e := edges[i]
		if b.used[e] {
			continue
		}
		v := b.g.edges[e].Src
		id := b.minInputIDs[e]
		excess := 0
		for j := i; j < len(edges) && b.minInputIDs[edges[j]] == id; j++ {
			e2 := edges[j]
			if b.used[e2] {
				continue
			}
			if b.g.edges[e2].Src == v {
				excess++
			}
			if b.g.edges[e2].Dst == v {
				excess--
			}
		}
		if excess == 1 || b.g.edges[e].Dst == v {
			pl := b.buildWalk(v)
			b.maximizeWalk(&pl)
			polylines = append(polylines, pl)
		}
	}
	CanonicalizeVectorOrder(b.minInputIDs, polylines)
	return polylines
}

func (b *builderPolylineBuilder) buildWalk(v int32) []int32 {
	var pl []int32
	for {
		bestEdge := int32(-1)
		bestOutID := maxInputEdgeID
		lo, hi := b.out.EdgeIDRange(v)
		for e := lo; e < hi; e++ {
			if b.used[e] || b.minInputIDs[e] >= bestOutID {
				continue
			}
			bestOutID = b.minInputIDs[e]
			bestEdge = e
		}
		if bestEdge < 0 {
			return pl
		}
		excess := b.excessDegree(v) - b.excessUsed[v]
		stopEarly := false
		if b.directed {
			stopEarly = excess < 0
		} else {
			stopEarly = (excess & 1) == 1
		}
		if stopEarly {
			for _, e := range b.in.EdgeIDs(v) {
				if !b.used[e] && b.minInputIDs[e] <= bestOutID {
					return pl
				}
			}
		}
		pl = append(pl, bestEdge)
		b.used[bestEdge] = true
		if !b.directed {
			b.used[b.siblingMap[bestEdge]] = true
		}
		b.edgesLeft--
		v = b.g.edges[bestEdge].Dst
	}
}

func (b *builderPolylineBuilder) maximizeWalk(pl *[]int32) {
	for i := 0; i <= len(*pl); i++ {
		var v int32
		if i == 0 {
			v = b.g.edges[(*pl)[0]].Src
		} else {
			v = b.g.edges[(*pl)[i-1]].Dst
		}
		lo, hi := b.out.EdgeIDRange(v)
		for e := lo; e < hi; e++ {
			if !b.used[e] {
				loop := b.buildWalk(v)
				*pl = slices.Insert(*pl, i, loop...)
				break
			}
		}
	}
}

// processBuilderGraphEdges sorts and transforms an unsorted collection of edges
// and input edge ID set IDs according to opts (discarding degenerates, merging
// duplicates, and handling sibling pairs). Note that opts.EdgeType may be
// updated from Undirected to Directed when SiblingPairsRequire or
// SiblingPairsCreate is specified.
func processBuilderGraphEdges(
	opts *BuilderGraphOptions,
	edges *[]BuilderGraphEdge,
	inputIDs *[]int32,
	lex *idSetLexicon,
) error {
	p := newGraphEdgeProcessor(*opts, *edges, *inputIDs, lex)
	err := p.run()
	*edges = p.newEdges
	*inputIDs = p.newInputIDs
	if opts.SiblingPairs == SiblingPairsRequire || opts.SiblingPairs == SiblingPairsCreate {
		opts.EdgeType = BuilderEdgeTypeDirected
	}
	return err
}

type graphEdgeProcessor struct {
	opts        BuilderGraphOptions
	edges       []BuilderGraphEdge
	inputIDs    []int32
	lex         *idSetLexicon
	outEdges    []int32
	inEdges     []int32
	newEdges    []BuilderGraphEdge
	newInputIDs []int32
	tmpIDs      []int32
}

func newGraphEdgeProcessor(opts BuilderGraphOptions, edges []BuilderGraphEdge, inputIDs []int32, lex *idSetLexicon) *graphEdgeProcessor {
	n := len(edges)
	outEdges := make([]int32, n)
	inEdges := make([]int32, n)
	for i := range n {
		outEdges[i] = int32(i)
		inEdges[i] = int32(i)
	}
	sort.Slice(outEdges, func(i, j int) bool {
		a, b := outEdges[i], outEdges[j]
		return graphEdgeStableLess(edges[a], edges[b], a, b)
	})
	sort.Slice(inEdges, func(i, j int) bool {
		a, b := inEdges[i], inEdges[j]
		return graphEdgeStableLess(edges[a].Reverse(), edges[b].Reverse(), a, b)
	})
	return &graphEdgeProcessor{
		opts:        opts,
		edges:       edges,
		inputIDs:    inputIDs,
		lex:         lex,
		outEdges:    outEdges,
		inEdges:     inEdges,
		newEdges:    make([]BuilderGraphEdge, 0, n),
		newInputIDs: make([]int32, 0, n),
	}
}

func (p *graphEdgeProcessor) addEdge(edge BuilderGraphEdge, id int32) {
	p.newEdges = append(p.newEdges, edge)
	p.newInputIDs = append(p.newInputIDs, id)
}

func (p *graphEdgeProcessor) addEdges(n int, edge BuilderGraphEdge, id int32) {
	for range n {
		p.addEdge(edge, id)
	}
}

func (p *graphEdgeProcessor) copyEdges(outBegin, outEnd int) {
	for i := outBegin; i < outEnd; i++ {
		idx := p.outEdges[i]
		p.addEdge(p.edges[idx], p.inputIDs[idx])
	}
}

func (p *graphEdgeProcessor) mergeInputIDs(outBegin, outEnd int) int32 {
	if outEnd-outBegin == 1 {
		return p.inputIDs[p.outEdges[outBegin]]
	}
	p.tmpIDs = p.tmpIDs[:0]
	for i := outBegin; i < outEnd; i++ {
		p.tmpIDs = append(p.tmpIDs, p.lex.idSet(p.inputIDs[p.outEdges[i]])...)
	}
	return p.lex.add(p.tmpIDs...)
}

func (p *graphEdgeProcessor) run() error {
	numEdges := len(p.edges)
	if numEdges == 0 {
		return nil
	}

	var retErr error
	sentinel := BuilderGraphEdge{Src: math.MaxInt32, Dst: math.MaxInt32}
	minEdgeOf := func(a, b BuilderGraphEdge) BuilderGraphEdge {
		if graphEdgeLess(a, b) {
			return a
		}
		return b
	}

	out, in := 0, 0
	outEdge := p.edges[p.outEdges[out]]
	inEdge := p.edges[p.inEdges[in]]
	for {
		edge := minEdgeOf(outEdge, inEdge.Reverse())
		if edge == sentinel {
			break
		}
		outBegin, inBegin := out, in
		for outEdge == edge {
			out++
			if out == numEdges {
				outEdge = sentinel
			} else {
				outEdge = p.edges[p.outEdges[out]]
			}
		}
		for inEdge.Reverse() == edge {
			in++
			if in == numEdges {
				inEdge = sentinel
			} else {
				inEdge = p.edges[p.inEdges[in]]
			}
		}
		nOut := out - outBegin
		nIn := in - inBegin
		if edge.Src == edge.Dst {
			if p.opts.DegenerateEdges == DegenerateEdgesDiscard {
				continue
			}
			if p.opts.DegenerateEdges == DegenerateEdgesDiscardExcess &&
				((outBegin > 0 && p.edges[p.outEdges[outBegin-1]].Src == edge.Src) ||
					(out < numEdges && p.edges[p.outEdges[out]].Src == edge.Src) ||
					(inBegin > 0 && p.edges[p.inEdges[inBegin-1]].Dst == edge.Src) ||
					(in < numEdges && p.edges[p.inEdges[in]].Dst == edge.Src)) {
				continue
			}
			merge := p.opts.DuplicateEdges == DuplicateEdgesMerge ||
				p.opts.DegenerateEdges == DegenerateEdgesDiscardExcess
			if p.opts.EdgeType == BuilderEdgeTypeUndirected &&
				(p.opts.SiblingPairs == SiblingPairsRequire || p.opts.SiblingPairs == SiblingPairsCreate) {
				count := nOut / 2
				if merge {
					count = 1
				}
				p.addEdges(count, edge, p.mergeInputIDs(outBegin, out))
			} else if merge {
				count := 1
				if p.opts.EdgeType == BuilderEdgeTypeUndirected {
					count = 2
				}
				p.addEdges(count, edge, p.mergeInputIDs(outBegin, out))
			} else if p.opts.SiblingPairs == SiblingPairsDiscard ||
				p.opts.SiblingPairs == SiblingPairsDiscardExcess {
				p.addEdges(nOut, edge, p.mergeInputIDs(outBegin, out))
			} else {
				p.copyEdges(outBegin, out)
			}
		} else if p.opts.SiblingPairs == SiblingPairsKeep {
			if nOut > 1 && p.opts.DuplicateEdges == DuplicateEdgesMerge {
				p.addEdge(edge, p.mergeInputIDs(outBegin, out))
			} else {
				p.copyEdges(outBegin, out)
			}
		} else if p.opts.SiblingPairs == SiblingPairsDiscard {
			if p.opts.EdgeType == BuilderEdgeTypeDirected {
				if nOut <= nIn {
					continue
				}
				count := nOut - nIn
				if p.opts.DuplicateEdges == DuplicateEdgesMerge {
					count = 1
				}
				p.addEdges(count, edge, p.mergeInputIDs(outBegin, out))
			} else {
				if (nOut & 1) == 0 {
					continue
				}
				p.addEdge(edge, p.mergeInputIDs(outBegin, out))
			}
		} else if p.opts.SiblingPairs == SiblingPairsDiscardExcess {
			if p.opts.EdgeType == BuilderEdgeTypeDirected {
				if nOut < nIn {
					continue
				}
				count := max(1, nOut-nIn)
				if p.opts.DuplicateEdges == DuplicateEdgesMerge {
					count = 1
				}
				p.addEdges(count, edge, p.mergeInputIDs(outBegin, out))
			} else {
				count := 2
				if (nOut & 1) == 1 {
					count = 1
				}
				p.addEdges(count, edge, p.mergeInputIDs(outBegin, out))
			}
		} else {
			if retErr == nil && p.opts.SiblingPairs == SiblingPairsRequire {
				missing := false
				if p.opts.EdgeType == BuilderEdgeTypeDirected {
					missing = nOut != nIn
				} else {
					missing = (nOut & 1) != 0
				}
				if missing {
					retErr = ErrBuilderMissingSiblingEdges
				}
			}
			if p.opts.DuplicateEdges == DuplicateEdgesMerge {
				p.addEdge(edge, p.mergeInputIDs(outBegin, out))
			} else if p.opts.EdgeType == BuilderEdgeTypeUndirected {
				p.addEdges((nOut+1)/2, edge, p.mergeInputIDs(outBegin, out))
			} else {
				p.copyEdges(outBegin, out)
				if nIn > nOut {
					p.addEdges(nIn-nOut, edge, emptySetID)
				}
			}
		}
	}
	return retErr
}

// FilterBuilderVertices removes vertices that have no incident edges and
// renumbers edges in place to reference the filtered vertex slice.
func FilterBuilderVertices(vertices []Point, edges []BuilderGraphEdge) []Point {
	used := make([]int32, 0, 2*len(edges))
	for _, e := range edges {
		used = append(used, e.Src, e.Dst)
	}
	slices.Sort(used)
	used = slices.Compact(used)

	vmap := make([]int32, len(vertices))
	newVertices := make([]Point, len(used))
	for i, oldV := range used {
		newVertices[i] = vertices[oldV]
		vmap[oldV] = int32(i)
	}
	for i := range edges {
		edges[i].Src = vmap[edges[i].Src]
		edges[i].Dst = vmap[edges[i].Dst]
	}
	return newVertices
}

// makeSubgraph constructs a new BuilderGraph with newOpts from a subset of
// edges over the same vertices and labels.
func (g *BuilderGraph) makeSubgraph(
	newOpts BuilderGraphOptions,
	newEdges []BuilderGraphEdge,
	newInputEdgeIDSetIDs []int32,
	newLex *idSetLexicon,
	isFullPolygon IsFullPolygonPredicate,
) (*BuilderGraph, error) {
	edges := append([]BuilderGraphEdge(nil), newEdges...)
	inputIDs := append([]int32(nil), newInputEdgeIDSetIDs...)
	if g.options.EdgeType == BuilderEdgeTypeDirected && newOpts.EdgeType == BuilderEdgeTypeUndirected {
		n := len(edges)
		edges = slices.Grow(edges, n)
		inputIDs = slices.Grow(inputIDs, n)
		for i := range n {
			edges = append(edges, edges[i].Reverse())
			inputIDs = append(inputIDs, emptySetID)
		}
	}
	err := processBuilderGraphEdges(&newOpts, &edges, &inputIDs, newLex)
	if err != nil {
		return nil, err
	}
	return newBuilderGraph(
		newOpts,
		g.vertices,
		edges,
		inputIDs,
		newLex,
		g.labelSetIDs,
		g.labelSetLexicon,
		isFullPolygon,
	), nil
}
