# `rsned/geo` Branch & PR Status Tracker

> **Base `master`**: [`6f3754a`](https://github.com/golang/geo/commit/6f3754ae363972288f2fa2b95a830e9154d2a066) — `s2: replace C++ type names with Go type names in comments (#364)`  
> **Fork**: [`rsned/geo`](https://github.com/rsned/geo) | **Upstream**: [`golang/geo`](https://github.com/golang/geo)  
> **Snapshot Date**: 2027-01-01

## Summary

| Category | Count | State |
| :--- | ---: | :--- |
| Merged PRs (`#351`, `#364`) | 2 | Merged into `golang/geo:master` |
| Open PRs `<= 370` (Active Cleanup Wave) | 15 | Cleaned, split, full `/review` passed, `-race` green, pushed to `origin` — **update GitHub titles & bodies** |
| Parked Split-Out Branches from `<= 370` | 30 | Cleaned, `-race` green, pushed to `origin` for safekeeping — **no PRs opened yet** |
| Open PRs `> 370` | 23 | Pushed to `origin` — **pending strict `/review` + split + description pass** |
| Unopened Feature / Perf / CI Branches | 21 | Pushed to `origin` for safekeeping — **no PRs opened yet** |
| **Total Non-`master` Branches in Fork** | **89** | All backed up on `origin` (`github.com/rsned/geo`) |

## Holiday Workflow Checklist

1. **Update GitHub PR titles and bodies** for the 15 cleaned PRs `<= 370` using Section 1 below (GitHub does not auto-sync PR titles/descriptions on force-push).
2. **Land `#352`–`#370`** (hold off on opening any new PRs until `<= 370` is reviewed/merged).
3. **Run the same strict `/review` + split + commit-description pass on Open PRs `> 370`** (`#371`–`#394`).
4. **Promote parked split branches** (Section 2) and **unopened Phase 4/5 branches** (Section 4) in small batches once open PRs drain.

---

## 1. Open PRs `<= 370` — Cleaned, `/review`ed & Pushed (15 PRs)

All 15 branches below are rebased cleanly onto `master` (`6f3754a`), verified with `gofmt -s`, `go vet ./...`, `go test -race ./...` (plus `-benchtime=1x` on `#365`–`#367`), and passed full `/review` (correctness, Go readability, unit-test integrity, commit-message conventions, and small-PR scoping).

| PR | Branch | SHA | Commits | Diffstat | Updated Title | Status / Split Notes |
| :--- | :--- | :--- | ---: | :--- | :--- | :--- |
| [#352](https://github.com/golang/geo/pull/352) | [`fix-loop-area-kahan`](https://github.com/rsned/geo/tree/fix-loop-area-kahan) | `e880e4a` | 1 | 2 files changed, 141 insertions(+), 12 deletions(-) | `s2: use Kahan summation and Remainder in Loop.Area` | Clean; title & body updated |
| [#353](https://github.com/golang/geo/pull/353) | [`fix-precisevector-intersections`](https://github.com/rsned/geo/tree/fix-precisevector-intersections) | `d9c2fd8` | 1 | 2 files changed, 276 insertions(+), 6 deletions(-) | `r3: scale exponents in PreciseVector.Vector to avoid underflow` | Narrowed to `r3.PreciseVector.Vector`; 2 slices parked |
| [#357](https://github.com/golang/geo/pull/357) | [`fix-loop-polygon-validate`](https://github.com/rsned/geo/tree/fix-loop-polygon-validate) | `1ea041e` | 2 | 7 files changed, 493 insertions(+), 36 deletions(-) | `s2: enable crossing and self-intersection checks in Loop and Polygon` | 2 commits (`TestLoopEncodeDecodeFuzzed` prereq + crossing/self-intersection); 1 slice parked |
| [#358](https://github.com/golang/geo/pull/358) | [`fix-chordangle-coords-math`](https://github.com/rsned/geo/tree/fix-chordangle-coords-math) | `78e3912` | 1 | 2 files changed, 58 insertions(+), 2 deletions(-) | `s1: fix ChordAngle.Sub cancellation and MaxAngleError factor` | Narrowed to `s1.ChordAngle`; 4 slices parked |
| [#359](https://github.com/golang/geo/pull/359) | [`fix-lexicon-polyline-alignment`](https://github.com/rsned/geo/tree/fix-lexicon-polyline-alignment) | `3b16a38` | 1 | 2 files changed, 91 insertions(+), 17 deletions(-) | `s2: fix sequenceLexicon hash collisions and idSetLexicon singleton dedup` | Narrowed to lexicons; 1 slice parked |
| [#360](https://github.com/golang/geo/pull/360) | [`fix-edge-query-correctness`](https://github.com/rsned/geo/tree/fix-edge-query-correctness) | `9694e05` | 1 | 3 files changed, 189 insertions(+), 2 deletions(-) | `s2: fix inverted avoidDuplicates check in EdgeQuery.maybeAddResult` | Narrowed to `avoidDuplicates`; 2 slices parked |
| [#361](https://github.com/golang/geo/pull/361) | [`fix-edge-distances-tessellator`](https://github.com/rsned/geo/tree/fix-edge-distances-tessellator) | `750154b` | 1 | 2 files changed, 212 insertions(+), 8 deletions(-) | `s2: add exact and symbolic fallbacks to Point.PointCross` | Narrowed to `Point.PointCross`; 2 slices parked |
| [#362](https://github.com/golang/geo/pull/362) | [`fix-decode-dos-hardening`](https://github.com/rsned/geo/tree/fix-decode-dos-hardening) | `0b4b241` | 1 | 3 files changed, 465 insertions(+), 7 deletions(-) | `s2: enforce vertex budget and loop invariants in Polygon.Decode` | Narrowed to `Polygon.Decode`; 2 slices parked |
| [#363](https://github.com/golang/geo/pull/363) | [`fix-loop-area-and-snappers`](https://github.com/rsned/geo/tree/fix-loop-area-and-snappers) | `b063e82` | 1 | 2 files changed, 25 insertions(+), 4 deletions(-) | `s2: initialize default snap radius in NewCellIDSnapper` | Narrowed to `NewCellIDSnapper`; 1 slice parked |
| [#365](https://github.com/golang/geo/pull/365) | [`bench-phase2a-primitives`](https://github.com/rsned/geo/tree/bench-phase2a-primitives) | `b4068e5` | 1 | 4 files changed, 377 insertions(+), 2 deletions(-) | `r3, s1: add core math benchmarks` | Narrowed to `r3, s1` math benchmarks; 2 `s2` slices parked |
| [#366](https://github.com/golang/geo/pull/366) | [`bench-phase2b-predicates-codecs`](https://github.com/rsned/geo/tree/bench-phase2b-predicates-codecs) | `2b00fbf` | 1 | 1 file changed, 379 insertions(+) | `s2: add geometric predicate benchmarks` | Unstacked off `master`, narrowed to predicates; 3 slices parked |
| [#367](https://github.com/golang/geo/pull/367) | [`bench-phase2c-shapes-queries`](https://github.com/rsned/geo/tree/bench-phase2c-shapes-queries) | `3d2e2fd` | 1 | 3 files changed, 777 insertions(+), 1 deletion(-) | `s2: add Loop, Polygon, and LaxPolygon benchmarks` | Unstacked off `master`, narrowed to Loop/Polygon/LaxPolygon; 3 slices parked |
| [#368](https://github.com/golang/geo/pull/368) | [`fix-predicates-precision`](https://github.com/rsned/geo/tree/fix-predicates-precision) | `20fab85` | 1 | 5 files changed, 286 insertions(+), 20 deletions(-) | `s2: guard predicates and EdgeCrosser against non-finite inputs` | Narrowed to non-finite guards + triage `math.Abs`; 3 slices parked |
| [#369](https://github.com/golang/geo/pull/369) | [`fix-shapeindex-race-and-dos`](https://github.com/rsned/geo/tree/fix-shapeindex-race-and-dos) | `cc6a056` | 1 | 2 files changed, 103 insertions(+), 8 deletions(-) | `s2: skip redundant update pass and defer unlock in ShapeIndex` | Narrowed to `maybeApplyUpdates` + `defer Unlock`; 1 slice parked |
| [#370](https://github.com/golang/geo/pull/370) | [`fix-coverer-crossing-intersect`](https://github.com/rsned/geo/tree/fix-coverer-crossing-intersect) | `2d9d878` | 1 | 2 files changed, 148 insertions(+), 4 deletions(-) | `s2: fix option loss and RangeMin search in normalizeCovering` | Narrowed to `normalizeCovering`; 2 slices parked |

### Updated Titles & Bodies for PRs `<= 370` (Copy-Paste to GitHub)

#### PR #352 — `fix-loop-area-kahan` (`e880e4a`)

- **PR URL**: https://github.com/golang/geo/pull/352
- **Branch**: [`fix-loop-area-kahan`](https://github.com/rsned/geo/tree/fix-loop-area-kahan) (base: `master` (`6f3754a`), 2 files changed, 141 insertions(+), 12 deletions(-))
- **Previous GitHub Title**: ~~`s2: use Kahan-Neumaier summation and Remainder in Loop.Area`~~
- **Updated PR Title**: `s2: use Kahan summation and Remainder in Loop.Area`

**Updated PR Body:**

```text
Loops with many vertices accumulate O(N^2 * eps) rounding error under naive
floating-point summation in the signed-area surface integral, and valid
loops whose unreduced surface integral exceeds 4*pi were clamped to 4*pi or
0 instead of reduced modulo 4*pi.

Switch surface-integral accumulation to branchless Kahan summation, reduce
the signed area modulo 4*pi with math.Remainder before shifting into
[0, 4*pi], and canonicalize -0.0 to +0.0.
```

#### PR #353 — `fix-precisevector-intersections` (`d9c2fd8`)

- **PR URL**: https://github.com/golang/geo/pull/353
- **Branch**: [`fix-precisevector-intersections`](https://github.com/rsned/geo/tree/fix-precisevector-intersections) (base: `master` (`6f3754a`), 2 files changed, 276 insertions(+), 6 deletions(-))
- **Previous GitHub Title**: ~~`Fix PreciseVector underflow and edge intersection symmetry/sign bugs`~~
- **Updated PR Title**: `r3: scale exponents in PreciseVector.Vector to avoid underflow`

**Updated PR Body:**

```text
Converting a PreciseVector directly to float64 before normalizing causes
components with extreme exponents (such as repeated cross products of nearly
parallel vectors) to underflow to zero or overflow to Inf, losing direction.

Scale non-zero finite components relative to the maximum exponent without
mutating the receiver, while preserving a direct fast path for normal-range
components and keeping Inf components intact.
```

#### PR #357 — `fix-loop-polygon-validate` (`1ea041e`)

- **PR URL**: https://github.com/golang/geo/pull/357
- **Branch**: [`fix-loop-polygon-validate`](https://github.com/rsned/geo/tree/fix-loop-polygon-validate) (base: stacked on `fix-loop-encode-decode-fuzzed-test` (`daa20fc`), 7 files changed, 493 insertions(+), 36 deletions(-))
- **Previous GitHub Title**: ~~`Enable self-intersection, crossing, and orientation validation in Loop.Validate and Polygon.Validate`~~
- **Updated PR Title**: `s2: enable crossing and self-intersection checks in Loop and Polygon`
- **Commits in PR**:
  - `daa20fc` `s2: fix TestLoopEncodeDecodeFuzzed to validate Loop roundtrips`
  - `1ea041e` `s2: enable crossing and self-intersection checks in Loop and Polygon`

**Updated PR Body:**

```text
Loop.Validate and Polygon.Validate skipped edge-crossing and
self-intersection checks, allowing self-intersecting loops, duplicate
vertices, shared edges, and vertex-crossing loops to pass validation.

Implement crossing edge-pair visitation over ShapeIndex cells and invoke
self-intersection validation from Loop.Validate and Polygon.Validate.

Includes prerequisite commit fixing TestLoopEncodeDecodeFuzzed so Loop roundtrip tests pass once Loop.Validate checks self-intersections.
```

#### PR #358 — `fix-chordangle-coords-math` (`78e3912`)

- **PR URL**: https://github.com/golang/geo/pull/358
- **Branch**: [`fix-chordangle-coords-math`](https://github.com/rsned/geo/tree/fix-chordangle-coords-math) (base: `master` (`6f3754a`), 2 files changed, 58 insertions(+), 2 deletions(-))
- **Previous GitHub Title**: ~~`Fix ChordAngle, Interval, Rect, ST/IJ, and Metric math edge cases`~~
- **Updated PR Title**: `s1: fix ChordAngle.Sub cancellation and MaxAngleError factor`

**Updated PR Body:**

```text
Subtracting nearly equal ChordAngles with x + y - 2*sqrt(x*y) suffered
catastrophic cancellation (losing precision at 1e-8 and cancelling to zero
at 1e-12), and MaxAngleError underestimated the squared sin() error bound by
using 1.0 instead of 1.5 times machine epsilon.

Compute the difference as (max(0, sqrt(x) - sqrt(y)))^2 and update
MaxAngleError to return 1.5 * machineEpsilon64 * float64(c).
```

#### PR #359 — `fix-lexicon-polyline-alignment` (`3b16a38`)

- **PR URL**: https://github.com/golang/geo/pull/359
- **Branch**: [`fix-lexicon-polyline-alignment`](https://github.com/rsned/geo/tree/fix-lexicon-polyline-alignment) (base: `master` (`6f3754a`), 2 files changed, 91 insertions(+), 17 deletions(-))
- **Previous GitHub Title**: ~~`Fix sequenceLexicon hash collisions, idSetLexicon singleton dedup, and warpPath ordering`~~
- **Updated PR Title**: `s2: fix sequenceLexicon hash collisions and idSetLexicon singleton dedup`

**Updated PR Body:**

```text
Previously, sequenceLexicon keyed entries by a bare 32-bit Adler-32 hash
without checking element equality, so any hash collision silently aliased
distinct sequences to the same ID and corrupted stored data. Replacing the
table with 64-bit FNV-1a hash buckets verified with slices.Equal ensures
distinct sequences always receive distinct IDs while removing binary.Write
reflection overhead.

In idSetLexicon, passing repeated copies of a single value (such as
add(5, 5)) bypassed the initial len(ids) == 1 fast path, stored the
singleton in the backing sequence lexicon, and returned a negative ID (such
as -1) instead of the element itself. Re-checking len(set) == 1 after
deduplication returns the singleton ID directly without allocating a
sequence entry.
```

#### PR #360 — `fix-edge-query-correctness` (`9694e05`)

- **PR URL**: https://github.com/golang/geo/pull/360
- **Branch**: [`fix-edge-query-correctness`](https://github.com/rsned/geo/tree/fix-edge-query-correctness) (base: `master` (`6f3754a`), 3 files changed, 189 insertions(+), 2 deletions(-))
- **Previous GitHub Title**: ~~`Fix EdgeQuery duplicate filtering, spherical distance math, and conservative limits`~~
- **Updated PR Title**: `s2: fix inverted avoidDuplicates check in EdgeQuery.maybeAddResult`

**Updated PR Body:**

```text
When an optimized EdgeQuery ran with MaxResults > 1 and a target that
uses MaxError (such as a ShapeIndex target), maybeAddResult checked for
!ok in an empty testedEdges map and returned early without ever inserting
visited edges. As a result, every candidate edge was silently skipped and
FindEdges returned no results.

Invert the lookup to skip only edges already present in testedEdges and
record each newly visited (shapeID, edgeID) pair so duplicate edges are
filtered without dropping valid matches.
```

#### PR #361 — `fix-edge-distances-tessellator` (`750154b`)

- **PR URL**: https://github.com/golang/geo/pull/361
- **Branch**: [`fix-edge-distances-tessellator`](https://github.com/rsned/geo/tree/fix-edge-distances-tessellator) (base: `master` (`6f3754a`), 2 files changed, 212 insertions(+), 8 deletions(-))
- **Previous GitHub Title**: ~~`Fix PointCross robustness, Project stability, edge-pair max distance, and EdgeTessellator hardening`~~
- **Updated PR Title**: `s2: add exact and symbolic fallbacks to Point.PointCross`

**Updated PR Body:**

```text
PointCross previously relied solely on a double-precision cross product
and only checked for exact equality with the zero vector. For nearly
parallel or antipodal points, floating-point cancellation produced
inaccurate directions or subnormal vectors that underflowed when
normalized, and exact antipodes yielded an arbitrary orthogonal vector
inconsistent with RobustSign.

Enforce the directional accuracy threshold on the fast path, fall back to
arbitrary-precision exponent-scaled arithmetic for nearly collinear
inputs, and apply symbolic perturbation (with a direct fast path for exact
antipodes) when the exact cross product is zero. Non-finite inputs are
guarded before exact arithmetic to avoid big.Float panics.
```

#### PR #362 — `fix-decode-dos-hardening` (`0b4b241`)

- **PR URL**: https://github.com/golang/geo/pull/362
- **Branch**: [`fix-decode-dos-hardening`](https://github.com/rsned/geo/tree/fix-decode-dos-hardening) (base: `master` (`6f3754a`), 3 files changed, 465 insertions(+), 7 deletions(-))
- **Previous GitHub Title**: ~~`Harden Polygon, Loop, PointCompression, and Polyline codecs against DoS and malformed data`~~
- **Updated PR Title**: `s2: enforce vertex budget and loop invariants in Polygon.Decode`

**Updated PR Body:**

```text
Polygon.Decode previously enforced maxEncodedVertices independently per
loop, allowing a multi-loop payload to exceed the total vertex limit by
splitting vertices across many loops. It also trusted the legacy wire
hasHoles flag, retained 0-vertex and empty loops, and accepted invalid
preorder loop depths that could break parent/hole invariants.

Enforce a single cumulative vertex budget across all loops in both
lossless and compressed Polygon decoding, strip empty and 0-vertex loops,
validate preorder loop depth transitions, and recompute hasHoles from the
decoded loop depths.
```

#### PR #363 — `fix-loop-area-and-snappers` (`b063e82`)

- **PR URL**: https://github.com/golang/geo/pull/363
- **Branch**: [`fix-loop-area-and-snappers`](https://github.com/rsned/geo/tree/fix-loop-area-and-snappers) (base: `master` (`6f3754a`), 2 files changed, 25 insertions(+), 4 deletions(-))
- **Previous GitHub Title**: ~~`s2: initialize CellIDSnapper default snapRadius and clamp snapper bounds`~~
- **Updated PR Title**: `s2: initialize default snap radius in NewCellIDSnapper`

**Updated PR Body:**

```text
NewCellIDSnapper previously returned a CellIDSnapper with a zero snap
radius, which violated the Snapper invariant that snapped points move by
at most SnapRadius() and caused MinEdgeVertexSeparation() to divide by
zero and return +Inf.

Delegate NewCellIDSnapper to CellIDSnapperForLevel(MaxLevel) so the
default snapper initializes the minimum snap radius for leaf cells,
matching C++ S2CellIdSnapFunction.
```

#### PR #365 — `bench-phase2a-primitives` (`b4068e5`)

- **PR URL**: https://github.com/golang/geo/pull/365
- **Branch**: [`bench-phase2a-primitives`](https://github.com/rsned/geo/tree/bench-phase2a-primitives) (base: `master` (`6f3754a`), 4 files changed, 377 insertions(+), 2 deletions(-))
- **Previous GitHub Title**: ~~`s1,r3,s2: add 61 core math and primitive benchmarks`~~
- **Updated PR Title**: `r3, s1: add core math benchmarks`

**Updated PR Body:**

```text
Core r3 and s1 primitives sit on hot paths across S2, yet lacked
reproducible performance and allocation baselines for catching regressions.

This change introduces microbenchmarks covering exact r3 vector arithmetic
across unit and near-underflow scales, s1 angle conversions and
normalization, chord-angle operations across small, medium, and near-pi
ranges, and normal and inverted circular intervals.
```

#### PR #366 — `bench-phase2b-predicates-codecs` (`2b00fbf`)

- **PR URL**: https://github.com/golang/geo/pull/366
- **Branch**: [`bench-phase2b-predicates-codecs`](https://github.com/rsned/geo/tree/bench-phase2b-predicates-codecs) (base: `master` (`6f3754a`), 1 file changed, 379 insertions(+))
- **Previous GitHub Title**: ~~`s2: add 28 predicates, edge math, codec, and lexicon benchmarks`~~
- **Updated PR Title**: `s2: add geometric predicate benchmarks`

**Updated PR Body:**

```text
S2's robust geometric predicates cascade through float64 triage, stable
precision, exact arbitrary-precision arithmetic, and symbolic perturbation,
requiring reproducible per-tier latency and allocation baselines to catch
regressions on each path independently.

Benchmark setup uses deterministic local RNGs, bounded rejection loops, and
explicit tier assertions so orientation, distance-comparison, dot-product
sign, and circle-edge ordering benchmarks isolate their intended precision
tier accurately.
```

#### PR #367 — `bench-phase2c-shapes-queries` (`3d2e2fd`)

- **PR URL**: https://github.com/golang/geo/pull/367
- **Branch**: [`bench-phase2c-shapes-queries`](https://github.com/rsned/geo/tree/bench-phase2c-shapes-queries) (base: `master` (`6f3754a`), 3 files changed, 777 insertions(+), 1 deletion(-))
- **Previous GitHub Title**: ~~`s2: add 57 shape, index, query, coverer, and s2intersect benchmarks`~~
- **Updated PR Title**: `s2: add Loop, Polygon, and LaxPolygon benchmarks`

**Updated PR Body:**

```text
Core shape operations on Loop, Polygon, and LaxPolygon lacked baseline
performance coverage for tracking latency and allocation regressions across
vertex counts, loop nesting, and spatial relations. This change benchmarks
loop construction, validation, area, containment, and boundary relations;
polygon construction, validation, covering, containment, intersection, and
complement queries; and lax polygon construction and edge/chain accessors.

Multi-loop polygon fixtures validate loop nesting during setup and pre-build
both polygon and per-loop ShapeIndexes before entering the timed loop.
```

#### PR #368 — `fix-predicates-precision` (`20fab85`)

- **PR URL**: https://github.com/golang/geo/pull/368
- **Branch**: [`fix-predicates-precision`](https://github.com/rsned/geo/tree/fix-predicates-precision) (base: `master` (`6f3754a`), 5 files changed, 286 insertions(+), 20 deletions(-))
- **Previous GitHub Title**: ~~`Fix predicate error bounds, NaN panics, and CompareDistance fast path`~~
- **Updated PR Title**: `s2: guard predicates and EdgeCrosser against non-finite inputs`

**Updated PR Body:**

```text
Passing NaN or infinite coordinates or chord angles to S2 predicates
previously panicked in math/big.Float on the exact fallback path,
returned spurious signs in triage fast paths (including negative error
bounds and negative chord angles bypassing infinity checks in
CompareDistance, broken RobustSign cyclic invariance for infinite
inputs, and -1 for NaN in SignDotProd), or reported false crossings when
a non-finite edge shared a finite vertex in EdgeCrosser or OrderedCCW.

Keep CompareDistance triage error bounds non-negative and limit the
sin^2 fast path to non-negative chord angles, reject non-finite triage
results, and check for non-finite inputs before exact arithmetic,
shared-vertex crossing checks, or OrderedCCW so predicates return
consistent fallback results without panicking.
```

#### PR #369 — `fix-shapeindex-race-and-dos` (`cc6a056`)

- **PR URL**: https://github.com/golang/geo/pull/369
- **Branch**: [`fix-shapeindex-race-and-dos`](https://github.com/rsned/geo/tree/fix-shapeindex-race-and-dos) (base: `master` (`6f3754a`), 2 files changed, 103 insertions(+), 8 deletions(-))
- **Previous GitHub Title**: ~~`Fix ShapeIndex concurrent lazy-build race and add linear-space DoS guard`~~
- **Updated PR Title**: `s2: skip redundant update pass and defer unlock in ShapeIndex`

**Updated PR Body:**

```text
When multiple goroutines concurrently queried an unbuilt ShapeIndex and
observed a stale status before acquiring the mutex, each waiting caller
ran the update pass again after the first caller finished, performing
redundant lock-held work and allocations. In addition, a panic inside a
custom Shape during an update left the mutex permanently locked.

Recheck the index freshness after acquiring the mutex so pending updates
are applied once per modification cycle, and defer releasing the mutex
so a panic during index construction cannot deadlock subsequent callers.
```

#### PR #370 — `fix-coverer-crossing-intersect` (`2d9d878`)

- **PR URL**: https://github.com/golang/geo/pull/370
- **Branch**: [`fix-coverer-crossing-intersect`](https://github.com/rsned/geo/tree/fix-coverer-crossing-intersect) (base: `master` (`6f3754a`), 2 files changed, 148 insertions(+), 4 deletions(-))
- **Previous GitHub Title**: ~~`Fix RegionCoverer, CrossingEdgeQuery, and s2intersect correctness bugs`~~
- **Updated PR Title**: `s2: fix option loss and RangeMin search in normalizeCovering`

**Updated PR Body:**

```text
When normalizeCovering fell back to recomputing a large covering, it
constructed a default RegionCoverer, discarding the caller's level and
cell-count constraints and passing a potentially denormalized CellUnion
to Covering. Separately, replaceCellsWithAncestor excluded leaf cells
at the ancestor's lower range boundary and wrote back into the input
slice in place, dropping matching boundary cells or corrupting adjacent
entries.

Recompute the fallback covering using a normalized union and the
coverer's configured options, and include lower-boundary descendants
safely when replacing descendants with their ancestor.
```

---

## 2. Parked Split-Out Branches from `<= 370` (30 Branches — Saved on Fork, No PRs Yet)

Every slice split out of `#353`–`#370` was cleaned, fixed, `-race` verified, and pushed to `origin` (`rsned/geo`) for safekeeping. Do not open PRs for these until `<= 370` is sorted out.

| Split From | Branch | SHA | Base | Diffstat | Ready Title | Notes |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| #353 | [`fix-edge-crossings-symmetry`](https://github.com/rsned/geo/tree/fix-edge-crossings-symmetry) | `4dfb3dd` | stacked on `fix-precisevector-intersections` (`d9c2fd8`) | 2 files changed, 359 insertions(+), 74 deletions(-) | `s2: fix intersection antipode sign, symmetry, and collinear fallback` | Wait for `#353` merge (stacked on `#353`), then open PR |
| #353 | [`cleanup-rounding-epsilon`](https://github.com/rsned/geo/tree/cleanup-rounding-epsilon) | `5f3764f` | `master` (`6f3754a`) | 3 files changed, 2 insertions(+), 84 deletions(-) | `s2: replace roundingEpsilon with unitRoundoff64` | Standalone off `master`; ready to open after `<= 370` |
| #357 | [`fix-loop-encode-decode-fuzzed-test`](https://github.com/rsned/geo/tree/fix-loop-encode-decode-fuzzed-test) | `daa20fc` | `master` (`6f3754a`) | 1 file changed, 17 insertions(+), 15 deletions(-) | `s2: fix TestLoopEncodeDecodeFuzzed to validate Loop roundtrips` | Included as parent commit of `#357` (or can merge first independently) |
| #357 | [`fix-polygon-oriented-loop-validation`](https://github.com/rsned/geo/tree/fix-polygon-oriented-loop-validation) | `5d87215` | `master` (`6f3754a`) | 2 files changed, 74 insertions(+), 4 deletions(-) | `s2: report inconsistent loop orientations in PolygonFromOrientedLoops` | Standalone off `master`; ready to open after `<= 370` |
| #358 | [`fix-r2-rect-from-points-empty`](https://github.com/rsned/geo/tree/fix-r2-rect-from-points-empty) | `e560553` | `master` (`6f3754a`) | 2 files changed, 4 insertions(+), 1 deletion(-) | `r2: return EmptyRect from RectFromPoints with no arguments` | Standalone off `master`; ready to open after `<= 370` |
| #358 | [`fix-s1-interval-addpoint-nan`](https://github.com/rsned/geo/tree/fix-s1-interval-addpoint-nan) | `a3bc26a` | `master` (`6f3754a`) | 2 files changed, 7 insertions(+), 2 deletions(-) | `s1: ignore NaN and out-of-range values in Interval.AddPoint` | Standalone off `master`; ready to open after `<= 370` |
| #358 | [`fix-s2-stuv-rounding-clamp`](https://github.com/rsned/geo/tree/fix-s2-stuv-rounding-clamp) | `373b94b` | `master` (`6f3754a`) | 2 files changed, 75 insertions(+), 8 deletions(-) | `s2: fix rounding and non-finite clamping in stToSiTi and stToIJ` | Standalone off `master`; ready to open after `<= 370` |
| #358 | [`fix-s2-metric-level-bounds`](https://github.com/rsned/geo/tree/fix-s2-metric-level-bounds) | `0139453` | `master` (`6f3754a`) | 2 files changed, 51 insertions(+), 3 deletions(-) | `s2: guard non-positive, NaN, and underflow in Metric level methods` | Standalone off `master`; ready to open after `<= 370` |
| #359 | [`fix-polyline-alignment-warppath`](https://github.com/rsned/geo/tree/fix-polyline-alignment-warppath) | `124930a` | `master` (`6f3754a`) | 2 files changed, 6 insertions(+), 1 deletion(-) | `s2: reverse warpPath before returning from dynamicTimewarp` | Standalone off `master`; ready to open after `<= 370` |
| #360 | [`fix-distance-targets-chordangle-math`](https://github.com/rsned/geo/tree/fix-distance-targets-chordangle-math) | `a637ace` | `master` (`6f3754a`) | 4 files changed, 141 insertions(+), 3 deletions(-) | `s2: use spherical ChordAngle arithmetic in minDistance and maxDistance` | Standalone off `master`; ready to open after `<= 370` |
| #360 | [`fix-edge-query-conservative-limits`](https://github.com/rsned/geo/tree/fix-edge-query-conservative-limits) | `2074823` | `master` (`6f3754a`) | 4 files changed, 108 insertions(+), 5 deletions(-) | `s2: include boundary distances in conservative EdgeQuery limits` | Standalone off `master`; ready to open after `<= 370` |
| #361 | [`fix-edge-distances-project`](https://github.com/rsned/geo/tree/fix-edge-distances-project) | `c8cb087` | stacked on `fix-edge-distances-tessellator` (`750154b`) | 2 files changed, 102 insertions(+), 8 deletions(-) | `s2: stabilize Project and handle shared vertices in edge-pair distances` | Wait for `#361` merge (stacked on `#361`), then open PR |
| #361 | [`fix-edge-tessellator-hardening`](https://github.com/rsned/geo/tree/fix-edge-tessellator-hardening) | `b354d0b` | `master` (`6f3754a`) | 2 files changed, 263 insertions(+), 20 deletions(-) | `s2: harden EdgeTessellator against NaN, antipodes, and deep recursion` | Standalone off `master`; ready to open after `<= 370` |
| #362 | [`fix-pointcompression-decode-bounds`](https://github.com/rsned/geo/tree/fix-pointcompression-decode-bounds) | `a2aa389` | `master` (`6f3754a`) | 2 files changed, 75 insertions(+) | `s2: validate level and coordinate bounds in decodePointsCompressed` | Standalone off `master`; ready to open after `<= 370` |
| #362 | [`fix-polyline-encode-limits`](https://github.com/rsned/geo/tree/fix-polyline-encode-limits) | `601d1d8` | `master` (`6f3754a`) | 2 files changed, 104 insertions(+), 2 deletions(-) | `s2: enforce maxEncodedVertices and preserve encoder errors in Polyline` | Standalone off `master`; ready to open after `<= 370` |
| #363 | [`fix-snapper-constructor-clamping`](https://github.com/rsned/geo/tree/fix-snapper-constructor-clamping) | `86069ac` | `master` (`6f3754a`) | 2 files changed, 59 insertions(+), 2 deletions(-) | `s2: clamp out-of-range level and exponent in snapper constructors` | Standalone off `master`; ready to open after `<= 370` |
| #365 | [`bench-s2-coords-cells`](https://github.com/rsned/geo/tree/bench-s2-coords-cells) | `682fc3f` | `master` (`6f3754a`) | 4 files changed, 452 insertions(+) | `s2: add coordinate, CellID, and Cell benchmarks` | Standalone off `master`; ready to open after `<= 370` |
| #365 | [`bench-s2-region-primitives`](https://github.com/rsned/geo/tree/bench-s2-region-primitives) | `f5bd373` | `master` (`6f3754a`) | 4 files changed, 457 insertions(+), 3 deletions(-) | `s2: add CellUnion, Cap, and Rect benchmarks` | Standalone off `master`; ready to open after `<= 370` |
| #366 | [`bench-s2-edge-crosser-clipping`](https://github.com/rsned/geo/tree/bench-s2-edge-crosser-clipping) | `2b37746` | `master` (`6f3754a`) | 2 files changed, 382 insertions(+) | `s2: add EdgeCrosser and edge clipping benchmarks` | Standalone off `master`; ready to open after `<= 370` |
| #366 | [`bench-s2-edge-crossings-distances`](https://github.com/rsned/geo/tree/bench-s2-edge-crossings-distances) | `6af08ca` | `master` (`6f3754a`) | 2 files changed, 303 insertions(+) | `s2: add edge intersection and distance benchmarks` | Standalone off `master`; ready to open after `<= 370` |
| #366 | [`bench-s2-codecs-lexicons`](https://github.com/rsned/geo/tree/bench-s2-codecs-lexicons) | `1bfca03` | `master` (`6f3754a`) | 3 files changed, 349 insertions(+), 2 deletions(-) | `s2: add codec, point compression, and lexicon benchmarks` | Standalone off `master`; ready to open after `<= 370` |
| #367 | [`bench-s2-polyline-point-crossing-queries`](https://github.com/rsned/geo/tree/bench-s2-polyline-point-crossing-queries) | `59998e8` | `master` (`6f3754a`) | 4 files changed, 368 insertions(+) | `s2: add Polyline, ContainsPointQuery, and CrossingEdgeQuery benchmarks` | Standalone off `master`; ready to open after `<= 370` |
| #367 | [`bench-s2-indexes-coverer`](https://github.com/rsned/geo/tree/bench-s2-indexes-coverer) | `1887b85` | `master` (`6f3754a`) | 4 files changed, 341 insertions(+), 1 deletion(-) | `s2: add ShapeIndex, CellIndex, and RegionCoverer benchmarks` | Standalone off `master`; ready to open after `<= 370` |
| #367 | [`bench-s2-edge-query`](https://github.com/rsned/geo/tree/bench-s2-edge-query) | `d252be1` | `master` (`6f3754a`) | 3 files changed, 579 insertions(+), 110 deletions(-) | `s2: add ClosestEdgeQuery and FurthestEdgeQuery benchmarks` | Standalone off `master`; note dependency on `#360` for `avoidDuplicates` |
| #368 | [`fix-predicates-triage-error-abs`](https://github.com/rsned/geo/tree/fix-predicates-triage-error-abs) | `eb2d182` | `master` (`6f3754a`) | 2 files changed, 53 insertions(+), 2 deletions(-) | `s2: take absolute value in triage distance error bounds` | Prod `math.Abs` lines already folded into `#368`; rebase after `#368` if obtuse-angle tests still desired |
| #368 | [`fix-predicates-max-determinant-error`](https://github.com/rsned/geo/tree/fix-predicates-max-determinant-error) | `90ace8e` | `master` (`6f3754a`) | 2 files changed, 54 insertions(+), 8 deletions(-) | `s2: double maxDeterminantError for unnormalized vectors` | Standalone off `master`; ready to open after `<= 370` |
| #368 | [`fix-predicates-comparedistance-fastpath`](https://github.com/rsned/geo/tree/fix-predicates-comparedistance-fastpath) | `d6d3058` | `master` (`6f3754a`) | 2 files changed, 36 insertions(+) | `s2: short-circuit CompareDistance for zero distance on equal points` | Standalone off `master`; ready to open after `<= 370` |
| #369 | [`fix-shapeindex-linear-space`](https://github.com/rsned/geo/tree/fix-shapeindex-linear-space) | `682e519` | `master` (`6f3754a`) | 2 files changed, 120 insertions(+), 15 deletions(-) | `shapeindex: enforce minShortEdgeFraction in makeIndexCell` | Fix subject prefix `shapeindex:` -> `s2:` before opening PR |
| #370 | [`fix-crossing-edge-query`](https://github.com/rsned/geo/tree/fix-crossing-edge-query) | `e8ebe6e` | `master` (`6f3754a`) | 2 files changed, 124 insertions(+), 16 deletions(-) | `s2: fix CrossingEdgeQuery shape lookup and getCells padding` | Standalone off `master`; ready to open after `<= 370` |
| #370 | [`fix-s2intersect-ordering-and-clone`](https://github.com/rsned/geo/tree/fix-s2intersect-ordering-and-clone) | `3662fbd` | `master` (`6f3754a`) | 2 files changed, 115 insertions(+), 5 deletions(-) | `s2intersect: fix collapseLimits ordering and clone input CellUnions` | Standalone off `master`; ready to open after `<= 370` |

### Ready Titles & Bodies for Parked Split-Out Branches

<details>
<summary><strong><code>fix-edge-crossings-symmetry</code></strong> (from #353, <code>4dfb3dd</code>) — s2: fix intersection antipode sign, symmetry, and collinear fallback</summary>

- **Branch**: [`fix-edge-crossings-symmetry`](https://github.com/rsned/geo/tree/fix-edge-crossings-symmetry)
- **Base**: stacked on `fix-precisevector-intersections` (`d9c2fd8`) | **Diffstat**: 2 files changed, 359 insertions(+), 74 deletions(-)
- **Notes**: Wait for `#353` merge (stacked on `#353`), then open PR
- **Title**: `s2: fix intersection antipode sign, symmetry, and collinear fallback`

```text
Edge intersection could return the antipode on nearly antipodal inputs,
depend on argument order when edge lengths tie or edges are collinear, and
produce non-unit or zero normals on subnormal or antipodal cross products.

Enforce intersection sign directly in both the stable and exact paths, fix
tie-breaking to compare second endpoints instead of repeating b0, restore
the smallest-normal norm-squared underflow guard, select the
lexicographically smallest interior collinear endpoint with normalized
symbolic fallback normals, and remove the broken vertex-sum sign flip.
```
</details>

<details>
<summary><strong><code>cleanup-rounding-epsilon</code></strong> (from #353, <code>5f3764f</code>) — s2: replace roundingEpsilon with unitRoundoff64</summary>

- **Branch**: [`cleanup-rounding-epsilon`](https://github.com/rsned/geo/tree/cleanup-rounding-epsilon)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 3 files changed, 2 insertions(+), 84 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: replace roundingEpsilon with unitRoundoff64`

```text
Edge intersection error bounds boxed a float64 into an interface on every
call to compute 2^-53 at runtime, duplicating the compile-time
unitRoundoff64 constant.

Use unitRoundoff64 directly for float64 rounding error bounds and remove
the now-unused roundingEpsilon and epsilonForDigits helpers.
```
</details>

<details>
<summary><strong><code>fix-loop-encode-decode-fuzzed-test</code></strong> (from #357, <code>daa20fc</code>) — s2: fix TestLoopEncodeDecodeFuzzed to validate Loop roundtrips</summary>

- **Branch**: [`fix-loop-encode-decode-fuzzed-test`](https://github.com/rsned/geo/tree/fix-loop-encode-decode-fuzzed-test)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 1 file changed, 17 insertions(+), 15 deletions(-)
- **Notes**: Included as parent commit of `#357` (or can merge first independently)
- **Title**: `s2: fix TestLoopEncodeDecodeFuzzed to validate Loop roundtrips`

```text
TestLoopEncodeDecodeFuzzed generated random self-intersecting loops,
encoded a Polygon while decoding into a Loop, and silently skipped every
decode failure via continue, leaving fuzzed Loop serialization untested and
breaking once Loop.Validate checks for self-intersections.

Generate valid regular loops, encode and decode them directly as Loops,
fail on decode errors, and verify vertices, origin containment, depth, and
bounding rect roundtrip accurately.
```
</details>

<details>
<summary><strong><code>fix-polygon-oriented-loop-validation</code></strong> (from #357, <code>5d87215</code>) — s2: report inconsistent loop orientations in PolygonFromOrientedLoops</summary>

- **Branch**: [`fix-polygon-oriented-loop-validation`](https://github.com/rsned/geo/tree/fix-polygon-oriented-loop-validation)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 74 insertions(+), 4 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: report inconsistent loop orientations in PolygonFromOrientedLoops`

```text
PolygonFromOrientedLoops normalized input loops and built the nesting
hierarchy without checking whether each loop's original orientation matched
its resulting shell or hole depth, so callers passing concentric loops with
conflicting orientations passed Polygon.Validate silently.

Track whether any loop was inverted inconsistently with its shell/hole
status in PolygonFromOrientedLoops and return an error from Polygon.Validate
when inconsistent loop orientations are detected.
```
</details>

<details>
<summary><strong><code>fix-r2-rect-from-points-empty</code></strong> (from #358, <code>e560553</code>) — r2: return EmptyRect from RectFromPoints with no arguments</summary>

- **Branch**: [`fix-r2-rect-from-points-empty`](https://github.com/rsned/geo/tree/fix-r2-rect-from-points-empty)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 4 insertions(+), 1 deletion(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `r2: return EmptyRect from RectFromPoints with no arguments`

```text
Calling RectFromPoints with zero arguments returned the zero-value Rect{},
which represents the degenerate point (0, 0) instead of an empty rectangle,
causing subsequent AddPoint or Union calls to spuriously include the origin.

Return EmptyRect() when no points are provided.
```
</details>

<details>
<summary><strong><code>fix-s1-interval-addpoint-nan</code></strong> (from #358, <code>a3bc26a</code>) — s1: ignore NaN and out-of-range values in Interval.AddPoint</summary>

- **Branch**: [`fix-s1-interval-addpoint-nan`](https://github.com/rsned/geo/tree/fix-s1-interval-addpoint-nan)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 7 insertions(+), 2 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s1: ignore NaN and out-of-range values in Interval.AddPoint`

```text
Checking math.Abs(p) > math.Pi evaluated to false when p was NaN, allowing
NaN to corrupt the interval endpoints instead of leaving the interval
unchanged.

Reject inputs where !(math.Abs(p) <= math.Pi) so NaN, +/-Inf, and angles
outside [-pi, pi] are ignored consistently.
```
</details>

<details>
<summary><strong><code>fix-s2-stuv-rounding-clamp</code></strong> (from #358, <code>373b94b</code>) — s2: fix rounding and non-finite clamping in stToSiTi and stToIJ</summary>

- **Branch**: [`fix-s2-stuv-rounding-clamp`](https://github.com/rsned/geo/tree/fix-s2-stuv-rounding-clamp)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 75 insertions(+), 8 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: fix rounding and non-finite clamping in stToSiTi and stToIJ`

```text
stToSiTi rounded via +/-0.5 and cast directly to uint32, which misrounded
values just below 0.5/maxSiTi and invoked architecture-dependent negative
float-to-uint32 conversion. stToIJ cast math.Floor(MaxSize*s) to int before
clamping, which is undefined for NaN and +/-Inf inputs.

Round stToSiTi with math.Round and convert through int64 before uint32, and
clamp non-positive, NaN, and >=1 inputs in float64 before converting to int
in stToIJ.
```
</details>

<details>
<summary><strong><code>fix-s2-metric-level-bounds</code></strong> (from #358, <code>0139453</code>) — s2: guard non-positive, NaN, and underflow in Metric level methods</summary>

- **Branch**: [`fix-s2-metric-level-bounds`](https://github.com/rsned/geo/tree/fix-s2-metric-level-bounds)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 51 insertions(+), 3 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: guard non-positive, NaN, and underflow in Metric level methods`

```text
MinLevel only checked val < 0 and MaxLevel checked val <= 0, so zero, NaN,
or tiny positive values whose quotient val/m.Deriv underflowed to zero
passed 0 or NaN into math.Ilogb and returned wrong or overflowed levels.

Guard MinLevel with !(q > 0) on the quotient q = val / m.Deriv and MaxLevel
with !(val > 0) so non-positive, NaN, and underflowing inputs consistently
return MaxLevel.
```
</details>

<details>
<summary><strong><code>fix-polyline-alignment-warppath</code></strong> (from #359, <code>124930a</code>) — s2: reverse warpPath before returning from dynamicTimewarp</summary>

- **Branch**: [`fix-polyline-alignment-warppath`](https://github.com/rsned/geo/tree/fix-polyline-alignment-warppath)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 6 insertions(+), 1 deletion(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: reverse warpPath before returning from dynamicTimewarp`

```text
dynamicTimewarp backtracks through the dynamic programming cost table from
(rows-1, cols-1) down to (0, 0), appending pairs in reverse order. Because
the final reversal was omitted, callers received a backwards vertex
alignment path starting at the polyline endpoints instead of the origins.

Reversing warpPath before returning restores forward (0, 0)-to-(end, end)
ordering so exact vertex alignment paths match the expected vertex sequence.
```
</details>

<details>
<summary><strong><code>fix-distance-targets-chordangle-math</code></strong> (from #360, <code>a637ace</code>) — s2: use spherical ChordAngle arithmetic in minDistance and maxDistance</summary>

- **Branch**: [`fix-distance-targets-chordangle-math`](https://github.com/rsned/geo/tree/fix-distance-targets-chordangle-math)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 4 files changed, 141 insertions(+), 3 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: use spherical ChordAngle arithmetic in minDistance and maxDistance`

```text
ChordAngle represents squared chord length (4*sin^2(theta/2)), which is
nonlinear in angle. Performing raw floating-point subtraction or addition
directly on ChordAngle values distorted distance adjustments in
minDistance.sub, maxDistance.sub, and maxDistance.chordAngleBound,
producing inaccurate pruning bounds and mishandling negative or infinite
sentinel values.

Switch these methods to spherical s1.ChordAngle.Sub and Add with explicit
guards for negative and infinite operands so distance limits and error
margins preserve true angular arithmetic.
```
</details>

<details>
<summary><strong><code>fix-edge-query-conservative-limits</code></strong> (from #360, <code>2074823</code>) — s2: include boundary distances in conservative EdgeQuery limits</summary>

- **Branch**: [`fix-edge-query-conservative-limits`](https://github.com/rsned/geo/tree/fix-edge-query-conservative-limits)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 4 files changed, 108 insertions(+), 5 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: include boundary distances in conservative EdgeQuery limits`

```text
Conservative distance checks delegate to strict inequality comparisons
(IsDistanceLess and IsDistanceGreater) after expanding the limit by the
distance error margin. At boundary values where Expanded clamps to the same
endpoint (StraightChordAngle for closest queries and 0 for furthest
queries), edges at that exact distance failed the strict comparison and
were omitted.

Append Successor for closest conservative limits and Predecessor for
furthest conservative limits so exact boundary distances are included
while preserving special-value behavior for NegativeChordAngle and
InfChordAngle.
```
</details>

<details>
<summary><strong><code>fix-edge-distances-project</code></strong> (from #361, <code>c8cb087</code>) — s2: stabilize Project and handle shared vertices in edge-pair distances</summary>

- **Branch**: [`fix-edge-distances-project`](https://github.com/rsned/geo/tree/fix-edge-distances-project)
- **Base**: stacked on `fix-edge-distances-tessellator` (`750154b`) | **Diffstat**: 2 files changed, 102 insertions(+), 8 deletions(-)
- **Notes**: Wait for `#361` merge (stacked on `#361`), then open PR
- **Title**: `s2: stabilize Project and handle shared vertices in edge-pair distances`

```text
Project previously computed x - aXb*(x.Dot(aXb)/aXb.Norm2()) and checked
segment bounds with non-robust Sign. On very short edges or when x lay
near the pole of the great circle through AB, floating-point underflow and
cancellation produced NaN or non-unit vectors, and Sign could misclassify
interior points. Short-circuiting exact endpoints, normalizing the edge
normal first, projecting via n.PointCross(x).Cross(n), and testing bounds
with RobustSign keeps projected points finite and unit-length.

In updateEdgePairMinDistance and updateEdgePairMaxDistance, checking
CrossingSign == Cross ignored MaybeCross (shared vertices). When two
edges shared a vertex or antipodal vertex whose squared norm was slightly
below 1, the fallback vertex-distance calculation could miss exact 0 or
StraightChordAngle. Treating CrossingSign != DoNotCross as an intersection
returns exact 0 and StraightChordAngle for shared and antipodal vertices.
```
</details>

<details>
<summary><strong><code>fix-edge-tessellator-hardening</code></strong> (from #361, <code>b354d0b</code>) — s2: harden EdgeTessellator against NaN, antipodes, and deep recursion</summary>

- **Branch**: [`fix-edge-tessellator-hardening`](https://github.com/rsned/geo/tree/fix-edge-tessellator-hardening)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 263 insertions(+), 20 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: harden EdgeTessellator against NaN, antipodes, and deep recursion`

```text
EdgeTessellator could loop indefinitely, overflow the call stack, or
produce invalid vertices on degenerate inputs: a NaN tolerance bypassed
minTessellationTolerance clamping, near-antipodal endpoints caused (a+b)
cancellation and normalization underflow, NaN or adjacent-ULP midpoints
prevented termination, and huge projected coordinates caused wrapping
precision loss or deep recursion in AppendUnprojected.

Clamp non-finite tolerances, use NaN-safe comparisons throughout, fall
back to Interpolate near antipodes while allowing finite Mercator edges
that cross a pole to keep tessellating, reduce wrapped coordinates before
unprojecting, and replace recursive AppendUnprojected subdivision with an
iterative work stack.
```
</details>

<details>
<summary><strong><code>fix-pointcompression-decode-bounds</code></strong> (from #362, <code>a2aa389</code>) — s2: validate level and coordinate bounds in decodePointsCompressed</summary>

- **Branch**: [`fix-pointcompression-decode-bounds`](https://github.com/rsned/geo/tree/fix-pointcompression-decode-bounds)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 75 insertions(+)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: validate level and coordinate bounds in decodePointsCompressed`

```text
decodePointsCompressed previously did not check that level fell within
[0, MaxLevel] or that decoded (pi, qi) coordinates fell within
[0, 1<<level). Out-of-range levels caused invalid bit shifts, and
malformed first-point bytes or negative derivative wraparounds produced
out-of-bounds ST coordinates and corrupted points instead of returning a
decode error.

Validate level before decoding and reject any decoded (pi, qi) coordinate
outside [0, 1<<level).
```
</details>

<details>
<summary><strong><code>fix-polyline-encode-limits</code></strong> (from #362, <code>601d1d8</code>) — s2: enforce maxEncodedVertices and preserve encoder errors in Polyline</summary>

- **Branch**: [`fix-polyline-encode-limits`](https://github.com/rsned/geo/tree/fix-polyline-encode-limits)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 104 insertions(+), 2 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: enforce maxEncodedVertices and preserve encoder errors in Polyline`

```text
Lossless Polyline encoding did not enforce maxEncodedVertices, allowing
encoders to emit payloads that Polyline.Decode would reject. In addition,
compressed Polyline encoding checked len(p) > maxEncodedVertices without
first checking e.err != nil, which could overwrite an earlier encoder
error or continue writing after a prior failure.

Return early when e.err != nil and enforce maxEncodedVertices consistently
in both lossless and compressed Polyline encoding.
```
</details>

<details>
<summary><strong><code>fix-snapper-constructor-clamping</code></strong> (from #363, <code>86069ac</code>) — s2: clamp out-of-range level and exponent in snapper constructors</summary>

- **Branch**: [`fix-snapper-constructor-clamping`](https://github.com/rsned/geo/tree/fix-snapper-constructor-clamping)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 59 insertions(+), 2 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: clamp out-of-range level and exponent in snapper constructors`

```text
Passing out-of-range levels to CellIDSnapperForLevel or out-of-range
exponents to NewIntLatLngSnapper previously produced invalid scale factors,
zero or infinite snap radii, and bogus or panicking SnapPoint results.

Clamp level to [0, MaxLevel] in CellIDSnapperForLevel and exponent to
[0, 10] in NewIntLatLngSnapper so both constructors always produce valid
snappers whose SnapPoint results stay within SnapRadius().
```
</details>

<details>
<summary><strong><code>bench-s2-coords-cells</code></strong> (from #365, <code>682fc3f</code>) — s2: add coordinate, CellID, and Cell benchmarks</summary>

- **Branch**: [`bench-s2-coords-cells`](https://github.com/rsned/geo/tree/bench-s2-coords-cells)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 4 files changed, 452 insertions(+)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: add coordinate, CellID, and Cell benchmarks`

```text
Add microbenchmarks covering face/ST/UV/IJ coordinate projections,
LatLng conversions and normalization, CellID decoding and token/ancestor
operations, and Cell construction, containment, bounding, and distance
calculations.

Inputs use deterministic local RNGs and balanced hit/miss or same-face
distributions so hot paths are exercised consistently.
```
</details>

<details>
<summary><strong><code>bench-s2-region-primitives</code></strong> (from #365, <code>f5bd373</code>) — s2: add CellUnion, Cap, and Rect benchmarks</summary>

- **Branch**: [`bench-s2-region-primitives`](https://github.com/rsned/geo/tree/bench-s2-region-primitives)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 4 files changed, 457 insertions(+), 3 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: add CellUnion, Cap, and Rect benchmarks`

```text
Add microbenchmarks for CellUnion normalization, denormalization,
intersection, containment, and radius expansion, along with Cap, Rect,
and RectBounder operations.

BenchmarkCellUnionFromRange is split into span=narrow, span=medium, and
span=full sub-benchmarks (renaming the previous top-level full-sphere
benchmark) using half-open [begin, end) ranges. Setup helpers use
deterministic local RNGs and boundary/overlap-aware sampling so core
code paths are exercised rather than trivially rejected.
```
</details>

<details>
<summary><strong><code>bench-s2-edge-crosser-clipping</code></strong> (from #366, <code>2b37746</code>) — s2: add EdgeCrosser and edge clipping benchmarks</summary>

- **Branch**: [`bench-s2-edge-crosser-clipping`](https://github.com/rsned/geo/tree/bench-s2-edge-crosser-clipping)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 382 insertions(+)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: add EdgeCrosser and edge clipping benchmarks`

```text
Add microbenchmarks for EdgeCrosser and ChainEdgeCrosser construction,
crossing sign checks across chain and disconnected edges, and 2D/3D
edge clipping and face segmentation.

Inputs use deterministic local RNGs and assert target clipping and
early-rejection branches during setup.
```
</details>

<details>
<summary><strong><code>bench-s2-edge-crossings-distances</code></strong> (from #366, <code>6af08ca</code>) — s2: add edge intersection and distance benchmarks</summary>

- **Branch**: [`bench-s2-edge-crossings-distances`](https://github.com/rsned/geo/tree/bench-s2-edge-crossings-distances)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 303 insertions(+)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: add edge intersection and distance benchmarks`

```text
Add microbenchmarks covering edge intersection across float64 stable,
near-parallel exact, and collinear symbolic tiers, along with segment
distance, projection, interpolation, and edge-pair closest points.

Setup helpers use deterministic local RNGs and bounded rejection loops.
```
</details>

<details>
<summary><strong><code>bench-s2-codecs-lexicons</code></strong> (from #366, <code>1bfca03</code>) — s2: add codec, point compression, and lexicon benchmarks</summary>

- **Branch**: [`bench-s2-codecs-lexicons`](https://github.com/rsned/geo/tree/bench-s2-codecs-lexicons)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 3 files changed, 349 insertions(+), 2 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: add codec, point compression, and lexicon benchmarks`

```text
Add microbenchmarks covering binary encoding and decoding across s2
types (including lossless and compressed polygons), snapped point
compression and decompression across vertex counts and cell levels,
and SequenceLexicon and IDSetLexicon insertion and lookup paths.

Snapped-point inputs follow a multi-turn spiral spaced above the target
cell width to avoid delta=(0,0) collapse at coarse levels, and all
setup paths are self-contained with deterministic local RNGs.
```
</details>

<details>
<summary><strong><code>bench-s2-polyline-point-crossing-queries</code></strong> (from #367, <code>59998e8</code>) — s2: add Polyline, ContainsPointQuery, and CrossingEdgeQuery benchmarks</summary>

- **Branch**: [`bench-s2-polyline-point-crossing-queries`](https://github.com/rsned/geo/tree/bench-s2-polyline-point-crossing-queries)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 4 files changed, 368 insertions(+)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: add Polyline, ContainsPointQuery, and CrossingEdgeQuery benchmarks`

```text
Add microbenchmarks covering Polyline intersection, projection,
interpolation, subsampling, length, and exact vertex alignment, along
with ContainsPointQuery across vertex models and CrossingEdgeQuery
across single- and multi-shape indexes.

Setup helpers use deterministic local RNGs, verify crossing/disjoint
invariants, and mix vertex hits so vertex-model branches are exercised.
```
</details>

<details>
<summary><strong><code>bench-s2-indexes-coverer</code></strong> (from #367, <code>1887b85</code>) — s2: add ShapeIndex, CellIndex, and RegionCoverer benchmarks</summary>

- **Branch**: [`bench-s2-indexes-coverer`](https://github.com/rsned/geo/tree/bench-s2-indexes-coverer)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 4 files changed, 341 insertions(+), 1 deletion(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: add ShapeIndex, CellIndex, and RegionCoverer benchmarks`

```text
Add microbenchmarks covering ShapeIndex construction and iterator
locate/scan operations, ShapeIndexRegion bounds, CellIndex build,
range-seek, and cap-covering intersection queries, and RegionCoverer
covering, interior covering, fast covering, flood fill, and
canonicalization.

CellIndex intersection benchmarks reset CellIndexContentsIterator on
each iteration and sample caps within a bounded region so queries
reliably hit indexed coverings.
```
</details>

<details>
<summary><strong><code>bench-s2-edge-query</code></strong> (from #367, <code>d252be1</code>) — s2: add ClosestEdgeQuery and FurthestEdgeQuery benchmarks</summary>

- **Branch**: [`bench-s2-edge-query`](https://github.com/rsned/geo/tree/bench-s2-edge-query)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 3 files changed, 579 insertions(+), 110 deletions(-)
- **Notes**: Standalone off `master`; note dependency on `#360` for `avoidDuplicates`
- **Title**: `s2: add ClosestEdgeQuery and FurthestEdgeQuery benchmarks`

```text
Add microbenchmarks covering ClosestEdgeQuery and FurthestEdgeQuery
across point, edge, cell, and ShapeIndex targets, including distance
limits, error tolerances, and threshold predicates.

Default edge counts for the extended target benchmarks are bounded to
{12, 192, 3072} and target ShapeIndex counts are capped so benchmark
runs remain fast and memory-bounded, with local deterministic RNGs
threaded through setup helpers. Note that the IsDistanceLess,
IsDistanceGreater, and FurthestMaxError1Pct cases assume the spherical
distance math from #360.
```
</details>

<details>
<summary><strong><code>fix-predicates-triage-error-abs</code></strong> (from #368, <code>eb2d182</code>) — s2: take absolute value in triage distance error bounds</summary>

- **Branch**: [`fix-predicates-triage-error-abs`](https://github.com/rsned/geo/tree/fix-predicates-triage-error-abs)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 53 insertions(+), 2 deletions(-)
- **Notes**: Prod `math.Abs` lines already folded into `#368`; rebase after `#368` if obtuse-angle tests still desired
- **Title**: `s2: take absolute value in triage distance error bounds`

```text
For obtuse chord angles (r^2 > 2), cosR is negative, so computing
cosRError without math.Abs subtracted from the error bound instead of
adding to it and could allow float64 triage to return an inaccurate sign
rather than falling back to exact arithmetic. The same sign bug applied
to sin2RError when r2 is negative.

Use math.Abs(cosR) in triageCompareCosDistance and math.Abs(sin2R) in
triageCompareSin2Distance so both error terms remain non-negative.
```
</details>

<details>
<summary><strong><code>fix-predicates-max-determinant-error</code></strong> (from #368, <code>90ace8e</code>) — s2: double maxDeterminantError for unnormalized vectors</summary>

- **Branch**: [`fix-predicates-max-determinant-error`](https://github.com/rsned/geo/tree/fix-predicates-max-determinant-error)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 54 insertions(+), 8 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: double maxDeterminantError for unnormalized vectors`

```text
Callers such as Cell.EdgeRaw pass unnormalized vectors of length up to
sqrt(2) to RobustSign. With maxDeterminantError sized only for
unit-length vectors (1.8274 * machineEpsilon64), float64 triage could
accept an unreliable determinant sign instead of falling back to
stableSign and exactSign.

Double maxDeterminantError to 3.6548 * machineEpsilon64 (matching C++
s2predicates.h) and update its derivation comment to cover vectors with
|A|*|B|*|C| <= 2.
```
</details>

<details>
<summary><strong><code>fix-predicates-comparedistance-fastpath</code></strong> (from #368, <code>d6d3058</code>) — s2: short-circuit CompareDistance for zero distance on equal points</summary>

- **Branch**: [`fix-predicates-comparedistance-fastpath`](https://github.com/rsned/geo/tree/fix-predicates-comparedistance-fastpath)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 36 insertions(+)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: short-circuit CompareDistance for zero distance on equal points`

```text
When CompareDistance(x, x, 0) is called with identical unit points, both
float64 triage paths return 0 because the exact distance equals the
threshold, forcing a fallback to arbitrary-precision big.Float arithmetic
and heap allocations on every call.

Return 0 directly after triageCompareCosDistance when r == 0 && x == y,
avoiding the exact-arithmetic fallback and bringing
BenchmarkCompareDistanceZeroSamePoint down to zero allocations while
preserving the existing behavior for zero-length vectors.
```
</details>

<details>
<summary><strong><code>fix-shapeindex-linear-space</code></strong> (from #369, <code>682e519</code>) — shapeindex: enforce minShortEdgeFraction in makeIndexCell</summary>

- **Branch**: [`fix-shapeindex-linear-space`](https://github.com/rsned/geo/tree/fix-shapeindex-linear-space)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 120 insertions(+), 15 deletions(-)
- **Notes**: Fix subject prefix `shapeindex:` -> `s2:` before opening PR
- **Title**: `shapeindex: enforce minShortEdgeFraction in makeIndexCell`

```text
When many long edges or overlapping 2D shapes coincide with clusters of
short edges, subdividing whenever short edges exceed maxEdgesPerCell can
duplicate every long edge or containing shape into every cluster, causing
O(N^2) index size and build time.

Raise the per-cell short-edge subdivision threshold in makeIndexCell to
max(maxEdgesPerCell, int(minShortEdgeFraction * (len(edges) +
len(t.shapeIDs)))) with minShortEdgeFraction = 0.2, matching C++
MutableS2ShapeIndex and guaranteeing linear worst-case index size.
```
</details>

<details>
<summary><strong><code>fix-crossing-edge-query</code></strong> (from #370, <code>e8ebe6e</code>) — s2: fix CrossingEdgeQuery shape lookup and getCells padding</summary>

- **Branch**: [`fix-crossing-edge-query`](https://github.com/rsned/geo/tree/fix-crossing-edge-query)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 124 insertions(+), 16 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2: fix CrossingEdgeQuery shape lookup and getCells padding`

```text
CrossingEdgeQuery had four correctness bugs: candidatesEdgeMap assumed a
sole remaining shape had ID 0 (panicking when shape 0 had been removed),
candidates fell back to shape ID 0 or brute-force edges for shapes not
present in the index, getCells accumulated stale cells across calls and
clipped faces without faceClipErrorUVCoord padding, and the interior
crossings test used an inverted emptiness condition that masked empty vs.
non-empty mismatches.

Look up the shape ID via idForShape before the brute-force shortcut and
return nil when absent, iterate the shapes map for the single-shape fast
path, clear and reuse c.cells with ClipToPaddedFace in getCells, and
compare interior crossing slices with slices.Equal.
```
</details>

<details>
<summary><strong><code>fix-s2intersect-ordering-and-clone</code></strong> (from #370, <code>3662fbd</code>) — s2intersect: fix collapseLimits ordering and clone input CellUnions</summary>

- **Branch**: [`fix-s2intersect-ordering-and-clone`](https://github.com/rsned/geo/tree/fix-s2intersect-ordering-and-clone)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 115 insertions(+), 5 deletions(-)
- **Notes**: Standalone off `master`; ready to open after `<= 370`
- **Title**: `s2intersect: fix collapseLimits ordering and clone input CellUnions`

```text
The comparator in collapseLimits returned lI.typ == start for equal leaf
cells, which violates strict weak ordering when two start limits share a
leaf and can misorder coinciding start and end limits under pdqsort.
collapseLimits also returned without sorting the final group's indices,
and cellUnionsToOverlaps normalized caller CellUnion slices in place.

Compare lI.typ == start && lJ.typ == end to restore strict weak ordering,
sort the final group's indices before returning, and clone each CellUnion
with slices.Clone before calling Normalize.
```
</details>

---

## 3. Open PRs `> 370` — Pending Strict `/review` & Split Pass (23 PRs)

These open PRs are pushed to `origin` and queued for the next cleanup wave (strict `/review` with correctness, Go readability, unit-test integrity, commit-description audit, and logical splitting where needed).

| PR | Branch | SHA | Commits | Base | Diffstat | Current Title |
| :--- | :--- | :--- | ---: | :--- | :--- | :--- |
| [#371](https://github.com/golang/geo/pull/371) | [`fix-cap-rect-cell-bounds`](https://github.com/rsned/geo/tree/fix-cap-rect-cell-bounds) | `7272bc0` | 1 | `7a68c13` (1 commits over `master`) | 43 files changed, 360 insertions(+), 532 deletions(-) | `Fix Cap, Rect, RectBounder, LatLng, Cell, and CellID bounds and validation bugs` |
| [#372](https://github.com/golang/geo/pull/372) | [`phase4-perf-edgequery-loop-polygon`](https://github.com/rsned/geo/tree/phase4-perf-edgequery-loop-polygon) | `3c67275` | 1 | `37a82b3` (1 commits over `master`) | 32 files changed, 529 insertions(+), 297 deletions(-) | `s2: optimize EdgeQuery value heap, Loop lazy indexing, and Polygon.Edge lookup` |
| [#373](https://github.com/golang/geo/pull/373) | [`phase4-perf-cellunion`](https://github.com/rsned/geo/tree/phase4-perf-cellunion) | `70c5c45` | 1 | `37a82b3` (1 commits over `master`) | 29 files changed, 405 insertions(+), 186 deletions(-) | `s2: optimize CellUnion Normalize, lowerBound, upperBound, and ContainsPoint` |
| [#374](https://github.com/golang/geo/pull/374) | [`phase4-perf-cellid-cap-edgecrosser`](https://github.com/rsned/geo/tree/phase4-perf-cellid-cap-edgecrosser) | `b733c0f` | 1 | `37a82b3` (1 commits over `master`) | 30 files changed, 260 insertions(+), 236 deletions(-) | `s2: optimize CellID tokens/tables, Cap.intersects, and EdgeCrosser hot paths` |
| [#375](https://github.com/golang/geo/pull/375) | [`perf-shapeindex-iterator-and-locate`](https://github.com/rsned/geo/tree/perf-shapeindex-iterator-and-locate) | `32d3b3b` | 1 | `37a82b3` (1 commits over `master`) | 28 files changed, 342 insertions(+), 212 deletions(-) | `s2: eliminate ShapeIndex cellMap hashing and stack-allocate ShapeIndexIterator` |
| [#376](https://github.com/golang/geo/pull/376) | [`promote-fractal`](https://github.com/rsned/geo/tree/promote-fractal) | `20dc8e8` | 1 | `37a82b3` (1 commits over `master`) | 29 files changed, 528 insertions(+), 175 deletions(-) | `s2: promote Fractal out of _test.go into exported API` |
| [#377](https://github.com/golang/geo/pull/377) | [`perf-edgequery-unbox-distance`](https://github.com/rsned/geo/tree/perf-edgequery-unbox-distance) | `c714d9c` | 1 | `37a82b3` (1 commits over `master`) | 31 files changed, 385 insertions(+), 326 deletions(-) | `s2: replace EdgeQuery distance interface with unboxed value struct` |
| [#379](https://github.com/golang/geo/pull/379) | [`fix-shapes-and-iterators`](https://github.com/rsned/geo/tree/fix-shapes-and-iterators) | `37c6820` | 1 | `7a68c13` (1 commits over `master`) | 45 files changed, 310 insertions(+), 520 deletions(-) | `Fix zero-value Polygon panics, LaxLoop/PointVector/LaxPolygon shapes, and iterators` |
| [#380](https://github.com/golang/geo/pull/380) | [`phase3-shapeindex-region`](https://github.com/rsned/geo/tree/phase3-shapeindex-region) | `2ea687f` | 1 | `37a82b3` (1 commits over `master`) | 29 files changed, 468 insertions(+), 209 deletions(-) | `s2: complete ShapeIndexRegion Region implementation and fix concurrent-read race` |
| [#381](https://github.com/golang/geo/pull/381) | [`phase3-random-seed-harness`](https://github.com/rsned/geo/tree/phase3-random-seed-harness) | `397ee36` | 1 | `37a82b3` (1 commits over `master`) | 30 files changed, 433 insertions(+), 218 deletions(-) | `s2: wire --s2_random_seed in TestMain and enforce seeded test RNGs` |
| [#382](https://github.com/golang/geo/pull/382) | [`phase3-coverage-loop-polygon-region`](https://github.com/rsned/geo/tree/phase3-coverage-loop-polygon-region) | `f627a83` | 1 | `37a82b3` (1 commits over `master`) | 28 files changed, 572 insertions(+), 175 deletions(-) | `s2: add Region, Shape, Invert, and Validate coverage tests for Loop and Polygon` |
| [#383](https://github.com/golang/geo/pull/383) | [`phase3-coverage-parity`](https://github.com/rsned/geo/tree/phase3-coverage-parity) | `3a6c26f` | 1 | `37a82b3` (1 commits over `master`) | 28 files changed, 631 insertions(+), 175 deletions(-) | `s2: add coverage parity tests for targets, snappers, codecs, and queries` |
| [#384](https://github.com/golang/geo/pull/384) | [`phase3-fuzz-suite`](https://github.com/rsned/geo/tree/phase3-fuzz-suite) | `d4ad1e2` | 1 | `37a82b3` (1 commits over `master`) | 29 files changed, 645 insertions(+), 175 deletions(-) | `s2: add 10 Go fuzz targets and s2fuzzing-style domain helpers` |
| [#385](https://github.com/golang/geo/pull/385) | [`perf-edgequery-maxresults-pruning`](https://github.com/rsned/geo/tree/perf-edgequery-maxresults-pruning) | `3ef318f` | 1 | `37a82b3` (1 commits over `master`) | 29 files changed, 604 insertions(+), 187 deletions(-) | `s2: tighten EdgeQuery distanceLimit for bounded MaxResults > 1` |
| [#386](https://github.com/golang/geo/pull/386) | [`fix-cell-distance-to-edge-flake`](https://github.com/rsned/geo/tree/fix-cell-distance-to-edge-flake) | `c778155` | 1 | `master` (`6f3754a`) | 1 file changed, 27 insertions(+), 5 deletions(-) | `s2: fix TestCellDistanceToEdge near-Pi tolerance flake (#120)` |
| [#387](https://github.com/golang/geo/pull/387) | [`phase4-perf-encode-zero-reflection`](https://github.com/rsned/geo/tree/phase4-perf-encode-zero-reflection) | `b2b4dee` | 1 | `37a82b3` (1 commits over `master`) | 29 files changed, 434 insertions(+), 208 deletions(-) | `s2: eliminate encoding/binary reflection in encoder and decoder` |
| [#388](https://github.com/golang/geo/pull/388) | [`phase4-perf-regioncoverer-and-cell-distance`](https://github.com/rsned/geo/tree/phase4-perf-regioncoverer-and-cell-distance) | `3c139b2` | 1 | `37a82b3` (1 commits over `master`) | 30 files changed, 505 insertions(+), 239 deletions(-) | `s2: optimize RegionCoverer covering passes and Cell cell-to-cell distances` |
| [#389](https://github.com/golang/geo/pull/389) | [`promote-edge-vector-shape`](https://github.com/rsned/geo/tree/promote-edge-vector-shape) | `2632c3c` | 1 | `37a82b3` (1 commits over `master`) | 30 files changed, 357 insertions(+), 276 deletions(-) | `s2: promote EdgeVectorShape out of _test.go into exported API` |
| [#390](https://github.com/golang/geo/pull/390) | [`promote-s2textformat`](https://github.com/rsned/geo/tree/promote-s2textformat) | `4ef3169` | 1 | `37a82b3` (1 commits over `master`) | 29 files changed, 981 insertions(+), 175 deletions(-) | `s2/s2textformat: add exported human-readable geometry parser and formatter` |
| [#391](https://github.com/golang/geo/pull/391) | [`phase5-polyline-simplifier`](https://github.com/rsned/geo/tree/phase5-polyline-simplifier) | `e7178db` | 1 | `37a82b3` (1 commits over `master`) | 29 files changed, 709 insertions(+), 175 deletions(-) | `s2: add PolylineSimplifier matching modern C++ S2PolylineSimplifier` |
| [#392](https://github.com/golang/geo/pull/392) | [`phase5-hausdorff-distance-query`](https://github.com/rsned/geo/tree/phase5-hausdorff-distance-query) | `f142b18` | 1 | `37a82b3` (1 commits over `master`) | 30 files changed, 747 insertions(+), 179 deletions(-) | `s2: add EdgeQuery.Project/FindEdge/Edge and HausdorffDistanceQuery` |
| [#393](https://github.com/golang/geo/pull/393) | [`docs-update-parity-status`](https://github.com/rsned/geo/tree/docs-update-parity-status) | `ccffef9` | 1 | `master` (`6f3754a`) | 1 file changed, 14 insertions(+), 12 deletions(-) | `docs: update README.md C++ parity status table to match master` |
| [#394](https://github.com/golang/geo/pull/394) | [`perf-cap-and-cell-distance`](https://github.com/rsned/geo/tree/perf-cap-and-cell-distance) | `0d9d501` | 1 | `master` (`6f3754a`) | 2 files changed, 102 insertions(+), 59 deletions(-) | `s2: optimize Cap.IntersectsCell, Cell.Vertex, and Cell.Distance` |

### Current Titles & Bodies for Open PRs `> 370`

<details>
<summary><strong>PR #371 — <code>fix-cap-rect-cell-bounds</code></strong> (<code>7272bc0</code>) — Fix Cap, Rect, RectBounder, LatLng, Cell, and CellID bounds and validation bugs</summary>

- **PR URL**: https://github.com/golang/geo/pull/371
- **Branch**: [`fix-cap-rect-cell-bounds`](https://github.com/rsned/geo/tree/fix-cap-rect-cell-bounds)
- **Base**: `7a68c13` (1 commits over `master`) | **Diffstat**: 43 files changed, 360 insertions(+), 532 deletions(-)
- **Current Title**: `Fix Cap, Rect, RectBounder, LatLng, Cell, and CellID bounds and validation bugs`

```text
- s2.Cap: fix ApproxEqual full-cap check (4-eps instead of 2-eps), fix
  InteriorIntersects for FullCap and >180deg overlapping caps, use C++ 4.02*eps
  expansion in AddCap, reject -Inf/NaN radii in IsValid (matching C++), and
  reject non-canonical negative radii in Decode.
- s2.RectBounder.AddPoint: clamp (1+4*eps)*latBudgetZ to 1.0 to avoid Asin NaN
  and under-bounding.
- s2.Rect: expand poleCap by 1+2*eps and include all 4 vertices in CapBound,
  add |lat| >= pi/2 guard in intersectsLatEdge, and mask Vertex(i) with i&3.
- s2.LatLng: return invalid LatLng from Normalized() on non-finite inputs and
  canonicalize -0.0 in latitude/longitude.
- s2.Cell: mask VertexRaw/EdgeRaw/UVCoordOfEdge indices with k&3 and guard
  invalid face indices in RectBound.
- s2.expandedByDistanceUV: return r2.EmptyRect() when shrinking collapses
  either axis instead of returning a half-empty r2.Rect.

Benchmarks (benchstat, -benchtime=80ms -count=6 vs master):
- CellApproxArea: -28.11% (122.1ns -> 87.7ns, p=0.002); CapContainsCell (full/hemisphere): -21.3% to -23.8%; CapIntersectsCell (empty/small/hemisphere): -14.8% to -22.5%; CellDistanceToEdge/CellDistanceToCell: -10.6% to -11.7% (p=0.002), driven by replacing % 4 / switch indexing in Cell vertex/edge accessors with k & 3 bitmasking.
- RectCapBound/kind=polar: -17.24% (26.5ns -> 22.0ns, p=0.002).
- RectCapBound/kind=normal,antimeridian: +50.6% to +56.5% (170-173ns -> 260-266ns, p=0.002, 0 allocs); expected because CapBound now includes all 4 rectangle vertices instead of only 2.
- LatLngNormalized: +10.9% (15.6ns -> 17.3ns, p=0.048, 0 allocs) from non-finite input guards.
```
</details>

<details>
<summary><strong>PR #372 — <code>phase4-perf-edgequery-loop-polygon</code></strong> (<code>3c67275</code>) — s2: optimize EdgeQuery value heap, Loop lazy indexing, and Polygon.Edge lookup</summary>

- **PR URL**: https://github.com/golang/geo/pull/372
- **Branch**: [`phase4-perf-edgequery-loop-polygon`](https://github.com/rsned/geo/tree/phase4-perf-edgequery-loop-polygon)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 32 files changed, 529 insertions(+), 297 deletions(-)
- **Current Title**: `s2: optimize EdgeQuery value heap, Loop lazy indexing, and Polygon.Edge lookup`

```text
- s2/query_entry.go, s2/edge_query.go:
  - Replace container/heap []*queryQueueEntry pointer+any-boxing heap with
    an inline typed value binary heap ([]queryQueueEntry).
  - Pass *ShapeIndexCell directly to processEdges instead of allocating
    temporary &queryQueueEntry{} structs.
  - Lazily allocate and clear e.testedEdges only when e.avoidDuplicates is
    true rather than allocating a map on every query.
- s2/loop.go:
  - Add atomic unindexedContainsCalls (initialized to 20, matching C++
    S2Loop) so one-shot construct/decode + ContainsPoint calls use brute
    force instead of immediately building a ShapeIndex.
  - Reuse the ShapeIndex allocated in LoopFromPoints/LoopFromCell inside
    initOriginAndBound instead of allocating a second ShapeIndex.
- s2/polygon.go:
  - Unify Polygon.Edge and Polygon.ChainPosition via findLoopForEdge using
    O(log numLoops) binary search over p.cumulativeEdges.
- Add unit tests in s2/loop_polygon_edgequery_test.go and update
  s2/query_entry_test.go for value queryQueueEntry.

Measured benchmarks (AMD EPYC 7B13, -benchtime=100ms -count=5, medians):
- LoopConstructAndContains/vertices=64/hit=true:    63611 ->  6805 ns/op (-89.3%,  9.3x),  48832 -> 544 B/op ( 478 -> 5 allocs)
- LoopConstructAndContains/vertices=256/hit=true:  244559 -> 24363 ns/op (-90.0%, 10.0x), 202537 -> 544 B/op (1267 -> 5 allocs)
- LoopConstructAndContains/vertices=1024/hit=true: 1151433 -> 93297 ns/op (-91.9%, 12.3x), 883793 -> 544 B/op (5351 -> 5 allocs)
- LoopDecodeAndContains/vertices=64/hit=true:       65447 ->  5014 ns/op (-92.3%, 13.1x)
- LoopDecodeAndContains/vertices=256/hit=true:     247315 -> 16466 ns/op (-93.3%, 15.0x)
- LoopDecodeAndContains/vertices=1024/hit=true:   1321077 -> 91060 ns/op (-93.1%, 14.5x)
- PolygonShapeEdge/loops=64/vertices=64:             34.5 ->  14.8 ns/op (-56.9%,  2.3x)
- PolygonShapeEdge/loops=64/vertices=256:            33.5 ->  14.9 ns/op (-55.4%,  2.2x)
- EdgeQueryFindEdges/ClosestToPointInterior/768:     6202 ->  5278 ns/op (-14.9%), 1103 -> 773 B/op (59 -> 48 allocs)
- EdgeQueryFindEdges/ClosestToPointErrorPoint1Pct/768: 8783 -> 7603 ns/op (-13.4%), 1430 -> 864 B/op (94 -> 76 allocs)
- EdgeQueryFindEdges/ClosestToPoint/192:             6183 ->  5659 ns/op ( -8.5%), 1109 -> 798 B/op (63 -> 53 allocs)
```
</details>

<details>
<summary><strong>PR #373 — <code>phase4-perf-cellunion</code></strong> (<code>70c5c45</code>) — s2: optimize CellUnion Normalize, lowerBound, upperBound, and ContainsPoint</summary>

- **PR URL**: https://github.com/golang/geo/pull/373
- **Branch**: [`phase4-perf-cellunion`](https://github.com/rsned/geo/tree/phase4-perf-cellunion)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 29 files changed, 405 insertions(+), 186 deletions(-)
- **Current Title**: `s2: optimize CellUnion Normalize, lowerBound, upperBound, and ContainsPoint`

```text
- Normalize() and ExpandAtLevel(): replace sort.Sort(cellIDs) with slices.Sort, eliminating the interface-boxing allocation while keeping output := make([]CellID, 0, len(*cu)) so callers holding slice-header aliases are never corrupted by in-place compaction.
- lowerBound(): replace the O(N) linear scan with an inlined 2-step fast path + overflow-free galloping (exponential) binary search (O(1) nearby, O(log N) far).
- IntersectsCellID() / ContainsCellID(): replace sort.Search closure with an inline upperBound binary search.
- ContainsPoint(): call ContainsCellID(cellIDFromPoint(p)) directly rather than constructing a full Cell via CellFromPoint(p).
- Add boundary, alias-safety, allocation, and asymmetric intersection tests in s2/cellunion_perf_test.go.

Measured benchmarks (AMD EPYC 7B13, -benchtime=100ms -count=5, medians):
- CellUnionNormalize/size=10:    332.4 ->   145.6 ns/op (-56.2%, 2.3x),  104 ->   80 B/op (2 -> 1 allocs)
- CellUnionNormalize/size=100:  3998.0 ->  1740.0 ns/op (-56.5%, 2.3x),  920 ->  896 B/op (2 -> 1 allocs)
- CellUnionNormalize/size=1000: 63842  -> 23679   ns/op (-62.9%, 2.7x), 8216 -> 8192 B/op (2 -> 1 allocs)
- CellUnionFromIntersectionAsymmetric (1 vs 10k): 3665.0 -> 76.7 ns/op (-97.9%, 47.8x), 40 -> 16 B/op (3 -> 2 allocs)
- CellUnionIntersects/disjoint:  655.2 ->  420.8 ns/op (-35.8%)
- CellUnionIntersects/partial:    16.0 ->   10.8 ns/op (-32.6%)
- CellUnionIntersects/nested:    377.6 ->  338.8 ns/op (-10.3%)
- CellUnionContainsPoint:        101.7 ->   46.3 ns/op (-54.5%, 2.2x, 0 allocs)
```
</details>

<details>
<summary><strong>PR #374 — <code>phase4-perf-cellid-cap-edgecrosser</code></strong> (<code>b733c0f</code>) — s2: optimize CellID tokens/tables, Cap.intersects, and EdgeCrosser hot paths</summary>

- **PR URL**: https://github.com/golang/geo/pull/374
- **Branch**: [`phase4-perf-cellid-cap-edgecrosser`](https://github.com/rsned/geo/tree/phase4-perf-cellid-cap-edgecrosser)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 30 files changed, 260 insertions(+), 236 deletions(-)
- **Current Title**: `s2: optimize CellID tokens/tables, Cap.intersects, and EdgeCrosser hot paths`

```text
- s2/cellid.go:
  - Shrink lookupIJ and lookupPos from [1024]int (16 KiB) to [1024]uint16
    (4 KiB), matching C++'s 2 KiB-per-table L1 cache design.
  - Replace fmt.Sprintf + strings.TrimRight in ToToken() with a stack
    [16]byte hex loop using bits.TrailingZeros64.
  - Replace strconv.ParseUint in CellIDFromToken() with an inline hex loop.
  - Replace sort.Sort(cellIDs(ci)) in sortCellIDs() with slices.Sort(ci).
- s2/cap.go:
  - Use cell.EdgeRaw(k) instead of cell.Edge(k) in Cap.intersects (the
    formula already divides by edge.Norm2(), matching C++ GetEdgeRaw).
  - Add IsEmpty()/IsFull() fast paths at the top of Cap.ContainsCell and
    Cap.IntersectsCell to avoid normalizing all 4 cell vertices on
    degenerate caps.
- s2/edge_crosser.go:
  - Match C++ S2EdgeCrosser by caching aXb = a.Cross(b.Vector) and using
    triageSignWithCrossProd in RestartAt/ChainCrossingSign instead of
    recomputing a.Cross(b) per vertex.
  - Compute aTangent/bTangent lazily on first entry into crossingSignInternal
    instead of eagerly calling PointCross + 2 cross products in init().
  - Share cXd = c.Cross(d.Vector) across cbd and dac checks in the slow path,
    replace runtime math.Sqrt(3) with compile-time sqrt3, and remove the
    defer closure in crossingSign().

Measured benchmarks (AMD EPYC 7B13, benchstat medians):
- CellIDToToken/level=10:             136.70 -> 14.26 ns/op (-89.6%, 9.6x), 24 -> 0 B/op (2 -> 0 allocs)
- CellIDToToken/level=20:             133.40 -> 16.81 ns/op (-87.4%, 7.9x), 24 -> 0 B/op (2 -> 0 allocs)
- CellIDToToken/level=30:             133.70 -> 21.79 ns/op (-83.7%, 6.1x), 24 -> 0 B/op (2 -> 0 allocs)
- CellIDFromToken/level=10..30:       22..74 -> 10.8..25.2 ns/op (-50.8% to -66.0%, up to 2.9x)
- CapIntersectsCell/empty:            148.55 ->  4.86 ns/op (-96.7%, 30.6x)
- CapIntersectsCell/full:              40.25 ->  4.92 ns/op (-87.8%, 8.2x)
- CapContainsCell/empty:               39.68 ->  4.95 ns/op (-87.5%, 8.0x)
- CapContainsCell/full:               147.80 ->  4.77 ns/op (-96.8%, 31.0x)
- CapIntersectsCell/small:            181.30 -> 162.70 ns/op (-10.3%)
- CapIntersectsCell/bulging:          178.50 -> 151.50 ns/op (-15.1%)
- CapIntersectsCell/hemisphere:       112.90 ->  98.28 ns/op (-12.9%)
- CapContainsCell/bulging:             61.64 ->  51.04 ns/op (-17.2%)
- EdgeCrosserChain/25pct:              11.72 ->   7.27 ns/op (-37.9%, 1.6x)
- EdgeCrosserChain/0pct:                6.68 ->   4.36 ns/op (-34.6%, 1.5x)
- EdgeCrosserChainCrossingSign:       146.10 ->  98.07 ns/op (-32.9%, 1.5x)
- EdgeCrosserConstruct/EdgeCrosser:    19.51 ->  13.27 ns/op (-32.0%, 1.5x)
- EdgeCrosserCrossingSign/25pct:       14.51 ->   9.91 ns/op (-31.7%, 1.5x)
- EdgeCrosserEdgeOrVertex/25pct:       13.82 ->   9.68 ns/op (-30.0%, 1.4x)
- CrossingSign:                        50.66 ->  38.78 ns/op (-23.5%, 1.3x)
- EdgeOrVertexCrossing:                53.61 ->  42.11 ns/op (-21.5%, 1.3x)
```
</details>

<details>
<summary><strong>PR #375 — <code>perf-shapeindex-iterator-and-locate</code></strong> (<code>32d3b3b</code>) — s2: eliminate ShapeIndex cellMap hashing and stack-allocate ShapeIndexIterator</summary>

- **PR URL**: https://github.com/golang/geo/pull/375
- **Branch**: [`perf-shapeindex-iterator-and-locate`](https://github.com/rsned/geo/tree/perf-shapeindex-iterator-and-locate)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 28 files changed, 342 insertions(+), 212 deletions(-)
- **Current Title**: `s2: eliminate ShapeIndex cellMap hashing and stack-allocate ShapeIndexIterator`

```text
- s2/shapeindex.go:
  - Replace map[CellID]*ShapeIndexCell (cellMap) with a parallel cellValues
    slice aligned to the sorted cells []CellID slice, eliminating map hashing
    on every iterator step/seek and removing the map allocation during Build.
  - Keep cells and cellValues strictly sorted and synchronized in both
    makeIndexCell (O(1) append on ascending build, binary-search insert/replace
    otherwise) and absorbIndexCell (removing stale entries from both slices).
  - Replace sort.Search closure with slices.BinarySearch in seek, LocatePoint,
    and LocateCellID, updating iterator fields once on match.
  - Inline ShapeIndex.Iterator/Begin/End so ShapeIndexIterator stays on the
    stack (0 B/op, 0 allocs/op) in Loop/Polygon containment queries.
- s2/shapeindex_iter_test.go:
  - Add invariant tests for sorted cells/cellValues sync and AllocsPerRun == 0
    checks for Iterator()+LocatePoint and indexed Loop.ContainsPoint.

Measured benchmarks (AMD EPYC 7B13, -benchtime=100ms -count=5, medians):
- ShapeIndexIteratorScan/edges=256:       741.2 -> 150.6 ns/op (-79.7%, 4.9x)
- ShapeIndexIteratorScan/edges=4096:     16.14u ->  2.63u/op   (-83.7%, 6.1x)
- ShapeIndexIteratorScan/edges=16384:    66.08u ->  9.91u/op   (-85.0%, 6.7x)
- ShapeIndexIteratorLocateCellID/256..16k: 23.5..29.3 -> 12.1..17.2 ns/op (-41.5% to -48.5%, 1.7x-1.9x)
- ShapeIndexIteratorLocatePoint:          68.03 ->  56.63 ns/op (-16.8%)
- ShapeIndexRegionBounds/CellUnionBound:  252..286 -> 171..196 ns/op (-31.5% to -32.0%)
- PolygonContainsPoint (all 12 shapes):   32 -> 0 B/op (1 -> 0 allocs), -18.0% to -38.4% time
- ShapeIndexBuild/edges=16384:            -5.1% to -8.3% time, -0.7% to -2.0% B/op
```
</details>

<details>
<summary><strong>PR #376 — <code>promote-fractal</code></strong> (<code>20dc8e8</code>) — s2: promote Fractal out of _test.go into exported API</summary>

- **PR URL**: https://github.com/golang/geo/pull/376
- **Branch**: [`promote-fractal`](https://github.com/rsned/geo/tree/promote-fractal)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 29 files changed, 528 insertions(+), 175 deletions(-)
- **Current Title**: `s2: promote Fractal out of _test.go into exported API`

```text
Promotes Fractal from s2/s2_test.go into s2/fractal.go matching modern C++
S2Fractal (s2fractal.h/cc):
- NewFractal(rng *rand.Rand), SetMaxLevel/MaxLevel, SetMinLevel/MinLevel,
  SetLevelForApproxMinEdges, SetLevelForApproxMaxEdges,
  SetFractalDimension/FractalDimension, MinRadiusFactor, MaxRadiusFactor,
  MakeLoop(center, radius), and MakeLoopForFrame(x, y, z, radius)
- Computes edge/offset fractions eagerly on construction and dimension updates
  so MinRadiusFactor/MaxRadiusFactor are valid before MakeLoop is called
- Accumulates R2 vertices into a shared slice rather than reallocating per node
- Keeps s2/s2_test.go untouched for zero conflict with other open PRs

Benchmark (3,072-vertex Koch fractal loop, 3-run median, AMD EPYC 7B13):
- BenchmarkFractalMakeLoop: 465.0 us/op (251,867 B/op, 24 allocs/op)
```
</details>

<details>
<summary><strong>PR #377 — <code>perf-edgequery-unbox-distance</code></strong> (<code>c714d9c</code>) — s2: replace EdgeQuery distance interface with unboxed value struct</summary>

- **PR URL**: https://github.com/golang/geo/pull/377
- **Branch**: [`perf-edgequery-unbox-distance`](https://github.com/rsned/geo/tree/perf-edgequery-unbox-distance)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 31 files changed, 385 insertions(+), 326 deletions(-)
- **Current Title**: `s2: replace EdgeQuery distance interface with unboxed value struct`

```text
Replace the unexported `distance` interface in `s2/distance_target.go`
(previously implemented by `minDistance` and `maxDistance` scalar types)
with a concrete value struct:

    type distance struct {
        val     s1.ChordAngle
        findMax bool
    }

Every `EdgeQuery` search previously boxed every `minDistance`/`maxDistance`
into the `distance` interface on every queue push, distance update, and
limit comparison — causing 16 to 894+ 8-byte heap allocations per query.
Also remove the unnecessary `&m` pointer indirection in
`NewMinDistanceToPointTarget` / `NewMaxDistanceToPointTarget`, and carry
the full spherical `Sub`/`Add` overflow/underflow guards on `distance`.

Measured benchmarks (AMD EPYC 7B13, -benchtime=150ms -count=6, benchstat):
- EdgeQueryFindEdges/ClosestToPoint/Fractal/edges=12:    819.2n -> 512.9n (-37.4%), 16 -> 1 allocs/op (-93.8%)
- EdgeQueryFindEdges/ClosestToPoint/Fractal/edges=768:   7.19u  -> 4.81u  (-33.1%), 80.5 -> 3 allocs/op (-96.3%)
- EdgeQueryFindEdges/ClosestToPoint/Fractal/edges=49152: 22.70u -> 17.48u (-23.0%), 212 -> 1 allocs/op (-99.5%)
- EdgeQueryFindEdges/ClosestToPoint/Regular/edges=12:    844.3n -> 527.0n (-37.6%), 17 -> 1 allocs/op (-94.1%)
- EdgeQueryFindEdges/ClosestToPoint/Regular/edges=3072:  34.79u -> 23.36u (-32.9%), 277 -> 1 allocs/op (-99.6%)
- EdgeQueryFindEdges/ClosestToPoint/Regular/edges=49152: 154.4u -> 117.7u (-23.7%), 894 -> 1 allocs/op (-99.9%)
- EdgeQueryFindEdges/ClosestToEdge/Regular/edges=49152:  236.3u -> 170.9u (-27.7%), 641.5 -> 1 allocs/op (-99.8%)
- FurthestEdgeQueryFindEdges/FurthestToPoint/Fractal/12..3072: -32.4% to -33.7%, 13..168.5 -> 1 allocs/op (-92.3% to -99.4%)
- FurthestEdgeQueryFindEdges/FurthestToPoint/Regular/12..3072: -25.6% to -39.2%, 16.5..437 -> 1 allocs/op (-93.9% to -99.8%)
- ClosestEdgeQueryMaxResults/k=1..100:  -35.4% to -43.3%, 84..683 -> 5..14 allocs/op (-94.1% to -98.0%)
- FurthestEdgeQueryMaxResults/k=5..100: -35.0% to -36.8%, 246..819 -> 7..14 allocs/op (-97.2% to -98.3%)
- Geomean across EdgeQuery suite: -87.1% B/op, -95.4% allocs/op.
```
</details>

<details>
<summary><strong>PR #379 — <code>fix-shapes-and-iterators</code></strong> (<code>37c6820</code>) — Fix zero-value Polygon panics, LaxLoop/PointVector/LaxPolygon shapes, and iterators</summary>

- **PR URL**: https://github.com/golang/geo/pull/379
- **Branch**: [`fix-shapes-and-iterators`](https://github.com/rsned/geo/tree/fix-shapes-and-iterators)
- **Base**: `7a68c13` (1 commits over `master`) | **Diffstat**: 45 files changed, 310 insertions(+), 520 deletions(-)
- **Current Title**: `Fix zero-value Polygon panics, LaxLoop/PointVector/LaxPolygon shapes, and iterators`

```text
- s2.Polygon: guard nil index and empty zero-value &Polygon{} in RectBound,
  ContainsPoint, ContainsCell, and IntersectsCell.
- s2.LaxLoop.ChainEdge: fix inverted j+1 != l.numVertices check that caused
  out-of-bounds panics and wrong edges.
- s2.PointVector.ChainEdge: return Edge{(*p)[i], (*p)[i]} instead of (*p)[j].
- s2.LaxPolygonFromPolygon: use loop.OrientedVertex(j) so hole loops are
  properly reversed to keep interior on the left.
- s2.EdgeIterator: iterate up to index.nextID rather than len(index.shapes)
  so shapes after removals are not skipped.
- s2.CellIndexRangeIterator.Advance: reject negative n and honor nonEmpty.

Benchmarks (benchstat, -benchtime=80ms -count=6 vs master):
- LaxPolygonFromPoints/loops=64/vertices=256: -24.15% (908us -> 689us, p=0.002); ContainsPointQueryContains/SemiOpen/shapes=16: -8.10% (183.9ns -> 169.0ns, p=0.015).
- Overall geomean: -1.32% time, +0.14% B/op, +0.19% allocs (neutral).
```
</details>

<details>
<summary><strong>PR #380 — <code>phase3-shapeindex-region</code></strong> (<code>2ea687f</code>) — s2: complete ShapeIndexRegion Region implementation and fix concurrent-read race</summary>

- **PR URL**: https://github.com/golang/geo/pull/380
- **Branch**: [`phase3-shapeindex-region`](https://github.com/rsned/geo/tree/phase3-shapeindex-region)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 29 files changed, 468 insertions(+), 209 deletions(-)
- **Current Title**: `s2: complete ShapeIndexRegion Region implementation and fix concurrent-read race`

```text
- Implement ContainsCell, IntersectsCell, ContainsPoint, contains, and
  anyEdgeIntersects on ShapeIndexRegion (matching C++ s2shape_index_region.h)
  and enable the compile-time Region interface assertion.
- Remove the shared mutable ShapeIndexIterator field from ShapeIndexRegion
  and allocate a per-call iterator from s.index.Iterator() so built
  ShapeIndexRegion values are safe for concurrent reads across goroutines.
- Port C++ ShapeIndexRegion tests (ContainsCellMultipleShapes,
  IntersectsShrunkenCell, IntersectsExactCell), plus ContainsPoint,
  RegionCoverer.Covering integration, and a concurrent -race test.
```
</details>

<details>
<summary><strong>PR #381 — <code>phase3-random-seed-harness</code></strong> (<code>397ee36</code>) — s2: wire --s2_random_seed in TestMain and enforce seeded test RNGs</summary>

- **PR URL**: https://github.com/golang/geo/pull/381
- **Branch**: [`phase3-random-seed-harness`](https://github.com/rsned/geo/tree/phase3-random-seed-harness)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 30 files changed, 433 insertions(+), 218 deletions(-)
- **Current Title**: `s2: wire --s2_random_seed in TestMain and enforce seeded test RNGs`

```text
Previously --s2_random_seed was parsed too late (random was initialized
before flag.Parse() using math/rand's global source), several tests
bypassed or clobbered the package-level random source, and three test
helpers dropped their optional *rand.Rand argument.

Changes:
- s2/s2_test.go:
  - Add TestMain(m *testing.M) to parse flags, pick --s2_random_seed
    (or generate a startup seed when 0), initialize package-level
    random, and log "s2: --s2_random_seed=<seed>" to stderr before any
    tests execute so every run can be reproduced.
  - Add testRand(t) deriving a deterministic per-test *rand.Rand from
    activeSeed and t.Name() that logs the reproduction flag on failure.
  - Fix missing r... forwarding in randomCellID, randomFrame,
    perturbedCornerOrMidpoint, and fractal (plus nil-safe r[0] checks).
- s2/polygon_test.go, s2/regioncoverer_test.go:
  - Replace direct global math/rand calls (rand.Intn, rand.Int31n) with
    randomUniformInt so all random generation uses the seeded source.
- s2/cellunion_test.go:
  - Thread optional r ...*rand.Rand through addCells and pass a local
    rand.New(rand.NewSource(1)) in TestCellUnionNormalizePseudoRandom so
    it no longer clobbers package-level random for subsequent tests.
- s2/random_seed_test.go:
  - Verify activeSeed initialization, helper determinism, and add a
    go/parser AST guardrail rejecting future direct global math/rand.*
    calls, crypto/rand / math/rand/v2 imports, or random reassignments
    outside s2_test.go.
```
</details>

<details>
<summary><strong>PR #382 — <code>phase3-coverage-loop-polygon-region</code></strong> (<code>f627a83</code>) — s2: add Region, Shape, Invert, and Validate coverage tests for Loop and Polygon</summary>

- **PR URL**: https://github.com/golang/geo/pull/382
- **Branch**: [`phase3-coverage-loop-polygon-region`](https://github.com/rsned/geo/tree/phase3-coverage-loop-polygon-region)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 28 files changed, 572 insertions(+), 175 deletions(-)
- **Current Title**: `s2: add Region, Shape, Invert, and Validate coverage tests for Loop and Polygon`

```text
- Add TestLoopRegionAndShapeCoverage covering Loop.ContainsCell,
  IntersectsCell, boundaryApproxIntersects, iteratorContainsPoint,
  CellUnionBound, ChainEdge, ChainPosition, and RegionCoverer integration
  (100% statement coverage across all 8 functions).
- Add TestPolygonRegionAndShapeCoverage covering Polygon.ContainsCell,
  IntersectsCell, boundaryApproxIntersects, iteratorContainsPoint, CapBound,
  CellUnionBound, ChainEdge, ChainPosition, and RegionCoverer integration
  on empty, full, and subdivided shell-with-hole polygons.
- Add TestPolygonInvertAndCompareLoopsCoverage covering empty/full/nested
  Invert, equal-area shell compareLoops tie-breaking, and direct compareLoops
  ordering cases (100% coverage on Invert and compareLoops).
- Add TestPolygonValidateErrorCases covering invalid loop and multi-loop
  empty/full validation rejections (100% coverage on Polygon.Validate).
```
</details>

<details>
<summary><strong>PR #383 — <code>phase3-coverage-parity</code></strong> (<code>3a6c26f</code>) — s2: add coverage parity tests for targets, snappers, codecs, and queries</summary>

- **PR URL**: https://github.com/golang/geo/pull/383
- **Branch**: [`phase3-coverage-parity`](https://github.com/rsned/geo/tree/phase3-coverage-parity)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 28 files changed, 631 insertions(+), 175 deletions(-)
- **Current Title**: `s2: add coverage parity tests for targets, snappers, codecs, and queries`

```text
Closes major test coverage gaps between the Go port and C++ S2 test
suites without touching any production code:
- s2/min_distance_targets_test.go:
  - Mark 3 empty MinCellUnionTarget test stubs with t.Skip so they no
    longer report false green passes until CellUnionTarget is ported.
- s2/coverage_parity_test.go:
  - Distance target coverage across minDistance, maxDistance,
    MinDistanceTo{Point,Edge,Cell,ShapeIndex}Target, and
    MaxDistanceToEdgeTarget.
  - Public API parity tests for Polyline, LaxPolyline, LaxLoop,
    PointVector, CellUnion, Cell, CellID, PaddedCell, ShapeEdgeID, Edge,
    EdgeIterator, Cap, Point, Rect, s1.Interval, r2.Rect, edge crossing
    and distance helpers, and CellIndexContentsIterator.
  - Port of C++ s2builderutil_snap_functions_test.cc separation ratio
    invariants across all CellIDSnapper levels and IntLatLngSnapper
    exponents.
  - Non-vacuous Loop lossless encode/decode roundtrips and failing
    writer / truncated reader error paths across encoder/decoder
    primitives.
  - Randomized brute-force vs optimized ClosestEdgeQuery and
    FurthestEdgeQuery equivalence checks across regular loop, fractal
    loop, and point cloud ShapeIndexes, plus EdgeQuery.Reset reuse.
```
</details>

<details>
<summary><strong>PR #384 — <code>phase3-fuzz-suite</code></strong> (<code>d4ad1e2</code>) — s2: add 10 Go fuzz targets and s2fuzzing-style domain helpers</summary>

- **PR URL**: https://github.com/golang/geo/pull/384
- **Branch**: [`phase3-fuzz-suite`](https://github.com/rsned/geo/tree/phase3-fuzz-suite)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 29 files changed, 645 insertions(+), 175 deletions(-)
- **Current Title**: `s2: add 10 Go fuzz targets and s2fuzzing-style domain helpers`

```text
- Add s2/fuzz_helpers_test.go with fuzzPoint, fuzzLatLng, and fuzzCellID
  domain helpers handling NaN, Inf, zero, and subnormal inputs (analogous
  to C++ s2fuzzing.h).
- Add 10 Go testing.F fuzz targets in s2/fuzz_test.go covering codecs
  (FuzzDecodeCap, FuzzDecodeRect, FuzzDecodeLoop, FuzzPointCompression)
  and core geometry invariants (FuzzPredicates, FuzzEdgeCrossings,
  FuzzEdgeDistances, FuzzEdgeTessellator, FuzzRegionCoverer,
  FuzzClosestEdgeQuery).
- All 10 seed corpora pass under go test -race and 1-2s active fuzzing
  runs cleanly with zero failures (and FuzzEdgeDistances independently
  reproduces the pre-#361 Project pole bug when the pole guard is removed).
```
</details>

<details>
<summary><strong>PR #385 — <code>perf-edgequery-maxresults-pruning</code></strong> (<code>3ef318f</code>) — s2: tighten EdgeQuery distanceLimit for bounded MaxResults > 1</summary>

- **PR URL**: https://github.com/golang/geo/pull/385
- **Branch**: [`perf-edgequery-maxresults-pruning`](https://github.com/rsned/geo/tree/perf-edgequery-maxresults-pruning)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 29 files changed, 604 insertions(+), 187 deletions(-)
- **Current Title**: `s2: tighten EdgeQuery distanceLimit for bounded MaxResults > 1`

```text
Previously EdgeQuery.addResult only tightened e.distanceLimit when
MaxResults == 1, causing any bounded top-K query (1 < MaxResults <
maxQueryResults) to scan the entire ShapeIndex without priority-queue
pruning and sort all edges at the end.

This change:
- Keeps MaxResults == 1 in-place (O(1) space, no post-sort).
- For 1 < MaxResults <= 64, maintains a sorted deduplicated slice in
  e.results (zero extra map allocations) and tightens e.distanceLimit to
  results[K-1].distance - maxError once K results are found.
- For 64 < MaxResults < maxQueryResults, maintains a bounded max-heap in
  e.results (root at index 0 is the K-th worst result) with a reused
  resultSet map for O(1) deduplication and O(1) limit tightening.
- Preserves caller-owned slice semantics across repeated FindEdges calls.

Benchmarks on a 3,072-edge fractal loop (3-run medians, AMD EPYC 7B13,
-benchtime=200ms):
- ClosestEdgeQuery/k=1:    10.7 us ->  9.3 us (-12.9%, 1.15x; 1,854 B ->  1,477 B)
- ClosestEdgeQuery/k=5:  2137.8 us -> 14.4 us (-99.3%, 148x; 488,057 B ->  2,528 B; 15,262 -> 173 allocs)
- ClosestEdgeQuery/k=10: 2073.0 us -> 17.8 us (-99.1%, 116x; 488,053 B ->  3,320 B; 15,262 -> 220 allocs)
- ClosestEdgeQuery/k=100:2143.7 us -> 76.3 us (-96.4%,  28x; 488,052 B -> 14,524 B; 15,262 -> 714 allocs)
- FurthestEdgeQuery/k=5: 2067.1 us -> 21.4 us (-99.0%,  97x; 483,634 B ->  3,607 B; 14,720 -> 264 allocs)
- FurthestEdgeQuery/k=100:1972.0 us -> 91.3 us (-95.4%, 22x; 483,634 B -> 16,450 B; 14,720 -> 889 allocs)
```
</details>

<details>
<summary><strong>PR #386 — <code>fix-cell-distance-to-edge-flake</code></strong> (<code>c778155</code>) — s2: fix TestCellDistanceToEdge near-Pi tolerance flake (#120)</summary>

- **PR URL**: https://github.com/golang/geo/pull/386
- **Branch**: [`fix-cell-distance-to-edge-flake`](https://github.com/rsned/geo/tree/fix-cell-distance-to-edge-flake)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 1 file changed, 27 insertions(+), 5 deletions(-)
- **Current Title**: `s2: fix TestCellDistanceToEdge near-Pi tolerance flake (#120)`

```text
TestCellDistanceToEdge failed ~0.24% of runs (12/5000 in a 5M-case sweep)
with identical antipodal errors (179.9999976 vs 180.0000000 deg, a 4.215e-8
rad difference exceeding the 3e-8 heuristic).

Near Pi (length2 ~= 4), normalizing cell vertices in UVW order
(Cell.Distance -> vertexChordDist2) versus XYZ order (Cell.Vertex in
minDistanceToEdgeBruteForce) can differ by a few ULPs (e.g.
3.9999999999999987 vs 4.0). Because d(2*asin(sqrt(x)/2))/dx diverges at
x = 4, even errors well inside ChordAngle.MaxPointError()
(18*eps ~= 4e-15, mapping to sqrt(18*eps) ~= 6.32e-8 rad) exceed 3e-8.

Changes:
- Update TestCellDistanceToEdge's > Pi/2 tolerance from 3e-8 to 7e-8 to
  match s1.ChordAngle.MaxPointError() near Pi, and remove the Issue #120
  TODO comments.
- Add deterministic TestCellDistanceToEdgeNearAntipodal covering an exact
  failing level-28 antipodal case in both ChordAngle and s1.Angle space.

Verified with 10,000 runs (10M random cell/edge checks) plus -race: 0/10,000
failures (down from 12/5,000 on master).
```
</details>

<details>
<summary><strong>PR #387 — <code>phase4-perf-encode-zero-reflection</code></strong> (<code>b2b4dee</code>) — s2: eliminate encoding/binary reflection in encoder and decoder</summary>

- **PR URL**: https://github.com/golang/geo/pull/387
- **Branch**: [`phase4-perf-encode-zero-reflection`](https://github.com/rsned/geo/tree/phase4-perf-encode-zero-reflection)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 29 files changed, 434 insertions(+), 208 deletions(-)
- **Current Title**: `s2: eliminate encoding/binary reflection in encoder and decoder`

```text
Replace binary.Write / binary.Read reflection calls and per-byte []byte{x}
allocations across encoder.write* and decoder.read* with direct
binary.LittleEndian.PutUint* / Uint* and io.ByteWriter / io.ByteReader fast
paths, while keeping a lazily allocated reusable buffer slice so the
encoder and decoder structs themselves remain stack-allocated.

Add bit-exact wire-format verification against encoding/binary in
s2/encode_codec_test.go.

Measured benchmarks (AMD EPYC 7B13, -benchtime=100ms -count=5, medians):
- Encode/Polyline256:            24747 ->   5292 ns/op (-78.6%, 4.7x),  6152 ->    16 B/op ( 770 -> 1 alloc)
- Encode/Loop256:                24641 ->   5646 ns/op (-77.1%, 4.4x),  6200 ->    16 B/op ( 777 -> 1 alloc)
- Encode/CellUnion100:            3187 ->  784.1 ns/op (-75.4%, 4.1x),   816 ->    16 B/op ( 102 -> 1 alloc)
- Encode/Rect:                   150.4 ->   60.0 ns/op (-60.1%, 2.5x),    40 ->    16 B/op (   5 -> 1 alloc)
- Encode/Cap:                    129.1 ->   54.8 ns/op (-57.5%, 2.4x),    32 ->    16 B/op (   4 -> 1 alloc)
- Encode/Point:                  120.5 ->   52.9 ns/op (-56.1%, 2.3x),    32 ->    16 B/op (   4 -> 1 alloc)
- Encode/Polygon1024Lossless:   186251 -> 103186 ns/op (-44.6%, 1.8x),  3092 -> 3 allocs
- Encode/Polygon1024Compressed: 129834 -> 103513 ns/op (-20.3%),        1049 -> 5 allocs
- EncodePointsCompressed/16384: 783336 -> 398750 ns/op (-49.1%, 2.0x)
- Decode/CellUnion100:            4317 ->   1902 ns/op (-55.9%, 2.3x),  1712 ->   904 B/op ( 103 -> 2 allocs)
- Decode/Point:                   93.7 ->   62.9 ns/op (-32.9%),          16 ->     8 B/op (   2 -> 1 alloc)
- Decode/CellID:                  40.1 ->   33.4 ns/op (-16.8%)
- Decode/Cap:                     80.0 ->   71.3 ns/op (-10.9%)
- RectDecode:                     90.8 ->   80.3 ns/op (-11.6%)
```
</details>

<details>
<summary><strong>PR #388 — <code>phase4-perf-regioncoverer-and-cell-distance</code></strong> (<code>3c139b2</code>) — s2: optimize RegionCoverer covering passes and Cell cell-to-cell distances</summary>

- **PR URL**: https://github.com/golang/geo/pull/388
- **Branch**: [`phase4-perf-regioncoverer-and-cell-distance`](https://github.com/rsned/geo/tree/phase4-perf-regioncoverer-and-cell-distance)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 30 files changed, 505 insertions(+), 239 deletions(-)
- **Current Title**: `s2: optimize RegionCoverer covering passes and Cell cell-to-cell distances`

```text
- s2/regioncoverer.go:
  - Eliminate redundant Normalize/Denormalize passes in Covering,
    InteriorCovering, CellUnion, and InteriorCellUnion (normalize once in
    coveringInternal; denormalize once in Covering/InteriorCovering).
  - Use cell.Children() in expandChildren instead of 4x CellFromCellID.
  - Replace container/heap any-boxing priorityQueue with an inline typed
    binary heap.
- s2/cell.go:
  - DistanceToCell(): add same-face UV facing-edge pruning (4 checks for
    1D-separated cells, 12 for diagonally separated cells vs 32) and use
    UpdateMinInteriorDistance on the second cross-face pass matching C++.
  - MaxDistanceToCell(): check the 16 vertex-to-vertex pairs first and
    return immediately when maxDist <= RightChordAngle (hemisphere convexity).
- Add 10,000-pair randomized brute-force parity tests in
  s2/cell_distance_test.go.

Measured benchmarks (AMD EPYC 7B13, -benchtime=100ms -count=5, medians):
- CellDistanceToCellSameFace/level=10: 630.7 -> 251.0 ns/op (-60.2%, 2.5x)
- CellDistanceToCellSameFace/level=20: 629.7 -> 249.9 ns/op (-60.3%, 2.5x)
- CellDistanceToCellSameFace/level=30: 621.2 -> 252.2 ns/op (-59.4%, 2.5x)
- CellDistanceToCell (arbitrary):      639.6 -> 470.6 ns/op (-26.4%, 1.4x)
- CellMaxDistanceToCell:               885.1 -> 751.4 ns/op (-15.1%)
- RegionCovererCoveringLoop/edges=256: 37341 -> 30201 ns/op (-19.1%)
- RegionCovererCoveringLoop/edges=16k: 25157 -> 21186 ns/op (-15.8%)
- RegionCovererCoveringLoop/edges=16:  55859 -> 49720 ns/op (-11.0%)
```
</details>

<details>
<summary><strong>PR #389 — <code>promote-edge-vector-shape</code></strong> (<code>2632c3c</code>) — s2: promote EdgeVectorShape out of _test.go into exported API</summary>

- **PR URL**: https://github.com/golang/geo/pull/389
- **Branch**: [`promote-edge-vector-shape`](https://github.com/rsned/geo/tree/promote-edge-vector-shape)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 30 files changed, 357 insertions(+), 276 deletions(-)
- **Current Title**: `s2: promote EdgeVectorShape out of _test.go into exported API`

```text
Promotes EdgeVectorShape from s2/edge_vector_shape_test.go to s2/edge_vector_shape.go,
matching C++ S2EdgeVectorShape (s2edge_vector_shape.h):
- Exports EdgeVectorShape (useful zero value with default Dimension() == 1)
- Adds EdgeVectorShapeFromPoints(a, b) and EdgeVectorShapeFromEdges(edges)
- Adds SetDimension(dim) matching C++ set_dimension()
- Consolidates tests into s2/edge_vector_shape_test.go (removing _test_test.go),
  adding TestEdgeVectorShapeEdgeAccess and defensive-copy/ShapeIndex tests while
  keeping unexported package-test aliases for zero conflict with other PRs.
```
</details>

<details>
<summary><strong>PR #390 — <code>promote-s2textformat</code></strong> (<code>4ef3169</code>) — s2/s2textformat: add exported human-readable geometry parser and formatter</summary>

- **PR URL**: https://github.com/golang/geo/pull/390
- **Branch**: [`promote-s2textformat`](https://github.com/rsned/geo/tree/promote-s2textformat)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 29 files changed, 981 insertions(+), 175 deletions(-)
- **Current Title**: `s2/s2textformat: add exported human-readable geometry parser and formatter`

```text
Adds the s2/s2textformat subpackage (mirroring C++ namespace s2textformat
and existing s2/s2intersect) so downstream Go callers can parse and format
S2 test fixtures and debug dumps without copying s2/textformat_test.go:
- Idiomatic error-returning parsers (ParseLatLngs, ParsePoint, ParsePoints,
  ParseRect, ParseCellUnion, ParseLoop, ParsePolygon, ParsePolyline,
  ParseLaxPolyline, ParseLaxPolygon, ParseShapeIndex) instead of panicking
  or silently dropping malformed input
- Fixes ParseRect("") to return s2.EmptyRect() rather than Null Island
- Must* panic-on-error convenience wrappers for test code
- Formatters (WriteLatLng/Point/Points, FormatLatLng/LatLngs/Point/Points,
  FormatLoop, FormatPolyline, FormatLaxPolyline, FormatPolygon,
  FormatShapeIndex with sparse/removed shape ID support)
```
</details>

<details>
<summary><strong>PR #391 — <code>phase5-polyline-simplifier</code></strong> (<code>e7178db</code>) — s2: add PolylineSimplifier matching modern C++ S2PolylineSimplifier</summary>

- **PR URL**: https://github.com/golang/geo/pull/391
- **Branch**: [`phase5-polyline-simplifier`](https://github.com/rsned/geo/tree/phase5-polyline-simplifier)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 29 files changed, 709 insertions(+), 175 deletions(-)
- **Current Title**: `s2: add PolylineSimplifier matching modern C++ S2PolylineSimplifier`

```text
- Implement PolylineSimplifier (NewPolylineSimplifier, Init, Src, Extend,
  TargetDisc, AvoidDisc) from modern C++ s2polyline_simplifier.{h,cc}.
- Includes deferred rangesToAvoid buffering + avoidRange so AvoidDisc calls
  before the first non-containing TargetDisc preserve multi-gap angular
  constraints, plus conservative spherical-trig error bounds and safe
  handling of negative/antipodal radii.
- Port all 8 C++ s2polyline_simplifier_test.cc tests (including
  AvoidSeveralPoints and the 1,000-iteration Precision stress test), add
  edge-case tests, and add BenchmarkPolylineSimplifier (1,024-vertex loop:
  ~119.6 us/op, 0 B/op, 0 allocs/op).
```
</details>

<details>
<summary><strong>PR #392 — <code>phase5-hausdorff-distance-query</code></strong> (<code>f142b18</code>) — s2: add EdgeQuery.Project/FindEdge/Edge and HausdorffDistanceQuery</summary>

- **PR URL**: https://github.com/golang/geo/pull/392
- **Branch**: [`phase5-hausdorff-distance-query`](https://github.com/rsned/geo/tree/phase5-hausdorff-distance-query)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 30 files changed, 747 insertions(+), 179 deletions(-)
- **Current Title**: `s2: add EdgeQuery.Project/FindEdge/Edge and HausdorffDistanceQuery`

```text
- s2/edge_query.go:
  - Export FindEdge(target), Edge(r), and Project(p, r) matching C++
    S2ClosestEdgeQuery::FindClosestEdge / GetEdge / Project.
- s2/hausdorff_distance_query.go:
  - Implement HausdorffDistanceQuery, HausdorffDistanceQueryOptions,
    DirectedHausdorffResult, and HausdorffResult matching modern C++
    s2hausdorff_distance_query.{h,cc}: DirectedResult, DirectedDistance,
    IsDirectedDistanceLess, Result, Distance, and IsDistanceLess.
  - Uses CompareDistance lower-bound pruning against the previous closest
    projected source point, handles nil/empty/full/removed shapes safely,
    and visits vertices across 0D/1D/2D shapes via Shape.Edge.
- s2/hausdorff_distance_query_test.go:
  - Port all C++ s2hausdorff_distance_query_test.cc tests (polylines,
    point vectors, overlapping polygons with/without interiors, whole
    world / full polygon cases), plus EdgeQuery.Project tests and
    BenchmarkHausdorffDistanceQueryPolygons (~1.59 ms/op for two 256-vertex
    polygons).
```
</details>

<details>
<summary><strong>PR #393 — <code>docs-update-parity-status</code></strong> (<code>ccffef9</code>) — docs: update README.md C++ parity status table to match master</summary>

- **PR URL**: https://github.com/golang/geo/pull/393
- **Branch**: [`docs-update-parity-status`](https://github.com/rsned/geo/tree/docs-update-parity-status)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 1 file changed, 14 insertions(+), 12 deletions(-)
- **Current Title**: `docs: update README.md C++ parity status table to match master`

```text
Audits the C++ parity matrix in README.md against the actual packages
and exported types on master:
- S2EdgeVector -> S2EdgeVectorShape (not yet on master)
- S2ShapeIndexRegion -> 🟡 (partial implementation on master)
- IdSetLexicon, SequenceLexicon -> 🟡 (internal); fix typo ValueSetLexicon -> ValueLexicon
- S2BuilderUtil_* -> 🟡 (Snapper implementations on master)
- Matrix3x3 -> 🟡 (internal in s2); S2Testing, S2TextFormat -> 🟡 (test helpers only)
- Clarify Encode/Decode coverage for core types vs. zero-copy Encoded* types.
```
</details>

<details>
<summary><strong>PR #394 — <code>perf-cap-and-cell-distance</code></strong> (<code>0d9d501</code>) — s2: optimize Cap.IntersectsCell, Cell.Vertex, and Cell.Distance</summary>

- **PR URL**: https://github.com/golang/geo/pull/394
- **Branch**: [`perf-cap-and-cell-distance`](https://github.com/rsned/geo/tree/perf-cap-and-cell-distance)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 102 insertions(+), 59 deletions(-)
- **Current Title**: `s2: optimize Cap.IntersectsCell, Cell.Vertex, and Cell.Distance`

```text
Addresses two major Go-vs-C++ benchmark hotspots identified in our
3-way sweep:

1. Cap.intersects (s2/cap.go):
   - Use cell.EdgeRaw(k) instead of cell.Edge(k), matching C++ S2Cap::Intersects
     and the existing comment explaining why Norm2() is required because the edge
     normal is unnormalized. Eliminates up to 4 vector normalizations per call.

2. Cell.Vertex / VertexRaw and Cell.Distance / BoundaryDistance / MaxDistance
   (s2/cell.go):
   - Replace double c.uv.Vertices() array construction in VertexRaw with a direct
     switch on k, and normalize directly from (u, v, 1) in Vertex.
   - Replace value-copied Cell receiver helpers (uEdgeIsClosest, vEdgeIsClosest,
     vertexChordDist2) with compact inlineable scalar helpers (cornerChordDist2,
     uEdgeIsClosest, vEdgeIsClosest) that reuse u^2/v^2 across all 4 corners and
     avoid per-corner PointFromCoords/ChordAngleBetweenPoints call overhead.

benchstat (-count=6, -benchtime=200ms, AMD EPYC 7B13):
- CapIntersectsCell/kind=small:      190.7 ns -> 96.23 ns (-49.5%, 0 allocs)
- CapIntersectsCell/kind=bulging:    173.4 ns -> 85.59 ns (-50.6%, 0 allocs)
- CapIntersectsCell/kind=hemisphere: 125.4 ns -> 59.64 ns (-52.4%, 0 allocs)
- Cell.Distance:                     63.51 ns -> 28.08 ns (-55.8%, 0 allocs)
- Cell.BoundaryDistance:             64.44 ns -> 29.13 ns (-54.8%, 0 allocs)
- Cell.MaxDistance:                  93.12 ns -> 39.80 ns (-57.3%, 0 allocs)
```
</details>

---

## 4. Unopened Feature / Perf / CI Branches (21 Branches — Saved on Fork, No PRs Yet)

All 21 branches below are pushed to `origin` (`rsned/geo`) for safekeeping. They will go through the strict `/review` + split + commit-description gate before any PRs are opened.

| Branch | SHA | Commits | Base | Diffstat | Current Title | Notes |
| :--- | :--- | ---: | :--- | :--- | :--- | :--- |
| [`bench-phase2d-ci-and-benchstat-harness`](https://github.com/rsned/geo/tree/bench-phase2d-ci-and-benchstat-harness) | `d2dd6fa` | 1 | `37a82b3` (1 commits over `master`) | 33 files changed, 1584 insertions(+), 175 deletions(-) | `ci,cmd/gbench2go: add benchmark smoke workflow and C++/Java-to-Go benchstat converter` | Scrub internal wording from commit message before opening PR |
| [`perf-polyline-alignment-and-pointcompression`](https://github.com/rsned/geo/tree/perf-polyline-alignment-and-pointcompression) | `7046c8d` | 1 | `master` (`6f3754a`) | 4 files changed, 377 insertions(+), 209 deletions(-) | `s2: optimize polyline alignment DP and compressed point coding` | Saved on fork; pending strict `/review` before opening PR |
| [`perf-predicates-double-double`](https://github.com/rsned/geo/tree/perf-predicates-double-double) | `ca95ab3` | 1 | `master` (`6f3754a`) | 3 files changed, 1627 insertions(+), 2 deletions(-) | `s2: add zero-alloc double-double intermediate precision tier for predicates` | Saved on fork; pending strict `/review` before opening PR |
| [`perf-shapeindex-build-arena`](https://github.com/rsned/geo/tree/perf-shapeindex-build-arena) | `af4d347` | 1 | `master` (`6f3754a`) | 2 files changed, 187 insertions(+), 66 deletions(-) | `s2: eliminate per-edge and per-cell allocations during ShapeIndex.Build` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-binary-marshaler`](https://github.com/rsned/geo/tree/phase5-binary-marshaler) | `ad92f21` | 1 | `master` (`6f3754a`) | 2 files changed, 1319 insertions(+) | `s2: implement encoding.BinaryMarshaler, BinaryUnmarshaler, and BinaryAppender` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-boolean-operation`](https://github.com/rsned/geo/tree/phase5-boolean-operation) | `61f974b` | 7 | stacked on `phase5-winding-and-buffer-operation` (`63a40eb`) | 22 files changed, 11012 insertions(+) | `s2: add FindPolygonDegeneracies, ClosedSetNormalizer, and BooleanOperation (Tier 3B)` | Depends on Builder stack |
| [`phase5-builder-core`](https://github.com/rsned/geo/tree/phase5-builder-core) | `07479de` | 4 | stacked on `phase5-builder-graph` (`521d2e8`) | 10 files changed, 6018 insertions(+) | `s2: implement S2Builder core snap-rounding engine` | Stacked on Builder exact predicates/graph |
| [`phase5-builder-exact-predicates`](https://github.com/rsned/geo/tree/phase5-builder-exact-predicates) | `a8e1201` | 1 | `37a82b3` (1 commits over `master`) | 29 files changed, 1822 insertions(+), 175 deletions(-) | `s2: port remaining exact predicates for S2Builder` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-builder-graph`](https://github.com/rsned/geo/tree/phase5-builder-graph) | `521d2e8` | 1 | `master` (`6f3754a`) | 2 files changed, 1736 insertions(+) | `s2: port S2Builder::Graph, GraphOptions, and Layer interface` | Stacked on Builder exact predicates |
| [`phase5-builder-layers`](https://github.com/rsned/geo/tree/phase5-builder-layers) | `a2f54e5` | 5 | stacked on `phase5-builder-core` (`07479de`) | 12 files changed, 6767 insertions(+) | `s2: implement core S2Builder layers (Polygon, Polyline, PolylineVector, Indexed)` | Stacked on Builder core/graph |
| [`phase5-cell-index-iterator`](https://github.com/rsned/geo/tree/phase5-cell-index-iterator) | `e2b9f54` | 1 | `master` (`6f3754a`) | 2 files changed, 131 insertions(+), 22 deletions(-) | `s2: implement CellIndexIterator, LabelledCell, NumCells, and Clear` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-chain-interpolation-query`](https://github.com/rsned/geo/tree/phase5-chain-interpolation-query) | `0af6d3d` | 1 | `master` (`6f3754a`) | 2 files changed, 541 insertions(+) | `s2: add ChainInterpolationQuery for cumulative distance interpolation along Shape chains` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-closest-cell-query`](https://github.com/rsned/geo/tree/phase5-closest-cell-query) | `c229351` | 2 | stacked on `phase5-cell-index-iterator` (`e2b9f54`) | 6 files changed, 1113 insertions(+), 46 deletions(-) | `s2: add ClosestCellQuery, queryOptions.Region, and MinDistanceToCellUnionTarget` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-iter-seq-iterators`](https://github.com/rsned/geo/tree/phase5-iter-seq-iterators) | `684d10f` | 1 | `master` (`6f3754a`) | 2 files changed, 1168 insertions(+) | `s2: add Go 1.25 iter.Seq and iter.Seq2 range-over-func iterators` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-lax-polyline`](https://github.com/rsned/geo/tree/phase5-lax-polyline) | `6eac569` | 1 | `master` (`6f3754a`) | 3 files changed, 517 insertions(+), 72 deletions(-) | `s2: complete LaxPolyline accessors and add LaxClosedPolyline` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-multi-operation`](https://github.com/rsned/geo/tree/phase5-multi-operation) | `be53c5b` | 7 | stacked on `phase5-winding-and-buffer-operation` (`63a40eb`) | 20 files changed, 10298 insertions(+) | `s2: implement MultiOperation for N-way polygon booleans` | Stacked on `phase5-winding-and-buffer-operation` |
| [`phase5-point-index-and-closest-query`](https://github.com/rsned/geo/tree/phase5-point-index-and-closest-query) | `8f0148f` | 1 | `master` (`6f3754a`) | 4 files changed, 1256 insertions(+) | `s2: add zero-dependency generic PointIndex[T] and ClosestPointQuery[T]` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-polygon-complement-and-distance`](https://github.com/rsned/geo/tree/phase5-polygon-complement-and-distance) | `9ca9c47` | 1 | `master` (`6f3754a`) | 3 files changed, 334 insertions(+), 1 deletion(-) | `s2: add Loop.Clone, Polygon.Clone, PolygonFromComplement, DistanceToPoint, and Project` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-shapeindex-buffered-region`](https://github.com/rsned/geo/tree/phase5-shapeindex-buffered-region) | `14b6d2b` | 2 | stacked on `phase3-shapeindex-region` (`2ea687f`) | 31 files changed, 1291 insertions(+), 209 deletions(-) | `s2: implement ShapeIndexBufferedRegion` | Stacked on `phase3-shapeindex-region` (`#380`) |
| [`phase5-value-lexicon`](https://github.com/rsned/geo/tree/phase5-value-lexicon) | `5c021bb` | 1 | `master` (`6f3754a`) | 2 files changed, 674 insertions(+) | `s2: implement generic ValueLexicon and CustomValueLexicon` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-winding-and-buffer-operation`](https://github.com/rsned/geo/tree/phase5-winding-and-buffer-operation) | `63a40eb` | 6 | stacked on `phase5-builder-layers` (`a2f54e5`) | 18 files changed, 8836 insertions(+) | `s2: add LaxPolygonLayer, WindingOperation, and BufferOperation (Tier 3A)` | Saved on fork; pending strict `/review` before opening PR |

### Current Titles & Bodies for Unopened Branches

<details>
<summary><strong><code>bench-phase2d-ci-and-benchstat-harness</code></strong> (<code>d2dd6fa</code>) — ci,cmd/gbench2go: add benchmark smoke workflow and C++/Java-to-Go benchstat converter</summary>

- **Branch**: [`bench-phase2d-ci-and-benchstat-harness`](https://github.com/rsned/geo/tree/bench-phase2d-ci-and-benchstat-harness)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 33 files changed, 1584 insertions(+), 175 deletions(-)
- **Notes**: Scrub internal wording from commit message before opening PR
- **Current Title**: `ci,cmd/gbench2go: add benchmark smoke workflow and C++/Java-to-Go benchstat converter`

```text
Adds:
- .github/workflows/benchmarks.yml: PR 1x benchmark smoke gate + weekly/manual
  multi-count baseline job with benchstat-ready artifact upload (Scorecard-compliant
  pinned SHAs, permissions: contents: read, safe package-arg validation).
- cmd/gbench2go: zero-dependency CLI converting both C++ Google Benchmark JSON
  (open-source cpu_time/time_unit and upstream C++ cpu_time_ns formats) and Java S2
  JMH JSON (-rf json, primaryMetric.rawData iterations) into Go testing.B format
  with S2 benchmark name & parameter mapping for side-by-side benchstat comparisons.
```
</details>

<details>
<summary><strong><code>perf-polyline-alignment-and-pointcompression</code></strong> (<code>7046c8d</code>) — s2: optimize polyline alignment DP and compressed point coding</summary>

- **Branch**: [`perf-polyline-alignment-and-pointcompression`](https://github.com/rsned/geo/tree/perf-polyline-alignment-and-pointcompression)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 4 files changed, 377 insertions(+), 209 deletions(-)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: optimize polyline alignment DP and compressed point coding`

```text
Optimizes three of the largest Go-vs-C++ benchmark hotspots identified in
our 3-way sweep:

1. Polyline alignment (s2/polyline_alignment.go):
   - ExactVertexAlignmentCost: hoist row vertex coordinates, prove slice
     bounds for BCE, compute Euclidean chord distance directly, and replace
     math.Min with direct comparisons to avoid NaN/signed-zero branching.
   - dynamicTimewarp / newCostTable: allocate a single contiguous backing
     slice for costTable (reducing rows+1 allocations to 2) and add an
     unchecked interior-column fast path.

2. Compressed point encoding/decoding (s2/pointcompression.go, s2/interleave.go):
   - Replace 16-entry lookup table deinterleaveUint32 with branchless SWAR
     bit compaction (compactEvenBits).
   - Inline order-2 derivative coding on the stack (eliminating heap-allocated
     nthDerivativeCoder instances and per-vertex loops).
   - Peel vertex 0 out of the vertex loop (removing indirect function calls),
     iterate face runs directly, precompute exact 2^-level inverse scale, and
     normalize (u, v, 1) directly without zero-vector checks.
   - Fast-path concrete *bytes.Reader / *bytes.Buffer varint decoding to
     avoid per-byte io.ByteReader interface dispatch.
   - Batch compressed point varints into a 512-byte buffer during encoding,
     eliminating per-vertex io.Writer calls and heap escapes.

benchstat (-count=6, -benchtime=200ms, AMD EPYC 7B13):
- ExactVertexAlignmentCost/vertices=16:   3859 ns ->  847.5 ns (-78.0%)
- ExactVertexAlignmentCost/vertices=64:   62.3 us ->  13.30 us (-78.6%, 4.68x)
- ExactVertexAlignmentCost/vertices=256: 999.3 us -> 196.80 us (-80.3%, 5.08x)
- ExactVertexAlignment/vertices=256:     787.3 us -> 440.10 us (-44.1%, 260 -> 5 allocs)
- EncodePointsCompressed/1024/level=20:  49.13 us ->  13.79 us (-71.9%, 1036 -> 7 allocs)
- EncodePointsCompressed/256/level=10:   12.54 us ->   3.79 us (-69.8%, 266 -> 7 allocs)
- DecodePointsCompressed/64/level=20:     3.80 us ->   2.68 us (-29.5%)
- DecodePointsCompressed/256/level=30:   15.55 us ->  10.50 us (-32.5%)
```
</details>

<details>
<summary><strong><code>perf-predicates-double-double</code></strong> (<code>ca95ab3</code>) — s2: add zero-alloc double-double intermediate precision tier for predicates</summary>

- **Branch**: [`perf-predicates-double-double`](https://github.com/rsned/geo/tree/perf-predicates-double-double)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 3 files changed, 1627 insertions(+), 2 deletions(-)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: add zero-alloc double-double intermediate precision tier for predicates`

```text
Add a self-contained, zero-allocation double-double (2x float64, ~106-bit
significand using IEEE-754 TwoSum/QuickTwoSum/TwoProd via math.FMA)
intermediate precision tier in s2/predicates_dd.go and wire it into
s2/predicates.go between float64 triage and heap-allocating math/big.Float
exact arithmetic for:

- expensiveSign (ddSign via longest-edge cyclic permutation)
- CompareDistances (ddCompareDistances via cos^2 and sin^2 identities)
- CompareDistance (ddCompareDistance via cos^2 and sin^2 identities, plus
  r == 0 && x == y fast path with zero-vector/non-finite guard)
- SignDotProd (ddSignDotProd)
- CircleEdgeIntersectionOrdering (ddIntersectionOrdering)

Error bounds follow Joldes-Muller-Popescu (2017) with conservative elementary
forward bounds, input norm guards (|v| <= 1e6) preventing overflow and
subnormal amplification, a 2^-900 additive underflow floor, and finiteness
checks so any non-zero dd sign is mathematically guaranteed to match exact
big.Float arithmetic.

Verified with 150,000+ adversarial tests (0 disagreements, >=99.99%
resolution of non-zero float64 triage failures), zero-alloc assertions,
go vet ./..., and go test -race ./... across all packages.

benchstat (n=10, linux/amd64 AMD EPYC 7B13):

name                                      old time/op   new time/op   delta
RobustSignAlmostCollinear-64              2333.0ns ±2%   133.0ns ±2%  -94.30% (p=0.000)
CompareDistancesNearTie-64                3703.0ns ±2%    99.3ns ±1%  -97.32% (p=0.000)
CompareDistanceNearTie-64                 2596.5ns ±3%    83.8ns ±3%  -96.77% (p=0.000)
SignDotProdNearOrthogonal-64               701.8ns ±4%    21.7ns ±1%  -96.90% (p=0.000)
CircleEdgeIntersectionOrderingNearTie-64  5756.0ns ±2%   159.8ns ±1%  -97.22% (p=0.000)
RobustSignSimple-64                          6.79ns ±2%    6.62ns ±2%  -2.48% (p=0.007)
RobustSignNearCollinear-64                  2.38µs ±2%    2.41µs ±2%       ~  (p=0.128)

name                                      old B/op      new B/op      delta
RobustSignAlmostCollinear-64               1992B ±0%        0B ±0%   -100.00% (p=0.000)
CompareDistancesNearTie-64                 3048B ±0%        0B ±0%   -100.00% (p=0.000)
CompareDistanceNearTie-64                  2184B ±0%        0B ±0%   -100.00% (p=0.000)
SignDotProdNearOrthogonal-64                648B ±0%        0B ±0%   -100.00% (p=0.000)
CircleEdgeIntersectionOrderingNearTie-64   5016B ±0%        0B ±0%   -100.00% (p=0.000)
RobustSignSimple-64                           0B ±0%        0B ±0%         ~  (p=1.000)
RobustSignNearCollinear-64                 1944B ±0%     1944B ±0%         ~  (p=1.000)

name                                      old allocs/op new allocs/op delta
RobustSignAlmostCollinear-64                  46 ±0%        0 ±0%    -100.00% (p=0.000)
CompareDistancesNearTie-64                    63 ±0%        0 ±0%    -100.00% (p=0.000)
CompareDistanceNearTie-64                     44 ±0%        0 ±0%    -100.00% (p=0.000)
SignDotProdNearOrthogonal-64                  16 ±0%        0 ±0%    -100.00% (p=0.000)
CircleEdgeIntersectionOrderingNearTie-64     113 ±0%        0 ±0%    -100.00% (p=0.000)
RobustSignSimple-64                            0 ±0%        0 ±0%          ~  (p=1.000)
RobustSignNearCollinear-64                    46 ±0%       46 ±0%          ~  (p=1.000)
```
</details>

<details>
<summary><strong><code>perf-shapeindex-build-arena</code></strong> (<code>af4d347</code>) — s2: eliminate per-edge and per-cell allocations during ShapeIndex.Build</summary>

- **Branch**: [`perf-shapeindex-build-arena`](https://github.com/rsned/geo/tree/perf-shapeindex-build-arena)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 187 insertions(+), 66 deletions(-)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: eliminate per-edge and per-cell allocations during ShapeIndex.Build`

```text
Introduces an indexBuildScratch arena for applyUpdatesInternal that cuts
ShapeIndex.Build allocations by 88% geomean (up to -96.7% at 4096 edges)
without changing any exported APIs or modifying s.cells/s.cellMap semantics:

- Pass PaddedCell by value in updateEdges using value-returning helpers
  paddedCellFromCellID and childPaddedCell (computing the single child
  CellID directly instead of all 4 via Children()), eliminating per-node
  PaddedCell heap escapes.
- Allocate initial face clippedEdges in a contiguous backing slice and
  allocate split clippedEdges from geometrically growing chunked slabs.
- Reuse per-depth childEdges [2][2][]*clippedEdge scratch slices across
  sibling recursive calls (grown on demand by depth).
- Allocate ShapeIndexCell, clippedShape, []*clippedShape, and []int edge
  IDs from chunked slabs in makeIndexCell.

benchstat (-count=6, -benchtime=200ms, AMD EPYC 7B13):
- regular/edges=48:        35.80 us -> 34.46 us (-3.7%),  28.6 KiB -> 26.6 KiB (-6.9%),   273 -> 111 allocs (-59.3%)
- regular/edges=256:       187.6 us -> 156.8 us (-16.4%), 146.7 KiB -> 129.2 KiB (-11.9%), 1111 -> 241 allocs (-78.3%)
- regular/edges=1024:      918.2 us -> 759.9 us (-17.2%), 746.7 KiB -> 598.7 KiB (-19.8%), 4676 -> 370 allocs (-92.1%)
- regular/edges=4096:      4.413 ms -> 2.964 ms (-32.8%), 3.560 MiB -> 2.712 MiB (-23.8%), 19386 -> 642 allocs (-96.7%)
- concentric/edges=1024:   990.6 us -> 779.7 us (-21.3%), 705.4 KiB -> 621.0 KiB (-12.0%), 4345 -> 401 allocs (-90.8%)
- geomean:                 -18.84% sec/op, -15.12% B/op, -88.36% allocs/op
```
</details>

<details>
<summary><strong><code>phase5-binary-marshaler</code></strong> (<code>ad92f21</code>) — s2: implement encoding.BinaryMarshaler, BinaryUnmarshaler, and BinaryAppender</summary>

- **Branch**: [`phase5-binary-marshaler`](https://github.com/rsned/geo/tree/phase5-binary-marshaler)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 1319 insertions(+)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: implement encoding.BinaryMarshaler, BinaryUnmarshaler, and BinaryAppender`

```text

```
</details>

<details>
<summary><strong><code>phase5-boolean-operation</code></strong> (<code>61f974b</code>) — s2: add FindPolygonDegeneracies, ClosedSetNormalizer, and BooleanOperation (Tier 3B)</summary>

- **Branch**: [`phase5-boolean-operation`](https://github.com/rsned/geo/tree/phase5-boolean-operation)
- **Base**: stacked on `phase5-winding-and-buffer-operation` (`63a40eb`) | **Diffstat**: 22 files changed, 11012 insertions(+)
- **Notes**: Depends on Builder stack
- **Commits**:
  - `521d2e8` `s2: port S2Builder::Graph, GraphOptions, and Layer interface`
  - `fbba41a` `s2: port remaining exact predicates for S2Builder`
  - `e8038d0` `s2: add zero-dependency generic PointIndex[T] and ClosestPointQuery[T]`
  - `07479de` `s2: implement S2Builder core snap-rounding engine`
  - `a2f54e5` `s2: implement core S2Builder layers (Polygon, Polyline, PolylineVector, Indexed)`
  - `63a40eb` `s2: add LaxPolygonLayer, WindingOperation, and BufferOperation (Tier 3A)`
  - `61f974b` `s2: add FindPolygonDegeneracies, ClosedSetNormalizer, and BooleanOperation (Tier 3B)`
- **Current Title**: `s2: add FindPolygonDegeneracies, ClosedSetNormalizer, and BooleanOperation (Tier 3B)`

```text
Implements the Tier 3B constructive geometry stack on S2Builder & WindingOperation:
- FindPolygonDegeneracies and IsFullyDegenerate classifying degenerate
  polygon vertices and sibling edge pairs as shells or holes (with both
  brute-force and indexed crossing-parity fallback).
- ClosedSetNormalizer and NormalizeClosedSet demoting degenerate polygon
  shells to polylines/points, discarding degenerate holes, and suppressing
  coincident lower-dimensional edges.
- BooleanOperation (Union, Intersection, Difference, SymmetricDifference)
  supporting 1-layer and 3-layer (points/polylines/polygons) outputs,
  PolygonModel (Open/SemiOpen/Closed), PolylineModel (Open/SemiOpen/Closed),
  predicates (BooleanOpIsEmpty, BooleanOpIntersects, BooleanOpContains,
  BooleanOpEquals), and PolygonFrom{Union,Intersection,Difference,
  SymmetricDifference} helpers.
```
</details>

<details>
<summary><strong><code>phase5-builder-core</code></strong> (<code>07479de</code>) — s2: implement S2Builder core snap-rounding engine</summary>

- **Branch**: [`phase5-builder-core`](https://github.com/rsned/geo/tree/phase5-builder-core)
- **Base**: stacked on `phase5-builder-graph` (`521d2e8`) | **Diffstat**: 10 files changed, 6018 insertions(+)
- **Notes**: Stacked on Builder exact predicates/graph
- **Commits**:
  - `521d2e8` `s2: port S2Builder::Graph, GraphOptions, and Layer interface`
  - `fbba41a` `s2: port remaining exact predicates for S2Builder`
  - `e8038d0` `s2: add zero-dependency generic PointIndex[T] and ClosestPointQuery[T]`
  - `07479de` `s2: implement S2Builder core snap-rounding engine`
- **Current Title**: `s2: implement S2Builder core snap-rounding engine`

```text
Ports the core S2Builder snap-rounding engine from C++ s2builder.{h,cc}:

- BuilderOptions (Snapper, SplitCrossingEdges, IntersectionTolerance,
  Idempotent, EdgeSnapRadius, MaxEdgeDeviation)
- Builder (StartLayer, AddPoint, AddEdge, AddPolyline, AddLoop, AddPolygon,
  AddShape, AddIsFullPolygonPredicate, ForceVertex, AddIntersection,
  PushLabel, PopLabel, SetLabel, ClearLabels, Build)
- Site selection (forced sites, CellID-ordered greedy site selection using
  PointIndex + ClosestPointQuery + exact CompareDistance, idempotency check)
- Crossing edge splitting via CrossingEdgeQuery + Intersection
- Exact limited-radius Voronoi edge snapping (CompareEdgeDistance,
  VoronoiSiteExclusion, EdgeCircumcenterSign)
- Extra/separation site insertion for MaxEdgeDeviation (isEdgeBNearEdgeA),
  MinEdgeVertexSeparation, and forced-site topology preservation
- Multi-layer edge snapping, ProcessBuilderGraphEdges, vertex filtering,
  and BuilderLayer dispatch.
- Verified with unit tests covering labels, vertex merging, idempotency,
  crossing edge splits, CellIDSnapper separation invariants, long edge
  splitting, and error handling under go test -race.
```
</details>

<details>
<summary><strong><code>phase5-builder-exact-predicates</code></strong> (<code>a8e1201</code>) — s2: port remaining exact predicates for S2Builder</summary>

- **Branch**: [`phase5-builder-exact-predicates`](https://github.com/rsned/geo/tree/phase5-builder-exact-predicates)
- **Base**: `37a82b3` (1 commits over `master`) | **Diffstat**: 29 files changed, 1822 insertions(+), 175 deletions(-)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: port remaining exact predicates for S2Builder`

```text
Ports the six remaining exact geometric predicates from C++ s2predicates
into standalone files (s2/predicates_exact.go and s2/predicates_exact_test.go)
so this PR merges cleanly alongside pending predicates precision fixes:

- CompareEdgeDistance (triage sin^2/cos^2 line distance + exact fallback)
- CompareEdgePairDistance (CrossingSign != DoNotCross + endpoint distances)
- CompareEdgeDirections (triage + exact dot product of edge normals)
- CircleEdgeIntersectionSign (Lagrange triple-product triage 14*eps + exact)
- EdgeCircumcenterSign (triage + degree-20 exact + pedestal symbolic tie-break)
- VoronoiSiteExclusion and Excluded enum (triage + exact + d < 0 handling +
  symbolic tie-break at shared coverage endpoints)

Includes full C++ coverage tests, 1,000-iteration randomized consistency
tests verifying float64 triage agrees with exact/symbolic arithmetic, and
zero-allocation benchmarks on the float64 fast path (3-run medians,
AMD EPYC 7B13, -benchtime=200ms):
- BenchmarkCompareEdgeDistance:          32.3 ns/op (0 B/op, 0 allocs/op)
- BenchmarkCompareEdgePairDistance:     153.4 ns/op (0 B/op, 0 allocs/op)
- BenchmarkCompareEdgeDirections:        12.3 ns/op (0 B/op, 0 allocs/op)
- BenchmarkCircleEdgeIntersectionSign:    6.4 ns/op (0 B/op, 0 allocs/op)
- BenchmarkEdgeCircumcenterSign:         40.7 ns/op (0 B/op, 0 allocs/op)
- BenchmarkVoronoiSiteExclusion:         62.9 ns/op (0 B/op, 0 allocs/op)
```
</details>

<details>
<summary><strong><code>phase5-builder-graph</code></strong> (<code>521d2e8</code>) — s2: port S2Builder::Graph, GraphOptions, and Layer interface</summary>

- **Branch**: [`phase5-builder-graph`](https://github.com/rsned/geo/tree/phase5-builder-graph)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 1736 insertions(+)
- **Notes**: Stacked on Builder exact predicates
- **Current Title**: `s2: port S2Builder::Graph, GraphOptions, and Layer interface`

```text
Implements BuilderGraph, BuilderGraphOptions, BuilderLayer, and the core
graph edge-processing and loop/polyline extraction algorithms from C++
s2builder_graph.{h,cc}:

- BuilderEdgeType, DegenerateEdges, DuplicateEdges, SiblingPairs,
  BuilderLoopType, BuilderDegenerateBoundaries, BuilderPolylineType
- BuilderGraph, BuilderGraphEdge, BuilderLayer, IsFullPolygonPredicate
- ProcessBuilderGraphEdges (degenerate discarding/merging, duplicate
  merging, sibling pair discard/require/create, directed & undirected)
- VertexOutMap, VertexInMap, BuilderLabelFetcher, FilterBuilderVertices,
  MakeSubgraph, InEdgeIDs, SiblingMap, CanonicalizeLoopOrder,
  CanonicalizeVectorOrder
- LeftTurnMap (clockwise OrderedCCW sorting + circular parenthesis matching)
- DirectedLoops (Simple & Circuit), DirectedComponents (with filament
  removal), UndirectedComponents (dual complements), Polylines (Path & Walk)
- Comprehensive unit tests verified with go test -race.
```
</details>

<details>
<summary><strong><code>phase5-builder-layers</code></strong> (<code>a2f54e5</code>) — s2: implement core S2Builder layers (Polygon, Polyline, PolylineVector, Indexed)</summary>

- **Branch**: [`phase5-builder-layers`](https://github.com/rsned/geo/tree/phase5-builder-layers)
- **Base**: stacked on `phase5-builder-core` (`07479de`) | **Diffstat**: 12 files changed, 6767 insertions(+)
- **Notes**: Stacked on Builder core/graph
- **Commits**:
  - `521d2e8` `s2: port S2Builder::Graph, GraphOptions, and Layer interface`
  - `fbba41a` `s2: port remaining exact predicates for S2Builder`
  - `e8038d0` `s2: add zero-dependency generic PointIndex[T] and ClosestPointQuery[T]`
  - `07479de` `s2: implement S2Builder core snap-rounding engine`
  - `a2f54e5` `s2: implement core S2Builder layers (Polygon, Polyline, PolylineVector, Indexed)`
- **Current Title**: `s2: implement core S2Builder layers (Polygon, Polyline, PolylineVector, Indexed)`

```text
Ports the core S2Builder::Layer implementations from C++ s2builderutil:

- PolygonLayer & IndexedPolygonLayer: directed/undirected polygon assembly,
  empty/full polygon handling via IsFullPolygonPredicate, label tracking
  with loop reordering/inversion adjustment, and optional Polygon.Validate.
- PolylineLayer & IndexedPolylineLayer: single unbroken polyline assembly
  with walk extraction, ErrBuilderEdgesDoNotFormPolyline on disconnected
  inputs, per-edge label tracking, and optional Polyline.Validate.
- PolylineVectorLayer & IndexedPolylineVectorLayer: multi-polyline assembly
  with configurable PolylineType (Path/Walk), DuplicateEdges, SiblingPairs,
  and per-edge label tracking.
- IndexedPointVectorLayer: collects snapped degenerate points into a
  PointVector added to a ShapeIndex.
- End-to-end tests including polygon-with-hole, adjacent cell union via
  snap rounding, and multi-layer indexed builds under go test -race.
```
</details>

<details>
<summary><strong><code>phase5-cell-index-iterator</code></strong> (<code>e2b9f54</code>) — s2: implement CellIndexIterator, LabelledCell, NumCells, and Clear</summary>

- **Branch**: [`phase5-cell-index-iterator`](https://github.com/rsned/geo/tree/phase5-cell-index-iterator)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 131 insertions(+), 22 deletions(-)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: implement CellIndexIterator, LabelledCell, NumCells, and Clear`

```text
Completes the stubbed CellIndexIterator and adds NumCells, Clear, and
LabelledCell to CellIndex (non-overlapping with open PR #98's
IntersectingLabels / VisitIntersectingCells):

- LabelledCell{CellID, Label} struct matching C++ S2CellIndex::LabelledCell
- CellIndexIterator with Begin, CellID, Label, LabelledCell, Done, Next
- CellIndex.NumCells() and CellIndex.Clear()
- Enables verifyCellIndexCellIterator in cell_index_test.go and adds
  TestCellIndexNumCellsAndClear.
```
</details>

<details>
<summary><strong><code>phase5-chain-interpolation-query</code></strong> (<code>0af6d3d</code>) — s2: add ChainInterpolationQuery for cumulative distance interpolation along Shape chains</summary>

- **Branch**: [`phase5-chain-interpolation-query`](https://github.com/rsned/geo/tree/phase5-chain-interpolation-query)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 541 insertions(+)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: add ChainInterpolationQuery for cumulative distance interpolation along Shape chains`

```text
Ports modern C++ S2ChainInterpolationQuery:
- NewChainInterpolationQuery / Init supporting single-chain (chainID >= 0)
  or whole-shape (chainID < 0) cumulative spherical distance indexing.
- Length, LengthBeforeEdge, AtDistance, AtFraction, Slice, and AddSlice
  with O(E) initialization and O(log E) queries.
- Handles empty/uninitialized shapes, degenerate zero-length edges,
  clamped out-of-range distances, and forward/reversed slicing.
```
</details>

<details>
<summary><strong><code>phase5-closest-cell-query</code></strong> (<code>c229351</code>) — s2: add ClosestCellQuery, queryOptions.Region, and MinDistanceToCellUnionTarget</summary>

- **Branch**: [`phase5-closest-cell-query`](https://github.com/rsned/geo/tree/phase5-closest-cell-query)
- **Base**: stacked on `phase5-cell-index-iterator` (`e2b9f54`) | **Diffstat**: 6 files changed, 1113 insertions(+), 46 deletions(-)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Commits**:
  - `e2b9f54` `s2: implement CellIndexIterator, LabelledCell, NumCells, and Clear`
  - `c229351` `s2: add ClosestCellQuery, queryOptions.Region, and MinDistanceToCellUnionTarget`
- **Current Title**: `s2: add ClosestCellQuery, queryOptions.Region, and MinDistanceToCellUnionTarget`

```text
Implements ClosestCellQuery over CellIndex matching C++ S2ClosestCellQuery:
- ClosestCellQueryOptions (MaxResults, DistanceLimit, InclusiveDistanceLimit,
  ConservativeDistanceLimit, MaxError, Region, UseBruteForce).
- ClosestCellQuery (FindClosestCells, FindClosestCell, Distance,
  IsDistanceLess, IsDistanceLessOrEqual, IsConservativeDistanceLessOrEqual,
  ReInit) with value-typed min-heap best-first range search and bounded
  max-heap top-K pruning.
- Uncomments and completes MinDistanceToCellUnionTarget backed by
  ClosestCellQuery, and adds Region(Region) on queryOptions.
- Verified optimized vs brute-force parity across multi-face and
  single-face indexes, duplicate CellIDs with distinct labels, all 5
  MinDistance targets, distance limits, and region filters.
```
</details>

<details>
<summary><strong><code>phase5-iter-seq-iterators</code></strong> (<code>684d10f</code>) — s2: add Go 1.25 iter.Seq and iter.Seq2 range-over-func iterators</summary>

- **Branch**: [`phase5-iter-seq-iterators`](https://github.com/rsned/geo/tree/phase5-iter-seq-iterators)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 1168 insertions(+)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: add Go 1.25 iter.Seq and iter.Seq2 range-over-func iterators`

```text

```
</details>

<details>
<summary><strong><code>phase5-lax-polyline</code></strong> (<code>6eac569</code>) — s2: complete LaxPolyline accessors and add LaxClosedPolyline</summary>

- **Branch**: [`phase5-lax-polyline`](https://github.com/rsned/geo/tree/phase5-lax-polyline)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 3 files changed, 517 insertions(+), 72 deletions(-)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: complete LaxPolyline accessors and add LaxClosedPolyline`

```text

```
</details>

<details>
<summary><strong><code>phase5-multi-operation</code></strong> (<code>be53c5b</code>) — s2: implement MultiOperation for N-way polygon booleans</summary>

- **Branch**: [`phase5-multi-operation`](https://github.com/rsned/geo/tree/phase5-multi-operation)
- **Base**: stacked on `phase5-winding-and-buffer-operation` (`63a40eb`) | **Diffstat**: 20 files changed, 10298 insertions(+)
- **Notes**: Stacked on `phase5-winding-and-buffer-operation`
- **Commits**:
  - `521d2e8` `s2: port S2Builder::Graph, GraphOptions, and Layer interface`
  - `fbba41a` `s2: port remaining exact predicates for S2Builder`
  - `e8038d0` `s2: add zero-dependency generic PointIndex[T] and ClosestPointQuery[T]`
  - `07479de` `s2: implement S2Builder core snap-rounding engine`
  - `a2f54e5` `s2: implement core S2Builder layers (Polygon, Polyline, PolylineVector, Indexed)`
  - `63a40eb` `s2: add LaxPolygonLayer, WindingOperation, and BufferOperation (Tier 3A)`
  - `be53c5b` `s2: implement MultiOperation for N-way polygon booleans`
- **Current Title**: `s2: implement MultiOperation for N-way polygon booleans`

```text

```
</details>

<details>
<summary><strong><code>phase5-point-index-and-closest-query</code></strong> (<code>8f0148f</code>) — s2: add zero-dependency generic PointIndex[T] and ClosestPointQuery[T]</summary>

- **Branch**: [`phase5-point-index-and-closest-query`](https://github.com/rsned/geo/tree/phase5-point-index-and-closest-query)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 4 files changed, 1256 insertions(+)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: add zero-dependency generic PointIndex[T] and ClosestPointQuery[T]`

```text
Implements C++ S2PointIndex<Data> and S2ClosestPointQuery<Data> using Go
generics with zero external dependencies (no go.mod changes):

- PointIndex[T comparable] (s2/point_index.go):
  - Backed by 2-level sorted blocks (max 128 entries/block, split at 64)
    giving O(log N) Add, Remove, Seek, LocatePoint, and LocateCellID with
    full support for duplicate points/data and zero external dependencies.
  - PointIndexIterator[T] with Begin, Finish, Done, Next, Prev, Seek,
    LocatePoint, LocateCellID, CellID, Point, Data, and Entry.

- ClosestPointQuery[T comparable] (s2/closest_point_query.go):
  - ClosestPointQueryOptions with chainable MaxResults, MaxDistance,
    InclusiveMaxDistance, ConservativeMaxDistance, MaxError, Region, and
    UseBruteForce options.
  - Supports all existing distanceTarget implementations (Point, Edge, Cell,
    ShapeIndex), ReInit after index mutations, brute-force & indexed
    cell-tree priority-queue traversal, FindClosestPoints, FindClosestPoint,
    Distance, IsDistanceLess, IsDistanceLessOrEqual, and
    IsConservativeDistanceLessOrEqual.

- Verified with randomized tests against brute force and go test -race.
```
</details>

<details>
<summary><strong><code>phase5-polygon-complement-and-distance</code></strong> (<code>9ca9c47</code>) — s2: add Loop.Clone, Polygon.Clone, PolygonFromComplement, DistanceToPoint, and Project</summary>

- **Branch**: [`phase5-polygon-complement-and-distance`](https://github.com/rsned/geo/tree/phase5-polygon-complement-and-distance)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 3 files changed, 334 insertions(+), 1 deletion(-)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: add Loop.Clone, Polygon.Clone, PolygonFromComplement, DistanceToPoint, and Project`

```text
Adds missing Polygon and Loop utility methods matching C++ S2Polygon:
- Loop.Clone() and Polygon.Clone() creating deep copies with independent
  spatial indexes.
- PolygonFromComplement(p) returning the complemented polygon without
  mutating the input (handling nil, empty, full, holes, and multi-shell).
- Polygon.DistanceToPoint, DistanceToBoundary, Project, and
  ProjectToBoundary using ClosestEdgeQuery with IncludeInteriors(false).
```
</details>

<details>
<summary><strong><code>phase5-shapeindex-buffered-region</code></strong> (<code>14b6d2b</code>) — s2: implement ShapeIndexBufferedRegion</summary>

- **Branch**: [`phase5-shapeindex-buffered-region`](https://github.com/rsned/geo/tree/phase5-shapeindex-buffered-region)
- **Base**: stacked on `phase3-shapeindex-region` (`2ea687f`) | **Diffstat**: 31 files changed, 1291 insertions(+), 209 deletions(-)
- **Notes**: Stacked on `phase3-shapeindex-region` (`#380`)
- **Commits**:
  - `2ea687f` `s2: complete ShapeIndexRegion Region implementation and fix concurrent-read race`
  - `14b6d2b` `s2: implement ShapeIndexBufferedRegion`
- **Current Title**: `s2: implement ShapeIndexBufferedRegion`

```text

```
</details>

<details>
<summary><strong><code>phase5-value-lexicon</code></strong> (<code>5c021bb</code>) — s2: implement generic ValueLexicon and CustomValueLexicon</summary>

- **Branch**: [`phase5-value-lexicon`](https://github.com/rsned/geo/tree/phase5-value-lexicon)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 674 insertions(+)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Current Title**: `s2: implement generic ValueLexicon and CustomValueLexicon`

```text

```
</details>

<details>
<summary><strong><code>phase5-winding-and-buffer-operation</code></strong> (<code>63a40eb</code>) — s2: add LaxPolygonLayer, WindingOperation, and BufferOperation (Tier 3A)</summary>

- **Branch**: [`phase5-winding-and-buffer-operation`](https://github.com/rsned/geo/tree/phase5-winding-and-buffer-operation)
- **Base**: stacked on `phase5-builder-layers` (`a2f54e5`) | **Diffstat**: 18 files changed, 8836 insertions(+)
- **Notes**: Saved on fork; pending strict `/review` before opening PR
- **Commits**:
  - `521d2e8` `s2: port S2Builder::Graph, GraphOptions, and Layer interface`
  - `fbba41a` `s2: port remaining exact predicates for S2Builder`
  - `e8038d0` `s2: add zero-dependency generic PointIndex[T] and ClosestPointQuery[T]`
  - `07479de` `s2: implement S2Builder core snap-rounding engine`
  - `a2f54e5` `s2: implement core S2Builder layers (Polygon, Polyline, PolylineVector, Indexed)`
  - `63a40eb` `s2: add LaxPolygonLayer, WindingOperation, and BufferOperation (Tier 3A)`
- **Current Title**: `s2: add LaxPolygonLayer, WindingOperation, and BufferOperation (Tier 3A)`

```text
Implements the Tier 3A constructive geometry stack on S2Builder:
- SignedVertexCrossing and EdgeCrosser.SignedEdgeOrVertexCrossing /
  SignedEdgeOrVertexChainCrossing / LastInteriorCrossingSign.
- Builder.NumInputEdges, InputEdge, MaxEdgeDeviation, AddLoopVertices.
- LaxPolygonLayer and IndexedLaxPolygonLayer preserving degenerate
  shells/holes when BuilderDegenerateBoundariesKeep is enabled.
- SnappedWindingDelta, FindFirstVertexID, and WindingOperation supporting
  WindingRulePositive, Negative, NonZero, Odd, and IncludeDegeneracies.
- BufferOperation supporting positive/negative/zero/180-deg buffer radii,
  points, polylines (round/flat caps, left/right/both sides), loops,
  shapes, and ShapeIndexes, with concave vertex splicing and >90-deg
  radius handling.
```
</details>

---

## 5. Recently Merged & Legacy Open PRs (Reference)

| PR | Branch | State | Title |
| :--- | :--- | :--- | :--- |
| [#351](https://github.com/golang/geo/pull/351) | `bench-phase0-fix-existing` | Merged (`923c918`) | `s2: fix measurement bugs and modernize existing benchmarks to b.Loop` |
| [#364](https://github.com/golang/geo/pull/364) | `cleanup-cpp-type-names-in-comments` | Merged (`1d09a00`) | `s2: replace C++ type names with Go type names in comments` |
| [#180](https://github.com/golang/geo/pull/180) | `internal` | Legacy Open (not local) | `Add incidentEdgeTracker and indexCellData types and tests` |
| [#182](https://github.com/golang/geo/pull/182) | `builder-foundations` | Legacy Open (not local) | `Builder foundation work` |
