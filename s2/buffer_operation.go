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

	"github.com/golang/geo/s1"
)

// BufferEndCapStyle controls polyline end cap shapes during BufferOperation.
type BufferEndCapStyle uint8

const (
	// BufferEndCapRound adds semicircular (or quarter-circle for one-sided) caps.
	BufferEndCapRound BufferEndCapStyle = iota
	// BufferEndCapFlat terminates buffered polylines flush with their endpoints.
	BufferEndCapFlat
)

// BufferPolylineSide selects which side(s) of a polyline are buffered.
type BufferPolylineSide uint8

const (
	// BufferPolylineSideLeft buffers only the left side of polylines.
	BufferPolylineSideLeft BufferPolylineSide = iota
	// BufferPolylineSideRight buffers only the right side of polylines.
	BufferPolylineSideRight
	// BufferPolylineSideBoth buffers both sides of polylines.
	BufferPolylineSideBoth
)

const (
	// BufferMinErrorFraction is the minimum allowed ErrorFraction for BufferOperation.
	BufferMinErrorFraction = 1e-6

	// BufferMaxCircleSegments corresponds to BufferMinErrorFraction.
	BufferMaxCircleSegments = 1570.7968503979573

	bufferMinRequestedError = s1.Angle(2 * unitRoundoff64)
	// Conservative upper bound on absolute interpolation error from PointCross + PointOnRay
	// (~10 nm on Earth's surface).
	bufferMaxAbsInterpolationError = s1.Angle(1.5e-15)
)

// ErrBufferNegativeMultipleLayers is returned when BufferOperation has a
// negative buffer radius and more than one polygon layer was added.
var ErrBufferNegativeMultipleLayers = errors.New("s2: negative buffer radius requires at most one polygon layer")

// BufferOperationOptions configures a BufferOperation.
type BufferOperationOptions struct {
	bufferRadius  s1.Angle
	errorFraction float64
	endCapStyle   BufferEndCapStyle
	polylineSide  BufferPolylineSide
	snapper       Snapper
}

// NewBufferOperationOptions returns default BufferOperationOptions (radius 0,
// errorFraction 0.02, round caps, both sides, IdentitySnapper(0)).
func NewBufferOperationOptions() *BufferOperationOptions {
	return &BufferOperationOptions{
		errorFraction: 0.02,
		endCapStyle:   BufferEndCapRound,
		polylineSide:  BufferPolylineSideBoth,
		snapper:       NewIdentitySnapper(0),
	}
}

// NewBufferOperationOptionsWithRadius returns BufferOperationOptions with the
// given buffer radius.
func NewBufferOperationOptionsWithRadius(radius s1.Angle) *BufferOperationOptions {
	return NewBufferOperationOptions().SetBufferRadius(radius)
}

// BufferRadius returns the configured buffer radius (negative shrinks polygons).
func (o *BufferOperationOptions) BufferRadius() s1.Angle { return o.bufferRadius }

// SetBufferRadius sets the buffer radius.
func (o *BufferOperationOptions) SetBufferRadius(r s1.Angle) *BufferOperationOptions {
	o.bufferRadius = r
	return o
}

// ErrorFraction returns the maximum allowable relative buffering error.
func (o *BufferOperationOptions) ErrorFraction() float64 { return o.errorFraction }

// SetErrorFraction sets the allowable relative buffering error, clamped to
// [BufferMinErrorFraction, 1.0].
func (o *BufferOperationOptions) SetErrorFraction(f float64) *BufferOperationOptions {
	o.errorFraction = max(BufferMinErrorFraction, min(1.0, f))
	return o
}

// CircleSegments returns the approximate number of segments per planar circle
// corresponding to ErrorFraction().
func (o *BufferOperationOptions) CircleSegments() float64 {
	return math.Pi / math.Acos(1-o.errorFraction)
}

// SetCircleSegments configures ErrorFraction from the desired number of segments
// per circle, clamped to [2.0, BufferMaxCircleSegments].
func (o *BufferOperationOptions) SetCircleSegments(n float64) *BufferOperationOptions {
	n = max(2.0, min(BufferMaxCircleSegments, n))
	return o.SetErrorFraction(1 - math.Cos(math.Pi/n) + 1e-15)
}

// EndCapStyle returns the polyline end cap style.
func (o *BufferOperationOptions) EndCapStyle() BufferEndCapStyle { return o.endCapStyle }

// SetEndCapStyle sets the polyline end cap style.
func (o *BufferOperationOptions) SetEndCapStyle(s BufferEndCapStyle) *BufferOperationOptions {
	o.endCapStyle = s
	return o
}

// PolylineSide returns which side(s) of polylines are buffered.
func (o *BufferOperationOptions) PolylineSide() BufferPolylineSide { return o.polylineSide }

// SetPolylineSide sets which side(s) of polylines are buffered.
func (o *BufferOperationOptions) SetPolylineSide(s BufferPolylineSide) *BufferOperationOptions {
	o.polylineSide = s
	return o
}

// Snapper returns the Snapper used during Build.
func (o *BufferOperationOptions) Snapper() Snapper { return o.snapper }

// SetSnapper sets the Snapper used during Build.
func (o *BufferOperationOptions) SetSnapper(sf Snapper) *BufferOperationOptions {
	if sf == nil {
		sf = NewIdentitySnapper(0)
	}
	o.snapper = sf
	return o
}

// MaxError returns the maximum total boundary error for the current options
// (requested error + interpolation error + snap rounding edge deviation).
func (o *BufferOperationOptions) MaxError() s1.Angle {
	bOpts := NewBuilderOptionsWithSnapper(o.snapper).SetSplitCrossingEdges(true)
	reqErr := max(bufferMinRequestedError, s1.Angle(o.errorFraction)*o.bufferRadius.Abs())
	return reqErr + bufferMaxAbsInterpolationError + bOpts.MaxEdgeDeviation()
}

// BufferOperation expands (positive radius) or contracts (negative radius)
// spherical points, polylines, loops, and polygons into an output polygon via
// WindingOperation.
type BufferOperation struct {
	opts                  BufferOperationOptions
	op                    *WindingOperation
	absRadius             s1.ChordAngle
	bufferSign            int
	pointStep             s1.ChordAngle
	vertexStep            s1.ChordAngle
	edgeStep              s1.ChordAngle
	refPoint              Point
	refWinding            int
	numPolygonLayers      int
	hadNegativeFullShrink bool
	haveInputStart        bool
	haveOffsetStart       bool
	inputStart            Point
	offsetStart           Point
	sweepA                Point
	sweepB                Point
	path                  []Point
	tmpVertices           []Point
}

// NewBufferOperation creates a BufferOperation writing its result to
// resultLayer with the given options (or defaults if opts is nil).
func NewBufferOperation(resultLayer BuilderLayer, opts *BufferOperationOptions) *BufferOperation {
	bo := &BufferOperation{}
	bo.Init(resultLayer, opts)
	return bo
}

// Init initializes or reinitializes the BufferOperation.
func (bo *BufferOperation) Init(resultLayer BuilderLayer, opts *BufferOperationOptions) {
	if opts == nil {
		bo.opts = *NewBufferOperationOptions()
	} else {
		bo.opts = *opts
		if bo.opts.snapper == nil {
			bo.opts.snapper = NewIdentitySnapper(0)
		}
	}

	bo.refPoint = OriginPoint()
	bo.refWinding = 0
	bo.numPolygonLayers = 0
	bo.hadNegativeFullShrink = false
	bo.haveInputStart = false
	bo.haveOffsetStart = false
	bo.path = bo.path[:0]
	bo.edgeStep = 0
	bo.vertexStep = 0
	bo.pointStep = 0

	switch {
	case bo.opts.bufferRadius > 0:
		bo.bufferSign = 1
	case bo.opts.bufferRadius < 0:
		bo.bufferSign = -1
	default:
		bo.bufferSign = 0
	}

	absRadius := bo.opts.bufferRadius.Abs()
	reqErr := max(bufferMinRequestedError, s1.Angle(bo.opts.errorFraction)*absRadius)
	maxErr := bufferMaxAbsInterpolationError + reqErr
	switch {
	case absRadius <= maxErr:
		bo.absRadius = 0
		bo.bufferSign = 0
	case absRadius+maxErr >= s1.Angle(math.Pi):
		bo.absRadius = s1.StraightChordAngle
	default:
		bo.absRadius = s1.ChordAngleFromAngle(absRadius)
		vStep := bufferMaxEdgeSpan(absRadius, reqErr)
		bo.vertexStep = s1.ChordAngleFromAngle(vStep)
		bo.pointStep = s1.ChordAngleFromAngle(s1.Angle(2*math.Pi/math.Ceil(2*math.Pi/vStep.Radians()) + 1e-15))
		edgeRadius := s1.Angle(math.Pi/2) - absRadius
		if edgeRadius > maxErr {
			bo.edgeStep = s1.ChordAngleFromAngle(bufferMaxEdgeSpan(edgeRadius, reqErr))
		}
	}

	wOpts := NewWindingOperationOptionsWithSnapper(bo.opts.snapper).
		SetIncludeDegeneracies(bo.bufferSign == 0 && bo.opts.bufferRadius >= 0)
	bo.op = NewWindingOperation(resultLayer, wOpts)
}

// Options returns a copy of the operation's options.
func (bo *BufferOperation) Options() BufferOperationOptions { return bo.opts }

func bufferMaxEdgeSpan(radius, reqErr s1.Angle) s1.Angle {
	step := s1.Angle(2*math.Pi/3 + 1e-15)
	minRadius := radius - reqErr
	if radius.Radians() < math.Pi/2 {
		r := math.Tan(minRadius.Radians()) / math.Tan(radius.Radians())
		step = min(step, s1.Angle(2*math.Acos(min(1.0, max(-1.0, r)))))
	} else if minRadius.Radians() > math.Pi/2 {
		r := math.Tan(radius.Radians()) / math.Tan(minRadius.Radians())
		step = min(step, s1.Angle(2*math.Acos(min(1.0, max(-1.0, r)))))
	}
	return step
}

func (bo *BufferOperation) setInputVertex(newA Point) {
	if bo.haveInputStart {
		bo.updateRefWinding(bo.sweepA, bo.sweepB, newA)
	} else {
		bo.inputStart = newA
		bo.haveInputStart = true
	}
	bo.sweepA = newA
}

func (bo *BufferOperation) addOffsetVertex(newB Point) {
	bo.path = append(bo.path, newB)
	if bo.haveOffsetStart {
		bo.updateRefWinding(bo.sweepA, bo.sweepB, newB)
	} else {
		bo.offsetStart = newB
		bo.haveOffsetStart = true
	}
	bo.sweepB = newB
}

func (bo *BufferOperation) closeBufferRegion() {
	if bo.haveOffsetStart && bo.haveInputStart {
		bo.updateRefWinding(bo.sweepA, bo.sweepB, bo.inputStart)
		bo.updateRefWinding(bo.inputStart, bo.sweepB, bo.offsetStart)
	}
}

func (bo *BufferOperation) outputPath() {
	bo.op.AddLoop(bo.path)
	bo.path = bo.path[:0]
	bo.haveInputStart = false
	bo.haveOffsetStart = false
}

func (bo *BufferOperation) updateRefWinding(a, b, c Point) {
	sign := int(RobustSign(a, b, c))
	if sign == 0 {
		return
	}
	inside := AngleContainsVertex(a, b, c) == (sign > 0)
	crosser := NewEdgeCrosser(b, bo.refPoint)
	if crosser.EdgeOrVertexCrossing(a, b) {
		inside = !inside
	}
	if crosser.EdgeOrVertexCrossing(b, c) {
		inside = !inside
	}
	if crosser.EdgeOrVertexCrossing(c, a) {
		inside = !inside
	}
	if inside {
		bo.refWinding += sign
	}
}

func (bo *BufferOperation) addFullPolygon() {
	bo.refWinding++
}

func (bo *BufferOperation) edgeAxis(a, b Point) Point {
	axis := b.PointCross(a).Normalize()
	if bo.bufferSign < 0 {
		axis = axis.Mul(-1)
	}
	return Point{axis}
}

func (bo *BufferOperation) addVertexArc(v, start, end Point) {
	rotDir := v.Cross(start.Vector).Normalize()
	if bo.bufferSign < 0 {
		rotDir = rotDir.Mul(-1)
	}
	rotateDir := Point{rotDir}
	span := ChordAngleBetweenPoints(start, end)
	var angle s1.ChordAngle
	for {
		dir := PointOnRay(start, rotateDir, angle.Angle())
		bo.addOffsetVertex(PointOnRay(v, dir, bo.absRadius.Angle()))
		angle = angle.Add(bo.vertexStep)
		if angle >= span {
			break
		}
	}
}

func (bo *BufferOperation) closeVertexArc(v, end Point) {
	bo.addOffsetVertex(PointOnRay(v, end, bo.absRadius.Angle()))
}

func (bo *BufferOperation) addEdgeArc(a, b Point) {
	abAxis := bo.edgeAxis(a, b)
	if bo.edgeStep == 0 {
		bo.addOffsetVertex(abAxis)
	} else {
		rotDir := a.Cross(abAxis.Vector).Normalize()
		if bo.bufferSign < 0 {
			rotDir = rotDir.Mul(-1)
		}
		rotateDir := Point{rotDir}
		span := ChordAngleBetweenPoints(a, b)
		var angle s1.ChordAngle
		for {
			p := PointOnRay(a, rotateDir, angle.Angle())
			bo.addOffsetVertex(PointOnRay(p, abAxis, bo.absRadius.Angle()))
			angle = angle.Add(bo.edgeStep)
			if angle >= span {
				break
			}
		}
	}
	bo.setInputVertex(b)
}

func (bo *BufferOperation) closeEdgeArc(a, b Point) {
	if bo.edgeStep != 0 {
		bo.addOffsetVertex(PointOnRay(b, bo.edgeAxis(a, b), bo.absRadius.Angle()))
	}
}

func (bo *BufferOperation) bufferEdgeAndVertex(a, b, c Point) {
	bo.addEdgeArc(a, b)
	if bo.bufferSign*int(RobustSign(a, b, c)) >= 0 {
		start := bo.edgeAxis(a, b)
		end := bo.edgeAxis(b, c)
		bo.addVertexArc(b, start, end)
		if bo.edgeStep == 0 {
			bo.closeVertexArc(b, end)
		}
	} else {
		bo.closeEdgeArc(a, b)
		bo.addOffsetVertex(b)
	}
}

func (bo *BufferOperation) addStartCap(a, b Point) {
	axis := bo.edgeAxis(a, b)
	negAxis := Point{axis.Mul(-1)}
	if bo.opts.endCapStyle == BufferEndCapFlat {
		if bo.opts.polylineSide == BufferPolylineSideBoth {
			bo.addOffsetVertex(PointOnRay(a, negAxis, bo.absRadius.Angle()))
		}
	} else {
		if bo.opts.polylineSide == BufferPolylineSideBoth {
			bo.addVertexArc(a, negAxis, axis)
		} else {
			bo.addVertexArc(a, Point{axis.Cross(a.Vector).Normalize()}, axis)
		}
	}
}

func (bo *BufferOperation) addEndCap(a, b Point) {
	axis := bo.edgeAxis(a, b)
	if bo.opts.endCapStyle == BufferEndCapFlat {
		bo.closeEdgeArc(a, b)
	} else {
		if bo.opts.polylineSide == BufferPolylineSideBoth {
			bo.addVertexArc(b, axis, Point{axis.Mul(-1)})
		} else {
			end := Point{b.Cross(axis.Vector).Normalize()}
			bo.addVertexArc(b, axis, end)
			bo.closeVertexArc(b, end)
		}
	}
}

// AddPoint adds a single point input layer.
func (bo *BufferOperation) AddPoint(point Point) {
	if bo.bufferSign < 0 {
		return
	}
	if bo.absRadius >= s1.StraightChordAngle {
		bo.addFullPolygon()
		return
	}
	if bo.bufferSign == 0 {
		bo.path = append(bo.path, point)
	} else {
		bo.setInputVertex(point)
		start := Point{point.Ortho()}
		var angle s1.ChordAngle
		for range 4 {
			rotateDir := Point{point.Cross(start.Vector).Normalize()}
			for angle < s1.RightChordAngle {
				dir := PointOnRay(start, rotateDir, angle.Angle())
				bo.addOffsetVertex(PointOnRay(point, dir, bo.absRadius.Angle()))
				angle = angle.Add(bo.pointStep)
			}
			angle = angle.Sub(s1.RightChordAngle)
			start = rotateDir
		}
		bo.closeBufferRegion()
	}
	bo.outputPath()
}

func (bo *BufferOperation) bufferLoop(loop []Point) {
	n := len(loop)
	if n == 0 {
		return
	}
	if n == 1 {
		bo.AddPoint(loop[0])
		return
	}
	if bo.absRadius >= s1.StraightChordAngle {
		if bo.bufferSign > 0 {
			bo.addFullPolygon()
		} else if bo.bufferSign < 0 {
			bo.hadNegativeFullShrink = true
		}
		return
	}
	if bo.bufferSign == 0 {
		bo.path = append(bo.path, loop...)
	} else {
		bo.setInputVertex(loop[0])
		for i := range n {
			bo.bufferEdgeAndVertex(loop[i], loop[(i+1)%n], loop[(i+2)%n])
		}
		bo.closeBufferRegion()
	}
	bo.outputPath()
}

// AddPolyline adds a polyline input layer.
func (bo *BufferOperation) AddPolyline(polyline []Point) {
	if bo.bufferSign < 0 {
		return
	}
	if bo.opts.polylineSide == BufferPolylineSideLeft {
		rev := append([]Point(nil), polyline...)
		slices.Reverse(rev)
		polyline = rev
	}
	n := len(polyline)
	if n <= 1 {
		return
	}
	if n == 2 && polyline[0] == polyline[1] {
		bo.AddPoint(polyline[0])
		return
	}
	if bo.absRadius >= s1.StraightChordAngle {
		bo.addFullPolygon()
		return
	}
	if bo.bufferSign == 0 {
		bo.path = append(bo.path, polyline[:n-1]...)
		for i := n - 1; i >= 1; i-- {
			bo.path = append(bo.path, polyline[i])
		}
	} else {
		bo.setInputVertex(polyline[0])
		bo.addStartCap(polyline[0], polyline[1])
		for i := range n - 2 {
			bo.bufferEdgeAndVertex(polyline[i], polyline[i+1], polyline[i+2])
		}
		bo.addEdgeArc(polyline[n-2], polyline[n-1])
		bo.addEndCap(polyline[n-2], polyline[n-1])

		if bo.opts.polylineSide == BufferPolylineSideBoth {
			for i := n - 3; i >= 0; i-- {
				bo.bufferEdgeAndVertex(polyline[i+2], polyline[i+1], polyline[i])
			}
			bo.addEdgeArc(polyline[1], polyline[0])
			bo.closeBufferRegion()
		} else {
			for i := n - 1; i >= 0; i-- {
				bo.path = append(bo.path, polyline[i])
			}
		}
	}
	bo.outputPath()
}

func shapeContainsBruteForce(shape Shape, p Point) bool {
	if shape.Dimension() < 2 {
		return false
	}
	refPt := shape.ReferencePoint()
	if refPt.Point == p {
		return refPt.Contained
	}
	crosser := NewEdgeCrosser(refPt.Point, p)
	inside := refPt.Contained
	for e := range shape.NumEdges() {
		ed := shape.Edge(e)
		if crosser.EdgeOrVertexCrossing(ed.V0, ed.V1) {
			inside = !inside
		}
	}
	return inside
}

// AddLoop adds a closed loop input layer (interior on the left).
func (bo *BufferOperation) AddLoop(loop []Point) {
	if len(loop) == 0 {
		return
	}
	bo.bufferLoop(loop)
	if shapeContainsBruteForce(LaxLoopFromPoints(loop), bo.refPoint) {
		bo.refWinding++
	}
	bo.numPolygonLayers++
}

func (bo *BufferOperation) bufferShape(shape Shape) {
	dim := shape.Dimension()
	numChains := shape.NumChains()
	for c := range numChains {
		chain := shape.Chain(c)
		if chain.Length == 0 {
			continue
		}
		if dim == 0 {
			bo.AddPoint(shape.Edge(chain.Start).V0)
			continue
		}
		bo.tmpVertices = bo.tmpVertices[:0]
		for off := range chain.Length {
			bo.tmpVertices = append(bo.tmpVertices, shape.ChainEdge(c, off).V0)
		}
		if dim == 1 {
			// Include the final vertex of the polyline chain.
			bo.tmpVertices = append(bo.tmpVertices, shape.ChainEdge(c, chain.Length-1).V1)
			bo.AddPolyline(bo.tmpVertices)
		} else {
			bo.bufferLoop(bo.tmpVertices)
		}
	}
}

// AddShape adds a Shape input layer (0D points, 1D polylines, or 2D polygons).
func (bo *BufferOperation) AddShape(shape Shape) {
	if shape == nil {
		return
	}
	bo.bufferShape(shape)
	if shapeContainsBruteForce(shape, bo.refPoint) {
		bo.refWinding++
	}
	if shape.Dimension() == 2 {
		bo.numPolygonLayers++
	}
}

// AddShapeIndex adds all shapes in index as a single input layer.
func (bo *BufferOperation) AddShapeIndex(index *ShapeIndex) {
	if index == nil {
		return
	}
	maxDim := -1
	for id := int32(0); id < index.nextID; id++ {
		shape := index.Shape(id)
		if shape == nil {
			continue
		}
		if d := shape.Dimension(); d > maxDim {
			maxDim = d
		}
		bo.bufferShape(shape)
	}
	if NewContainsPointQuery(index, VertexModelSemiOpen).Contains(bo.refPoint) {
		bo.refWinding++
	}
	if maxDim == 2 {
		bo.numPolygonLayers++
	}
}

// Build executes the buffer operation and sends the resulting polygon to the
// configured BuilderLayer.
func (bo *BufferOperation) Build() error {
	if bo.bufferSign < 0 && bo.numPolygonLayers > 1 {
		return ErrBufferNegativeMultipleLayers
	}
	refWinding := bo.refWinding
	if bo.hadNegativeFullShrink {
		refWinding = 0
	}
	return bo.op.Build(bo.refPoint, refWinding, WindingRulePositive)
}
