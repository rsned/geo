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
	"container/heap"
	"math"
	"sort"

	"github.com/golang/geo/s1"
)

const (
	// minPointsToEnqueue is the minimum number of indexed points a cell must
	// contain before we enqueue it for subdivision rather than scanning its
	// points immediately. Matches C++ S2ClosestPointQueryBase::kMinPointsToEnqueue.
	minPointsToEnqueue = 13

	// closestPointMaxBruteForceSize is the default index size below which a
	// linear scan is faster than priority-queue cell traversal.
	closestPointMaxBruteForceSize = 150
)

// ClosestPointQueryOptions controls which points are returned by a
// ClosestPointQuery. By default all points are returned, so callers normally
// set MaxResults, MaxDistance, or both.
type ClosestPointQueryOptions struct {
	maxResults    int
	maxDistance   s1.ChordAngle
	maxError      s1.ChordAngle
	region        Region
	useBruteForce bool
}

// NewClosestPointQueryOptions returns default options for ClosestPointQuery.
func NewClosestPointQueryOptions() *ClosestPointQueryOptions {
	return &ClosestPointQueryOptions{
		maxResults:  math.MaxInt,
		maxDistance: s1.InfChordAngle(),
		maxError:    0,
	}
}

// MaxResults limits the number of points returned. Requires n >= 1.
func (o *ClosestPointQueryOptions) MaxResults(n int) *ClosestPointQueryOptions {
	o.maxResults = n
	return o
}

// MaxDistance specifies that only points whose distance to the target is
// strictly less than d are returned.
func (o *ClosestPointQueryOptions) MaxDistance(d s1.ChordAngle) *ClosestPointQueryOptions {
	o.maxDistance = d
	return o
}

// InclusiveMaxDistance specifies that points whose distance is less than or
// equal to d are returned.
func (o *ClosestPointQueryOptions) InclusiveMaxDistance(d s1.ChordAngle) *ClosestPointQueryOptions {
	o.maxDistance = d.Successor()
	return o
}

// ConservativeMaxDistance specifies that all points whose true distance is at
// most d are returned (along with possibly some slightly farther points due to
// floating-point error bounds).
func (o *ClosestPointQueryOptions) ConservativeMaxDistance(d s1.ChordAngle) *ClosestPointQueryOptions {
	o.maxDistance = d.Expanded(minUpdateDistanceMaxError(d)).Successor()
	return o
}

// MaxError allows points up to d farther than the true closest points to be
// substituted in the result set, enabling early termination.
func (o *ClosestPointQueryOptions) MaxError(d s1.ChordAngle) *ClosestPointQueryOptions {
	o.maxError = d
	return o
}

// Region restricts returned points to those contained by r (nil clears it).
func (o *ClosestPointQueryOptions) Region(r Region) *ClosestPointQueryOptions {
	o.region = r
	return o
}

// UseBruteForce forces linear scanning over all indexed points instead of
// using the spatial index (useful for testing and benchmarking).
func (o *ClosestPointQueryOptions) UseBruteForce(b bool) *ClosestPointQueryOptions {
	o.useBruteForce = b
	return o
}

// ClosestPointQueryResult represents a point returned by ClosestPointQuery.
type ClosestPointQueryResult[T comparable] struct {
	distance s1.ChordAngle
	point    Point
	data     T
	valid    bool
}

// Distance returns the distance from the target to this point.
func (r ClosestPointQueryResult[T]) Distance() s1.ChordAngle { return r.distance }

// Point returns the indexed point.
func (r ClosestPointQueryResult[T]) Point() Point { return r.point }

// Data returns the client-supplied data associated with the indexed point.
func (r ClosestPointQueryResult[T]) Data() T { return r.data }

// IsEmpty reports whether this result does not refer to any indexed point.
func (r ClosestPointQueryResult[T]) IsEmpty() bool { return !r.valid }

type pointQueueEntry struct {
	distance s1.ChordAngle
	id       CellID
}

type pointCellQueue []pointQueueEntry

func (q pointCellQueue) Len() int           { return len(q) }
func (q pointCellQueue) Less(i, j int) bool { return q[i].distance < q[j].distance }
func (q pointCellQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pointCellQueue) Push(x any)        { *q = append(*q, x.(pointQueueEntry)) }
func (q *pointCellQueue) Pop() any {
	old := *q
	n := len(old)
	item := old[n-1]
	*q = old[:n-1]
	return item
}

type pointResultMaxHeap[T comparable] []ClosestPointQueryResult[T]

func (h pointResultMaxHeap[T]) Len() int           { return len(h) }
func (h pointResultMaxHeap[T]) Less(i, j int) bool { return h[i].distance > h[j].distance }
func (h pointResultMaxHeap[T]) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *pointResultMaxHeap[T]) Push(x any)        { *h = append(*h, x.(ClosestPointQueryResult[T])) }
func (h *pointResultMaxHeap[T]) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// ClosestPointQuery finds the closest point(s) in a PointIndex to a target
// geometry (point, edge, cell, or ShapeIndex).
//
// If the underlying PointIndex is modified, ReInit must be called before
// running further queries.
type ClosestPointQuery[T comparable] struct {
	index *PointIndex[T]
	opts  *ClosestPointQueryOptions

	// Cached covering of the indexed points (at most 6 cells).
	indexCovering []CellID
	coveringReady bool
	queue         pointCellQueue
}

// NewClosestPointQuery creates a ClosestPointQuery for the given index and
// options. If opts is nil, default options are used.
func NewClosestPointQuery[T comparable](index *PointIndex[T], opts *ClosestPointQueryOptions) *ClosestPointQuery[T] {
	if opts == nil {
		opts = NewClosestPointQueryOptions()
	}
	q := &ClosestPointQuery[T]{
		index: index,
		opts:  opts,
	}
	q.ReInit()
	return q
}

// Index returns the underlying PointIndex.
func (q *ClosestPointQuery[T]) Index() *PointIndex[T] {
	return q.index
}

// ReInit resets cached index state and must be called whenever the underlying
// PointIndex is modified.
func (q *ClosestPointQuery[T]) ReInit() {
	q.coveringReady = false
	q.indexCovering = q.indexCovering[:0]
}

// FindClosestPoints returns the closest points to target satisfying the query
// options, sorted in non-decreasing order of distance.
func (q *ClosestPointQuery[T]) FindClosestPoints(target distanceTarget) []ClosestPointQueryResult[T] {
	return q.findPoints(target, *q.opts)
}

// FindClosestPoint returns the single closest point to target satisfying the
// query options, or an empty result (IsEmpty() == true, Distance() == Inf) if
// no point matches.
func (q *ClosestPointQuery[T]) FindClosestPoint(target distanceTarget) ClosestPointQueryResult[T] {
	opts := *q.opts
	opts.maxResults = 1
	res := q.findPoints(target, opts)
	if len(res) == 0 {
		return ClosestPointQueryResult[T]{distance: s1.InfChordAngle()}
	}
	return res[0]
}

// Distance returns the distance to the closest point to target, or
// s1.InfChordAngle() if the index is empty or no point satisfies the options.
func (q *ClosestPointQuery[T]) Distance(target distanceTarget) s1.ChordAngle {
	return q.FindClosestPoint(target).Distance()
}

// IsDistanceLess reports whether the distance from target to the index is
// strictly less than limit.
func (q *ClosestPointQuery[T]) IsDistanceLess(target distanceTarget, limit s1.ChordAngle) bool {
	opts := *q.opts
	opts.maxResults = 1
	opts.maxDistance = limit
	opts.maxError = s1.StraightChordAngle
	return len(q.findPoints(target, opts)) > 0
}

// IsDistanceLessOrEqual reports whether the distance from target to the index
// is at most limit.
func (q *ClosestPointQuery[T]) IsDistanceLessOrEqual(target distanceTarget, limit s1.ChordAngle) bool {
	return q.IsDistanceLess(target, limit.Successor())
}

// IsConservativeDistanceLessOrEqual reports whether the distance from target
// to the index is conservatively at most limit.
func (q *ClosestPointQuery[T]) IsConservativeDistanceLessOrEqual(target distanceTarget, limit s1.ChordAngle) bool {
	return q.IsDistanceLess(target, limit.Expanded(minUpdateDistanceMaxError(limit)).Successor())
}

type pointSearchState[T comparable] struct {
	q                           *ClosestPointQuery[T]
	target                      distanceTarget
	opts                        ClosestPointQueryOptions
	distanceLimit               s1.ChordAngle
	useConservativeCellDistance bool
	singleton                   ClosestPointQueryResult[T]
	resultHeap                  pointResultMaxHeap[T]
	results                     []ClosestPointQueryResult[T]
}

func (s *pointSearchState[T]) maybeAddResult(pt Point, data T) {
	d, ok := s.target.updateDistanceToPoint(pt, minDistance(s.distanceLimit))
	if !ok {
		return
	}
	if s.opts.region != nil && !s.opts.region.ContainsPoint(pt) {
		return
	}
	ca := d.chordAngle()
	res := ClosestPointQueryResult[T]{
		distance: ca,
		point:    pt,
		data:     data,
		valid:    true,
	}
	if s.opts.maxResults == 1 {
		s.singleton = res
		s.distanceLimit = subChordAngle(ca, s.opts.maxError)
	} else if s.opts.maxResults == math.MaxInt {
		s.results = append(s.results, res)
	} else {
		if len(s.resultHeap) < s.opts.maxResults {
			heap.Push(&s.resultHeap, res)
			if len(s.resultHeap) == s.opts.maxResults {
				s.distanceLimit = subChordAngle(s.resultHeap[0].distance, s.opts.maxError)
			}
		} else if ca < s.resultHeap[0].distance {
			s.resultHeap[0] = res
			heap.Fix(&s.resultHeap, 0)
			s.distanceLimit = subChordAngle(s.resultHeap[0].distance, s.opts.maxError)
		}
	}
}

func subChordAngle(a, b s1.ChordAngle) s1.ChordAngle {
	if b <= 0 {
		return a
	}
	if a.IsInfinity() {
		if b.IsInfinity() {
			return 0
		}
		return a
	}
	if a <= b {
		return 0
	}
	return a.Sub(b)
}

func (q *ClosestPointQuery[T]) findPoints(target distanceTarget, opts ClosestPointQueryOptions) []ClosestPointQueryResult[T] {
	if q.index.NumPoints() == 0 || opts.maxResults <= 0 || opts.maxDistance <= 0 {
		return nil
	}

	maxErr := opts.maxError
	if maxErr < 0 {
		maxErr = 0
	}
	s := pointSearchState[T]{
		q:             q,
		target:        target,
		opts:          opts,
		distanceLimit: opts.maxDistance,
	}
	s.opts.maxError = maxErr

	// Always inform target of maxError so target-side early termination works
	// even when maxError >= distanceLimit (e.g. IsDistanceLess predicates).
	if target.setMaxError(maxErr) && (s.distanceLimit.IsInfinity() || subChordAngle(s.distanceLimit, maxErr) > 0) {
		s.useConservativeCellDistance = true
	}

	if opts.useBruteForce || q.index.NumPoints() <= closestPointMaxBruteForceSize {
		s.findBruteForce()
	} else {
		s.findOptimized()
	}

	if opts.maxResults == 1 {
		if s.singleton.valid {
			return []ClosestPointQueryResult[T]{s.singleton}
		}
		return nil
	}
	if opts.maxResults != math.MaxInt {
		s.results = s.resultHeap
	}
	if len(s.results) > 1 {
		sort.SliceStable(s.results, func(i, j int) bool {
			if s.results[i].distance != s.results[j].distance {
				return s.results[i].distance < s.results[j].distance
			}
			a, b := s.results[i].point, s.results[j].point
			if a.X != b.X {
				return a.X < b.X
			}
			if a.Y != b.Y {
				return a.Y < b.Y
			}
			return a.Z < b.Z
		})
	}
	return s.results
}

func (s *pointSearchState[T]) findBruteForce() {
	for _, blk := range s.q.index.blocks {
		for _, e := range blk.entries {
			s.maybeAddResult(e.Point, e.Data)
		}
	}
}

func (q *ClosestPointQuery[T]) ensureCovering() {
	if q.coveringReady {
		return
	}
	q.coveringReady = true
	q.indexCovering = q.indexCovering[:0]

	iter := q.index.Iterator()
	iter.Begin()
	if iter.Done() {
		return
	}
	last := q.index.Iterator()
	last.Finish()
	last.Prev()
	lastID := last.CellID()

	if iter.CellID() == lastID {
		q.indexCovering = append(q.indexCovering, lastID)
		return
	}

	// Find the common ancestor of the first and last entries on each face.
	for !iter.Done() {
		firstID := iter.CellID()
		face := firstID.Face()
		if lastID.Face() == face {
			level, ok := firstID.CommonAncestorLevel(lastID)
			if ok {
				q.indexCovering = append(q.indexCovering, firstID.Parent(level))
			}
			break
		}
		faceEnd := CellIDFromFace(face).RangeMax()
		iter.Seek(faceEnd.Next())
		prevIter := *iter
		prevIter.Prev()
		level, ok := firstID.CommonAncestorLevel(prevIter.CellID())
		if ok {
			q.indexCovering = append(q.indexCovering, firstID.Parent(level))
		}
	}
}

func (s *pointSearchState[T]) findOptimized() {
	q := s.q
	q.ensureCovering()
	q.queue = q.queue[:0]
	s.initQueue()

	iter := q.index.Iterator()
	for len(q.queue) > 0 {
		entry := heap.Pop(&q.queue).(pointQueueEntry)
		if entry.distance >= s.distanceLimit {
			break
		}
		// Subdivide the cell into its 4 children and either scan or enqueue each.
		seek := true
		for child := entry.id.ChildBegin(); child != entry.id.ChildEnd(); child = child.Next() {
			seek = s.processOrEnqueue(child, iter, seek)
		}
	}
}

func (s *pointSearchState[T]) initQueue() {
	q := s.q
	capBound := s.target.capBound()
	if capBound.IsEmpty() {
		return
	}

	iter := q.index.Iterator()
	if s.opts.maxResults == 1 {
		// Seed distanceLimit with the indexed point(s) adjacent to capBound.center
		// in Hilbert order to tighten the search cap before computing a covering.
		iter.Seek(cellIDFromPoint(capBound.center))
		if !iter.Done() {
			s.maybeAddResult(iter.Point(), iter.Data())
		}
		if iter.Prev() {
			s.maybeAddResult(iter.Point(), iter.Data())
		}
		if s.distanceLimit <= 0 {
			return
		}
	}

	// If a search radius or region is given, compute a small covering of the
	// search region and intersect it with indexCovering.
	var searchCap Cap
	haveCap := false
	if s.distanceLimit < s1.StraightChordAngle {
		r := capBound.radius.Add(minDistance(s.distanceLimit).chordAngleBound())
		r = r.Expanded(r.MaxPointError())
		if r < s1.StraightChordAngle {
			searchCap = CapFromCenterChordAngle(capBound.center, r)
			haveCap = true
		}
	}

	cov := &RegionCoverer{MaxLevel: MaxLevel, LevelMod: 1, MaxCells: 4}
	var maxCells CellUnion
	useMaxCells := false
	if s.opts.region != nil {
		useMaxCells = true
		rc := cov.Covering(s.opts.region)
		rc.Normalize()
		if haveCap {
			cc := cov.FastCovering(searchCap)
			cc.Normalize()
			maxCells = CellUnionFromIntersection(rc, cc)
		} else {
			maxCells = rc
		}
	} else if haveCap {
		useMaxCells = true
		maxCells = cov.FastCovering(searchCap)
		maxCells.Normalize()
	}

	if useMaxCells {
		if len(maxCells) == 0 {
			return
		}
		idxUnion := CellUnion(append([]CellID(nil), q.indexCovering...))
		idxUnion.Normalize()
		initial := CellUnionFromIntersection(idxUnion, maxCells)
		for _, id := range initial {
			s.processOrEnqueue(id, iter, true)
		}
		return
	}

	for _, id := range q.indexCovering {
		s.processOrEnqueue(id, iter, true)
	}
}

// processOrEnqueue either processes all points in cell id directly (when the
// cell contains fewer than minPointsToEnqueue points or is a leaf) or adds it
// to the priority queue if its distance to target is within distanceLimit.
// Returns true if the next sequential sibling cell needs a Seek.
func (s *pointSearchState[T]) processOrEnqueue(id CellID, iter *PointIndexIterator[T], seek bool) bool {
	if seek {
		iter.Seek(id.RangeMin())
	}
	if id.IsLeaf() {
		for !iter.Done() && iter.CellID() == id {
			s.maybeAddResult(iter.Point(), iter.Data())
			iter.Next()
		}
		return false
	}

	lastID := id.RangeMax()
	if iter.Done() || iter.CellID() > lastID {
		return false
	}

	// Count up to minPointsToEnqueue - 1 entries in this cell.
	var small [minPointsToEnqueue - 1]PointIndexEntry[T]
	n := 0
	for !iter.Done() && iter.CellID() <= lastID {
		if n == minPointsToEnqueue-1 {
			// Too many points; enqueue this cell if close enough and intersects region.
			cell := CellFromCellID(id)
			if s.opts.region != nil && !s.opts.region.IntersectsCell(cell) {
				return true
			}
			d, ok := s.target.updateDistanceToCell(cell, minDistance(s.distanceLimit))
			if ok {
				ca := d.chordAngle()
				if s.useConservativeCellDistance {
					ca = subChordAngle(ca, s.opts.maxError)
				}
				heap.Push(&s.q.queue, pointQueueEntry{distance: ca, id: id})
			}
			return true
		}
		small[n] = iter.Entry()
		n++
		iter.Next()
	}

	for i := range n {
		s.maybeAddResult(small[i].Point, small[i].Data)
	}
	return false
}
