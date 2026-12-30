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

import "sort"

// PolygonDegeneracy represents a degenerate polygon edge (an edge from a vertex
// to itself) or a sibling edge pair (AB and BA), classified as either a
// degenerate shell (IsHole == false) or degenerate hole (IsHole == true).
type PolygonDegeneracy struct {
	EdgeID int32
	IsHole bool
}

// FindPolygonDegeneracies finds all degenerate edges and sibling pairs in a
// directed polygon BuilderGraph and classifies each as a shell or hole.
// Returned degeneracies are sorted by EdgeID.
//
// Requires g.Options().EdgeType == BuilderEdgeTypeDirected,
// DegenerateEdges in {Discard, DiscardExcess}, and
// SiblingPairs in {Discard, DiscardExcess}.
func FindPolygonDegeneracies(g *BuilderGraph) ([]PolygonDegeneracy, error) {
	opts := g.Options()
	if opts.DegenerateEdges == DegenerateEdgesDiscard && opts.SiblingPairs == SiblingPairsDiscard {
		return nil, nil
	}
	f := &degeneracyFinder{
		g:   g,
		in:  NewVertexInMap(g),
		out: NewVertexOutMap(g),
	}
	return f.run()
}

// IsFullyDegenerate reports whether g consists solely of degenerate edges
// and/or sibling edge pairs (representing either an empty polygon with
// degenerate shells or a full polygon with degenerate holes).
func IsFullyDegenerate(g *BuilderGraph) bool {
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

type degeneracyComponent struct {
	root         int32
	rootSign     int // +1 inside, -1 outside, 0 unknown
	degeneracies []PolygonDegeneracy
}

type degeneracyFinder struct {
	g                  *BuilderGraph
	in                 *VertexInMap
	out                *VertexOutMap
	isVertexUsed       []bool
	isEdgeDegeneracy   []bool
	isVertexUnbalanced []bool
}

func (f *degeneracyFinder) run() ([]PolygonDegeneracy, error) {
	numDeg := f.computeDegeneracies()
	if numDeg == 0 {
		return nil, nil
	}

	if numDeg == int(f.g.NumEdges()) {
		isHole, err := f.g.IsFullPolygon()
		if err != nil {
			return nil, err
		}
		res := make([]PolygonDegeneracy, f.g.NumEdges())
		for e := int32(0); e < f.g.NumEdges(); e++ {
			res[e] = PolygonDegeneracy{EdgeID: e, IsHole: isHole}
		}
		return res, nil
	}

	var components []degeneracyComponent
	knownVertex := int32(-1)
	knownSign := 0
	numUnknown := 0
	f.isVertexUsed = make([]bool, f.g.NumVertices())

	for e := int32(0); e < f.g.NumEdges(); e++ {
		if !f.isEdgeDegeneracy[e] {
			continue
		}
		root := f.g.Edge(e).Src
		if f.isVertexUsed[root] {
			continue
		}
		comp := f.buildComponent(root)
		if comp.rootSign == 0 {
			numUnknown++
		} else {
			knownVertex = root
			knownSign = comp.rootSign
		}
		components = append(components, comp)
	}

	if numUnknown > 0 {
		if knownSign == 0 {
			knownVertex = f.findUnbalancedVertex()
			knownSign = f.containsVertexSign(knownVertex)
		}
		const maxUnindexedSignComputations = 25
		if numUnknown <= maxUnindexedSignComputations {
			f.computeUnknownSignsBruteForce(knownVertex, knownSign, components)
		} else {
			f.computeUnknownSignsIndexed(knownVertex, knownSign, components)
		}
	}

	return f.mergeDegeneracies(components), nil
}

func (f *degeneracyFinder) computeDegeneracies() int {
	n := int(f.g.NumEdges())
	f.isEdgeDegeneracy = make([]bool, n)
	f.isVertexUnbalanced = make([]bool, f.g.NumVertices())
	inEdgeIDs := f.in.InEdgeIDs()
	numDeg := 0
	inIdx := 0
	for outIdx := range n {
		outEdge := f.g.Edge(int32(outIdx))
		if outEdge.Src == outEdge.Dst {
			f.isEdgeDegeneracy[outIdx] = true
			numDeg++
			continue
		}
		for inIdx < n && graphEdgeLess(f.g.Edge(inEdgeIDs[inIdx]).Reverse(), outEdge) {
			inIdx++
		}
		if inIdx < n && f.g.Edge(inEdgeIDs[inIdx]).Reverse() == outEdge {
			f.isEdgeDegeneracy[outIdx] = true
			numDeg++
		} else {
			f.isVertexUnbalanced[outEdge.Src] = true
		}
	}
	return numDeg
}

func (f *degeneracyFinder) buildComponent(root int32) degeneracyComponent {
	comp := degeneracyComponent{root: root}
	type item struct {
		v          int32
		sameInside bool
	}
	frontier := []item{{v: root, sameInside: true}}
	f.isVertexUsed[root] = true

	for len(frontier) > 0 {
		cur := frontier[len(frontier)-1]
		frontier = frontier[:len(frontier)-1]
		v0 := cur.v
		v0SameInside := cur.sameInside

		if comp.rootSign == 0 && f.isVertexUnbalanced[v0] {
			v0Sign := f.containsVertexSign(v0)
			if v0SameInside {
				comp.rootSign = v0Sign
			} else {
				comp.rootSign = -v0Sign
			}
		}

		begin, end := f.out.EdgeIDRange(v0)
		for e := begin; e < end; e++ {
			v1 := f.g.Edge(e).Dst
			sameInside := v0SameInside != f.crossingParity(v0, v1, false)
			if f.isEdgeDegeneracy[e] {
				comp.degeneracies = append(comp.degeneracies, PolygonDegeneracy{
					EdgeID: e,
					IsHole: sameInside,
				})
			}
			if f.isVertexUsed[v1] {
				continue
			}
			sameInside = sameInside != f.crossingParity(v1, v0, true)
			frontier = append(frontier, item{v: v1, sameInside: sameInside})
			f.isVertexUsed[v1] = true
		}
	}
	return comp
}

func (f *degeneracyFinder) crossingParity(v0, v1 int32, includeSame bool) bool {
	crossings := 0
	p0 := f.g.Vertex(v0)
	p1 := f.g.Vertex(v1)
	p0Ref := p0.referenceDir()
	for _, edge := range f.out.Edges(v0) {
		if edge.Dst == v1 {
			if includeSame {
				crossings++
			}
		} else if OrderedCCW(p0Ref, f.g.Vertex(edge.Dst), p1, p0) {
			crossings++
		}
	}
	for _, e := range f.in.EdgeIDs(v0) {
		edge := f.g.Edge(e)
		if edge.Src == v1 {
			if includeSame {
				crossings++
			}
		} else if OrderedCCW(p0Ref, f.g.Vertex(edge.Src), p1, p0) {
			crossings++
		}
	}
	return (crossings & 1) != 0
}

func (f *degeneracyFinder) findUnbalancedVertex() int32 {
	for v := int32(0); v < f.g.NumVertices(); v++ {
		if f.isVertexUnbalanced[v] {
			return v
		}
	}
	return -1
}

func (f *degeneracyFinder) containsVertexSign(v0 int32) int {
	q := NewContainsVertexQuery(f.g.Vertex(v0))
	for _, edge := range f.out.Edges(v0) {
		q.AddEdge(f.g.Vertex(edge.Dst), 1)
	}
	for _, e := range f.in.EdgeIDs(v0) {
		q.AddEdge(f.g.Vertex(f.g.Edge(e).Src), -1)
	}
	return q.ContainsVertex()
}

func (f *degeneracyFinder) computeUnknownSignsBruteForce(knownVertex int32, knownSign int, components []degeneracyComponent) {
	knownPt := f.g.Vertex(knownVertex)
	for i := range components {
		if components[i].rootSign != 0 {
			continue
		}
		inside := knownSign > 0
		crosser := NewEdgeCrosser(knownPt, f.g.Vertex(components[i].root))
		for e := int32(0); e < f.g.NumEdges(); e++ {
			if f.isEdgeDegeneracy[e] {
				continue
			}
			ed := f.g.Edge(e)
			if crosser.EdgeOrVertexCrossing(f.g.Vertex(ed.Src), f.g.Vertex(ed.Dst)) {
				inside = !inside
			}
		}
		if inside {
			components[i].rootSign = 1
		} else {
			components[i].rootSign = -1
		}
	}
}

func (f *degeneracyFinder) computeUnknownSignsIndexed(knownVertex int32, knownSign int, components []degeneracyComponent) {
	shape := &builderGraphShape{g: f.g}
	idx := NewShapeIndex()
	idx.Add(shape)
	q := NewCrossingEdgeQuery(idx)
	knownPt := f.g.Vertex(knownVertex)
	for i := range components {
		if components[i].rootSign != 0 {
			continue
		}
		inside := knownSign > 0
		rootPt := f.g.Vertex(components[i].root)
		crosser := NewEdgeCrosser(knownPt, rootPt)
		for _, eid := range q.candidates(knownPt, rootPt, shape) {
			e := int32(eid)
			if f.isEdgeDegeneracy[e] {
				continue
			}
			ed := f.g.Edge(e)
			if crosser.EdgeOrVertexCrossing(f.g.Vertex(ed.Src), f.g.Vertex(ed.Dst)) {
				inside = !inside
			}
		}
		if inside {
			components[i].rootSign = 1
		} else {
			components[i].rootSign = -1
		}
	}
}

func (f *degeneracyFinder) mergeDegeneracies(components []degeneracyComponent) []PolygonDegeneracy {
	var res []PolygonDegeneracy
	for _, comp := range components {
		invert := comp.rootSign < 0
		for _, d := range comp.degeneracies {
			res = append(res, PolygonDegeneracy{
				EdgeID: d.EdgeID,
				IsHole: d.IsHole != invert,
			})
		}
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].EdgeID != res[j].EdgeID {
			return res[i].EdgeID < res[j].EdgeID
		}
		return !res[i].IsHole && res[j].IsHole
	})
	return res
}
