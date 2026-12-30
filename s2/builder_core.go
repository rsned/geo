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
	"fmt"
	"math"
	"slices"
	"sort"

	"github.com/golang/geo/s1"
)

// ErrBuilderSnapRadiusTooSmall is returned when a Snapper moves a vertex
// farther than its declared SnapRadius.
var ErrBuilderSnapRadiusTooSmall = errors.New("s2builder: snap function moved vertex farther than snap radius")

// BuilderOptions configures how Builder snaps and assembles geometry.
type BuilderOptions struct {
	snapper               Snapper
	splitCrossingEdges    bool
	intersectionTolerance s1.Angle
	idempotent            bool
}

// NewBuilderOptions returns default BuilderOptions using an IdentitySnapper
// with zero snap radius and idempotency enabled.
func NewBuilderOptions() *BuilderOptions {
	return &BuilderOptions{
		snapper:    NewIdentitySnapper(0),
		idempotent: true,
	}
}

// NewBuilderOptionsWithSnapper returns BuilderOptions using the given Snapper.
func NewBuilderOptionsWithSnapper(sf Snapper) *BuilderOptions {
	opts := NewBuilderOptions()
	if sf != nil {
		opts.snapper = sf
	}
	return opts
}

// Snapper returns the configured Snapper.
func (o *BuilderOptions) Snapper() Snapper { return o.snapper }

// SetSnapper sets the Snapper used to place output vertices.
func (o *BuilderOptions) SetSnapper(sf Snapper) *BuilderOptions {
	if sf == nil {
		sf = NewIdentitySnapper(0)
	}
	o.snapper = sf
	return o
}

// SplitCrossingEdges reports whether crossing input edges are automatically
// split at their intersection points.
func (o *BuilderOptions) SplitCrossingEdges() bool { return o.splitCrossingEdges }

// SetSplitCrossingEdges enables or disables automatic splitting of crossing
// edges. When enabled, IntersectionTolerance is effectively at least
// intersectionError.
func (o *BuilderOptions) SetSplitCrossingEdges(b bool) *BuilderOptions {
	o.splitCrossingEdges = b
	return o
}

// IntersectionTolerance returns the extra snap radius reserved for computed
// intersection vertices (at least intersectionError when SplitCrossingEdges is true).
func (o *BuilderOptions) IntersectionTolerance() s1.Angle {
	if o.splitCrossingEdges && o.intersectionTolerance < intersectionError {
		return intersectionError
	}
	return o.intersectionTolerance
}

// SetIntersectionTolerance sets the intersection tolerance (clamping negative
// values to zero).
func (o *BuilderOptions) SetIntersectionTolerance(tol s1.Angle) *BuilderOptions {
	if tol < 0 {
		tol = 0
	}
	o.intersectionTolerance = tol
	return o
}

// Idempotent reports whether Builder preserves inputs that already satisfy all
// snapping invariants without modifying them.
func (o *BuilderOptions) Idempotent() bool { return o.idempotent }

// SetIdempotent configures idempotency.
func (o *BuilderOptions) SetIdempotent(b bool) *BuilderOptions {
	o.idempotent = b
	return o
}

// EdgeSnapRadius returns the maximum distance by which edges may be snapped to
// Voronoi sites (SnapRadius + IntersectionTolerance).
func (o *BuilderOptions) EdgeSnapRadius() s1.Angle {
	return o.snapper.SnapRadius() + o.IntersectionTolerance()
}

// MaxEdgeDeviation returns the maximum allowed deviation of a snapped edge
// from its input edge (1.1 * EdgeSnapRadius).
func (o *BuilderOptions) MaxEdgeDeviation() s1.Angle {
	return maxEdgeDeviationRatio * o.EdgeSnapRadius()
}

func roundUpChordAngle(a s1.Angle) s1.ChordAngle {
	ca := s1.ChordAngleFromAngle(a)
	return ca.Expanded(ca.MaxAngleError())
}

func addPointToPointError(ca s1.ChordAngle) s1.ChordAngle {
	return ca.Expanded(ca.MaxPointError())
}

func addPointToEdgeError(ca s1.ChordAngle) s1.ChordAngle {
	return ca.Expanded(minUpdateDistanceMaxError(ca))
}

// isEdgeBNearEdgeA reports whether every point on edge B=(b0,b1) is within
// tolerance of edge A=(a0,a1). Ported from C++ S2::IsEdgeBNearEdgeA.
func isEdgeBNearEdgeA(a0, a1, b0, b1 Point, tolerance s1.Angle) bool {
	aOrtho := Point{a0.PointCross(a1).Normalize()}
	aNearestB0 := Project(b0, a0, a1)
	aNearestB1 := Project(b1, a0, a1)
	if RobustSign(aOrtho, aNearestB0, aNearestB1) == Clockwise {
		aOrtho = Point{aOrtho.Mul(-1)}
	}
	if b0.Distance(aNearestB0) > tolerance || b1.Distance(aNearestB1) > tolerance {
		return false
	}

	bOrtho := Point{b0.PointCross(b1).Normalize()}
	planarAngle := aOrtho.Distance(bOrtho)
	if planarAngle <= tolerance {
		return true
	}
	if planarAngle >= s1.Angle(math.Pi/2) {
		return (b0.Distance(a0) < b0.Distance(a1)) == (b1.Distance(a0) < b1.Distance(a1))
	}

	furthest := Point{bOrtho.Cross(aOrtho.PointCross(bOrtho).Vector).Normalize()}
	furthestInv := Point{furthest.Mul(-1)}

	return !((RobustSign(bOrtho, b0, furthest) == CounterClockwise &&
		RobustSign(furthest, b1, bOrtho) == CounterClockwise) ||
		(RobustSign(bOrtho, b0, furthestInv) == CounterClockwise &&
			RobustSign(furthestInv, b1, bOrtho) == CounterClockwise))
}

type builderInputEdge struct {
	v0 int32
	v1 int32
}

// vertexIDEdgeVectorShape adapts Builder's input edges/vertices to Shape for
// ShapeIndex, CrossingEdgeQuery, and ClosestEdgeQuery.
type vertexIDEdgeVectorShape struct {
	edges    []builderInputEdge
	vertices []Point
}

func (s *vertexIDEdgeVectorShape) NumEdges() int { return len(s.edges) }
func (s *vertexIDEdgeVectorShape) Edge(e int) Edge {
	ed := s.edges[e]
	return Edge{V0: s.vertices[ed.v0], V1: s.vertices[ed.v1]}
}
func (s *vertexIDEdgeVectorShape) ReferencePoint() ReferencePoint {
	return OriginReferencePoint(false)
}
func (s *vertexIDEdgeVectorShape) NumChains() int { return len(s.edges) }
func (s *vertexIDEdgeVectorShape) Chain(i int) Chain {
	return Chain{Start: i, Length: 1}
}
func (s *vertexIDEdgeVectorShape) ChainEdge(i, j int) Edge { return s.Edge(i) }
func (s *vertexIDEdgeVectorShape) ChainPosition(e int) ChainPosition {
	return ChainPosition{ChainID: e, Offset: 0}
}
func (s *vertexIDEdgeVectorShape) Dimension() int    { return 1 }
func (s *vertexIDEdgeVectorShape) IsEmpty() bool     { return len(s.edges) == 0 }
func (s *vertexIDEdgeVectorShape) IsFull() bool      { return false }
func (s *vertexIDEdgeVectorShape) typeTag() typeTag  { return typeTagNone }
func (s *vertexIDEdgeVectorShape) privateInterface() {}

// Builder snaps and assembles collections of spherical edges into polygons,
// polylines, and other layer outputs with guaranteed accuracy, separation,
// idempotency, and topology preservation via snap rounding.
type Builder struct {
	opts BuilderOptions

	// Precomputed snapping radii and error bounds.
	siteSnapRadiusCA           s1.ChordAngle
	edgeSnapRadiusCA           s1.ChordAngle
	snappingRequested          bool
	maxEdgeDeviation           s1.Angle
	edgeSiteQueryRadiusCA      s1.ChordAngle
	minEdgeLengthToSplitCA     s1.ChordAngle
	checkAllSiteCrossings      bool
	minSiteSeparationCA        s1.ChordAngle
	minEdgeSiteSeparationCA    s1.ChordAngle
	minEdgeSiteSeparationLimit s1.ChordAngle
	maxAdjacentSiteSeparation  s1.ChordAngle
	edgeSnapRadiusSin2         float64

	// Input geometry and layer metadata.
	layers              []BuilderLayer
	layerOptions        []BuilderGraphOptions
	layerBegins         []int32
	layerIsFullPolygons []IsFullPolygonPredicate
	inputVertices       []Point
	inputEdges          []builderInputEdge
	labelSet            []int32
	labelSetID          int32
	labelSetModified    bool
	labelSetIDs         []int32
	labelSetLexicon     *idSetLexicon
	sites               []Point
	numForcedSites      int32
	edgeSites           [][]int32
	snappingNeeded      bool
	buildErr            error
}

// NewBuilder constructs a Builder with the given options (or defaults if nil).
func NewBuilder(opts *BuilderOptions) *Builder {
	if opts == nil {
		opts = NewBuilderOptions()
	}
	b := &Builder{
		labelSetLexicon: newIDSetLexicon(),
	}
	b.init(*opts)
	return b
}

func (b *Builder) init(opts BuilderOptions) {
	if opts.snapper == nil {
		opts.snapper = NewIdentitySnapper(0)
	}
	b.opts = opts

	snapRadius := opts.snapper.SnapRadius()
	b.siteSnapRadiusCA = s1.ChordAngleFromAngle(snapRadius)

	edgeSnapRadius := opts.EdgeSnapRadius()
	b.edgeSnapRadiusCA = roundUpChordAngle(edgeSnapRadius)
	b.snappingRequested = edgeSnapRadius > 0

	b.maxEdgeDeviation = opts.MaxEdgeDeviation()
	b.edgeSiteQueryRadiusCA = s1.ChordAngleFromAngle(b.maxEdgeDeviation + opts.snapper.MinEdgeVertexSeparation())

	if !b.snappingRequested {
		b.minEdgeLengthToSplitCA = s1.InfChordAngle()
	} else {
		ratio := math.Sin(edgeSnapRadius.Radians()) / math.Sin(b.maxEdgeDeviation.Radians())
		if ratio > 1 {
			ratio = 1
		}
		b.minEdgeLengthToSplitCA = s1.ChordAngleFromAngle(s1.Angle(2 * math.Acos(ratio)))
	}

	b.checkAllSiteCrossings = b.maxEdgeDeviation > edgeSnapRadius+opts.snapper.MinEdgeVertexSeparation()

	b.minSiteSeparationCA = s1.ChordAngleFromAngle(opts.snapper.MinVertexSeparation())
	b.minEdgeSiteSeparationCA = s1.ChordAngleFromAngle(opts.snapper.MinEdgeVertexSeparation())
	b.minEdgeSiteSeparationLimit = addPointToEdgeError(b.minEdgeSiteSeparationCA)
	b.maxAdjacentSiteSeparation = addPointToPointError(roundUpChordAngle(2 * edgeSnapRadius))

	d := math.Sin(edgeSnapRadius.Radians())
	b.edgeSnapRadiusSin2 = d*d + ((9.5*d+2.5+2*math.Sqrt(3))*d+9*machineEpsilon64)*machineEpsilon64

	b.labelSetID = emptySetID
	b.labelSetModified = false
	b.snappingNeeded = false
}

// StartLayer starts a new output layer. Subsequent Add* calls contribute edges
// to this layer until StartLayer is called again or Build is invoked.
func (b *Builder) StartLayer(layer BuilderLayer) {
	b.layerOptions = append(b.layerOptions, layer.GraphOptions())
	b.layerBegins = append(b.layerBegins, int32(len(b.inputEdges)))
	b.layerIsFullPolygons = append(b.layerIsFullPolygons, IsFullPolygon(false))
	b.layers = append(b.layers, layer)
}

// ClearLabels clears the current edge label stack.
func (b *Builder) ClearLabels() {
	b.labelSet = b.labelSet[:0]
	b.labelSetModified = true
}

// PushLabel pushes a non-negative label onto the current edge label stack.
func (b *Builder) PushLabel(label int32) {
	if label < 0 {
		panic("s2builder: labels must be non-negative")
	}
	b.labelSet = append(b.labelSet, label)
	b.labelSetModified = true
}

// PopLabel pops the most recently pushed label from the stack.
func (b *Builder) PopLabel() {
	if len(b.labelSet) > 0 {
		b.labelSet = b.labelSet[:len(b.labelSet)-1]
		b.labelSetModified = true
	}
}

// SetLabel replaces the current label stack with a single non-negative label.
func (b *Builder) SetLabel(label int32) {
	if label < 0 {
		panic("s2builder: labels must be non-negative")
	}
	b.labelSet = append(b.labelSet[:0], label)
	b.labelSetModified = true
}

func (b *Builder) addVertex(v Point) int32 {
	if len(b.inputVertices) == 0 || v != b.inputVertices[len(b.inputVertices)-1] {
		b.inputVertices = append(b.inputVertices, v)
	}
	return int32(len(b.inputVertices) - 1)
}

// AddPoint adds a degenerate edge (v, v) representing a point to the current layer.
func (b *Builder) AddPoint(v Point) {
	b.AddEdge(v, v)
}

// AddEdge adds the directed (or undirected, per the current layer's options)
// edge (v0, v1) to the current layer.
func (b *Builder) AddEdge(v0, v1 Point) {
	if len(b.layers) == 0 {
		panic("s2builder: StartLayer must be called before adding edges")
	}
	if v0 == v1 && b.layerOptions[len(b.layerOptions)-1].DegenerateEdges == DegenerateEdgesDiscard {
		return
	}
	j0 := b.addVertex(v0)
	j1 := b.addVertex(v1)
	b.inputEdges = append(b.inputEdges, builderInputEdge{v0: j0, v1: j1})

	if b.labelSetModified {
		if len(b.labelSetIDs) == 0 {
			for range len(b.inputEdges) - 1 {
				b.labelSetIDs = append(b.labelSetIDs, b.labelSetID)
			}
		}
		b.labelSetID = b.labelSetLexicon.add(b.labelSet...)
		b.labelSetIDs = append(b.labelSetIDs, b.labelSetID)
		b.labelSetModified = false
	} else if len(b.labelSetIDs) > 0 {
		b.labelSetIDs = append(b.labelSetIDs, b.labelSetID)
	}
}

// NumInputEdges returns the total number of input edges added to the builder
// so far across all layers.
func (b *Builder) NumInputEdges() int32 {
	return int32(len(b.inputEdges))
}

// InputEdge returns the input edge with the given ID (0 <= id < NumInputEdges()).
// Valid during layer Build calls before Builder.Build resets state.
func (b *Builder) InputEdge(id int32) Edge {
	e := b.inputEdges[id]
	return Edge{V0: b.inputVertices[e.v0], V1: b.inputVertices[e.v1]}
}

// MaxEdgeDeviation returns the maximum distance any snapped output edge can
// deviate from its input edge under the current BuilderOptions.
func (b *Builder) MaxEdgeDeviation() s1.Angle {
	return b.maxEdgeDeviation
}

// AddLoopVertices adds a closed loop specified by a slice of vertices.
// An empty slice adds nothing; a single vertex adds a degenerate edge (v, v);
// two or more vertices add the closed cycle of directed edges.
func (b *Builder) AddLoopVertices(loop []Point) {
	n := len(loop)
	if n == 0 {
		return
	}
	if n == 1 {
		b.AddPoint(loop[0])
		return
	}
	for i := range n {
		b.AddEdge(loop[i], loop[(i+1)%n])
	}
}

// AddPolyline adds all edges of polyline p to the current layer.
func (b *Builder) AddPolyline(p *Polyline) {
	pts := *p
	for i := 1; i < len(pts); i++ {
		b.AddEdge(pts[i-1], pts[i])
	}
}

// AddLoop adds all oriented boundary edges of loop l to the current layer.
func (b *Builder) AddLoop(l *Loop) {
	if l.IsEmpty() || l.IsFull() {
		return
	}
	n := l.NumVertices()
	for i := range n {
		b.AddEdge(l.OrientedVertex(i), l.OrientedVertex(i+1))
	}
}

// AddPolygon adds all loops of polygon p to the current layer.
func (b *Builder) AddPolygon(p *Polygon) {
	for i := range p.NumLoops() {
		b.AddLoop(p.Loop(i))
	}
}

// AddShape adds all edges of shape s to the current layer.
func (b *Builder) AddShape(s Shape) {
	for e := range s.NumEdges() {
		ed := s.Edge(e)
		b.AddEdge(ed.V0, ed.V1)
	}
}

// AddIsFullPolygonPredicate sets the predicate used by the current layer if
// its snapped graph contains no non-degenerate boundary edges.
func (b *Builder) AddIsFullPolygonPredicate(pred IsFullPolygonPredicate) {
	b.layerIsFullPolygons[len(b.layerIsFullPolygons)-1] = pred
}

// ForceVertex guarantees that vertex is included as a Voronoi site without
// snapping it, preserving its exact location in the output.
func (b *Builder) ForceVertex(vertex Point) {
	b.sites = append(b.sites, vertex)
}

// AddIntersection adds a known intersection point as an input vertex so that
// nearby edges snap to it. Requires IntersectionTolerance() > 0.
func (b *Builder) AddIntersection(vertex Point) {
	if b.opts.IntersectionTolerance() <= 0 {
		panic("s2builder: AddIntersection requires IntersectionTolerance > 0")
	}
	b.snappingNeeded = true
	b.addVertex(vertex)
}

// Build performs snap rounding across all layers, invokes each layer's Build
// method, resets the builder for reuse, and returns the first error if any.
func (b *Builder) Build() error {
	b.buildErr = nil
	b.layerBegins = append(b.layerBegins, int32(len(b.inputEdges)))

	if b.snappingRequested && !b.opts.idempotent {
		b.snappingNeeded = true
	}
	b.chooseSites()
	if b.buildErr == nil {
		b.buildLayers()
	}
	err := b.buildErr
	b.reset()
	return err
}

func (b *Builder) reset() {
	b.inputVertices = b.inputVertices[:0]
	b.inputEdges = b.inputEdges[:0]
	clear(b.layers)
	b.layers = b.layers[:0]
	b.layerOptions = b.layerOptions[:0]
	b.layerBegins = b.layerBegins[:0]
	clear(b.layerIsFullPolygons)
	b.layerIsFullPolygons = b.layerIsFullPolygons[:0]
	b.labelSetIDs = b.labelSetIDs[:0]
	b.labelSetLexicon.clear()
	b.labelSet = b.labelSet[:0]
	b.labelSetID = emptySetID
	b.labelSetModified = false
	b.sites = b.sites[:0]
	b.numForcedSites = 0
	b.edgeSites = nil
	b.snappingNeeded = false
	b.buildErr = nil
}

func (b *Builder) isForced(siteID int32) bool {
	return siteID < b.numForcedSites
}

func pointLess(a, b Point) bool {
	if a.X != b.X {
		return a.X < b.X
	}
	if a.Y != b.Y {
		return a.Y < b.Y
	}
	return a.Z < b.Z
}

func comparePoints(a, b Point) int {
	if a == b {
		return 0
	}
	if pointLess(a, b) {
		return -1
	}
	return 1
}

type inputVertexKey struct {
	cellID CellID
	id     int32
}

func (b *Builder) sortInputVertices() []inputVertexKey {
	keys := make([]inputVertexKey, len(b.inputVertices))
	for i, v := range b.inputVertices {
		keys[i] = inputVertexKey{cellID: cellIDFromPoint(v), id: int32(i)}
	}
	sort.Slice(keys, func(i, j int) bool {
		a, c := keys[i], keys[j]
		if a.cellID != c.cellID {
			return a.cellID < c.cellID
		}
		va, vc := b.inputVertices[a.id], b.inputVertices[c.id]
		if va != vc {
			return pointLess(va, vc)
		}
		return a.id < c.id
	})
	return keys
}

func (b *Builder) chooseSites() {
	if len(b.inputVertices) == 0 {
		return
	}

	inputEdgeIndex := NewShapeIndex()
	edgeShape := &vertexIDEdgeVectorShape{edges: b.inputEdges, vertices: b.inputVertices}
	inputEdgeIndex.Add(edgeShape)

	if b.opts.splitCrossingEdges {
		b.addEdgeCrossings(inputEdgeIndex, edgeShape)
	}

	if b.snappingRequested {
		siteIndex := NewPointIndex[int32]()
		b.addForcedSites(siteIndex)
		b.chooseInitialSites(siteIndex)
		if b.buildErr != nil {
			return
		}
		b.collectSiteEdges(siteIndex)
	}
	if b.snappingNeeded {
		b.addExtraSites(inputEdgeIndex)
	} else {
		b.chooseAllVerticesAsSites()
	}
}

func (b *Builder) addEdgeCrossings(index *ShapeIndex, edgeShape *vertexIDEdgeVectorShape) {
	if len(b.inputEdges) < 2 {
		return
	}
	index.Build()
	q := NewCrossingEdgeQuery(index)
	var newVertices []Point
	for e1 := range len(b.inputEdges) {
		ed1 := edgeShape.Edge(e1)
		crossings := q.Crossings(ed1.V0, ed1.V1, edgeShape, CrossingTypeInterior)
		for _, e2 := range crossings {
			if e2 <= e1 {
				continue
			}
			ed2 := edgeShape.Edge(e2)
			newVertices = append(newVertices, Intersection(ed1.V0, ed1.V1, ed2.V0, ed2.V1))
		}
	}
	if len(newVertices) == 0 {
		return
	}
	b.snappingNeeded = true
	b.inputVertices = append(b.inputVertices, newVertices...)
	// Keep edgeShape's slice header synchronized with inputVertices.
	edgeShape.vertices = b.inputVertices
}

func (b *Builder) chooseAllVerticesAsSites() {
	b.sites = b.sites[:0]
	sorted := b.sortInputVertices()
	vmap := make([]int32, len(b.inputVertices))
	for i := 0; i < len(sorted); {
		site := b.inputVertices[sorted[i].id]
		siteID := int32(len(b.sites))
		vmap[sorted[i].id] = siteID
		for i++; i < len(sorted) && b.inputVertices[sorted[i].id] == site; i++ {
			vmap[sorted[i].id] = siteID
		}
		b.sites = append(b.sites, site)
	}
	b.inputVertices = append(b.inputVertices[:0], b.sites...)
	for i := range b.inputEdges {
		b.inputEdges[i].v0 = vmap[b.inputEdges[i].v0]
		b.inputEdges[i].v1 = vmap[b.inputEdges[i].v1]
	}
}

func (b *Builder) addForcedSites(siteIndex *PointIndex[int32]) {
	sort.Slice(b.sites, func(i, j int) bool {
		return pointLess(b.sites[i], b.sites[j])
	})
	b.sites = slices.Compact(b.sites)
	for id, pt := range b.sites {
		siteIndex.Add(pt, int32(id))
	}
	b.numForcedSites = int32(len(b.sites))
}

func (b *Builder) snapSite(pt Point) Point {
	if !b.snappingRequested {
		return pt
	}
	site := b.opts.snapper.SnapPoint(pt)
	distMoved := ChordAngleBetweenPoints(site, pt)
	if distMoved > b.siteSnapRadiusCA {
		b.buildErr = fmt.Errorf("%w: moved (%g, %g, %g) by %g > %g",
			ErrBuilderSnapRadiusTooSmall, pt.X, pt.Y, pt.Z,
			distMoved.Angle().Radians(), b.siteSnapRadiusCA.Angle().Radians())
	}
	return site
}

func (b *Builder) chooseInitialSites(siteIndex *PointIndex[int32]) {
	opts := NewClosestPointQueryOptions().ConservativeMaxDistance(b.minSiteSeparationCA)
	siteQuery := NewClosestPointQuery(siteIndex, opts)

	sortedKeys := b.sortInputVertices()
	for _, key := range sortedKeys {
		vertex := b.inputVertices[key.id]
		site := b.snapSite(vertex)
		if b.buildErr != nil {
			return
		}
		if site != vertex {
			b.snappingNeeded = true
		}

		addSite := true
		if b.siteSnapRadiusCA == 0 {
			// Check both the sorted forced-site prefix and the last added site
			// (input vertices are already sorted by (CellID, Point)).
			if _, found := slices.BinarySearchFunc(b.sites[:b.numForcedSites], site, comparePoints); found {
				addSite = false
			} else if len(b.sites) > int(b.numForcedSites) && site == b.sites[len(b.sites)-1] {
				addSite = false
			}
		} else {
			results := siteQuery.FindClosestPoints(NewMinDistanceToPointTarget(site))
			for _, res := range results {
				if CompareDistance(site, res.Point(), b.minSiteSeparationCA) <= 0 {
					addSite = false
					if site != res.Point() {
						b.snappingNeeded = true
					}
				}
			}
		}
		if addSite {
			siteID := int32(len(b.sites))
			siteIndex.Add(site, siteID)
			b.sites = append(b.sites, site)
			siteQuery.ReInit()
		}
	}
}

func (b *Builder) collectSiteEdges(siteIndex *PointIndex[int32]) {
	opts := NewClosestPointQueryOptions().ConservativeMaxDistance(b.edgeSiteQueryRadiusCA)
	siteQuery := NewClosestPointQuery(siteIndex, opts)

	b.edgeSites = make([][]int32, len(b.inputEdges))
	for e, edge := range b.inputEdges {
		v0 := b.inputVertices[edge.v0]
		v1 := b.inputVertices[edge.v1]
		results := siteQuery.FindClosestPoints(NewMinDistanceToEdgeTarget(Edge{V0: v0, V1: v1}))
		sites := make([]int32, 0, len(results))
		for _, res := range results {
			sites = append(sites, res.Data())
			if !b.snappingNeeded &&
				res.Distance() < b.minEdgeSiteSeparationLimit &&
				res.Point() != v0 && res.Point() != v1 &&
				CompareEdgeDistance(res.Point(), v0, v1, b.minEdgeSiteSeparationCA) < 0 {
				b.snappingNeeded = true
			}
		}
		b.sortSitesByDistance(v0, sites)
		b.edgeSites[e] = sites
	}
}

func (b *Builder) sortSitesByDistance(x Point, sites []int32) {
	sort.Slice(sites, func(i, j int) bool {
		si, sj := sites[i], sites[j]
		if si == sj {
			return false
		}
		diff := CompareDistances(x, b.sites[si], b.sites[sj])
		if diff != 0 {
			return diff < 0
		}
		return si < sj
	})
}

func (b *Builder) insertSiteByDistance(newSiteID int32, x Point, sites *[]int32) {
	s := *sites
	pos := sort.Search(len(s), func(i int) bool {
		return CompareDistances(x, b.sites[s[i]], b.sites[newSiteID]) >= 0
	})
	*sites = slices.Insert(s, pos, newSiteID)
}

func (b *Builder) addExtraSites(inputEdgeIndex *ShapeIndex) {
	edgesToResnap := make(map[int32]struct{})
	var chain []int32

	checkEdge := func(e int32) bool {
		if b.buildErr != nil {
			return false
		}
		b.snapEdge(e, &chain)
		delete(edgesToResnap, e)
		b.maybeAddExtraSites(e, chain, inputEdgeIndex, edgesToResnap)
		return b.buildErr == nil
	}

	for e := int32(0); e < int32(len(b.inputEdges)); e++ {
		if !checkEdge(e) {
			return
		}
	}

	for len(edgesToResnap) > 0 {
		// Process in deterministic edge ID order.
		batch := make([]int32, 0, len(edgesToResnap))
		for e := range edgesToResnap {
			batch = append(batch, e)
		}
		slices.Sort(batch)
		clear(edgesToResnap)
		for _, e := range batch {
			if !checkEdge(e) {
				return
			}
		}
	}
}

func (b *Builder) maybeAddExtraSites(edgeID int32, chain []int32, inputEdgeIndex *ShapeIndex, edgesToResnap map[int32]struct{}) {
	if len(chain) == 0 {
		return
	}
	edge := b.inputEdges[edgeID]
	a0 := b.inputVertices[edge.v0]
	a1 := b.inputVertices[edge.v1]

	i := 0
	for j := 0; j < len(b.edgeSites[edgeID]); j++ {
		id := b.edgeSites[edgeID][j]
		if id == chain[i] {
			i++
			if i == len(chain) {
				break
			}
			v0 := b.sites[chain[i-1]]
			v1 := b.sites[chain[i]]
			if ChordAngleBetweenPoints(v0, v1) < b.minEdgeLengthToSplitCA {
				continue
			}
			if !isEdgeBNearEdgeA(a0, a1, v0, v1, b.maxEdgeDeviation) {
				mid := Point{Project(v0, a0, a1).Add(Project(v1, a0, a1).Vector).Normalize()}
				newSite := b.getSeparationSite(mid, v0, v1, edgeID)
				if b.buildErr != nil {
					return
				}
				b.addExtraSite(newSite, inputEdgeIndex, edgesToResnap)
				return
			}
		} else {
			if i == 0 {
				continue
			}
			siteToAvoid := b.sites[id]
			v0 := b.sites[chain[i-1]]
			v1 := b.sites[chain[i]]
			addSep := false
			if !b.isForced(id) &&
				b.minEdgeSiteSeparationCA > 0 &&
				CompareEdgeDistance(siteToAvoid, v0, v1, b.minEdgeSiteSeparationCA) < 0 {
				addSep = true
			}
			if !addSep &&
				(b.isForced(id) || b.checkAllSiteCrossings) &&
				(RobustSign(a0, a1, siteToAvoid) != RobustSign(v0, v1, siteToAvoid)) &&
				CompareEdgeDirections(a0, a1, a0, siteToAvoid) > 0 &&
				CompareEdgeDirections(a0, a1, siteToAvoid, a1) > 0 &&
				CompareEdgeDirections(a0, a1, v0, siteToAvoid) > 0 &&
				CompareEdgeDirections(a0, a1, siteToAvoid, v1) > 0 {
				addSep = true
			}
			if addSep {
				newSite := b.getSeparationSite(siteToAvoid, v0, v1, edgeID)
				if b.buildErr != nil {
					return
				}
				b.addExtraSite(newSite, inputEdgeIndex, edgesToResnap)
				// Skip remaining sites near this chain edge; note that addExtraSite
				// may have inserted into b.edgeSites[edgeID].
				for j+1 < len(b.edgeSites[edgeID]) && b.edgeSites[edgeID][j+1] != chain[i] {
					j++
				}
			}
		}
	}
}

func (b *Builder) addExtraSite(newSite Point, inputEdgeIndex *ShapeIndex, edgesToResnap map[int32]struct{}) {
	newSiteID := int32(len(b.sites))
	b.sites = append(b.sites, newSite)

	opts := NewClosestEdgeQueryOptions().
		DistanceLimit(b.edgeSiteQueryRadiusCA.Expanded(minUpdateDistanceMaxError(b.edgeSiteQueryRadiusCA)).Successor()).
		IncludeInteriors(false)
	if !inputEdgeIndex.IsFresh() {
		inputEdgeIndex.Build()
	}
	query := NewClosestEdgeQuery(inputEdgeIndex, opts)
	results := query.FindEdges(NewMinDistanceToPointTarget(newSite))
	for _, res := range results {
		e := res.EdgeID()
		v0 := b.inputVertices[b.inputEdges[e].v0]
		b.insertSiteByDistance(newSiteID, v0, &b.edgeSites[e])
		edgesToResnap[e] = struct{}{}
	}
}

func (b *Builder) getSeparationSite(siteToAvoid, v0, v1 Point, inputEdgeID int32) Point {
	edge := b.inputEdges[inputEdgeID]
	x := b.inputVertices[edge.v0]
	y := b.inputVertices[edge.v1]
	xyDir := y.Sub(x.Vector)
	n := x.PointCross(y)
	newSite := Project(siteToAvoid, x, y)
	gapMin := b.getCoverageEndpoint(v0, n)
	gapMax := b.getCoverageEndpoint(v1, Point{n.Mul(-1)})
	if newSite.Sub(gapMin.Vector).Dot(xyDir) < 0 {
		newSite = gapMin
	} else if gapMax.Sub(newSite.Vector).Dot(xyDir) < 0 {
		newSite = gapMax
	}
	return b.snapSite(newSite)
}

func (b *Builder) getCoverageEndpoint(p, n Point) Point {
	n2 := n.Norm2()
	nDp := n.Dot(p.Vector)
	nXp := n.Cross(p.Vector)
	nXpXn := p.Mul(n2).Sub(n.Mul(nDp))
	om := nXpXn.Mul(math.Sqrt(max(0.0, 1.0-b.edgeSnapRadiusSin2)))
	mr2 := b.edgeSnapRadiusSin2*n2 - nDp*nDp
	mr := nXp.Mul(math.Sqrt(max(0.0, mr2)))
	return Point{om.Add(mr).Normalize()}
}

func (b *Builder) snapEdge(e int32, chain *[]int32) {
	c := (*chain)[:0]
	edge := b.inputEdges[e]
	if !b.snappingNeeded {
		*chain = append(c, edge.v0, edge.v1)
		return
	}

	x := b.inputVertices[edge.v0]
	y := b.inputVertices[edge.v1]
	candidates := b.edgeSites[e]

	for _, siteID := range candidates {
		ptC := b.sites[siteID]
		if CompareEdgeDistance(ptC, x, y, b.edgeSnapRadiusCA) > 0 {
			continue
		}
		addSiteC := true
		for len(c) > 0 {
			ptB := b.sites[c[len(c)-1]]
			if ChordAngleBetweenPoints(ptB, ptC) >= b.maxAdjacentSiteSeparation {
				break
			}
			excl := VoronoiSiteExclusion(ptB, ptC, x, y, b.edgeSnapRadiusCA)
			if excl == ExcludedFirst {
				c = c[:len(c)-1]
				continue
			}
			if excl == ExcludedSecond {
				addSiteC = false
				break
			}
			if len(c) < 2 {
				break
			}
			ptA := b.sites[c[len(c)-2]]
			if ChordAngleBetweenPoints(ptA, ptC) >= b.maxAdjacentSiteSeparation {
				break
			}
			xyb := int(RobustSign(x, y, ptB))
			if int(RobustSign(ptA, ptB, ptC)) == xyb {
				break
			}
			if EdgeCircumcenterSign(x, y, ptA, ptB, ptC) != xyb {
				break
			}
			c = c[:len(c)-1]
		}
		if addSiteC {
			c = append(c, siteID)
		}
	}
	*chain = c
}

func (b *Builder) buildLayers() {
	numLayers := len(b.layers)
	layerEdges := make([][]BuilderGraphEdge, numLayers)
	layerInputEdgeIDs := make([][]int32, numLayers)
	inputEdgeIDSetLexicon := newIDSetLexicon()

	for i := range numLayers {
		b.addSnappedEdges(b.layerBegins[i], b.layerBegins[i+1], b.layerOptions[i],
			&layerEdges[i], &layerInputEdgeIDs[i], inputEdgeIDSetLexicon)
	}

	b.edgeSites = nil
	for i := range numLayers {
		if err := processBuilderGraphEdges(&b.layerOptions[i], &layerEdges[i], &layerInputEdgeIDs[i], inputEdgeIDSetLexicon); err != nil && b.buildErr == nil {
			b.buildErr = err
		}
	}

	const minLayersForVertexFiltering = 10
	var layerVertices [][]Point
	if numLayers >= minLayersForVertexFiltering {
		allowFiltering := true
		for _, opt := range b.layerOptions {
			if !opt.AllowVertexFiltering {
				allowFiltering = false
				break
			}
		}
		if allowFiltering {
			layerVertices = make([][]Point, numLayers)
			for i := range numLayers {
				layerVertices[i] = FilterBuilderVertices(b.sites, layerEdges[i])
			}
		}
	}

	for i := range numLayers {
		verts := b.sites
		if layerVertices != nil {
			verts = layerVertices[i]
		}
		g := newBuilderGraph(
			b.layerOptions[i],
			verts,
			layerEdges[i],
			layerInputEdgeIDs[i],
			inputEdgeIDSetLexicon,
			b.labelSetIDs,
			b.labelSetLexicon,
			b.layerIsFullPolygons[i],
		)
		if err := b.layers[i].Build(g); err != nil && b.buildErr == nil {
			b.buildErr = err
		}
	}
}

func (b *Builder) addSnappedEdges(
	begin, end int32,
	opts BuilderGraphOptions,
	edges *[]BuilderGraphEdge,
	inputEdgeIDs *[]int32,
	lex *idSetLexicon,
) {
	discardDegenerates := opts.DegenerateEdges == DegenerateEdgesDiscard
	var chain []int32
	for e := begin; e < end; e++ {
		id := lex.add(e)
		b.snapEdge(e, &chain)
		if len(chain) == 0 {
			continue
		}
		if len(chain) == 1 {
			if discardDegenerates {
				continue
			}
			b.appendSnappedEdge(chain[0], chain[0], id, opts.EdgeType, edges, inputEdgeIDs)
		} else {
			for i := 1; i < len(chain); i++ {
				b.appendSnappedEdge(chain[i-1], chain[i], id, opts.EdgeType, edges, inputEdgeIDs)
			}
		}
	}
}

func (b *Builder) appendSnappedEdge(
	src, dst, id int32,
	edgeType BuilderEdgeType,
	edges *[]BuilderGraphEdge,
	inputEdgeIDs *[]int32,
) {
	*edges = append(*edges, BuilderGraphEdge{Src: src, Dst: dst})
	*inputEdgeIDs = append(*inputEdgeIDs, id)
	if edgeType == BuilderEdgeTypeUndirected {
		*edges = append(*edges, BuilderGraphEdge{Src: dst, Dst: src})
		*inputEdgeIDs = append(*inputEdgeIDs, emptySetID)
	}
}
