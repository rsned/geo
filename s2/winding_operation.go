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
	"sort"
)

// WindingRule determines which regions of a winding-number partition belong to
// the interior of a WindingOperation output.
type WindingRule int

const (
	// WindingRulePositive selects regions with winding number > 0.
	WindingRulePositive WindingRule = iota
	// WindingRuleNegative selects regions with winding number < 0.
	WindingRuleNegative
	// WindingRuleNonZero selects regions with winding number != 0.
	WindingRuleNonZero
	// WindingRuleOdd selects regions with odd winding number (winding & 1 != 0).
	WindingRuleOdd
)

// WindingOperationOptions configures a WindingOperation.
type WindingOperationOptions struct {
	snapper             Snapper
	includeDegeneracies bool
}

// NewWindingOperationOptions returns default WindingOperationOptions using an
// IdentitySnapper(0) with IncludeDegeneracies disabled.
func NewWindingOperationOptions() *WindingOperationOptions {
	return &WindingOperationOptions{
		snapper: NewIdentitySnapper(0),
	}
}

// NewWindingOperationOptionsWithSnapper returns WindingOperationOptions using
// the given Snapper.
func NewWindingOperationOptionsWithSnapper(sf Snapper) *WindingOperationOptions {
	opts := NewWindingOperationOptions()
	if sf != nil {
		opts.snapper = sf
	}
	return opts
}

// Snapper returns the configured Snapper.
func (o *WindingOperationOptions) Snapper() Snapper { return o.snapper }

// SetSnapper sets the Snapper used for snap rounding during Build.
func (o *WindingOperationOptions) SetSnapper(sf Snapper) *WindingOperationOptions {
	if sf == nil {
		sf = NewIdentitySnapper(0)
	}
	o.snapper = sf
	return o
}

// IncludeDegeneracies reports whether degenerate boundaries (sibling edge pairs
// and isolated vertices) are preserved according to the winding rule.
func (o *WindingOperationOptions) IncludeDegeneracies() bool { return o.includeDegeneracies }

// SetIncludeDegeneracies enables or disables emitting degenerate boundaries.
func (o *WindingOperationOptions) SetIncludeDegeneracies(b bool) *WindingOperationOptions {
	o.includeDegeneracies = b
	return o
}

// WindingOperation partitions the sphere into regions of constant winding number
// given a set of possibly self-intersecting closed loops and outputs the
// boundary of regions matching a WindingRule.
type WindingOperation struct {
	opts           WindingOperationOptions
	builder        *Builder
	refInputEdgeID int32
	refWindingIn   int
	rule           WindingRule
}

// NewWindingOperation creates a WindingOperation sending its output to
// resultLayer with the given options (or defaults if opts is nil).
func NewWindingOperation(resultLayer BuilderLayer, opts *WindingOperationOptions) *WindingOperation {
	op := &WindingOperation{}
	op.Init(resultLayer, opts)
	return op
}

// Init initializes or reinitializes the WindingOperation.
func (op *WindingOperation) Init(resultLayer BuilderLayer, opts *WindingOperationOptions) {
	if opts == nil {
		op.opts = *NewWindingOperationOptions()
	} else {
		op.opts = *opts
		if op.opts.snapper == nil {
			op.opts.snapper = NewIdentitySnapper(0)
		}
	}
	bOpts := NewBuilderOptionsWithSnapper(op.opts.snapper).SetSplitCrossingEdges(true)
	op.builder = NewBuilder(bOpts)
	op.builder.StartLayer(&windingLayer{
		op:          op,
		resultLayer: resultLayer,
	})
}

// Options returns a copy of the operation's options.
func (op *WindingOperation) Options() WindingOperationOptions { return op.opts }

// AddLoop adds a closed loop (possibly degenerate or self-intersecting) to the
// partition.
func (op *WindingOperation) AddLoop(loop []Point) {
	op.builder.AddLoopVertices(loop)
}

// Build snaps all added loops, computes the winding-number partition starting
// from refP (whose pre-snap winding number is refWinding), and sends the
// boundary of regions matching rule to the result layer.
func (op *WindingOperation) Build(refP Point, refWinding int, rule WindingRule) error {
	op.refInputEdgeID = op.builder.NumInputEdges()
	op.builder.AddPoint(refP)
	op.refWindingIn = refWinding
	op.rule = rule
	return op.builder.Build()
}

// ErrSnappedWindingNotLoops is returned by SnappedWindingDelta when filtered
// input edges incident to the reference vertex do not form closed loops.
var ErrSnappedWindingNotLoops = errors.New("s2: input edges (after filtering) do not form loops")

type windingEdgeSnap struct {
	input Edge
	vIn   int32
	vOut  int32
}

// FindFirstVertexID returns the output vertex ID to which the source of
// inputEdgeID snapped in g, or -1 if no edge in g corresponds to inputEdgeID.
func FindFirstVertexID(inputEdgeID int32, g *BuilderGraph) int32 {
	excess := make(map[int32]int)
	for e := int32(0); e < g.NumEdges(); e++ {
		for _, id := range g.InputEdgeIDs(e) {
			if id == inputEdgeID {
				edge := g.Edge(e)
				excess[edge.Src]++
				excess[edge.Dst]--
				break
			}
		}
	}
	if len(excess) == 0 {
		return -1
	}
	// Look for the unique vertex with excess out-degree +1.
	best := int32(-1)
	for v, deg := range excess {
		if deg == 1 {
			return v
		}
		if best < 0 || v < best {
			best = v
		}
	}
	// Otherwise inputEdgeID snapped to a single degenerate edge at best.
	return best
}

func incidentEdgesBruteForce(v int32, g *BuilderGraph) []int32 {
	var res []int32
	for e := int32(0); e < g.NumEdges(); e++ {
		ed := g.Edge(e)
		if ed.Src == v || ed.Dst == v {
			res = append(res, e)
		}
	}
	return res
}

func edgeWindingDelta(a, b Point, chain []Point) int {
	delta := 0
	crosser := NewChainEdgeCrosser(a, b, chain[0])
	for i := 1; i < len(chain); i++ {
		delta += crosser.SignedEdgeOrVertexChainCrossing(chain[i])
	}
	return delta
}

func windingConnector(b0, b1, b1Snapped Point) Point {
	if b1Snapped.Dot(b1.Vector) >= 0 {
		return b1
	}
	x := Point{b0.PointCross(b1).Cross(b1Snapped.Vector).Normalize()}
	mid := Interpolate(0.5, b0, b1)
	if x.Dot(mid.Vector) >= 0 {
		return x
	}
	return Point{x.Mul(-1)}
}

// SnappedWindingDelta computes the change in winding number of reference point
// refIn when snapped to vertex refV in g. If incidentEdges is nil, all edges in
// g incident to refV are collected automatically. Optional filter returns true
// for input edge IDs to exclude.
func SnappedWindingDelta(
	refIn Point,
	refV int32,
	incidentEdges []int32,
	filter func(inputEdgeID int32) bool,
	b *Builder,
	g *BuilderGraph,
) (int, error) {
	if incidentEdges == nil {
		incidentEdges = incidentEdgesBruteForce(refV, g)
	}

	inputMap := make(map[int32]*windingEdgeSnap)
	for _, e := range incidentEdges {
		ed := g.Edge(e)
		for _, inputID := range g.InputEdgeIDs(e) {
			if filter != nil && filter(inputID) {
				continue
			}
			snap, ok := inputMap[inputID]
			if !ok {
				snap = &windingEdgeSnap{
					input: b.InputEdge(inputID),
					vIn:   -1,
					vOut:  -1,
				}
				inputMap[inputID] = snap
			}
			if ed.Src != refV {
				snap.vIn = ed.Src
			}
			if ed.Dst != refV {
				snap.vOut = ed.Dst
			}
		}
	}

	// Group by input edge start vertex in deterministic order.
	inputIDs := make([]int32, 0, len(inputMap))
	for id := range inputMap {
		inputIDs = append(inputIDs, id)
	}
	sort.Slice(inputIDs, func(i, j int) bool { return inputIDs[i] < inputIDs[j] })

	byStart := make(map[Point][]windingEdgeSnap, len(inputIDs))
	remaining := len(inputIDs)
	for _, id := range inputIDs {
		snap := *inputMap[id]
		byStart[snap.input.V0] = append(byStart[snap.input.V0], snap)
	}

	popAt := func(v Point) (windingEdgeSnap, bool) {
		list := byStart[v]
		if len(list) == 0 {
			return windingEdgeSnap{}, false
		}
		snap := list[0]
		if len(list) == 1 {
			delete(byStart, v)
		} else {
			byStart[v] = list[1:]
		}
		remaining--
		return snap, true
	}

	popStart := func() windingEdgeSnap {
		// Prefer an incoming edge to refV (starts an open chain that exits).
		var bestKey Point
		haveBest := false
		haveIncoming := false
		var incomingIdx int
		for k, list := range byStart {
			for i, s := range list {
				if s.vIn >= 0 {
					if !haveIncoming || k.Cmp(bestKey.Vector) < 0 {
						bestKey = k
						incomingIdx = i
						haveIncoming = true
						haveBest = true
					}
					break
				}
			}
			if !haveIncoming && (!haveBest || k.Cmp(bestKey.Vector) < 0) {
				bestKey = k
				haveBest = true
			}
		}
		list := byStart[bestKey]
		idx := 0
		if haveIncoming {
			idx = incomingIdx
		}
		snap := list[idx]
		if len(list) == 1 {
			delete(byStart, bestKey)
		} else {
			byStart[bestKey] = append(list[:idx], list[idx+1:]...)
		}
		remaining--
		return snap
	}

	refOut := g.Vertex(refV)
	windingDelta := 0

	for remaining > 0 {
		var chainIn, chainOut []Point
		snap := popStart()
		if snap.vIn >= 0 {
			chainOut = append(chainOut, g.Vertex(snap.vIn))
		}
		chainIn = append(chainIn, snap.input.V0, snap.input.V1)
		chainOut = append(chainOut, refOut)
		if snap.vOut >= 0 {
			chainOut = append(chainOut, g.Vertex(snap.vOut))
		} else {
			for chainIn[len(chainIn)-1] != chainIn[0] {
				next, ok := popAt(chainIn[len(chainIn)-1])
				if !ok {
					return math.MaxInt, ErrSnappedWindingNotLoops
				}
				chainIn = append(chainIn, next.input.V1)
				if next.vOut >= 0 {
					chainOut = append(chainOut, g.Vertex(next.vOut))
					break
				}
			}
		}

		if len(chainOut) == 1 {
			z := Point{refOut.Ortho()}
			windingDelta += -edgeWindingDelta(z, refIn, chainIn)
		} else {
			if len(chainOut) != 3 {
				return math.MaxInt, ErrSnappedWindingNotLoops
			}
			za := Point{chainIn[0].PointCross(chainIn[1]).Normalize()}
			zb := Point{chainIn[len(chainIn)-2].PointCross(chainIn[len(chainIn)-1]).Normalize()}
			if za.Dot(refOut.Vector) > 0 {
				za = Point{za.Mul(-1)}
			}
			if zb.Dot(refOut.Vector) > 0 {
				zb = Point{zb.Mul(-1)}
			}

			a0Conn := windingConnector(chainIn[1], chainIn[0], chainOut[0])
			b1Conn := windingConnector(chainIn[len(chainIn)-2], chainIn[len(chainIn)-1], chainOut[2])

			chainZ := []Point{chainOut[0], chainOut[1], chainIn[1], chainIn[0], a0Conn, chainOut[0]}
			windingDelta += edgeWindingDelta(za, zb, chainZ)

			chainDiff := make([]Point, 0, len(chainOut)+len(chainIn)+3)
			chainDiff = append(chainDiff, chainOut...)
			chainDiff = append(chainDiff, b1Conn)
			for i := len(chainIn) - 1; i >= 0; i-- {
				chainDiff = append(chainDiff, chainIn[i])
			}
			chainDiff = append(chainDiff, a0Conn, chainOut[0])
			windingDelta += edgeWindingDelta(zb, refIn, chainDiff)

			windingDelta += edgeWindingDelta(refIn, refOut, chainOut)
		}
	}

	return windingDelta, nil
}

// builderGraphShape adapts a BuilderGraph as a 1-dimensional Shape so
// CrossingEdgeQuery can accelerate WindingOracle queries on multi-component graphs.
type builderGraphShape struct {
	g *BuilderGraph
}

func (s *builderGraphShape) NumEdges() int { return int(s.g.NumEdges()) }
func (s *builderGraphShape) Edge(i int) Edge {
	e := s.g.Edge(int32(i))
	return Edge{V0: s.g.Vertex(e.Src), V1: s.g.Vertex(e.Dst)}
}
func (s *builderGraphShape) ReferencePoint() ReferencePoint { return OriginReferencePoint(false) }
func (s *builderGraphShape) NumChains() int                 { return int(s.g.NumEdges()) }
func (s *builderGraphShape) Chain(i int) Chain              { return Chain{Start: i, Length: 1} }
func (s *builderGraphShape) ChainEdge(i, j int) Edge        { return s.Edge(i) }
func (s *builderGraphShape) ChainPosition(e int) ChainPosition {
	return ChainPosition{ChainID: e, Offset: 0}
}
func (s *builderGraphShape) Dimension() int    { return 1 }
func (s *builderGraphShape) IsEmpty() bool     { return s.g.NumEdges() == 0 }
func (s *builderGraphShape) IsFull() bool      { return false }
func (s *builderGraphShape) typeTag() typeTag  { return typeTagNone }
func (s *builderGraphShape) privateInterface() {}

type windingOracle struct {
	g                   *BuilderGraph
	refP                Point
	refWinding          int
	bruteForceTestsLeft int
	index               *ShapeIndex
	shape               *builderGraphShape
}

func newWindingOracle(refInputEdgeID int32, refWindingIn int, b *Builder, g *BuilderGraph) (*windingOracle, error) {
	refIn := b.InputEdge(refInputEdgeID).V0
	refV := FindFirstVertexID(refInputEdgeID, g)
	if refV < 0 {
		return nil, errors.New("s2: reference vertex missing from snapped graph")
	}
	refP := g.Vertex(refV)
	delta, err := SnappedWindingDelta(refIn, refV, nil, nil, b, g)
	if err != nil {
		return nil, err
	}
	shape := &builderGraphShape{g: g}
	idx := NewShapeIndex()
	idx.Add(shape)
	return &windingOracle{
		g:                   g,
		refP:                refP,
		refWinding:          refWindingIn + delta,
		bruteForceTestsLeft: 1,
		index:               idx,
		shape:               shape,
	}, nil
}

func (o *windingOracle) signedCrossingDelta(crosser *EdgeCrosser, e int32) int {
	ed := o.g.Edge(e)
	return crosser.SignedEdgeOrVertexCrossing(o.g.Vertex(ed.Src), o.g.Vertex(ed.Dst))
}

func (o *windingOracle) windingNumber(p Point) int {
	crosser := NewEdgeCrosser(o.refP, p)
	winding := o.refWinding
	o.bruteForceTestsLeft--
	if o.bruteForceTestsLeft >= 0 {
		for e := int32(0); e < o.g.NumEdges(); e++ {
			winding += o.signedCrossingDelta(crosser, e)
		}
	} else {
		q := NewCrossingEdgeQuery(o.index)
		for _, id := range q.candidates(o.refP, p, o.shape) {
			winding += o.signedCrossingDelta(crosser, int32(id))
		}
	}
	o.refP = p
	o.refWinding = winding
	return winding
}

type windingLayer struct {
	op                 *WindingOperation
	resultLayer        BuilderLayer
	resultEdges        []BuilderGraphEdge
	resultInputEdgeIDs []int32
}

func (l *windingLayer) GraphOptions() BuilderGraphOptions {
	return NewBuilderGraphOptions(
		BuilderEdgeTypeDirected,
		DegenerateEdgesKeep,
		DuplicateEdgesKeep,
		SiblingPairsKeep,
	)
}

func (l *windingLayer) Build(g *BuilderGraph) error {
	l.resultEdges = l.resultEdges[:0]
	l.resultInputEdgeIDs = l.resultInputEdgeIDs[:0]

	oracle, err := newWindingOracle(l.op.refInputEdgeID, l.op.refWindingIn, l.op.builder, g)
	if err != nil {
		return err
	}

	// Copy all edges except the synthetic reference point edge.
	newEdges := make([]BuilderGraphEdge, 0, max(0, int(g.NumEdges())-1))
	newInputIDs := make([]int32, 0, max(0, int(g.NumEdges())-1))
	newLex := newIDSetLexicon()
	for e := int32(0); e < g.NumEdges(); e++ {
		ids := g.InputEdgeIDs(e)
		if len(ids) > 0 && ids[0] == l.op.refInputEdgeID {
			continue
		}
		newEdges = append(newEdges, g.Edge(e))
		newInputIDs = append(newInputIDs, newLex.add(ids...))
	}

	newOpts := NewBuilderGraphOptions(
		BuilderEdgeTypeDirected,
		DegenerateEdgesDiscardExcess,
		DuplicateEdgesMerge,
		SiblingPairsCreate,
	)
	newGraph, err := g.makeSubgraph(newOpts, newEdges, newInputIDs, newLex, nil)
	if err != nil {
		return err
	}

	if err := l.computeBoundary(newGraph, oracle); err != nil {
		return err
	}

	resultLex := newIDSetLexicon()
	remappedIDs := make([]int32, len(l.resultInputEdgeIDs))
	for i, setID := range l.resultInputEdgeIDs {
		remappedIDs[i] = resultLex.add(newLex.idSet(setID)...)
	}

	isFullPred := func(rg *BuilderGraph) (bool, error) {
		return l.matchesRule(oracle.refWinding), nil
	}
	resultGraph, err := newGraph.makeSubgraph(
		l.resultLayer.GraphOptions(),
		l.resultEdges,
		remappedIDs,
		resultLex,
		isFullPred,
	)
	if err != nil {
		return err
	}
	return l.resultLayer.Build(resultGraph)
}

func (l *windingLayer) computeBoundary(g *BuilderGraph, oracle *windingOracle) error {
	siblingMap := g.SiblingMap()
	leftTurnMap, err := g.LeftTurnMap(siblingMap)
	if err != nil {
		return err
	}

	edgeWinding := make([]int, g.NumEdges())
	var frontier []int32
	for eMin := int32(0); eMin < g.NumEdges(); eMin++ {
		if leftTurnMap[eMin] < 0 {
			continue
		}
		v0 := g.Edge(eMin).Dst
		e0 := l.containingLoopEdge(v0, eMin, g, leftTurnMap, siblingMap)
		edgeWinding[e0] = oracle.windingNumber(g.Vertex(v0))

		frontier = append(frontier, e0)
		for len(frontier) > 0 {
			e := frontier[len(frontier)-1]
			frontier = frontier[:len(frontier)-1]
			if leftTurnMap[e] < 0 {
				continue
			}
			winding := edgeWinding[e]
			for leftTurnMap[e] >= 0 {
				sibling := siblingMap[e]
				windingMinus := len(g.InputEdgeIDs(e))
				windingPlus := len(g.InputEdgeIDs(sibling))
				siblingWinding := winding - windingMinus + windingPlus

				if (l.matchesRule(winding) && !l.matchesRule(siblingWinding)) ||
					l.matchesDegeneracy(winding, windingMinus, windingPlus) {
					l.resultEdges = append(l.resultEdges, g.Edge(e))
					l.resultInputEdgeIDs = append(l.resultInputEdgeIDs, g.inputEdgeIDSetIDs[e])
				}

				next := leftTurnMap[e]
				leftTurnMap[e] = -1
				if leftTurnMap[sibling] >= 0 {
					edgeWinding[sibling] = siblingWinding
					frontier = append(frontier, sibling)
				}
				e = next
			}
		}
	}
	return nil
}

func (l *windingLayer) containingLoopEdge(v, start int32, g *BuilderGraph, leftTurnMap, siblingMap []int32) int32 {
	if g.Edge(start).Src == v {
		return start
	}
	e0 := start
	for {
		e1 := leftTurnMap[e0]
		if g.Edge(e0).Src == g.Edge(e1).Dst ||
			AngleContainsVertex(g.Vertex(g.Edge(e0).Src), g.Vertex(v), g.Vertex(g.Edge(e1).Dst)) {
			return e0
		}
		e0 = siblingMap[e1]
		if e0 == start {
			return start
		}
	}
}

func (l *windingLayer) matchesRule(winding int) bool {
	switch l.op.rule {
	case WindingRulePositive:
		return winding > 0
	case WindingRuleNegative:
		return winding < 0
	case WindingRuleNonZero:
		return winding != 0
	case WindingRuleOdd:
		return (winding & 1) != 0
	default:
		return false
	}
}

func (l *windingLayer) matchesDegeneracy(winding, windingMinus, windingPlus int) bool {
	if !l.op.opts.includeDegeneracies {
		return false
	}
	if windingMinus != windingPlus {
		return false
	}
	if l.op.rule == WindingRuleOdd {
		return (windingPlus & 1) != 0
	}
	return winding == 0
}
