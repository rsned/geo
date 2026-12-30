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

	"github.com/golang/geo/s1"
)

// ClosestCellQueryOptions controls which indexed cells are returned by ClosestCellQuery.
// By default all indexed cells are returned, so callers should normally specify
// MaxResults, DistanceLimit, or both.
type ClosestCellQueryOptions struct {
	common *queryOptions
}

// NewClosestCellQueryOptions returns default options for ClosestCellQuery.
func NewClosestCellQueryOptions() *ClosestCellQueryOptions {
	return &ClosestCellQueryOptions{
		common: newQueryOptions(minDistance(0)),
	}
}

// MaxResults specifies that at most n cells should be returned (must be >= 1).
func (o *ClosestCellQueryOptions) MaxResults(n int) *ClosestCellQueryOptions {
	o.common = o.common.MaxResults(n)
	return o
}

// DistanceLimit specifies that only cells whose distance to the target is
// strictly less than limit should be returned.
func (o *ClosestCellQueryOptions) DistanceLimit(limit s1.ChordAngle) *ClosestCellQueryOptions {
	o.common = o.common.DistanceLimit(limit)
	return o
}

// InclusiveDistanceLimit specifies that only cells whose distance to the target
// is less than or equal to limit should be returned.
func (o *ClosestCellQueryOptions) InclusiveDistanceLimit(limit s1.ChordAngle) *ClosestCellQueryOptions {
	o.common = o.common.ClosestInclusiveDistanceLimit(limit)
	return o
}

// ConservativeDistanceLimit specifies that cells whose true distance is <= limit
// are guaranteed to be returned, accounting for distance-calculation error.
func (o *ClosestCellQueryOptions) ConservativeDistanceLimit(limit s1.ChordAngle) *ClosestCellQueryOptions {
	o.common = o.common.ClosestConservativeDistanceLimit(limit)
	return o
}

// MaxError allows cells up to maxErr farther than the true closest cells to be
// substituted in the result set, accelerating bounded MaxResults queries.
func (o *ClosestCellQueryOptions) MaxError(maxErr s1.ChordAngle) *ClosestCellQueryOptions {
	o.common = o.common.MaxError(maxErr)
	return o
}

// Region restricts results to indexed cells that intersect r (nil disables).
func (o *ClosestCellQueryOptions) Region(r Region) *ClosestCellQueryOptions {
	o.common = o.common.Region(r)
	return o
}

// UseBruteForce forces brute-force scanning over all indexed cells when true.
func (o *ClosestCellQueryOptions) UseBruteForce(x bool) *ClosestCellQueryOptions {
	o.common = o.common.UseBruteForce(x)
	return o
}

// ClosestCellQueryResult represents a single (CellID, label) pair matching a
// ClosestCellQuery, together with its chord distance to the target.
type ClosestCellQueryResult struct {
	distance s1.ChordAngle
	cellID   CellID
	label    int32
}

// Distance returns the chord distance from the target to this cell.
func (r ClosestCellQueryResult) Distance() s1.ChordAngle { return r.distance }

// CellID returns the matched indexed CellID.
func (r ClosestCellQueryResult) CellID() CellID { return r.cellID }

// Label returns the label associated with this CellID in the CellIndex.
func (r ClosestCellQueryResult) Label() int32 { return r.label }

// IsEmpty reports whether this result represents "no cell found".
func (r ClosestCellQueryResult) IsEmpty() bool { return r.cellID == 0 }

// Less reports whether r orders before other by distance, then CellID, then label.
func (r ClosestCellQueryResult) Less(other ClosestCellQueryResult) bool {
	if r.distance != other.distance {
		return r.distance < other.distance
	}
	if r.cellID != other.cellID {
		return r.cellID < other.cellID
	}
	return r.label < other.label
}

// cellQueueEntry is a priority-queue entry for ClosestCellQuery's best-first search.
type cellQueueEntry struct {
	distance s1.ChordAngle
	id       CellID
}

type cellMinHeap []cellQueueEntry

func (h *cellMinHeap) push(e cellQueueEntry) {
	q := append(*h, e)
	i := len(q) - 1
	for i > 0 {
		parent := (i - 1) >> 1
		if q[parent].distance <= q[i].distance {
			break
		}
		q[parent], q[i] = q[i], q[parent]
		i = parent
	}
	*h = q
}

func (h *cellMinHeap) pop() cellQueueEntry {
	q := *h
	n := len(q) - 1
	top := q[0]
	q[0] = q[n]
	q = q[:n]
	*h = q
	i := 0
	for {
		left := 2*i + 1
		if left >= n {
			break
		}
		smallest := left
		if right := left + 1; right < n && q[right].distance < q[left].distance {
			smallest = right
		}
		if q[i].distance <= q[smallest].distance {
			break
		}
		q[i], q[smallest] = q[smallest], q[i]
		i = smallest
	}
	return top
}

// ClosestCellQuery finds the closest indexed (CellID, label) pairs in a
// CellIndex to a given target (point, edge, cell, cell union, or shape index).
//
// Call ReInit() if the underlying CellIndex is modified after construction.
type ClosestCellQuery struct {
	index *CellIndex
	opts  *ClosestCellQueryOptions

	// Cached covering of the indexed cells; cleared by ReInit().
	indexCovering []CellID

	// Per-search working state.
	target                  distanceTarget
	searchOpts              queryOptions
	distanceLimit           s1.ChordAngle
	useConservativeCellDist bool
	avoidDuplicates         bool
	testedCells             map[LabelledCell]struct{}
	queue                   cellMinHeap
	contentsIt              *CellIndexContentsIterator
	results                 []ClosestCellQueryResult
	resultSet               map[LabelledCell]struct{}
	resultSingleton         ClosestCellQueryResult
	hasSingleton            bool
}

// minRangesToEnqueue controls the minimum number of CellIndex range nodes a
// search cell must span before it is enqueued for subdivision rather than
// processed immediately (matches C++ S2ClosestCellQueryBase::kMinRangesToEnqueue).
const minRangesToEnqueue = 6

// NewClosestCellQuery returns a new ClosestCellQuery over index with the given
// options (nil selects default options).
func NewClosestCellQuery(index *CellIndex, opts *ClosestCellQueryOptions) *ClosestCellQuery {
	if opts == nil {
		opts = NewClosestCellQueryOptions()
	}
	q := &ClosestCellQuery{
		index: index,
		opts:  opts,
	}
	q.ReInit()
	return q
}

// ReInit resets cached index metadata and must be called if the underlying
// CellIndex is cleared and rebuilt.
func (q *ClosestCellQuery) ReInit() {
	q.indexCovering = q.indexCovering[:0]
	if q.index != nil {
		q.contentsIt = NewCellIndexContentsIterator(q.index)
	}
}

// Options returns the query's mutable options.
func (q *ClosestCellQuery) Options() *ClosestCellQueryOptions {
	return q.opts
}

// FindClosestCells returns the closest cells to target satisfying the query options,
// sorted by ascending distance (then CellID, then label).
func (q *ClosestCellQuery) FindClosestCells(target distanceTarget) []ClosestCellQueryResult {
	return q.findCells(target, *q.opts.common)
}

// FindClosestCell returns the single closest cell to target satisfying the query
// options, or an empty result (IsEmpty() == true, Label() == -1,
// Distance() == InfChordAngle) if no cell matches.
func (q *ClosestCellQuery) FindClosestCell(target distanceTarget) ClosestCellQueryResult {
	opts := *q.opts.common
	opts.maxResults = 1
	return q.findCell(target, opts)
}

// Distance returns the minimum chord distance from the index to target, or
// s1.InfChordAngle() if no cell satisfies the query options.
func (q *ClosestCellQuery) Distance(target distanceTarget) s1.ChordAngle {
	return q.FindClosestCell(target).distance
}

// IsDistanceLess reports whether the minimum distance to target is strictly less
// than limit.
func (q *ClosestCellQuery) IsDistanceLess(target distanceTarget, limit s1.ChordAngle) bool {
	opts := *q.opts.common
	opts.maxResults = 1
	opts.distanceLimit = limit
	opts.maxError = s1.StraightChordAngle
	return !q.findCell(target, opts).IsEmpty()
}

// IsDistanceLessOrEqual reports whether the minimum distance to target is less
// than or equal to limit.
func (q *ClosestCellQuery) IsDistanceLessOrEqual(target distanceTarget, limit s1.ChordAngle) bool {
	opts := *q.opts.common
	opts.maxResults = 1
	opts.distanceLimit = limit.Successor()
	opts.maxError = s1.StraightChordAngle
	return !q.findCell(target, opts).IsEmpty()
}

// IsConservativeDistanceLessOrEqual reports whether the minimum distance to
// target is conservatively <= limit (accounting for distance error).
func (q *ClosestCellQuery) IsConservativeDistanceLessOrEqual(target distanceTarget, limit s1.ChordAngle) bool {
	opts := *q.opts.common
	opts.maxResults = 1
	opts.ClosestConservativeDistanceLimit(limit)
	opts.maxError = s1.StraightChordAngle
	return !q.findCell(target, opts).IsEmpty()
}

func (q *ClosestCellQuery) findCell(target distanceTarget, opts queryOptions) ClosestCellQueryResult {
	results := q.findCells(target, opts)
	if len(results) > 0 {
		return results[0]
	}
	return ClosestCellQueryResult{distance: s1.InfChordAngle(), label: -1}
}

func (q *ClosestCellQuery) findCells(target distanceTarget, opts queryOptions) []ClosestCellQueryResult {
	q.findCellsInternal(target, opts)
	if opts.maxResults < 1 {
		return nil
	}
	if opts.maxResults == 1 {
		if !q.hasSingleton {
			return nil
		}
		return []ClosestCellQueryResult{q.resultSingleton}
	}
	if len(q.results) == 0 {
		return nil
	}
	sort.Slice(q.results, func(i, j int) bool { return q.results[i].Less(q.results[j]) })
	if opts.maxResults >= maxQueryResults {
		// Deduplicate in case optimized mode wasn't using testedCells (unused here,
		// kept for safety) and return a fresh caller-owned slice.
		q.results = slices.Compact(q.results)
	}
	out := make([]ClosestCellQueryResult, len(q.results))
	copy(out, q.results)
	return out
}

func cellQuerySubChordAngle(a, b s1.ChordAngle) s1.ChordAngle {
	if a.IsInfinity() || b <= 0 {
		return a
	}
	if b.IsInfinity() || a <= b {
		return 0
	}
	return a.Sub(b)
}

func (q *ClosestCellQuery) findCellsInternal(target distanceTarget, opts queryOptions) {
	q.target = target
	q.searchOpts = opts
	q.distanceLimit = opts.distanceLimit
	q.results = q.results[:0]
	q.hasSingleton = false
	q.queue = q.queue[:0]

	// Always inform target of maxError to clear any state from prior queries.
	targetUsesMaxError := target != nil && target.setMaxError(opts.maxError) && opts.maxError > 0

	if q.index == nil || target == nil || opts.maxResults < 1 || q.distanceLimit <= 0 || q.index.NumCells() == 0 {
		return
	}
	if opts.maxResults > 1 && opts.maxResults < maxQueryResults {
		if q.resultSet == nil {
			q.resultSet = make(map[LabelledCell]struct{}, min(opts.maxResults, 256))
		} else {
			clear(q.resultSet)
		}
	}

	q.useConservativeCellDist = targetUsesMaxError &&
		(q.distanceLimit.IsInfinity() || cellQuerySubChordAngle(q.distanceLimit, opts.maxError) > 0)

	// Decide between brute force and indexed search.
	// Note: target.maxBruteForceIndexSize() is shared with EdgeQuery (C++
	// S2ClosestCellQuery uses 9 for point targets down to 5 for edge targets).
	maxBF := target.maxBruteForceIndexSize()
	if maxBF < 0 {
		maxBF = 0
	}
	if opts.useBruteForce || q.index.NumCells() <= maxBF {
		q.avoidDuplicates = false
		q.findCellsBruteForce()
	} else {
		q.avoidDuplicates = true
		if q.testedCells == nil {
			q.testedCells = make(map[LabelledCell]struct{})
		} else {
			clear(q.testedCells)
		}
		if q.contentsIt == nil {
			q.contentsIt = NewCellIndexContentsIterator(q.index)
		} else {
			q.contentsIt.Clear()
		}
		q.findCellsOptimized()
	}
}

func (q *ClosestCellQuery) findCellsBruteForce() {
	for it := NewCellIndexIterator(q.index); !it.Done(); it.Next() {
		q.maybeAddResult(it.CellID(), it.Label())
		if q.distanceLimit == 0 {
			break
		}
	}
}

func (q *ClosestCellQuery) findCellsOptimized() {
	q.initQueue()
	for len(q.queue) > 0 {
		entry := q.queue.pop()
		if entry.distance >= q.distanceLimit {
			q.queue = q.queue[:0]
			break
		}
		child := entry.id.ChildBegin()
		seek := true
		rng := NewCellIndexNonEmptyRangeIterator(q.index)
		for range 4 {
			seek = q.processOrEnqueue(child, rng, seek)
			if q.distanceLimit == 0 {
				return
			}
			child = child.Next()
		}
	}
}

func (q *ClosestCellQuery) initQueue() {
	capBound := q.target.capBound()
	if capBound.IsEmpty() {
		return
	}
	if q.searchOpts.maxResults == 1 {
		rng := NewCellIndexNonEmptyRangeIterator(q.index)
		targetID := cellIDFromPoint(capBound.Center())
		rng.Seek(targetID)
		if !rng.Done() {
			q.addRange(rng)
			if q.distanceLimit == 0 {
				return
			}
		}
		if (rng.Done() || rng.StartID() > targetID) && rng.Prev() {
			q.addRange(rng)
			if q.distanceLimit == 0 {
				return
			}
		}
	}

	if len(q.indexCovering) == 0 {
		q.initCovering()
	}
	if len(q.indexCovering) == 0 {
		return
	}

	initialCells := q.indexCovering
	if !q.distanceLimit.IsInfinity() {
		coverer := &RegionCoverer{MaxLevel: MaxLevel, LevelMod: 1, MaxCells: 4}
		radius := capBound.radius.Add(minDistance(q.distanceLimit).chordAngleBound())
		searchCap := CapFromCenterChordAngle(capBound.Center(), radius)
		maxDistCovering := coverer.FastCovering(searchCap)
		initialCells = CellUnionFromIntersection(CellUnion(initialCells), maxDistCovering)
	}

	rng := NewCellIndexNonEmptyRangeIterator(q.index)
	for i, id := range initialCells {
		seek := i == 0 || id.RangeMin() >= rng.LimitID()
		q.processOrEnqueue(id, rng, seek)
		if q.distanceLimit == 0 || rng.Done() {
			break
		}
	}
}

func (q *ClosestCellQuery) initCovering() {
	q.indexCovering = q.indexCovering[:0]
	it := NewCellIndexNonEmptyRangeIterator(q.index)
	last := NewCellIndexNonEmptyRangeIterator(q.index)
	it.Begin()
	last.Finish()
	if !last.Prev() {
		return // Empty index.
	}
	indexLastID := last.LimitID().Prev()
	if it.StartID() != last.StartID() {
		level, ok := it.StartID().CommonAncestorLevel(indexLastID)
		if !ok {
			level = 0
		} else {
			level++
		}
		startID := it.StartID().Parent(level)
		lastID := indexLastID.Parent(level)
		for id := startID; id != lastID; id = id.Next() {
			if id.RangeMax() < it.StartID() {
				continue
			}
			cellFirstID := it.StartID()
			it.Seek(id.RangeMax().Next())
			prev := *it
			prev.Prev()
			q.addInitialRange(cellFirstID, prev.LimitID().Prev())
		}
	}
	q.addInitialRange(it.StartID(), indexLastID)
	// Normalize so q.indexCovering is strictly sorted, deduplicated, and
	// non-overlapping before CellUnionFromIntersection (important when coarse
	// indexed cells span multiple children of the index LCA).
	cu := CellUnion(q.indexCovering)
	cu.Normalize()
	q.indexCovering = cu
}

func (q *ClosestCellQuery) addInitialRange(firstID, lastID CellID) {
	level, ok := firstID.CommonAncestorLevel(lastID)
	if !ok {
		// Unreachable for valid same-face ranges, fall back to face cell.
		level = 0
	}
	q.indexCovering = append(q.indexCovering, firstID.Parent(level))
}

func (q *ClosestCellQuery) processOrEnqueue(id CellID, iter *CellIndexRangeIterator, seek bool) bool {
	if seek {
		iter.Seek(id.RangeMin())
	}
	last := id.RangeMax()
	if iter.Done() || iter.StartID() > last {
		return false // No need to seek to next child.
	}
	// Copy iterator value to probe whether this cell spans at least
	// minRangesToEnqueue range nodes (matching C++ RangeIterator).
	probe := *iter
	if probe.Advance(minRangesToEnqueue-1) && probe.StartID() <= last {
		cell := CellFromCellID(id)
		dist, updated := q.target.updateDistanceToCell(cell, minDistance(q.distanceLimit))
		if updated && (q.searchOpts.region == nil || q.searchOpts.region.IntersectsCell(cell)) {
			d := dist.chordAngle()
			if q.useConservativeCellDist {
				d = cellQuerySubChordAngle(d, q.searchOpts.maxError)
			}
			q.queue.push(cellQueueEntry{distance: d, id: id})
		}
		return true // Seek to next child.
	}
	for !iter.Done() && iter.StartID() <= last {
		q.addRange(iter)
		if q.distanceLimit == 0 {
			return false
		}
		iter.Next()
	}
	return false // No need to seek to next child.
}

func (q *ClosestCellQuery) addRange(rng *CellIndexRangeIterator) {
	for q.contentsIt.StartUnion(rng); !q.contentsIt.Done(); q.contentsIt.Next() {
		q.maybeAddResult(q.contentsIt.CellID(), q.contentsIt.Label())
		if q.distanceLimit == 0 {
			return
		}
	}
}

func (q *ClosestCellQuery) maybeAddResult(cellID CellID, label int32) {
	key := LabelledCell{CellID: cellID, Label: label}
	if q.avoidDuplicates {
		if _, seen := q.testedCells[key]; seen {
			return
		}
		q.testedCells[key] = struct{}{}
	}

	cell := CellFromCellID(cellID)
	dist, updated := q.target.updateDistanceToCell(cell, minDistance(q.distanceLimit))
	if !updated {
		return
	}
	if q.searchOpts.region != nil && !q.searchOpts.region.IntersectsCell(cell) {
		return
	}

	res := ClosestCellQueryResult{
		distance: dist.chordAngle(),
		cellID:   cellID,
		label:    label,
	}
	maxResults := q.searchOpts.maxResults
	if maxResults == 1 {
		q.resultSingleton = res
		q.hasSingleton = true
		q.distanceLimit = cellQuerySubChordAngle(res.distance, q.searchOpts.maxError)
		return
	}
	if maxResults >= maxQueryResults {
		q.results = append(q.results, res)
		return
	}

	// Bounded top-K max-heap (root at index 0 is the worst accepted result).
	if _, dup := q.resultSet[key]; dup {
		return
	}
	if len(q.results) < maxResults {
		q.resultSet[key] = struct{}{}
		q.results = append(q.results, res)
		cellResultHeapSiftUp(q.results, len(q.results)-1)
	} else if res.Less(q.results[0]) {
		evicted := q.results[0]
		delete(q.resultSet, LabelledCell{CellID: evicted.cellID, Label: evicted.label})
		q.resultSet[key] = struct{}{}
		q.results[0] = res
		cellResultHeapSiftDown(q.results, 0)
	} else {
		return
	}
	if len(q.results) == maxResults {
		q.distanceLimit = cellQuerySubChordAngle(q.results[0].distance, q.searchOpts.maxError)
	}
}

func cellResultHeapSiftUp(h []ClosestCellQueryResult, i int) {
	for i > 0 {
		parent := (i - 1) >> 1
		if !h[parent].Less(h[i]) {
			break
		}
		h[parent], h[i] = h[i], h[parent]
		i = parent
	}
}

func cellResultHeapSiftDown(h []ClosestCellQueryResult, i int) {
	n := len(h)
	for {
		left := 2*i + 1
		if left >= n {
			break
		}
		largest := left
		if right := left + 1; right < n && h[left].Less(h[right]) {
			largest = right
		}
		if !h[i].Less(h[largest]) {
			break
		}
		h[i], h[largest] = h[largest], h[i]
		i = largest
	}
}
