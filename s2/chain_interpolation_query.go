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
	"fmt"
	"slices"
	"sort"

	"github.com/golang/geo/s1"
)

// ChainInterpolationQuery is a helper for querying points on a Shape's edges
// by spherical distance. Distances are computed cumulatively along the edges
// in the order stored by the Shape.
//
// If a non-negative chainID is specified during initialization, distances are
// computed along that single chain. Otherwise (chainID < 0), edges from all
// chains are used in storage order (with discontinuities at chain boundaries).
//
// Initialization takes O(E) time and memory; each subsequent query takes
// O(log E) time where E is the number of edges being interpolated.
type ChainInterpolationQuery struct {
	shape            Shape
	cumulativeValues []s1.Angle
	// Edges being interpolated are in the half-open range [edgeIDBegin, edgeIDEnd).
	edgeIDBegin int
	edgeIDEnd   int
}

// ChainInterpolationResult holds the outcome of a ChainInterpolationQuery
// lookup. When valid, it contains the interpolated Point, the shape edge ID
// containing that point, and the actual cumulative distance along the chain(s).
type ChainInterpolationResult struct {
	valid    bool
	point    Point
	edgeID   int
	distance s1.Angle
}

// IsValid reports whether the result is valid. An invalid result is returned
// only by a query that is uninitialized or has no edges to interpolate.
func (r ChainInterpolationResult) IsValid() bool { return r.valid }

// Point returns the interpolated point. Defined iff IsValid() is true.
func (r ChainInterpolationResult) Point() Point { return r.point }

// EdgeID returns the shape edge ID on which the point lies. Defined iff IsValid() is true.
func (r ChainInterpolationResult) EdgeID() int { return r.edgeID }

// Distance returns the actual cumulative distance corresponding to the result.
// It may differ from the input distance when the input is clamped to [0, Length()].
// Defined iff IsValid() is true.
func (r ChainInterpolationResult) Distance() s1.Angle { return r.distance }

// NewChainInterpolationQuery returns a ChainInterpolationQuery initialized with
// the given shape and chainID. Pass chainID < 0 to interpolate across all chains
// of the shape.
func NewChainInterpolationQuery(shape Shape, chainID int) *ChainInterpolationQuery {
	q := &ChainInterpolationQuery{}
	q.Init(shape, chainID)
	return q
}

// Init initializes or reinitializes the query for the given shape and chainID.
// If chainID >= 0, only edges belonging to that chain are used; if chainID < 0,
// all edges of the shape are used in order.
//
// Panics if shape != nil and chainID >= shape.NumChains().
func (q *ChainInterpolationQuery) Init(shape Shape, chainID int) {
	if shape == nil {
		q.shape = nil
		q.cumulativeValues = q.cumulativeValues[:0]
		q.edgeIDBegin = 0
		q.edgeIDEnd = 0
		return
	}
	if chainID >= shape.NumChains() {
		panic(fmt.Sprintf("s2.ChainInterpolationQuery.Init: chainID %d out of range [0, %d)", chainID, shape.NumChains()))
	}

	var edgeIDBegin, edgeIDEnd int
	if chainID >= 0 {
		chain := shape.Chain(chainID)
		edgeIDBegin = chain.Start
		edgeIDEnd = chain.Start + chain.Length
	} else {
		edgeIDBegin = 0
		edgeIDEnd = shape.NumEdges()
	}

	q.cumulativeValues = q.cumulativeValues[:0]
	if edgeIDBegin < edgeIDEnd {
		n := edgeIDEnd - edgeIDBegin + 1
		if cap(q.cumulativeValues) < n {
			q.cumulativeValues = make([]s1.Angle, 0, n)
		}
		var cumulative s1.Angle
		for i := edgeIDBegin; i < edgeIDEnd; i++ {
			q.cumulativeValues = append(q.cumulativeValues, cumulative)
			edge := shape.Edge(i)
			cumulative += edge.V0.Distance(edge.V1)
		}
		q.cumulativeValues = append(q.cumulativeValues, cumulative)
	}

	q.shape = shape
	q.edgeIDBegin = edgeIDBegin
	q.edgeIDEnd = edgeIDEnd
}

// Length returns the total length of the interpolated chain(s), or 0 if the
// query is uninitialized or has no edges.
func (q *ChainInterpolationQuery) Length() s1.Angle {
	if len(q.cumulativeValues) == 0 {
		return 0
	}
	return q.cumulativeValues[len(q.cumulativeValues)-1]
}

// LengthBeforeEdge returns the cumulative length of the interpolated edges
// preceding edgeID (using the shape's edge ID numbering). edgeID may also be
// one past the last interpolated edge, in which case Length() is returned.
//
// Panics if the query has no edges or edgeID is outside [edgeIDBegin, edgeIDEnd].
func (q *ChainInterpolationQuery) LengthBeforeEdge(edgeID int) s1.Angle {
	if len(q.cumulativeValues) == 0 {
		panic("s2.ChainInterpolationQuery.LengthBeforeEdge: query has no edges")
	}
	if edgeID < q.edgeIDBegin || edgeID-q.edgeIDBegin >= len(q.cumulativeValues) {
		panic(fmt.Sprintf("s2.ChainInterpolationQuery.LengthBeforeEdge: edgeID %d out of range [%d, %d]",
			edgeID, q.edgeIDBegin, q.edgeIDEnd))
	}
	return q.cumulativeValues[edgeID-q.edgeIDBegin]
}

// AtDistance returns the point located at the given cumulative distance along
// the interpolated chain(s), together with its edge ID and actual clamped
// distance.
//
// Returns an invalid result if the query is uninitialized or has no edges.
// Negative distances clamp to 0; distances exceeding Length() clamp to Length().
// If multiple degenerate (zero-length) edges share the target distance, the
// first such edge is returned.
func (q *ChainInterpolationQuery) AtDistance(distance s1.Angle) ChainInterpolationResult {
	if len(q.cumulativeValues) == 0 {
		return ChainInterpolationResult{}
	}

	idx := sort.Search(len(q.cumulativeValues), func(i int) bool {
		return q.cumulativeValues[i] >= distance
	})

	switch {
	case idx == 0:
		return ChainInterpolationResult{
			valid:    true,
			point:    q.shape.Edge(q.edgeIDBegin).V0,
			edgeID:   q.edgeIDBegin,
			distance: q.cumulativeValues[0],
		}
	case idx == len(q.cumulativeValues):
		lastEdgeID := q.edgeIDEnd - 1
		return ChainInterpolationResult{
			valid:    true,
			point:    q.shape.Edge(lastEdgeID).V1,
			edgeID:   lastEdgeID,
			distance: q.cumulativeValues[len(q.cumulativeValues)-1],
		}
	default:
		edgeID := idx + q.edgeIDBegin - 1
		edge := q.shape.Edge(edgeID)
		return ChainInterpolationResult{
			valid:    true,
			point:    PointOnLine(edge.V0, edge.V1, distance-q.cumulativeValues[idx-1]),
			edgeID:   edgeID,
			distance: distance,
		}
	}
}

// AtFraction returns the point located at the normalized fraction in [0, 1] of
// the total length, forwarding to AtDistance(s1.Angle(fraction) * q.Length()).
func (q *ChainInterpolationQuery) AtFraction(fraction float64) ChainInterpolationResult {
	return q.AtDistance(s1.Angle(fraction) * q.Length())
}

// Slice returns the vertices of the chain slice from beginFraction to
// endFraction. If beginFraction > endFraction, points are returned in reverse
// order. Returns nil if the query is uninitialized or has no edges.
func (q *ChainInterpolationQuery) Slice(beginFraction, endFraction float64) []Point {
	return q.AddSlice(beginFraction, endFraction, nil)
}

// AddSlice appends the vertices of the chain slice from beginFraction to
// endFraction to dst and returns the updated slice. If beginFraction >
// endFraction, the appended points are reversed. If the query is uninitialized
// or has no edges, dst is returned unchanged.
func (q *ChainInterpolationQuery) AddSlice(beginFraction, endFraction float64, dst []Point) []Point {
	if len(q.cumulativeValues) == 0 {
		return dst
	}

	origLen := len(dst)
	reverse := beginFraction > endFraction
	if reverse {
		beginFraction, endFraction = endFraction, beginFraction
	}

	beginRes := q.AtFraction(beginFraction)
	beginEdge := beginRes.edgeID
	lastPoint := beginRes.point
	dst = append(dst, lastPoint)

	endRes := q.AtFraction(endFraction)
	endEdge := endRes.edgeID
	for edgeID := beginEdge; edgeID < endEdge; edgeID++ {
		edge := q.shape.Edge(edgeID)
		if lastPoint != edge.V1 {
			lastPoint = edge.V1
			dst = append(dst, lastPoint)
		}
	}
	dst = append(dst, endRes.point)

	if reverse {
		slices.Reverse(dst[origLen:])
	}
	return dst
}
