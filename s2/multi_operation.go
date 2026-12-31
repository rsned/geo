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
	"slices"
)

// MultiOpType specifies the boolean operation performed by MultiOperation.
type MultiOpType uint8

const (
	// MultiOpUnion computes the union of all added shapes. Regions covered by at
	// least one shape are kept.
	MultiOpUnion MultiOpType = iota

	// MultiOpIntersection computes the intersection of all added shapes. Regions
	// covered by all shapes are kept.
	MultiOpIntersection

	// MultiOpSymmetricDifference computes the symmetric difference (XOR) of all
	// added shapes. Regions covered by an odd number of input shapes are kept.
	MultiOpSymmetricDifference
)

var (
	// ErrMultiOpNon2DShape is returned when a non-2D shape (point or polyline)
	// is added to a MultiOperation via AddIndex or AddIndexComplement.
	ErrMultiOpNon2DShape = errors.New("s2: MultiOperation only supports 2D shapes (polygons)")

	// ErrMultiOpNotInitialized is returned when Add* or Build is called on a
	// MultiOperation without an initialized result layer (or after Build has
	// already been called without a subsequent Init/InitLayer).
	ErrMultiOpNotInitialized = errors.New("s2: MultiOperation has not been initialized with a result layer")

	// ErrMultiOpInvalidType is returned when Build is called with an unknown
	// MultiOpType value.
	ErrMultiOpInvalidType = errors.New("s2: invalid MultiOpType")
)

// DefaultMultiOperationOptions returns the default WindingOperationOptions for
// MultiOperation, configured with IdentitySnapper(intersectionMergeRadius) to
// match legacy S2Polygon boolean operations.
func DefaultMultiOperationOptions() *WindingOperationOptions {
	return NewWindingOperationOptionsWithSnapper(NewIdentitySnapper(intersectionMergeRadius))
}

// MultiOperation computes boolean operations (union, intersection, symmetric
// difference, difference) on large numbers of 2D shapes (polygons) efficiently
// using WindingOperation.
//
// Performing boolean operations on N polygons using cascading pairwise
// operations has quadratic complexity because each step builds and snap-rounds
// a full intermediate polygon. MultiOperation defers geometric construction by
// extracting boundary loops across all shapes into a single WindingOperation
// sweep and evaluating relative spherical winding numbers around OriginPoint()
// according to the boolean rule.
//
// Only 2D shapes (polygons) are supported. Adding 0D (point) or 1D (polyline)
// shapes via AddIndex or AddIndexComplement records ErrMultiOpNon2DShape,
// which is returned by Build.
type MultiOperation struct {
	opType             MultiOpType
	opts               WindingOperationOptions
	resultLayer        BuilderLayer
	windingOp          WindingOperation
	windingInitialized bool
	refWinding         int
	num2DShapes        int
	err                error
}

// NewMultiOperation constructs and initializes a MultiOperation sending output
// to layer with the given options (or DefaultMultiOperationOptions if opts is nil).
func NewMultiOperation(opType MultiOpType, layer BuilderLayer, opts *WindingOperationOptions) *MultiOperation {
	op := &MultiOperation{}
	op.Init(opType, layer, opts)
	return op
}

// Init initializes or re-initializes the operation for a new boolean operation,
// sending the resulting boundary edges to layer. If opts is nil,
// DefaultMultiOperationOptions() is used.
func (op *MultiOperation) Init(opType MultiOpType, layer BuilderLayer, opts *WindingOperationOptions) {
	op.opType = opType
	if opts == nil {
		op.opts = *DefaultMultiOperationOptions()
	} else {
		op.opts = *opts
		if op.opts.snapper == nil {
			op.opts.snapper = NewIdentitySnapper(0)
		}
	}
	op.resultLayer = layer
	op.windingInitialized = false
	op.refWinding = 0
	op.num2DShapes = 0
	op.err = nil
}

// InitLayer clears the accumulated shape counts, reference winding, and error
// state, and re-initializes the operation with a new target layer while keeping
// the current operation type and options. If called on a zero-value
// MultiOperation whose options have not yet been initialized, options default
// to DefaultMultiOperationOptions().
func (op *MultiOperation) InitLayer(layer BuilderLayer) {
	if op.opts.snapper == nil {
		op.opts = *DefaultMultiOperationOptions()
	}
	op.resultLayer = layer
	op.windingInitialized = false
	op.refWinding = 0
	op.num2DShapes = 0
	op.err = nil
}

// OpType returns the configured boolean operation type.
func (op *MultiOperation) OpType() MultiOpType { return op.opType }

// Options returns a copy of the configured WindingOperationOptions.
func (op *MultiOperation) Options() WindingOperationOptions { return op.opts }

// SetOptions updates the WindingOperationOptions before any shapes are added
// or Build is called. If opts is nil, DefaultMultiOperationOptions() is used.
// Panics if called after shapes have been added or after Build has been called.
func (op *MultiOperation) SetOptions(opts *WindingOperationOptions) {
	if op.num2DShapes != 0 {
		panic("s2: MultiOperation options cannot be changed after shapes are added")
	}
	if op.resultLayer == nil {
		panic("s2: MultiOperation options cannot be changed after the operation has been initialized or built")
	}
	if opts == nil {
		op.opts = *DefaultMultiOperationOptions()
	} else {
		op.opts = *opts
		if op.opts.snapper == nil {
			op.opts.snapper = NewIdentitySnapper(0)
		}
	}
}

func (op *MultiOperation) ensureWindingOpInitialized() {
	if op.resultLayer != nil {
		op.windingOp.Init(op.resultLayer, &op.opts)
		op.resultLayer = nil
		op.windingInitialized = true
	}
}

// AddPolygon adds a polygon to the operation. A nil polygon is treated as an
// empty polygon.
func (op *MultiOperation) AddPolygon(p *Polygon) {
	op.addPolygonInternal(p, false)
}

// AddPolygonComplement adds the spatial complement of a polygon to the
// operation. A nil polygon is treated as an empty polygon (whose complement is
// the full sphere).
func (op *MultiOperation) AddPolygonComplement(p *Polygon) {
	op.addPolygonInternal(p, true)
}

// AddIndex adds all 2D shapes in the given ShapeIndex to the operation.
// If any shape in index has Dimension() != 2, ErrMultiOpNon2DShape is recorded
// and returned by Build.
func (op *MultiOperation) AddIndex(index *ShapeIndex) {
	op.addIndexInternal(index, false)
}

// AddIndexComplement adds the spatial complement of all 2D shapes in the given
// ShapeIndex to the operation. If any shape in index has Dimension() != 2,
// ErrMultiOpNon2DShape is recorded and returned by Build.
func (op *MultiOperation) AddIndexComplement(index *ShapeIndex) {
	op.addIndexInternal(index, true)
}

func (op *MultiOperation) addPolygonInternal(p *Polygon, complement bool) {
	if op.err != nil {
		return
	}
	op.ensureWindingOpInitialized()
	if !op.windingInitialized {
		op.err = ErrMultiOpNotInitialized
		return
	}
	op.num2DShapes++
	polygonContainsOrigin := false
	if p != nil {
		var rev []Point
		for _, loop := range p.loops {
			polygonContainsOrigin = polygonContainsOrigin != loop.ContainsOrigin()
			if loop.isEmptyOrFull() {
				continue
			}
			// Polygon stores both outer shells and holes with Vertices() in CCW
			// order (marking holes at odd nesting depth with loop.IsHole()),
			// whereas WindingOperation requires polygon interior on the left
			// (CW for holes). Thus Vertices() can be passed directly unless
			// loop.IsHole() != complement.
			if loop.IsHole() == complement {
				op.windingOp.AddLoop(loop.Vertices())
			} else {
				verts := loop.Vertices()
				rev = rev[:0]
				for i := len(verts) - 1; i >= 0; i-- {
					rev = append(rev, verts[i])
				}
				op.windingOp.AddLoop(rev)
			}
		}
	}
	if complement != polygonContainsOrigin {
		op.refWinding++
	}
}

func (op *MultiOperation) addIndexInternal(index *ShapeIndex, complement bool) {
	if op.err != nil {
		return
	}
	op.ensureWindingOpInitialized()
	if !op.windingInitialized {
		op.err = ErrMultiOpNotInitialized
		return
	}
	if index == nil {
		return
	}
	// Validate that all present shapes are 2D before mutating state.
	for id := int32(0); id < index.nextID; id++ {
		shape := index.Shape(id)
		if shape == nil {
			continue
		}
		if shape.Dimension() != 2 {
			op.err = ErrMultiOpNon2DShape
			return
		}
	}

	// When index is already built (IsFresh), query OriginPoint() containment via
	// the spatial index in O(log V). When unbuilt, use containsBruteForce to
	// avoid forcing quadtree construction solely for OriginPoint().
	var query *ContainsPointQuery
	originLocated := false
	if index.IsFresh() {
		query = NewContainsPointQuery(index, VertexModelSemiOpen)
		originLocated = query.iter.LocatePoint(OriginPoint())
	}

	var vertices []Point
	for id := int32(0); id < index.nextID; id++ {
		shape := index.Shape(id)
		if shape == nil {
			continue
		}
		op.num2DShapes++

		var shapeContainsOrigin bool
		if query != nil {
			if originLocated {
				if clipped := query.iter.IndexCell().findByShapeID(id); clipped != nil {
					shapeContainsOrigin = query.shapeContains(clipped, query.iter.Center(), OriginPoint())
				}
			}
		} else {
			shapeContainsOrigin = containsBruteForce(shape, OriginPoint())
		}
		if complement != shapeContainsOrigin {
			op.refWinding++
		}

		numChains := shape.NumChains()
		for c := range numChains {
			chainLen := shape.Chain(c).Length
			if chainLen == 0 {
				continue
			}
			vertices = vertices[:0]
			for off := range chainLen {
				vertices = append(vertices, shape.ChainEdge(c, off).V0)
			}
			if complement {
				slices.Reverse(vertices)
			}
			op.windingOp.AddLoop(vertices)
		}
	}
}

// Build executes the multi-way boolean operation and builds the output geometry
// into the configured layer. Subsequent Add* or Build calls return
// ErrMultiOpNotInitialized until Init or InitLayer is called.
func (op *MultiOperation) Build() error {
	if op.err != nil {
		return op.err
	}
	op.ensureWindingOpInitialized()
	if !op.windingInitialized {
		return ErrMultiOpNotInitialized
	}
	op.windingInitialized = false

	rule := WindingRulePositive
	refWinding := op.refWinding
	switch op.opType {
	case MultiOpUnion:
		rule = WindingRulePositive
	case MultiOpIntersection:
		refWinding = op.refWinding - op.num2DShapes + 1
		rule = WindingRulePositive
	case MultiOpSymmetricDifference:
		rule = WindingRuleOdd
	default:
		return fmt.Errorf("%w: %d", ErrMultiOpInvalidType, op.opType)
	}

	return op.windingOp.Build(OriginPoint(), refWinding, rule)
}

func clonePolygon(p *Polygon) *Polygon {
	if p == nil || p.IsEmpty() {
		return PolygonFromLoops(nil)
	}
	if p.IsFull() {
		return FullPolygon()
	}
	loops := make([]*Loop, p.NumLoops())
	for i, l := range p.Loops() {
		cloned := &Loop{
			vertices:       append([]Point(nil), l.vertices...),
			originInside:   l.originInside,
			depth:          l.depth,
			bound:          l.bound,
			subregionBound: l.subregionBound,
			index:          NewShapeIndex(),
		}
		cloned.index.Add(cloned)
		loops[i] = cloned
	}
	out := &Polygon{
		loops:          loops,
		hasHoles:       p.hasHoles,
		numVertices:    p.numVertices,
		bound:          p.bound,
		subregionBound: p.subregionBound,
	}
	out.initEdgesAndIndex()
	return out
}

// MultiUnion computes the union of the given polygons. Returns an empty polygon
// for 0 inputs, or a deep copy of the single input polygon directly (without
// running Builder snapping) for 1 input. Uses DefaultMultiOperationOptions if
// opts is nil.
func MultiUnion(polygons []*Polygon, opts *WindingOperationOptions) (*Polygon, error) {
	if len(polygons) == 0 {
		return PolygonFromLoops(nil), nil
	}
	if len(polygons) == 1 {
		return clonePolygon(polygons[0]), nil
	}
	layer := NewPolygonLayer(nil)
	op := NewMultiOperation(MultiOpUnion, layer, opts)
	for _, p := range polygons {
		op.AddPolygon(p)
	}
	if err := op.Build(); err != nil {
		return nil, err
	}
	return layer.Polygon(), nil
}

// MultiIntersection computes the intersection of the given polygons. Returns a
// full polygon for 0 inputs, or a deep copy of the single input polygon
// directly (without running Builder snapping) for 1 input. Uses
// DefaultMultiOperationOptions if opts is nil.
func MultiIntersection(polygons []*Polygon, opts *WindingOperationOptions) (*Polygon, error) {
	if len(polygons) == 0 {
		return FullPolygon(), nil
	}
	if len(polygons) == 1 {
		return clonePolygon(polygons[0]), nil
	}
	layer := NewPolygonLayer(nil)
	op := NewMultiOperation(MultiOpIntersection, layer, opts)
	for _, p := range polygons {
		op.AddPolygon(p)
	}
	if err := op.Build(); err != nil {
		return nil, err
	}
	return layer.Polygon(), nil
}

// MultiSymmetricDifference computes the symmetric difference (XOR) of the given
// polygons. Returns an empty polygon for 0 inputs, or a deep copy of the single
// input polygon directly (without running Builder snapping) for 1 input. Uses
// DefaultMultiOperationOptions if opts is nil.
func MultiSymmetricDifference(polygons []*Polygon, opts *WindingOperationOptions) (*Polygon, error) {
	if len(polygons) == 0 {
		return PolygonFromLoops(nil), nil
	}
	if len(polygons) == 1 {
		return clonePolygon(polygons[0]), nil
	}
	layer := NewPolygonLayer(nil)
	op := NewMultiOperation(MultiOpSymmetricDifference, layer, opts)
	for _, p := range polygons {
		op.AddPolygon(p)
	}
	if err := op.Build(); err != nil {
		return nil, err
	}
	return layer.Polygon(), nil
}

// MultiDifference computes the set difference: regions covered by minuend but
// not by any of the subtrahends (minuend \ (subtrahend0 U subtrahend1 U ...)).
// Returns a deep copy of minuend directly (without running Builder snapping) if
// minuend is nil/empty or subtrahends is empty. Uses
// DefaultMultiOperationOptions if opts is nil.
func MultiDifference(minuend *Polygon, subtrahends []*Polygon, opts *WindingOperationOptions) (*Polygon, error) {
	if minuend == nil || minuend.IsEmpty() || len(subtrahends) == 0 {
		return clonePolygon(minuend), nil
	}
	layer := NewPolygonLayer(nil)
	op := NewMultiOperation(MultiOpIntersection, layer, opts)
	op.AddPolygon(minuend)
	for _, s := range subtrahends {
		op.AddPolygonComplement(s)
	}
	if err := op.Build(); err != nil {
		return nil, err
	}
	return layer.Polygon(), nil
}
