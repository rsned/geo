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
	"slices"
	"sort"
)

// BooleanOpType selects the set operation performed by BooleanOperation.
type BooleanOpType uint8

const (
	// BooleanOpUnion returns points contained by either region A or B.
	BooleanOpUnion BooleanOpType = iota
	// BooleanOpIntersection returns points contained by both regions A and B.
	BooleanOpIntersection
	// BooleanOpDifference returns points contained by region A but not B.
	BooleanOpDifference
	// BooleanOpSymmetricDifference returns points contained by exactly one of A or B.
	BooleanOpSymmetricDifference
)

// String returns the canonical name of op.
func (op BooleanOpType) String() string {
	switch op {
	case BooleanOpUnion:
		return "UNION"
	case BooleanOpIntersection:
		return "INTERSECTION"
	case BooleanOpDifference:
		return "DIFFERENCE"
	case BooleanOpSymmetricDifference:
		return "SYMMETRIC_DIFFERENCE"
	default:
		return "UNKNOWN"
	}
}

// PolygonModel specifies whether polygons contain their boundary vertices and edges.
type PolygonModel uint8

const (
	// PolygonModelOpen treats polygons as open sets (excluding boundary edges/vertices).
	PolygonModelOpen PolygonModel = iota
	// PolygonModelSemiOpen treats polygons as semi-open sets matching S2 point containment.
	PolygonModelSemiOpen
	// PolygonModelClosed treats polygons as closed sets (including boundary edges/vertices).
	PolygonModelClosed
)

// String returns the canonical name of m.
func (m PolygonModel) String() string {
	switch m {
	case PolygonModelOpen:
		return "OPEN"
	case PolygonModelSemiOpen:
		return "SEMI_OPEN"
	case PolygonModelClosed:
		return "CLOSED"
	default:
		return "UNKNOWN"
	}
}

func (m PolygonModel) vertexModel() VertexModel {
	switch m {
	case PolygonModelOpen:
		return VertexModelOpen
	case PolygonModelClosed:
		return VertexModelClosed
	default:
		return VertexModelSemiOpen
	}
}

// PolylineModel specifies whether polylines contain their endpoint vertices.
type PolylineModel uint8

const (
	// PolylineModelOpen treats polylines as excluding both endpoints.
	PolylineModelOpen PolylineModel = iota
	// PolylineModelSemiOpen treats polylines as including start and excluding end.
	PolylineModelSemiOpen
	// PolylineModelClosed treats polylines as including both endpoints.
	PolylineModelClosed
)

// String returns the canonical name of m.
func (m PolylineModel) String() string {
	switch m {
	case PolylineModelOpen:
		return "OPEN"
	case PolylineModelSemiOpen:
		return "SEMI_OPEN"
	case PolylineModelClosed:
		return "CLOSED"
	default:
		return "UNKNOWN"
	}
}

// BooleanOperationOptions configures a BooleanOperation.
type BooleanOperationOptions struct {
	snapper                       Snapper
	polygonModel                  PolygonModel
	polylineModel                 PolylineModel
	polylineLoopsHaveBoundaries   bool
	splitAllCrossingPolylineEdges bool
}

// NewBooleanOperationOptions returns default BooleanOperationOptions
// (IdentitySnapper(0), PolygonModelSemiOpen, PolylineModelClosed,
// PolylineLoopsHaveBoundaries=true).
func NewBooleanOperationOptions() *BooleanOperationOptions {
	return &BooleanOperationOptions{
		snapper:                     NewIdentitySnapper(0),
		polygonModel:                PolygonModelSemiOpen,
		polylineModel:               PolylineModelClosed,
		polylineLoopsHaveBoundaries: true,
	}
}

// NewBooleanOperationOptionsWithSnapper returns BooleanOperationOptions using sf.
func NewBooleanOperationOptionsWithSnapper(sf Snapper) *BooleanOperationOptions {
	return NewBooleanOperationOptions().SetSnapper(sf)
}

// Snapper returns the Snapper used for output snap rounding.
func (o *BooleanOperationOptions) Snapper() Snapper { return o.snapper }

// SetSnapper sets the Snapper used for output snap rounding.
func (o *BooleanOperationOptions) SetSnapper(sf Snapper) *BooleanOperationOptions {
	if sf == nil {
		sf = NewIdentitySnapper(0)
	}
	o.snapper = sf
	return o
}

// PolygonModel returns the polygon boundary model.
func (o *BooleanOperationOptions) PolygonModel() PolygonModel { return o.polygonModel }

// SetPolygonModel sets the polygon boundary model.
func (o *BooleanOperationOptions) SetPolygonModel(m PolygonModel) *BooleanOperationOptions {
	o.polygonModel = m
	return o
}

// PolylineModel returns the polyline boundary model.
func (o *BooleanOperationOptions) PolylineModel() PolylineModel { return o.polylineModel }

// SetPolylineModel sets the polyline boundary model.
func (o *BooleanOperationOptions) SetPolylineModel(m PolylineModel) *BooleanOperationOptions {
	o.polylineModel = m
	return o
}

// PolylineLoopsHaveBoundaries reports whether closed polyline loops have
// start/end boundaries.
func (o *BooleanOperationOptions) PolylineLoopsHaveBoundaries() bool {
	return o.polylineLoopsHaveBoundaries
}

// SetPolylineLoopsHaveBoundaries sets whether closed polyline loops have boundaries.
func (o *BooleanOperationOptions) SetPolylineLoopsHaveBoundaries(b bool) *BooleanOperationOptions {
	o.polylineLoopsHaveBoundaries = b
	return o
}

// SplitAllCrossingPolylineEdges reports whether self-crossing polyline edges
// within the same region are also split.
func (o *BooleanOperationOptions) SplitAllCrossingPolylineEdges() bool {
	return o.splitAllCrossingPolylineEdges
}

// SetSplitAllCrossingPolylineEdges configures whether all crossing polyline
// edges (including within the same region) are split.
func (o *BooleanOperationOptions) SetSplitAllCrossingPolylineEdges(b bool) *BooleanOperationOptions {
	o.splitAllCrossingPolylineEdges = b
	return o
}

// BooleanOperation computes set operations (union, intersection, difference,
// symmetric difference) on two ShapeIndexes containing points, polylines,
// and/or polygons, sending output geometry to one or three BuilderLayers.
type BooleanOperation struct {
	opType      BooleanOpType
	opts        BooleanOperationOptions
	singleLayer BuilderLayer
	dimLayers   [3]BuilderLayer
	threeLayers bool
}

// NewBooleanOperation creates a BooleanOperation sending all output edges to a
// single BuilderLayer (e.g., PolygonLayer for 2D polygon operations).
func NewBooleanOperation(opType BooleanOpType, layer BuilderLayer, opts *BooleanOperationOptions) *BooleanOperation {
	o := *NewBooleanOperationOptions()
	if opts != nil {
		o = *opts
		if o.snapper == nil {
			o.snapper = NewIdentitySnapper(0)
		}
	}
	return &BooleanOperation{
		opType:      opType,
		opts:        o,
		singleLayer: layer,
	}
}

// NewBooleanOperationWithLayers creates a BooleanOperation sending output edges
// to three dimension-specific BuilderLayers: layers[0] (points), layers[1]
// (polylines), and layers[2] (polygons). Compatible with NormalizeClosedSet.
func NewBooleanOperationWithLayers(opType BooleanOpType, layers [3]BuilderLayer, opts *BooleanOperationOptions) *BooleanOperation {
	o := *NewBooleanOperationOptions()
	if opts != nil {
		o = *opts
		if o.snapper == nil {
			o.snapper = NewIdentitySnapper(0)
		}
	}
	return &BooleanOperation{
		opType:      opType,
		opts:        o,
		dimLayers:   layers,
		threeLayers: true,
	}
}

// OpType returns the configured BooleanOpType.
func (bo *BooleanOperation) OpType() BooleanOpType { return bo.opType }

// Options returns a copy of the configured BooleanOperationOptions.
func (bo *BooleanOperation) Options() BooleanOperationOptions { return bo.opts }

func forEachIndexShape(idx *ShapeIndex, fn func(id int32, s Shape)) {
	if idx == nil {
		return
	}
	for id := int32(0); id < idx.nextID; id++ {
		if s := idx.Shape(id); s != nil {
			fn(id, s)
		}
	}
}

func indexHasDimension(idx *ShapeIndex, dim int) bool {
	found := false
	forEachIndexShape(idx, func(_ int32, s Shape) {
		if !found && s.Dimension() == dim && (!s.IsEmpty() || s.IsFull()) {
			found = true
		}
	})
	return found
}

// pointStrictlyOnEdge reports whether p lies strictly in the interior of the
// minor geodesic arc (v0, v1), using exact orientation arithmetic (no symbolic
// perturbation) and working for all edge lengths in (0, Pi).
func pointStrictlyOnEdge(p, v0, v1 Point) bool {
	if p == v0 || p == v1 || v0 == v1 {
		return false
	}
	if exactSign(v0, v1, p, false) != Indeterminate {
		return false
	}
	n := v0.PointCross(v1).Vector
	return v0.Cross(p.Vector).Dot(n) > 0 && p.Cross(v1.Vector).Dot(n) > 0
}

// rawEdgeCollector is an internal BuilderLayer capturing output edges and full
// polygon status from WindingOperation without losing precision.
type rawEdgeCollector struct {
	edges  []Edge
	isFull bool
}

func (c *rawEdgeCollector) GraphOptions() BuilderGraphOptions {
	return NewBuilderGraphOptions(
		BuilderEdgeTypeDirected,
		DegenerateEdgesDiscardExcess,
		DuplicateEdgesKeep,
		SiblingPairsDiscardExcess,
	)
}

func (c *rawEdgeCollector) Build(g *BuilderGraph) error {
	c.edges = make([]Edge, g.NumEdges())
	for e := int32(0); e < g.NumEdges(); e++ {
		ed := g.Edge(e)
		c.edges[e] = Edge{V0: g.Vertex(ed.Src), V1: g.Vertex(ed.Dst)}
	}
	if IsFullyDegenerate(g) {
		full, err := g.IsFullPolygon()
		if err != nil {
			return err
		}
		c.isFull = full
	}
	return nil
}

// Build executes the boolean operation on ShapeIndexes a and b and sends the
// resulting geometry to the configured output layer(s).
func (bo *BooleanOperation) Build(a, b *ShapeIndex) error {
	has0 := indexHasDimension(a, 0) || indexHasDimension(b, 0)
	has1 := indexHasDimension(a, 1) || indexHasDimension(b, 1)
	has2 := indexHasDimension(a, 2) || indexHasDimension(b, 2)

	// Fast path: 1-layer pure 2D polygon boolean (except Closed Intersection,
	// which may also emit touching boundary edges/vertices) goes directly
	// through WindingOperation in a single Builder pass.
	if !bo.threeLayers && !has0 && !has1 && !(bo.opType == BooleanOpIntersection && bo.opts.polygonModel == PolygonModelClosed) {
		return bo.buildPolygons2D(a, b, bo.singleLayer, bo.opts.snapper)
	}

	var polyEdges []Edge
	var polyIsFull bool
	if has2 {
		// Use IdentitySnapper(0) here so bo.opts.snapper is applied only once
		// in the final Builder pass (avoiding double snapping).
		col := &rawEdgeCollector{}
		if err := bo.buildPolygons2D(a, b, col, NewIdentitySnapper(0)); err != nil {
			return err
		}
		polyEdges = col.edges
		polyIsFull = col.isFull

		// Under PolygonModelClosed Intersection, preserve touching boundary
		// segments/vertices shared between A and B (whether or not interiors
		// also overlap elsewhere).
		if bo.opType == BooleanOpIntersection && bo.opts.polygonModel == PolygonModelClosed && !polyIsFull {
			polyEdges = append(polyEdges, bo.collectClosedPolygonTouches(a, b, polyEdges)...)
		}
	}

	var lineEdges []Edge
	if has1 {
		lineEdges = bo.buildPolylines1D(a, b)
	}

	var pointEdges []Point
	if has0 {
		pointEdges = bo.buildPoints0D(a, b)
	}

	bOpts := NewBuilderOptionsWithSnapper(bo.opts.snapper).
		SetSplitCrossingEdges(bo.opts.splitAllCrossingPolylineEdges || (has1 && has2))
	builder := NewBuilder(bOpts)

	if bo.threeLayers {
		builder.StartLayer(bo.dimLayers[0])
		for _, p := range pointEdges {
			builder.AddPoint(p)
		}

		builder.StartLayer(bo.dimLayers[1])
		for _, e := range lineEdges {
			builder.AddEdge(e.V0, e.V1)
		}

		builder.StartLayer(bo.dimLayers[2])
		for _, e := range polyEdges {
			builder.AddEdge(e.V0, e.V1)
		}
		builder.AddIsFullPolygonPredicate(IsFullPolygon(polyIsFull))
	} else {
		builder.StartLayer(bo.singleLayer)
		for _, p := range pointEdges {
			builder.AddPoint(p)
		}
		for _, e := range lineEdges {
			builder.AddEdge(e.V0, e.V1)
		}
		for _, e := range polyEdges {
			builder.AddEdge(e.V0, e.V1)
		}
		builder.AddIsFullPolygonPredicate(IsFullPolygon(polyIsFull))
	}

	return builder.Build()
}

func (bo *BooleanOperation) addIndexPolygonsToWinding(idx *ShapeIndex, op *WindingOperation, reverse bool) {
	forEachIndexShape(idx, func(_ int32, s Shape) {
		if s.Dimension() != 2 {
			return
		}
		for c := range s.NumChains() {
			chain := s.Chain(c)
			if chain.Length == 0 {
				continue
			}
			verts := make([]Point, chain.Length)
			for off := range chain.Length {
				verts[off] = s.ChainEdge(c, off).V0
			}
			if reverse {
				slices.Reverse(verts)
			}
			op.AddLoop(verts)
		}
	})
}

func (bo *BooleanOperation) buildPolygons2D(a, b *ShapeIndex, layer BuilderLayer, sf Snapper) error {
	// IncludeDegeneracies on WindingOperation is only valid for union-like
	// (Positive with non-negative winding) or Odd rules; for Difference and
	// Intersection, sibling pairs in winding-0 regions represent cancelled
	// boundaries rather than degenerate output shells.
	includeDeg := bo.opts.polygonModel == PolygonModelClosed &&
		(bo.opType == BooleanOpUnion || bo.opType == BooleanOpSymmetricDifference)
	wOpts := NewWindingOperationOptionsWithSnapper(sf).
		SetIncludeDegeneracies(includeDeg)
	op := NewWindingOperation(layer, wOpts)

	refP := OriginPoint()
	inA := 0
	if a != nil && NewContainsPointQuery(a, VertexModelSemiOpen).Contains(refP) {
		inA = 1
	}
	inB := 0
	if b != nil && NewContainsPointQuery(b, VertexModelSemiOpen).Contains(refP) {
		inB = 1
	}

	var refWinding int
	var rule WindingRule
	switch bo.opType {
	case BooleanOpUnion:
		bo.addIndexPolygonsToWinding(a, op, false)
		bo.addIndexPolygonsToWinding(b, op, false)
		refWinding = inA + inB
		rule = WindingRulePositive
	case BooleanOpIntersection:
		bo.addIndexPolygonsToWinding(a, op, false)
		bo.addIndexPolygonsToWinding(b, op, false)
		refWinding = inA + inB - 1
		rule = WindingRulePositive
	case BooleanOpDifference:
		bo.addIndexPolygonsToWinding(a, op, false)
		bo.addIndexPolygonsToWinding(b, op, true)
		refWinding = inA - inB
		rule = WindingRulePositive
	case BooleanOpSymmetricDifference:
		bo.addIndexPolygonsToWinding(a, op, false)
		bo.addIndexPolygonsToWinding(b, op, false)
		refWinding = inA + inB
		rule = WindingRuleOdd
	}
	return op.Build(refP, refWinding, rule)
}

func (bo *BooleanOperation) collectClosedPolygonTouches(a, b *ShapeIndex, existing []Edge) []Edge {
	if a == nil || b == nil {
		return nil
	}
	existingEdges := make(map[Edge]struct{}, len(existing)*2)
	coveredVerts := make(map[Point]struct{}, len(existing)*2)
	for _, ed := range existing {
		existingEdges[ed] = struct{}{}
		existingEdges[Edge{V0: ed.V1, V1: ed.V0}] = struct{}{}
		coveredVerts[ed.V0] = struct{}{}
		coveredVerts[ed.V1] = struct{}{}
	}

	var bEdgeList []Edge
	bVerts := make(map[Point]struct{})
	forEachIndexShape(b, func(_ int32, s Shape) {
		if s.Dimension() != 2 {
			return
		}
		for e := range s.NumEdges() {
			ed := s.Edge(e)
			bEdgeList = append(bEdgeList, ed)
			bVerts[ed.V0] = struct{}{}
			bVerts[ed.V1] = struct{}{}
		}
	})
	if len(bEdgeList) == 0 {
		return nil
	}

	var out []Edge
	emitSegment := func(p, q Point) {
		ed := Edge{V0: p, V1: q}
		rev := Edge{V0: q, V1: p}
		if _, dup := existingEdges[ed]; dup {
			return
		}
		existingEdges[ed] = struct{}{}
		existingEdges[rev] = struct{}{}
		coveredVerts[p] = struct{}{}
		coveredVerts[q] = struct{}{}
		out = append(out, ed, rev)
	}

	// Check each edge of A against overlapping collinear edges of B (including
	// exact shared edges and partial collinear overlaps), plus vertex-on-edge touches.
	var aVerts []Point
	seenAVert := make(map[Point]struct{})
	forEachIndexShape(a, func(_ int32, s Shape) {
		if s.Dimension() != 2 {
			return
		}
		for e := range s.NumEdges() {
			ae := s.Edge(e)
			if _, ok := seenAVert[ae.V0]; !ok {
				seenAVert[ae.V0] = struct{}{}
				aVerts = append(aVerts, ae.V0)
			}
			for _, be := range bEdgeList {
				if ae == be || (ae.V0 == be.V1 && ae.V1 == be.V0) {
					emitSegment(ae.V0, ae.V1)
					continue
				}
				// Check partial collinear overlap: both endpoints of one edge or
				// mixed endpoints lie on the same great circle.
				if ae.V0 != ae.V1 && be.V0 != be.V1 &&
					exactSign(ae.V0, ae.V1, be.V0, false) == Indeterminate &&
					exactSign(ae.V0, ae.V1, be.V1, false) == Indeterminate {
					// Find overlap interval of [be.V0, be.V1] along [ae.V0, ae.V1].
					var pts []Point
					for _, p := range []Point{ae.V0, ae.V1} {
						if p == be.V0 || p == be.V1 || pointStrictlyOnEdge(p, be.V0, be.V1) {
							pts = append(pts, p)
						}
					}
					for _, p := range []Point{be.V0, be.V1} {
						if p != ae.V0 && p != ae.V1 && pointStrictlyOnEdge(p, ae.V0, ae.V1) {
							pts = append(pts, p)
						}
					}
					if len(pts) >= 2 {
						sort.Slice(pts, func(i, j int) bool {
							return ae.V0.Distance(pts[i]) < ae.V0.Distance(pts[j])
						})
						if pts[0] != pts[len(pts)-1] {
							emitSegment(pts[0], pts[len(pts)-1])
						}
					}
				}
			}
		}
	})

	// Vertex-vertex and vertex-on-edge T-junction touches not already covered.
	emitVertex := func(v Point) {
		if _, covered := coveredVerts[v]; covered {
			return
		}
		coveredVerts[v] = struct{}{}
		out = append(out, Edge{V0: v, V1: v})
	}
	for _, v := range aVerts {
		if _, ok := bVerts[v]; ok {
			emitVertex(v)
			continue
		}
		for _, be := range bEdgeList {
			if pointStrictlyOnEdge(v, be.V0, be.V1) {
				emitVertex(v)
				break
			}
		}
	}
	// Check B vertices lying strictly on an edge of A.
	forEachIndexShape(a, func(_ int32, s Shape) {
		if s.Dimension() != 2 {
			return
		}
		for e := range s.NumEdges() {
			ae := s.Edge(e)
			for _, be := range bEdgeList {
				if pointStrictlyOnEdge(be.V0, ae.V0, ae.V1) {
					emitVertex(be.V0)
				}
			}
		}
	})
	return out
}

func (bo *BooleanOperation) indexContainsPointDim2(idx *ShapeIndex, p Point) bool {
	if idx == nil || !indexHasDimension(idx, 2) {
		return false
	}
	return NewContainsPointQuery(idx, bo.opts.polygonModel.vertexModel()).Contains(p)
}

func (bo *BooleanOperation) chainEndpointIncluded(offset, chainLen int, isLoop, isEnd bool) bool {
	if isLoop {
		return true
	}
	if !isEnd && offset == 0 {
		return bo.opts.polylineModel != PolylineModelOpen
	}
	if isEnd && offset == chainLen-1 {
		return bo.opts.polylineModel == PolylineModelClosed
	}
	return true
}

func (bo *BooleanOperation) polylineContainsPoint(s Shape, p Point) bool {
	for c := range s.NumChains() {
		chain := s.Chain(c)
		if chain.Length == 0 {
			continue
		}
		firstV := s.ChainEdge(c, 0).V0
		lastV := s.ChainEdge(c, chain.Length-1).V1
		isLoop := firstV == lastV && !bo.opts.polylineLoopsHaveBoundaries

		for off := range chain.Length {
			ed := s.ChainEdge(c, off)
			if p == ed.V0 && bo.chainEndpointIncluded(off, chain.Length, isLoop, false) {
				return true
			}
			if p == ed.V1 && bo.chainEndpointIncluded(off, chain.Length, isLoop, true) {
				return true
			}
			if pointStrictlyOnEdge(p, ed.V0, ed.V1) {
				return true
			}
		}
	}
	return false
}

func (bo *BooleanOperation) indexContainsPointDim1(idx *ShapeIndex, p Point) bool {
	found := false
	forEachIndexShape(idx, func(_ int32, s Shape) {
		if !found && s.Dimension() == 1 && bo.polylineContainsPoint(s, p) {
			found = true
		}
	})
	return found
}

func indexContainsPointDim0(idx *ShapeIndex, p Point) bool {
	found := false
	forEachIndexShape(idx, func(_ int32, s Shape) {
		if found || s.Dimension() != 0 {
			return
		}
		for e := range s.NumEdges() {
			if s.Edge(e).V0 == p {
				found = true
				return
			}
		}
	})
	return found
}

func (bo *BooleanOperation) buildPoints0D(a, b *ShapeIndex) []Point {
	var out []Point
	checkRegion := func(src, other *ShapeIndex, regionID int) {
		forEachIndexShape(src, func(_ int32, s Shape) {
			if s.Dimension() != 0 {
				return
			}
			for e := range s.NumEdges() {
				p := s.Edge(e).V0
				inOther2 := bo.indexContainsPointDim2(other, p)
				inOther1 := bo.indexContainsPointDim1(other, p)
				inOther0 := indexContainsPointDim0(other, p)
				inOtherAny := inOther2 || inOther1 || inOther0
				inOtherHigher := inOther2 || inOther1

				var keep bool
				switch bo.opType {
				case BooleanOpUnion:
					keep = !inOtherHigher
				case BooleanOpIntersection:
					// Emit each intersecting point once from region 0, or from region 1
					// only if region 0 contains it in a higher dimension (1D/2D).
					if regionID == 0 {
						keep = inOtherAny
					} else {
						keep = inOtherHigher
					}
				case BooleanOpDifference:
					keep = regionID == 0 && !inOtherAny
				case BooleanOpSymmetricDifference:
					keep = !inOtherAny
				}
				if keep {
					out = append(out, p)
				}
			}
		})
	}
	checkRegion(a, b, 0)
	checkRegion(b, a, 1)
	return out
}

func (bo *BooleanOperation) segmentContainedByOther2D(v0, v1 Point, other *ShapeIndex) bool {
	if other == nil || !indexHasDimension(other, 2) {
		return false
	}
	// Check exact boundary coincidence first to respect PolygonModel.
	matched := false
	result := false
	forEachIndexShape(other, func(_ int32, s Shape) {
		if matched || s.Dimension() != 2 {
			return
		}
		for e := range s.NumEdges() {
			oe := s.Edge(e)
			sameDir := oe.V0 == v0 && oe.V1 == v1
			revDir := oe.V0 == v1 && oe.V1 == v0
			if !sameDir && !revDir && oe.V0 != oe.V1 && v0 != v1 {
				// Exact collinear subsegment check.
				v0On := v0 == oe.V0 || v0 == oe.V1 || pointStrictlyOnEdge(v0, oe.V0, oe.V1)
				v1On := v1 == oe.V0 || v1 == oe.V1 || pointStrictlyOnEdge(v1, oe.V0, oe.V1)
				if v0On && v1On {
					sameDir = v0.PointCross(v1).Dot(oe.V0.PointCross(oe.V1).Vector) > 0
					revDir = !sameDir
				}
			}
			if sameDir || revDir {
				matched = true
				switch bo.opts.polygonModel {
				case PolygonModelOpen:
					result = false
				case PolygonModelClosed:
					result = true
				case PolygonModelSemiOpen:
					result = sameDir
				}
				return
			}
		}
	})
	if matched {
		return result
	}
	mid := Interpolate(0.5, v0, v1)
	return NewContainsPointQuery(other, bo.opts.polygonModel.vertexModel()).Contains(mid)
}

func segmentCoincidesWithOther1D(v0, v1 Point, other *ShapeIndex) bool {
	found := false
	forEachIndexShape(other, func(_ int32, s Shape) {
		if found || s.Dimension() != 1 {
			return
		}
		for e := range s.NumEdges() {
			oe := s.Edge(e)
			if oe.V0 == oe.V1 {
				continue
			}
			v0On := v0 == oe.V0 || v0 == oe.V1 || pointStrictlyOnEdge(v0, oe.V0, oe.V1)
			v1On := v1 == oe.V0 || v1 == oe.V1 || pointStrictlyOnEdge(v1, oe.V0, oe.V1)
			if v0On && v1On {
				found = true
				return
			}
		}
	})
	return found
}

func (bo *BooleanOperation) clipPolylineEdge(ed Edge, includeStart, includeEnd bool, other *ShapeIndex, regionID int) []Edge {
	if ed.V0 == ed.V1 {
		// Degenerate polyline edge (point polyline).
		in2 := bo.indexContainsPointDim2(other, ed.V0)
		in1 := bo.indexContainsPointDim1(other, ed.V0)
		in0 := indexContainsPointDim0(other, ed.V0)
		var keep bool
		switch bo.opType {
		case BooleanOpUnion:
			keep = !in2
		case BooleanOpIntersection:
			// Lower dimension wins: 0D point intersection with 1D degenerate edge
			// is emitted in dim 0 by buildPoints0D, not duplicated in dim 1.
			if regionID == 0 {
				keep = in2 || in1
			} else {
				keep = in2
			}
		case BooleanOpDifference:
			keep = regionID == 0 && !(in2 || in1 || in0)
		case BooleanOpSymmetricDifference:
			keep = !(in2 || in1 || in0)
		}
		if keep {
			return []Edge{ed}
		}
		return nil
	}

	edgeLen := ed.V0.Distance(ed.V1)
	var interiorSplits []Point
	var crossingPts []Point
	addInteriorSplit := func(pt Point) {
		if pt == ed.V0 || pt == ed.V1 {
			return
		}
		if ed.V0.Distance(pt) < edgeLen && ed.V1.Distance(pt) < edgeLen {
			interiorSplits = append(interiorSplits, pt)
		}
	}

	if other != nil {
		q := NewCrossingEdgeQuery(other)
		edgeMap := q.candidatesEdgeMap(ed.V0, ed.V1)
		// Iterate shapes deterministically by shape ID.
		forEachIndexShape(other, func(_ int32, shape Shape) {
			edgeIDs, ok := edgeMap[shape]
			if !ok {
				return
			}
			dim := shape.Dimension()
			if dim == 0 {
				return
			}
			for _, oid := range edgeIDs {
				oe := shape.Edge(oid)
				cs := CrossingSign(ed.V0, ed.V1, oe.V0, oe.V1)
				if cs == Cross {
					ix := Intersection(ed.V0, ed.V1, oe.V0, oe.V1)
					addInteriorSplit(ix)
					if dim == 1 && bo.opType == BooleanOpIntersection && regionID == 0 {
						crossingPts = append(crossingPts, ix)
					}
				} else if cs == MaybeCross {
					// Shared endpoint: respect PolylineModel & PolygonModel.
					if bo.opType == BooleanOpIntersection {
						checkShared := func(pt Point, srcIncluded bool) {
							if !srcIncluded {
								return
							}
							if dim == 1 && regionID == 0 && bo.polylineContainsPoint(shape, pt) {
								crossingPts = append(crossingPts, pt)
							} else if dim == 2 && bo.opts.polygonModel == PolygonModelClosed {
								crossingPts = append(crossingPts, pt)
							}
						}
						if oe.V0 == ed.V0 || oe.V1 == ed.V0 {
							checkShared(ed.V0, includeStart)
						}
						if oe.V0 == ed.V1 || oe.V1 == ed.V1 {
							checkShared(ed.V1, includeEnd)
						}
					}
				} else {
					// Check exact collinear interior touches.
					if pointStrictlyOnEdge(oe.V0, ed.V0, ed.V1) {
						interiorSplits = append(interiorSplits, oe.V0)
						if bo.opType == BooleanOpIntersection {
							if dim == 1 && regionID == 0 && bo.polylineContainsPoint(shape, oe.V0) {
								crossingPts = append(crossingPts, oe.V0)
							} else if dim == 2 && bo.opts.polygonModel == PolygonModelClosed {
								crossingPts = append(crossingPts, oe.V0)
							}
						}
					}
					if pointStrictlyOnEdge(oe.V1, ed.V0, ed.V1) {
						interiorSplits = append(interiorSplits, oe.V1)
						if bo.opType == BooleanOpIntersection {
							if dim == 1 && regionID == 0 && bo.polylineContainsPoint(shape, oe.V1) {
								crossingPts = append(crossingPts, oe.V1)
							} else if dim == 2 && bo.opts.polygonModel == PolygonModelClosed {
								crossingPts = append(crossingPts, oe.V1)
							}
						}
					}
					// Also check if ed's endpoints lie strictly on oe (T-junction touch).
					if bo.opType == BooleanOpIntersection {
						if includeStart && pointStrictlyOnEdge(ed.V0, oe.V0, oe.V1) {
							if (dim == 1 && regionID == 0) || (dim == 2 && bo.opts.polygonModel == PolygonModelClosed) {
								crossingPts = append(crossingPts, ed.V0)
							}
						}
						if includeEnd && pointStrictlyOnEdge(ed.V1, oe.V0, oe.V1) {
							if (dim == 1 && regionID == 0) || (dim == 2 && bo.opts.polygonModel == PolygonModelClosed) {
								crossingPts = append(crossingPts, ed.V1)
							}
						}
					}
				}
			}
		})
	}

	sort.Slice(interiorSplits, func(i, j int) bool {
		di, dj := ed.V0.Distance(interiorSplits[i]), ed.V0.Distance(interiorSplits[j])
		if di != dj {
			return di < dj
		}
		return interiorSplits[i].Cmp(interiorSplits[j].Vector) < 0
	})
	splits := make([]Point, 0, len(interiorSplits)+2)
	splits = append(splits, ed.V0)
	for _, pt := range interiorSplits {
		if splits[len(splits)-1] != pt {
			splits = append(splits, pt)
		}
	}
	if splits[len(splits)-1] != ed.V1 {
		splits = append(splits, ed.V1)
	}

	var out []Edge
	for i := 0; i+1 < len(splits); i++ {
		s0, s1p := splits[i], splits[i+1]
		if s0 == s1p {
			continue
		}
		inOther2 := bo.segmentContainedByOther2D(s0, s1p, other)
		inOther1 := segmentCoincidesWithOther1D(s0, s1p, other)

		var keep bool
		switch bo.opType {
		case BooleanOpUnion:
			keep = !inOther2
		case BooleanOpIntersection:
			if regionID == 0 {
				keep = inOther2 || inOther1
			} else {
				keep = inOther2
			}
		case BooleanOpDifference:
			keep = regionID == 0 && !(inOther2 || inOther1)
		case BooleanOpSymmetricDifference:
			keep = !(inOther2 || inOther1)
		}
		if keep {
			out = append(out, Edge{V0: s0, V1: s1p})
		}
	}

	// Emit isolated point intersections as degenerate edges (ix, ix) deterministically.
	if len(crossingPts) > 0 {
		sort.Slice(crossingPts, func(i, j int) bool {
			return crossingPts[i].Cmp(crossingPts[j].Vector) < 0
		})
		for i, ix := range crossingPts {
			if i > 0 && crossingPts[i-1] == ix {
				continue
			}
			covered := false
			for _, e := range out {
				if e.V0 == ix || e.V1 == ix {
					covered = true
					break
				}
			}
			if !covered {
				out = append(out, Edge{V0: ix, V1: ix})
			}
		}
	}

	return out
}

func (bo *BooleanOperation) buildPolylines1D(a, b *ShapeIndex) []Edge {
	var out []Edge
	process := func(src, other *ShapeIndex, regionID int) {
		forEachIndexShape(src, func(_ int32, s Shape) {
			if s.Dimension() != 1 {
				return
			}
			for c := range s.NumChains() {
				chain := s.Chain(c)
				if chain.Length == 0 {
					continue
				}
				firstV := s.ChainEdge(c, 0).V0
				lastV := s.ChainEdge(c, chain.Length-1).V1
				isLoop := firstV == lastV && !bo.opts.polylineLoopsHaveBoundaries
				for off := range chain.Length {
					ed := s.ChainEdge(c, off)
					incStart := bo.chainEndpointIncluded(off, chain.Length, isLoop, false)
					incEnd := bo.chainEndpointIncluded(off, chain.Length, isLoop, true)
					out = append(out, bo.clipPolylineEdge(ed, incStart, incEnd, other, regionID)...)
				}
			}
		})
	}
	process(a, b, 0)
	process(b, a, 1)
	return out
}

type emptyCheckLayer struct {
	nonEmpty bool
}

func (l *emptyCheckLayer) GraphOptions() BuilderGraphOptions {
	return NewBuilderGraphOptions(
		BuilderEdgeTypeDirected,
		DegenerateEdgesKeep,
		DuplicateEdgesKeep,
		SiblingPairsKeep,
	)
}

func (l *emptyCheckLayer) Build(g *BuilderGraph) error {
	if g.NumEdges() > 0 {
		l.nonEmpty = true
		return nil
	}
	full, err := g.IsFullPolygon()
	if err != nil {
		return err
	}
	if full {
		l.nonEmpty = true
	}
	return nil
}

// BooleanOpIsEmpty reports whether the exact result of opType on ShapeIndexes
// a and b is empty under the given options (ignoring any Snapper so predicates
// evaluate exact input geometry).
func BooleanOpIsEmpty(opType BooleanOpType, a, b *ShapeIndex, opts *BooleanOperationOptions) bool {
	exactOpts := *NewBooleanOperationOptions()
	if opts != nil {
		exactOpts = *opts
	}
	exactOpts.snapper = NewIdentitySnapper(0)
	layer := &emptyCheckLayer{}
	op := NewBooleanOperation(opType, layer, &exactOpts)
	if err := op.Build(a, b); err != nil {
		return false
	}
	return !layer.nonEmpty
}

// BooleanOpIntersects reports whether region a intersects region b under opts.
func BooleanOpIntersects(a, b *ShapeIndex, opts *BooleanOperationOptions) bool {
	return !BooleanOpIsEmpty(BooleanOpIntersection, a, b, opts)
}

// BooleanOpContains reports whether region a contains region b (i.e., b - a is empty).
func BooleanOpContains(a, b *ShapeIndex, opts *BooleanOperationOptions) bool {
	return BooleanOpIsEmpty(BooleanOpDifference, b, a, opts)
}

// BooleanOpEquals reports whether regions a and b contain the same point set
// (i.e., their symmetric difference is empty).
func BooleanOpEquals(a, b *ShapeIndex, opts *BooleanOperationOptions) bool {
	return BooleanOpIsEmpty(BooleanOpSymmetricDifference, a, b, opts)
}

func polygonBooleanOp(opType BooleanOpType, a, b *Polygon, opts *BooleanOperationOptions) (*Polygon, error) {
	if opts == nil {
		opts = NewBooleanOperationOptionsWithSnapper(NewIdentitySnapper(intersectionMergeRadius))
	}
	idxA := NewShapeIndex()
	if a != nil && !a.IsEmpty() {
		idxA.Add(a)
	}
	idxB := NewShapeIndex()
	if b != nil && !b.IsEmpty() {
		idxB.Add(b)
	}
	layer := NewPolygonLayer(&PolygonLayerOptions{Validate: true})
	op := NewBooleanOperation(opType, layer, opts)
	if err := op.Build(idxA, idxB); err != nil {
		return nil, err
	}
	return layer.Polygon(), nil
}

// PolygonFromUnion returns the union of polygons a and b using opts (defaulting
// to IdentitySnapper(intersectionMergeRadius) if nil).
func PolygonFromUnion(a, b *Polygon, opts *BooleanOperationOptions) (*Polygon, error) {
	return polygonBooleanOp(BooleanOpUnion, a, b, opts)
}

// PolygonFromIntersection returns the intersection of polygons a and b.
func PolygonFromIntersection(a, b *Polygon, opts *BooleanOperationOptions) (*Polygon, error) {
	return polygonBooleanOp(BooleanOpIntersection, a, b, opts)
}

// PolygonFromDifference returns the difference a - b.
func PolygonFromDifference(a, b *Polygon, opts *BooleanOperationOptions) (*Polygon, error) {
	return polygonBooleanOp(BooleanOpDifference, a, b, opts)
}

// PolygonFromSymmetricDifference returns the symmetric difference (a XOR b).
func PolygonFromSymmetricDifference(a, b *Polygon, opts *BooleanOperationOptions) (*Polygon, error) {
	return polygonBooleanOp(BooleanOpSymmetricDifference, a, b, opts)
}
