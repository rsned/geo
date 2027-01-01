# `rsned/geo` Branch & PR Status Tracker

> **Base `master`**: [`6f3754a`](https://github.com/golang/geo/commit/6f3754ae363972288f2fa2b95a830e9154d2a066) — `s2: replace C++ type names with Go type names in comments (#364)`  
> **Fork**: [`rsned/geo`](https://github.com/rsned/geo) | **Upstream**: [`golang/geo`](https://github.com/golang/geo) | **Status Branch**: [`branch-status-tracker`](https://github.com/rsned/geo/tree/branch-status-tracker)  
> **Snapshot Date**: 2027-01-01

## Summary

| Category | Count | State |
| :--- | ---: | :--- |
| Merged PRs (`#351`, `#364`) | 2 | Merged into `golang/geo:master` |
| Open PRs `<= 370` | 15 | Cleaned, split, `/review`ed, `-race` green, pushed — **update GitHub titles & bodies** |
| Open PRs `> 370` | 23 | Cleaned, split, `/review`ed, `-race` green, pushed — **update GitHub titles & bodies** |
| Parked Split / Prereq Branches (from `<= 370`) | 30 | Cleaned, `-race` green, pushed to `origin` — **no PRs opened yet** |
| Parked Split / Prereq Branches (from `> 370`) | 22 | Cleaned, `-race` green, pushed to `origin` — **no PRs opened yet** |
| Unopened Feature / Perf / CI Branches | 21 | Saved on `origin` — **pending strict `/review` before opening PRs** |
| **Total Non-`master` Work Branches in Fork** | **111** | All synced 1:1 with `origin` (`github.com/rsned/geo`) |

## Holiday Workflow Checklist

1. **Update GitHub PR titles and bodies** for all **38 cleaned open PRs** (`#352`–`#394`) using Sections 1 & 2 below (GitHub does not auto-sync PR titles/descriptions on force-push).
2. **Land `#352`–`#370` first**, then **`#371`–`#394`** (hold off on opening any new PRs until existing ones drain).
3. **Recommended `EdgeQuery` landing order**: `#360` + parked `fix-distance-targets-chordangle-math` + parked `fix-edge-query-conservative-limits` -> `#377` (pure unboxing) -> `#372` / `#385` / `#392`.
4. **Promote parked split branches** (Sections 3 & 4) in small batches, then run strict `/review` on the unopened Phase 2D/4/5 branches (Section 5).

---

## 1. Open PRs `<= 370` — Cleaned, `/review`ed & Pushed (15 PRs)

All 15 branches are rebased cleanly onto `master` (`6f3754a`), verified with `gofmt -s`, `go vet ./...`, `go test -race ./...` (plus `-benchtime=1x` on `#365`–`#367`), and passed full `/review`.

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

### Updated Titles & Bodies (1. Open PRs `<= 370`)

<details>
<summary><strong>PR #352 — <code>fix-loop-area-kahan</code></strong> (<code>e880e4a</code>) — s2: use Kahan summation and Remainder in Loop.Area</summary>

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
</details>

<details>
<summary><strong>PR #353 — <code>fix-precisevector-intersections</code></strong> (<code>d9c2fd8</code>) — r3: scale exponents in PreciseVector.Vector to avoid underflow</summary>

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
</details>

<details>
<summary><strong>PR #357 — <code>fix-loop-polygon-validate</code></strong> (<code>1ea041e</code>) — s2: enable crossing and self-intersection checks in Loop and Polygon</summary>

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
</details>

<details>
<summary><strong>PR #358 — <code>fix-chordangle-coords-math</code></strong> (<code>78e3912</code>) — s1: fix ChordAngle.Sub cancellation and MaxAngleError factor</summary>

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
</details>

<details>
<summary><strong>PR #359 — <code>fix-lexicon-polyline-alignment</code></strong> (<code>3b16a38</code>) — s2: fix sequenceLexicon hash collisions and idSetLexicon singleton dedup</summary>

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
</details>

<details>
<summary><strong>PR #360 — <code>fix-edge-query-correctness</code></strong> (<code>9694e05</code>) — s2: fix inverted avoidDuplicates check in EdgeQuery.maybeAddResult</summary>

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
</details>

<details>
<summary><strong>PR #361 — <code>fix-edge-distances-tessellator</code></strong> (<code>750154b</code>) — s2: add exact and symbolic fallbacks to Point.PointCross</summary>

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
</details>

<details>
<summary><strong>PR #362 — <code>fix-decode-dos-hardening</code></strong> (<code>0b4b241</code>) — s2: enforce vertex budget and loop invariants in Polygon.Decode</summary>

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
</details>

<details>
<summary><strong>PR #363 — <code>fix-loop-area-and-snappers</code></strong> (<code>b063e82</code>) — s2: initialize default snap radius in NewCellIDSnapper</summary>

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
</details>

<details>
<summary><strong>PR #365 — <code>bench-phase2a-primitives</code></strong> (<code>b4068e5</code>) — r3, s1: add core math benchmarks</summary>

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
</details>

<details>
<summary><strong>PR #366 — <code>bench-phase2b-predicates-codecs</code></strong> (<code>2b00fbf</code>) — s2: add geometric predicate benchmarks</summary>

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
</details>

<details>
<summary><strong>PR #367 — <code>bench-phase2c-shapes-queries</code></strong> (<code>3d2e2fd</code>) — s2: add Loop, Polygon, and LaxPolygon benchmarks</summary>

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
</details>

<details>
<summary><strong>PR #368 — <code>fix-predicates-precision</code></strong> (<code>20fab85</code>) — s2: guard predicates and EdgeCrosser against non-finite inputs</summary>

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
</details>

<details>
<summary><strong>PR #369 — <code>fix-shapeindex-race-and-dos</code></strong> (<code>cc6a056</code>) — s2: skip redundant update pass and defer unlock in ShapeIndex</summary>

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
</details>

<details>
<summary><strong>PR #370 — <code>fix-coverer-crossing-intersect</code></strong> (<code>2d9d878</code>) — s2: fix option loss and RangeMin search in normalizeCovering</summary>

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
</details>

---

## 2. Open PRs `> 370` — Cleaned, `/review`ed & Pushed (23 PRs)

All 23 branches are rebased cleanly onto `master` (`6f3754a`), verified with `gofmt -s`, `go vet ./...`, `go test -race ./...` (plus 2s active fuzzing on `#384` and `GOARCH=arm64` build on `#394`), and passed full `/review` + polish.

| PR | Branch | SHA | Commits | Diffstat | Updated Title | Status / Split Notes |
| :--- | :--- | :--- | ---: | :--- | :--- | :--- |
| [#371](https://github.com/golang/geo/pull/371) | [`fix-cap-rect-cell-bounds`](https://github.com/rsned/geo/tree/fix-cap-rect-cell-bounds) | `c1d7716` | 1 | 2 files changed, 98 insertions(+), 7 deletions(-) | `s2: fix Cap ApproxEqual, InteriorIntersects, AddCap, and validation` | Narrowed to `Cap` fixes; 5 slices parked |
| [#372](https://github.com/golang/geo/pull/372) | [`phase4-perf-edgequery-loop-polygon`](https://github.com/rsned/geo/tree/phase4-perf-edgequery-loop-polygon) | `7142933` | 1 | 4 files changed, 289 insertions(+), 68 deletions(-) | `s2: replace EdgeQuery pointer heap with value min-heap` | Narrowed to `EdgeQuery` value heap; 2 slices parked |
| [#373](https://github.com/golang/geo/pull/373) | [`phase4-perf-cellunion`](https://github.com/rsned/geo/tree/phase4-perf-cellunion) | `333c118` | 1 | 2 files changed, 388 insertions(+), 11 deletions(-) | `s2: optimize CellUnion sorting, search, and ContainsPoint` | Clean single PR; fixed benchmark collapse & tests |
| [#374](https://github.com/golang/geo/pull/374) | [`phase4-perf-cellid-cap-edgecrosser`](https://github.com/rsned/geo/tree/phase4-perf-cellid-cap-edgecrosser) | `49f7584` | 1 | 2 files changed, 99 insertions(+), 35 deletions(-) | `s2: cache cross product and defer tangents in EdgeCrosser` | Narrowed to `EdgeCrosser`; 2 slices parked |
| [#375](https://github.com/golang/geo/pull/375) | [`perf-shapeindex-iterator-and-locate`](https://github.com/rsned/geo/tree/perf-shapeindex-iterator-and-locate) | `5422b6c` | 1 | 2 files changed, 292 insertions(+), 37 deletions(-) | `s2: replace ShapeIndex cellMap with parallel slices and inline iterators` | Clean single PR; removed `-gcflags='-N -l'` brittle test |
| [#376](https://github.com/golang/geo/pull/376) | [`promote-fractal`](https://github.com/rsned/geo/tree/promote-fractal) | `23f3a8f` | 1 | 5 files changed, 694 insertions(+), 353 deletions(-) | `s2: promote Fractal generator to exported API` | Clean single PR; `math/rand/v2`, safe zero value, deleted `_test.go` duplicate |
| [#377](https://github.com/golang/geo/pull/377) | [`perf-edgequery-unbox-distance`](https://github.com/rsned/geo/tree/perf-edgequery-unbox-distance) | `fd9225e` | 1 | 7 files changed, 290 insertions(+), 153 deletions(-) | `s2: replace EdgeQuery distance interface with unboxed value struct` | Clean pure-unboxing PR (zero overlap with distance-math fix) |
| [#379](https://github.com/golang/geo/pull/379) | [`fix-shapes-and-iterators`](https://github.com/rsned/geo/tree/fix-shapes-and-iterators) | `0467e05` | 1 | 6 files changed, 64 insertions(+), 3 deletions(-) | `s2: fix LaxLoop, PointVector, and LaxPolygon Shape bugs` | Narrowed to `LaxLoop`/`PointVector`/`LaxPolygon`; 3 slices parked |
| [#380](https://github.com/golang/geo/pull/380) | [`phase3-shapeindex-region`](https://github.com/rsned/geo/tree/phase3-shapeindex-region) | `27c2309` | 1 | 3 files changed, 497 insertions(+), 34 deletions(-) | `s2: implement ShapeIndexRegion Region methods without shared iterator` | Clean single PR; stack-allocated iterator + 0D/FullLoop coverage |
| [#381](https://github.com/golang/geo/pull/381) | [`phase3-random-seed-harness`](https://github.com/rsned/geo/tree/phase3-random-seed-harness) | `1274d32` | 1 | 5 files changed, 234 insertions(+), 44 deletions(-) | `s2: wire --s2_random_seed in TestMain and fix unseeded test RNGs` | Narrowed to seed wiring + RNG fixes; AST guardrail parked |
| [#382](https://github.com/golang/geo/pull/382) | [`phase3-coverage-loop-polygon-region`](https://github.com/rsned/geo/tree/phase3-coverage-loop-polygon-region) | `e6db819` | 1 | 2 files changed, 528 insertions(+) | `s2: add Region, Shape, Invert, and Validate tests for Loop and Polygon` | Clean single PR in canonical `loop_test.go`/`polygon_test.go`; parked empty `Cap.CellUnionBound` fix |
| [#383](https://github.com/golang/geo/pull/383) | [`phase3-coverage-parity`](https://github.com/rsned/geo/tree/phase3-coverage-parity) | `4fab85a` | 1 | 2 files changed, 327 insertions(+) | `s2: skip MinCellUnionTarget stubs and test distance targets` | Narrowed to `MinCellUnionTarget` skips + distance targets; 4 slices parked |
| [#384](https://github.com/golang/geo/pull/384) | [`phase3-fuzz-suite`](https://github.com/rsned/geo/tree/phase3-fuzz-suite) | `6f1246f` | 1 | 1 file changed, 307 insertions(+) | `s2: add fuzz targets for Cap, Rect, Loop, and point compression codecs` | Narrowed to codec fuzzers (2s active fuzzing green on `master`); geometry fuzzers parked |
| [#385](https://github.com/golang/geo/pull/385) | [`perf-edgequery-maxresults-pruning`](https://github.com/rsned/geo/tree/perf-edgequery-maxresults-pruning) | `6f00f19` | 1 | 2 files changed, 642 insertions(+), 12 deletions(-) | `s2: tighten EdgeQuery distanceLimit for bounded MaxResults > 1` | Clean single PR; fixed negative-`MaxError` guard + behavioral tests |
| [#386](https://github.com/golang/geo/pull/386) | [`fix-cell-distance-to-edge-flake`](https://github.com/rsned/geo/tree/fix-cell-distance-to-edge-flake) | `03172a3` | 1 | 1 file changed, 33 insertions(+), 5 deletions(-) | `s2: fix TestCellDistanceToEdge near-Pi tolerance flake` | Clean single PR; moved `Fixes #120` to footer + literal oracle |
| [#387](https://github.com/golang/geo/pull/387) | [`phase4-perf-encode-zero-reflection`](https://github.com/rsned/geo/tree/phase4-perf-encode-zero-reflection) | `e11f93a` | 1 | 2 files changed, 576 insertions(+), 33 deletions(-) | `s2: eliminate encoding/binary reflection in encoder and decoder` | Clean single PR; full edge/EOF/ByteWriter tests + `readFloat64` fix noted |
| [#388](https://github.com/golang/geo/pull/388) | [`phase4-perf-regioncoverer-and-cell-distance`](https://github.com/rsned/geo/tree/phase4-perf-regioncoverer-and-cell-distance) | `bbe1158` | 1 | 2 files changed, 203 insertions(+), 51 deletions(-) | `s2: eliminate redundant covering passes and heap boxing in RegionCoverer` | Narrowed to `RegionCoverer` + heap tests; `Cell` distance parked |
| [#389](https://github.com/golang/geo/pull/389) | [`promote-edge-vector-shape`](https://github.com/rsned/geo/tree/promote-edge-vector-shape) | `b22e563` | 1 | 3 files changed, 277 insertions(+), 101 deletions(-) | `s2: export EdgeVectorShape` | Clean single PR; `slices.Clone` + focused tests |
| [#390](https://github.com/golang/geo/pull/390) | [`promote-s2textformat`](https://github.com/rsned/geo/tree/promote-s2textformat) | `55a37da` | 2 | 4 files changed, 1151 insertions(+) | `s2/s2textformat: add exported geometry text parser and formatter` | 2 commits (`ShapeIndex.NumShapeIDs` prereq + `s2textformat`); fixed `nil`-shape DoS, `LaxLoop`, `,`/`-10:0` bugs |
| [#391](https://github.com/golang/geo/pull/391) | [`phase5-polyline-simplifier`](https://github.com/rsned/geo/tree/phase5-polyline-simplifier) | `86644e7` | 1 | 2 files changed, 1522 insertions(+) | `s2: add PolylineSimplifier` | Clean single PR; fixed all obtuse-disc/antipode/exact-pi bugs |
| [#392](https://github.com/golang/geo/pull/392) | [`phase5-hausdorff-distance-query`](https://github.com/rsned/geo/tree/phase5-hausdorff-distance-query) | `884162a` | 2 | 5 files changed, 896 insertions(+), 4 deletions(-) | `s2: add HausdorffDistanceQuery` | 2 commits (`EdgeQuery` prereq + `HausdorffDistanceQuery`); safe zero-value options |
| [#393](https://github.com/golang/geo/pull/393) | [`docs-update-parity-status`](https://github.com/rsned/geo/tree/docs-update-parity-status) | `649fd08` | 1 | 1 file changed, 15 insertions(+), 13 deletions(-) | `docs: update README.md C++ parity status table to match master` | Clean single PR; verified every row against `master` |
| [#394](https://github.com/golang/geo/pull/394) | [`perf-cap-and-cell-distance`](https://github.com/rsned/geo/tree/perf-cap-and-cell-distance) | `85ec4b2` | 1 | 2 files changed, 101 insertions(+), 58 deletions(-) | `s2: optimize Cell.Vertex, Cell.VertexRaw, and Cell point distances` | Narrowed to `Cell.Vertex`/`Distance` (`Cap` already in `perf-cap-cell-predicates`); ARM64 FMA guard + `k & 3` |

### Updated Titles & Bodies (2. Open PRs `> 370`)

<details>
<summary><strong>PR #371 — <code>fix-cap-rect-cell-bounds</code></strong> (<code>c1d7716</code>) — s2: fix Cap ApproxEqual, InteriorIntersects, AddCap, and validation</summary>

- **PR URL**: https://github.com/golang/geo/pull/371
- **Branch**: [`fix-cap-rect-cell-bounds`](https://github.com/rsned/geo/tree/fix-cap-rect-cell-bounds) (base: `master` (`6f3754a`), 2 files changed, 98 insertions(+), 7 deletions(-))
- **Previous GitHub Title**: ~~`Fix Cap, Rect, RectBounder, LatLng, Cell, and CellID bounds and validation bugs`~~
- **Updated PR Title**: `s2: fix Cap ApproxEqual, InteriorIntersects, AddCap, and validation`

**Updated PR Body:**

```text
Fix several boundary and validation bugs in spherical cap operations:

- Hemispheres and other large caps were falsely treated as approximately
  full in ApproxEqual because the full-cap threshold compared squared
  chord lengths against 2 instead of StraightChordAngle (4). Compare
  against StraightChordAngle.
- InteriorIntersects returned false negatives for antipodal centers with
  full caps or pairs whose angular radii sum to more than 180 degrees,
  because ChordAngle.Add clamps at StraightChordAngle and loses small
  radii in floating-point addition. Short-circuit full caps and radius
  sums exceeding StraightChordAngle.
- AddCap could fail to contain the added cap when point-distance and
  chord-angle summation rounding errors compounded beyond its 1 * eps
  margin. Increase the rounding margin to 4.02 * eps per the reference
  error analysis.
- Caps with -Inf radii passed IsValid (and Decode, which delegates to
  IsValid), while negative height or area inputs produced arbitrary
  negative radii instead of NegativeChordAngle. Reject -Inf in IsValid
  and canonicalize negative height and area inputs to NegativeChordAngle
  so empty caps construct and roundtrip consistently.
```
</details>

<details>
<summary><strong>PR #372 — <code>phase4-perf-edgequery-loop-polygon</code></strong> (<code>7142933</code>) — s2: replace EdgeQuery pointer heap with value min-heap</summary>

- **PR URL**: https://github.com/golang/geo/pull/372
- **Branch**: [`phase4-perf-edgequery-loop-polygon`](https://github.com/rsned/geo/tree/phase4-perf-edgequery-loop-polygon) (base: `master` (`6f3754a`), 4 files changed, 289 insertions(+), 68 deletions(-))
- **Previous GitHub Title**: ~~`s2: optimize EdgeQuery value heap, Loop lazy indexing, and Polygon.Edge lookup`~~
- **Updated PR Title**: `s2: replace EdgeQuery pointer heap with value min-heap`

**Updated PR Body:**

```text
The optimized edge query priority queue previously stored pointers behind
container/heap, allocating a heap object for every enqueued entry and
boxing values through the heap interface. It also allocated temporary
wrapper entries when processing cells directly and eagerly allocated a
duplicate-tracking map even when duplicate filtering was unused.

Store queue entries by value in an inline binary min-heap that zeroes
popped and reset slots for garbage collection, pass index cells directly
when processing edges, and allocate or clear the duplicate-tracking map
only when duplicate filtering is enabled.
```
</details>

<details>
<summary><strong>PR #373 — <code>phase4-perf-cellunion</code></strong> (<code>333c118</code>) — s2: optimize CellUnion sorting, search, and ContainsPoint</summary>

- **PR URL**: https://github.com/golang/geo/pull/373
- **Branch**: [`phase4-perf-cellunion`](https://github.com/rsned/geo/tree/phase4-perf-cellunion) (base: `master` (`6f3754a`), 2 files changed, 388 insertions(+), 11 deletions(-))
- **Previous GitHub Title**: ~~`s2: optimize CellUnion Normalize, lowerBound, upperBound, and ContainsPoint`~~
- **Updated PR Title**: `s2: optimize CellUnion sorting, search, and ContainsPoint`

**Updated PR Body:**

```text
CellUnion operations incurred unnecessary allocations and linear work on
hot paths. Sorting used sort.Sort through a boxed slice wrapper and
ExpandAtLevel sorted a slice immediately before Normalize sorted it again.
Range queries scanned linearly in lowerBound and called sort.Search with
closures, while point containment constructed a full Cell when only its
CellID is needed.

Sort directly with slices.Sort in Normalize, drop the redundant sort in
ExpandAtLevel, replace closure-based upper-bound searches with an inline
binary search, switch lowerBound to a two-step fast path with galloping
binary search, and delegate point containment directly to CellID lookup.
```
</details>

<details>
<summary><strong>PR #374 — <code>phase4-perf-cellid-cap-edgecrosser</code></strong> (<code>49f7584</code>) — s2: cache cross product and defer tangents in EdgeCrosser</summary>

- **PR URL**: https://github.com/golang/geo/pull/374
- **Branch**: [`phase4-perf-cellid-cap-edgecrosser`](https://github.com/rsned/geo/tree/phase4-perf-cellid-cap-edgecrosser) (base: `master` (`6f3754a`), 2 files changed, 99 insertions(+), 35 deletions(-))
- **Previous GitHub Title**: ~~`s2: optimize CellID tokens/tables, Cap.intersects, and EdgeCrosser hot paths`~~
- **Updated PR Title**: `s2: cache cross product and defer tangents in EdgeCrosser`

**Updated PR Body:**

```text
EdgeCrosser previously recomputed the fixed edge's cross product on every
vertex check and eagerly computed outward-facing tangents during
initialization even when the fast path rejected all candidate edges. In
the slow path, it also computed the candidate edge's cross product twice,
evaluated math.Sqrt(3) at runtime, and updated chain state through a
deferred closure.

Reuse the cached fixed-edge cross product during orientation checks,
compute tangents lazily on first entry into the slow path, share the
candidate edge cross product across both orientation tests, use the
compile-time sqrt3 constant, and update chain state directly without defer.
```
</details>

<details>
<summary><strong>PR #375 — <code>perf-shapeindex-iterator-and-locate</code></strong> (<code>5422b6c</code>) — s2: replace ShapeIndex cellMap with parallel slices and inline iterators</summary>

- **PR URL**: https://github.com/golang/geo/pull/375
- **Branch**: [`perf-shapeindex-iterator-and-locate`](https://github.com/rsned/geo/tree/perf-shapeindex-iterator-and-locate) (base: `master` (`6f3754a`), 2 files changed, 292 insertions(+), 37 deletions(-))
- **Previous GitHub Title**: ~~`s2: eliminate ShapeIndex cellMap hashing and stack-allocate ShapeIndexIterator`~~
- **Updated PR Title**: `s2: replace ShapeIndex cellMap with parallel slices and inline iterators`

**Updated PR Body:**

```text
Every iterator step and seek on ShapeIndex previously hashed a CellID into
a Go map to fetch its cell pointer, and creating an iterator through the
variadic constructor prevented escape analysis from keeping the iterator
on the stack. Location methods also searched with sort.Search closures and
refreshed iterator state redundantly.

Store index cell pointers in a parallel slice aligned with the sorted
CellID slice, replace closure-based searches with slices.BinarySearch that
updates iterator state directly on match, and inline Iterator, Begin, and
End so local iterators stay stack-allocated. Initial index builds append
cells in ascending order in O(1), trading O(N) slice shifts during
out-of-order incremental updates for contiguous cache-friendly scans and
lookups without map overhead.
```
</details>

<details>
<summary><strong>PR #376 — <code>promote-fractal</code></strong> (<code>23f3a8f</code>) — s2: promote Fractal generator to exported API</summary>

- **PR URL**: https://github.com/golang/geo/pull/376
- **Branch**: [`promote-fractal`](https://github.com/rsned/geo/tree/promote-fractal) (base: `master` (`6f3754a`), 5 files changed, 694 insertions(+), 353 deletions(-))
- **Previous GitHub Title**: ~~`s2: promote Fractal out of _test.go into exported API`~~
- **Updated PR Title**: `s2: promote Fractal generator to exported API`

**Updated PR Body:**

```text
Generating realistic multi-scale coastline-like spherical loops is useful
for testing, benchmarking, and synthetic geometry workloads outside the s2
package, where the existing test-only Koch snowflake generator was
unexported and tied to package-global random state.

Promote the Koch snowflake fractal generator to an exported type backed by
math/rand/v2 with safe zero-value defaults, eager radius-factor
computation, single-pass vertex normalization during tangent-plane
projection, and shared-slice vertex accumulation. Migrate existing internal
fractal test callers and geometric oracle tests onto the exported API and
remove the duplicate test-only implementation.
```
</details>

<details>
<summary><strong>PR #377 — <code>perf-edgequery-unbox-distance</code></strong> (<code>fd9225e</code>) — s2: replace EdgeQuery distance interface with unboxed value struct</summary>

- **PR URL**: https://github.com/golang/geo/pull/377
- **Branch**: [`perf-edgequery-unbox-distance`](https://github.com/rsned/geo/tree/perf-edgequery-unbox-distance) (base: `master` (`6f3754a`), 7 files changed, 290 insertions(+), 153 deletions(-))
- **Updated PR Title**: `s2: replace EdgeQuery distance interface with unboxed value struct`

**Updated PR Body:**

```text
EdgeQuery searches previously stored cell and edge distances behind an
unexported interface implemented by min and max scalar types. Every queue
push, distance comparison, and limit update therefore boxed a scalar
ChordAngle onto the heap, dominating allocations on EdgeQuery hot paths.

Replace the interface with a small value struct carrying the ChordAngle and
a boolean polarity flag, and drop the redundant stored distance field on
each distance target type (including the extra pointer indirection in point
targets). All arithmetic, ordering, and bound semantics are preserved
identically so this change is a pure unboxing refactor.
```
</details>

<details>
<summary><strong>PR #379 — <code>fix-shapes-and-iterators</code></strong> (<code>0467e05</code>) — s2: fix LaxLoop, PointVector, and LaxPolygon Shape bugs</summary>

- **PR URL**: https://github.com/golang/geo/pull/379
- **Branch**: [`fix-shapes-and-iterators`](https://github.com/rsned/geo/tree/fix-shapes-and-iterators) (base: `master` (`6f3754a`), 6 files changed, 64 insertions(+), 3 deletions(-))
- **Previous GitHub Title**: ~~`Fix zero-value Polygon panics, LaxLoop/PointVector/LaxPolygon shapes, and iterators`~~
- **Updated PR Title**: `s2: fix LaxLoop, PointVector, and LaxPolygon Shape bugs`

**Updated PR Body:**

```text
Fix three Shape implementation bugs in lax loop, point vector, and lax
polygon types:

- LaxLoop.ChainEdge panicked with an out-of-bounds index on the final
  edge and collapsed earlier edges back to vertex 0 because its
  wraparound condition was inverted. Invert the condition so edges
  connect consecutive vertices and wrap the final vertex back to 0.
- PointVector.ChainEdge paired p[i] with p[j] (always p[0] for
  single-edge point chains) instead of returning a degenerate point
  edge. Return {p[i], p[i]}.
- LaxPolygonFromPolygon copied raw loop vertices directly, leaving
  odd-depth hole loops in CCW order instead of CW so the polygon
  interior was not on the left of hole edges. Copy loop vertices via
  Loop.OrientedVertex so odd-depth holes are reversed.
```
</details>

<details>
<summary><strong>PR #380 — <code>phase3-shapeindex-region</code></strong> (<code>27c2309</code>) — s2: implement ShapeIndexRegion Region methods without shared iterator</summary>

- **PR URL**: https://github.com/golang/geo/pull/380
- **Branch**: [`phase3-shapeindex-region`](https://github.com/rsned/geo/tree/phase3-shapeindex-region) (base: `master` (`6f3754a`), 3 files changed, 497 insertions(+), 34 deletions(-))
- **Previous GitHub Title**: ~~`s2: complete ShapeIndexRegion Region implementation and fix concurrent-read race`~~
- **Updated PR Title**: `s2: implement ShapeIndexRegion Region methods without shared iterator`

**Updated PR Body:**

```text
ShapeIndexRegion previously lacked cell containment, cell intersection,
and point containment methods, preventing it from satisfying the Region
interface or being passed directly to RegionCoverer. It also held a
shared mutable iterator on the struct, which made concurrent reads from a
built index race even though the underlying index is read-only after
construction.

Implement the missing Region methods with the same conservative UV error
bounds and semi-open containment semantics as the C++ reference, and
enable the compile-time interface check. Remove the shared iterator field
so each query uses a stack-allocated local iterator after ensuring index
updates are applied, avoiding both data races and per-call heap
allocations. Add focused tests covering empty, full, lower-dimensional,
multi-shape, descendant, vertex, cell-center, covering, and concurrent
read cases.
```
</details>

<details>
<summary><strong>PR #381 — <code>phase3-random-seed-harness</code></strong> (<code>1274d32</code>) — s2: wire --s2_random_seed in TestMain and fix unseeded test RNGs</summary>

- **PR URL**: https://github.com/golang/geo/pull/381
- **Branch**: [`phase3-random-seed-harness`](https://github.com/rsned/geo/tree/phase3-random-seed-harness) (base: `master` (`6f3754a`), 5 files changed, 234 insertions(+), 44 deletions(-))
- **Previous GitHub Title**: ~~`s2: wire --s2_random_seed in TestMain and enforce seeded test RNGs`~~
- **Updated PR Title**: `s2: wire --s2_random_seed in TestMain and fix unseeded test RNGs`

**Updated PR Body:**

```text
Previously the package-level test RNG was initialized before flags were
parsed, so passing a seed had no effect, and several tests either called
the global math/rand source directly or overwrote the shared generator.
Several test helpers also failed to forward their optional RNG parameter
or panicked when given a nil element, and the proportional branch of the
point perturbation helper looped forever because it compared angular
equality on collinear vectors instead of exact equality.

Initialize the package-level RNG in TestMain after parsing flags and
print the selected seed to stderr so full-suite runs can be reproduced
by passing that seed back to the test binary. Document that the shared
generator is not safe for concurrent parallel tests, switch direct
global math/rand calls and the cell-union normalization test to use
seeded or local generators, forward optional RNG parameters with nil
guards across test helpers, fix the perturbation loop check, and add
focused unit tests for seed initialization, nil fallback, and explicit
RNG forwarding.
```
</details>

<details>
<summary><strong>PR #382 — <code>phase3-coverage-loop-polygon-region</code></strong> (<code>e6db819</code>) — s2: add Region, Shape, Invert, and Validate tests for Loop and Polygon</summary>

- **PR URL**: https://github.com/golang/geo/pull/382
- **Branch**: [`phase3-coverage-loop-polygon-region`](https://github.com/rsned/geo/tree/phase3-coverage-loop-polygon-region) (base: `master` (`6f3754a`), 2 files changed, 528 insertions(+))
- **Previous GitHub Title**: ~~`s2: add Region, Shape, Invert, and Validate coverage tests for Loop and Polygon`~~
- **Updated PR Title**: `s2: add Region, Shape, Invert, and Validate tests for Loop and Polygon`

**Updated PR Body:**

```text
Several core Loop and Polygon operations, including Region cell relation
checks, RegionCoverer integration, Shape chain indexing across both
linear and cumulative-edge lookup paths, inversion tie-breaking, and
validation error rejection, had gaps in the existing unit test suite.

This change adds focused tests directly in the canonical Loop and
Polygon test files covering empty, full, cell-aligned, padded, and
multi-loop geometries, verifying exact face bounds, containment and
covering invariants, deterministic inversion ordering, and expected
validation errors.
```
</details>

<details>
<summary><strong>PR #383 — <code>phase3-coverage-parity</code></strong> (<code>4fab85a</code>) — s2: skip MinCellUnionTarget stubs and test distance targets</summary>

- **PR URL**: https://github.com/golang/geo/pull/383
- **Branch**: [`phase3-coverage-parity`](https://github.com/rsned/geo/tree/phase3-coverage-parity) (base: `master` (`6f3754a`), 2 files changed, 327 insertions(+))
- **Previous GitHub Title**: ~~`s2: add coverage parity tests for targets, snappers, codecs, and queries`~~
- **Updated PR Title**: `s2: skip MinCellUnionTarget stubs and test distance targets`

**Updated PR Body:**

```text
Three empty cell-union target test stubs previously passed silently
despite their assertions being commented out until the cell-union target
is implemented. Several distance sentinel, cap bound, point-distance
update, and max-error paths across min and max distance targets also
lacked direct unit test coverage.

Skip the three unimplemented stub tests explicitly so they are no longer
reported as passing, and add unit tests verifying min and max distance
sentinels and chord-angle bounds, cap bound containment (including
antipodal reflection for max-distance targets), point-distance updates,
and max-error support across point, edge, cell, and shape-index targets.
```
</details>

<details>
<summary><strong>PR #384 — <code>phase3-fuzz-suite</code></strong> (<code>6f1246f</code>) — s2: add fuzz targets for Cap, Rect, Loop, and point compression codecs</summary>

- **PR URL**: https://github.com/golang/geo/pull/384
- **Branch**: [`phase3-fuzz-suite`](https://github.com/rsned/geo/tree/phase3-fuzz-suite) (base: `master` (`6f3754a`), 1 file changed, 307 insertions(+))
- **Previous GitHub Title**: ~~`s2: add 10 Go fuzz targets and s2fuzzing-style domain helpers`~~
- **Updated PR Title**: `s2: add fuzz targets for Cap, Rect, Loop, and point compression codecs`

**Updated PR Body:**

```text
Binary decoders and compressed vertex codecs parse untrusted byte streams
and perform multi-step derivative coding, where subtle bounds bugs, panics,
or roundtrip drift are easy to miss with hand-crafted unit tests alone.

Add Go fuzz targets exercising arbitrary wire inputs for Cap, Rect, and
Loop decoding (verifying non-negative areas and lossless encode/decode
roundtrips on valid shapes), multi-point roundtrips across all snap levels
and off-center fallbacks to cover second-order derivative coding, and raw
byte-stream fuzzing of compressed point decoding on malformed payloads
including truncated varints, out-of-range off-center counts, and invalid
levels.
```
</details>

<details>
<summary><strong>PR #385 — <code>perf-edgequery-maxresults-pruning</code></strong> (<code>6f00f19</code>) — s2: tighten EdgeQuery distanceLimit for bounded MaxResults > 1</summary>

- **PR URL**: https://github.com/golang/geo/pull/385
- **Branch**: [`perf-edgequery-maxresults-pruning`](https://github.com/rsned/geo/tree/perf-edgequery-maxresults-pruning) (base: `master` (`6f3754a`), 2 files changed, 642 insertions(+), 12 deletions(-))
- **Updated PR Title**: `s2: tighten EdgeQuery distanceLimit for bounded MaxResults > 1`

**Updated PR Body:**

```text
Bounded top-K EdgeQuery searches with 1 < MaxResults < maxQueryResults
previously only tightened the distance limit when MaxResults == 1. As a
result, top-K queries visited the entire ShapeIndex without priority-queue
pruning and sorted all candidate edges at the end.

Maintain top-K results incrementally during search so the distance limit
tightens to the K-th worst accepted distance (minus MaxError) as soon as K
results are collected. Single-result queries keep the best result in place
while guarding against non-improving candidates when MaxError is negative,
small bounded queries (up to 64 results) keep a sorted deduplicated slice
with no extra map allocations, and larger bounded queries use a bounded
max-heap with a reused deduplication map.

Non-positive MaxResults values now return an empty slice cleanly rather
than panicking on negative bounds, while preserving caller-owned result
slices across repeated queries. On the added MaxResults fractal-loop
benchmarks, bounded top-K queries prune the search tree and avoid scanning
all indexed edges.
```
</details>

<details>
<summary><strong>PR #386 — <code>fix-cell-distance-to-edge-flake</code></strong> (<code>03172a3</code>) — s2: fix TestCellDistanceToEdge near-Pi tolerance flake</summary>

- **PR URL**: https://github.com/golang/geo/pull/386
- **Branch**: [`fix-cell-distance-to-edge-flake`](https://github.com/rsned/geo/tree/fix-cell-distance-to-edge-flake) (base: `master` (`6f3754a`), 1 file changed, 33 insertions(+), 5 deletions(-))
- **Previous GitHub Title**: ~~`s2: fix TestCellDistanceToEdge near-Pi tolerance flake (#120)`~~
- **Updated PR Title**: `s2: fix TestCellDistanceToEdge near-Pi tolerance flake`

**Updated PR Body:**

```text
Near Pi (squared chord length near 4), normalizing cell vertices in UVW
order versus XYZ order can differ by a few ULPs. Because the derivative
of 2*asin(sqrt(x)/2) diverges at x = 4, even errors well inside
ChordAngle.MaxPointError() (18*eps + 16*eps^2 ~= 4e-15, which maps to
~6.66e-8 rad in float64) exceed the previous 3e-8 radian heuristic and
caused intermittent test failures.

Raise the > Pi/2 angle tolerance in TestCellDistanceToEdge to 7e-8 to
match ChordAngle.MaxPointError() near Pi, remove the stale issue TODOs,
and add a deterministic near-antipodal regression test checked against
both StraightChordAngle and the brute-force reference.

Fixes #120
```
</details>

<details>
<summary><strong>PR #387 — <code>phase4-perf-encode-zero-reflection</code></strong> (<code>e11f93a</code>) — s2: eliminate encoding/binary reflection in encoder and decoder</summary>

- **PR URL**: https://github.com/golang/geo/pull/387
- **Branch**: [`phase4-perf-encode-zero-reflection`](https://github.com/rsned/geo/tree/phase4-perf-encode-zero-reflection) (base: `master` (`6f3754a`), 2 files changed, 576 insertions(+), 33 deletions(-))
- **Updated PR Title**: `s2: eliminate encoding/binary reflection in encoder and decoder`

**Updated PR Body:**

```text
Primitive encoding and decoding previously routed through binary.Write and
binary.Read, incurring reflection overhead and per-call slice or interface
allocations on every scalar value written or read.

Replace those calls with direct little-endian encoding into a lazily
allocated reusable scratch buffer (keeping the encoder and decoder structs
themselves stack-allocated) and use io.ByteWriter and io.ByteReader fast
paths for single-byte values.

Also fix decoder.readFloat64() to return 0 immediately on read errors
instead of decoding stale bytes left in the scratch buffer from an earlier
read.
```
</details>

<details>
<summary><strong>PR #388 — <code>phase4-perf-regioncoverer-and-cell-distance</code></strong> (<code>bbe1158</code>) — s2: eliminate redundant covering passes and heap boxing in RegionCoverer</summary>

- **PR URL**: https://github.com/golang/geo/pull/388
- **Branch**: [`phase4-perf-regioncoverer-and-cell-distance`](https://github.com/rsned/geo/tree/phase4-perf-regioncoverer-and-cell-distance) (base: `master` (`6f3754a`), 2 files changed, 203 insertions(+), 51 deletions(-))
- **Previous GitHub Title**: ~~`s2: optimize RegionCoverer covering passes and Cell cell-to-cell distances`~~
- **Updated PR Title**: `s2: eliminate redundant covering passes and heap boxing in RegionCoverer`

**Updated PR Body:**

```text
RegionCoverer previously paid for repeated normalization and
denormalization passes across its covering entry points, constructed four
child cells via CellFromCellID on every subdivision step, and pushed
candidates through container/heap using interface boxing.

Normalize the covering once inside the internal covering loop so CellUnion
and InteriorCellUnion return it directly while Covering and
InteriorCovering denormalize once when required by MinLevel or LevelMod.
Subdivide cells directly via Children() to reuse parent coordinates, and
replace the container/heap wrapper with a typed binary max-heap that clears
released candidate pointers on reset.
```
</details>

<details>
<summary><strong>PR #389 — <code>promote-edge-vector-shape</code></strong> (<code>b22e563</code>) — s2: export EdgeVectorShape</summary>

- **PR URL**: https://github.com/golang/geo/pull/389
- **Branch**: [`promote-edge-vector-shape`](https://github.com/rsned/geo/tree/promote-edge-vector-shape) (base: `master` (`6f3754a`), 3 files changed, 277 insertions(+), 101 deletions(-))
- **Previous GitHub Title**: ~~`s2: promote EdgeVectorShape out of _test.go into exported API`~~
- **Updated PR Title**: `s2: export EdgeVectorShape`

**Updated PR Body:**

```text
External callers building ad-hoc edge collections for spatial indexing or
testing previously had to wrap edges in heavier geometry types because the
lightweight edge-vector shape lived only in package tests.

Export this shape with a usable zero value (defaulting to dimension 1),
constructors for single edges and defensively copied edge slices, and
configurable geometric dimension matching C++ S2EdgeVectorShape. Keep an
unexported test alias temporarily to avoid conflicts with unrelated tests.
```
</details>

<details>
<summary><strong>PR #390 — <code>promote-s2textformat</code></strong> (<code>55a37da</code>) — s2/s2textformat: add exported geometry text parser and formatter</summary>

- **PR URL**: https://github.com/golang/geo/pull/390
- **Branch**: [`promote-s2textformat`](https://github.com/rsned/geo/tree/promote-s2textformat) (base: stacked on `s2-shapeindex-num-shape-ids` (`5eb25c8`), 4 files changed, 1151 insertions(+))
- **Previous GitHub Title**: ~~`s2/s2textformat: add exported human-readable geometry parser and formatter`~~
- **Updated PR Title**: `s2/s2textformat: add exported geometry text parser and formatter`
- **Commits in PR**:
  - `5eb25c8` `s2: export ShapeIndex.NumShapeIDs`
  - `55a37da` `s2/s2textformat: add exported geometry text parser and formatter`

**Updated PR Body:**

```text
Downstream callers writing tests or debugging S2 geometries previously had
to duplicate internal text-format helpers from package s2 tests. Providing
an exported subpackage mirrors C++ s2textformat while exposing idiomatic
error-returning parsers, panic-on-error convenience wrappers, and
formatters with optional round-trip float64 precision.

Depends on the prerequisite ShapeIndex.NumShapeIDs method so shape-index
formatting can iterate assigned IDs directly without scanning past removed
or nil slots. Empty comma-separated tokens and loops with fewer than three
vertices are rejected as errors, negative-zero coordinates are
canonicalized before formatting, and LaxPolygon loops are formatted in O(1)
per edge via chain-edge access.

Intentional divergences from C++ s2textformat are documented in the package
and function comments: variadic CellID tokens for cell unions, empty-string
output for single-vertex lax polylines, "empty" output for empty lax
polygons, and explicit "empty" tokens for empty 2D shapes in shape indexes.

Includes prerequisite commit exporting ShapeIndex.NumShapeIDs so FormatShapeIndex iterates bounded shape IDs safely.
```
</details>

<details>
<summary><strong>PR #391 — <code>phase5-polyline-simplifier</code></strong> (<code>86644e7</code>) — s2: add PolylineSimplifier</summary>

- **PR URL**: https://github.com/golang/geo/pull/391
- **Branch**: [`phase5-polyline-simplifier`](https://github.com/rsned/geo/tree/phase5-polyline-simplifier) (base: `master` (`6f3754a`), 2 files changed, 1522 insertions(+))
- **Previous GitHub Title**: ~~`s2: add PolylineSimplifier matching modern C++ S2PolylineSimplifier`~~
- **Updated PR Title**: `s2: add PolylineSimplifier`

**Updated PR Body:**

```text
Callers simplifying spherical polylines within a tolerance while optionally
preserving topology around nearby obstacles previously had no Go equivalent
of C++ S2PolylineSimplifier.

Add a conservative bearing-window simplifier that tracks the range of
acceptable edge directions from a source vertex, keeping the primary window
either full or less than 180 degrees by deferring avoidance constraints and
wide (>=180-degree) obtuse target exclusions so multi-target intersections
never collapse to a convex hull. Conservative error bounds account for point
normalization, spherical trigonometry, and directional uncertainty across
both acute and obtuse (including near-antipodal) disc centers, including the
pi/2 side-condition boundary in AvoidDisc.
```
</details>

<details>
<summary><strong>PR #392 — <code>phase5-hausdorff-distance-query</code></strong> (<code>884162a</code>) — s2: add HausdorffDistanceQuery</summary>

- **PR URL**: https://github.com/golang/geo/pull/392
- **Branch**: [`phase5-hausdorff-distance-query`](https://github.com/rsned/geo/tree/phase5-hausdorff-distance-query) (base: stacked on `s2-edge-query-find-edge-project` (`8d27c99`), 5 files changed, 896 insertions(+), 4 deletions(-))
- **Previous GitHub Title**: ~~`s2: add EdgeQuery.Project/FindEdge/Edge and HausdorffDistanceQuery`~~
- **Updated PR Title**: `s2: add HausdorffDistanceQuery`
- **Commits in PR**:
  - `8d27c99` `s2: export EdgeQuery.FindEdge, Edge, and Project`
  - `884162a` `s2: add HausdorffDistanceQuery`

**Updated PR Body:**

```text
Computing geometric similarity between two ShapeIndex collections
previously required callers to iterate over vertices and run closest-edge
queries manually without lower-bound pruning.

Add a discrete directed and undirected Hausdorff distance query modeled on
C++ S2HausdorffDistanceQuery, built on the prerequisite EdgeQuery.FindEdge,
Edge, and Project methods. Exact distance comparison against the previously
projected source point prunes vertices that cannot improve the current
maximum, and both the query and its options have usable zero values that
default to including polygon interiors.

Includes prerequisite commit exporting EdgeQuery.FindEdge, Edge, and Project.
```
</details>

<details>
<summary><strong>PR #393 — <code>docs-update-parity-status</code></strong> (<code>649fd08</code>) — docs: update README.md C++ parity status table to match master</summary>

- **PR URL**: https://github.com/golang/geo/pull/393
- **Branch**: [`docs-update-parity-status`](https://github.com/rsned/geo/tree/docs-update-parity-status) (base: `master` (`6f3754a`), 1 file changed, 15 insertions(+), 13 deletions(-))
- **Updated PR Title**: `docs: update README.md C++ parity status table to match master`

**Updated PR Body:**

```text
Several entries in the README parity matrix overstated or misstated
public API availability on master, and the yellow legend ("Mostly
Complete") conflicted with types that are only partially implemented.

Reconcile the legend and parity entries with the exported API on master:
change the yellow legend to "Partially Implemented", note that
R3ExactVector maps to r3.PreciseVector, mark unexported internal types
(Matrix3x3, IdSetLexicon, SequenceLexicon) and test-only helpers
(S2EdgeVectorShape, S2Testing, S2TextFormat) as unavailable in the
public API, record partial coverage for S2ShapeIndexRegion (bounds only)
and S2BuilderUtil_* (snappers only), fix the ValueSetLexicon typo to
ValueLexicon, and clarify that Encode/Decode covers the core types while
zero-copy Encoded* types remain unimplemented.
```
</details>

<details>
<summary><strong>PR #394 — <code>perf-cap-and-cell-distance</code></strong> (<code>85ec4b2</code>) — s2: optimize Cell.Vertex, Cell.VertexRaw, and Cell point distances</summary>

- **PR URL**: https://github.com/golang/geo/pull/394
- **Branch**: [`perf-cap-and-cell-distance`](https://github.com/rsned/geo/tree/perf-cap-and-cell-distance) (base: `master` (`6f3754a`), 2 files changed, 101 insertions(+), 58 deletions(-))
- **Previous GitHub Title**: ~~`s2: optimize Cap.IntersectsCell, Cell.Vertex, and Cell.Distance`~~
- **Updated PR Title**: `s2: optimize Cell.Vertex, Cell.VertexRaw, and Cell point distances`

**Updated PR Body:**

```text
Cell.VertexRaw previously constructed the full four-element UV vertex array
twice per call, and Cell.Distance, BoundaryDistance, and MaxDistance copied
the Cell receiver into non-inlined helpers that recomputed corner
coordinates and vector normalizations repeatedly.

Select the corner UV coordinates directly with a modulo-4 index (k & 3,
matching C++ GetVertexRaw) and normalize the mapped face (X, Y, Z) vector
inline in Cell.Vertex so squared-norm summation matches
VertexRaw(k).Normalize() bit-for-bit across all six cube faces.

Replace the Cell-receiver edge and vertex helpers in Cell point-distance
calculations with inlineable scalar helpers that reuse squared UV bounds
across all four corners while keeping builtin min/max semantics intact.
```
</details>

---

## 3. Parked Split-Out Branches from `<= 370` (30 Branches — Saved on Fork, No PRs Yet)

Every slice split out of `#353`–`#370` is cleaned, `-race` verified, and pushed to `origin` (`rsned/geo`) for safekeeping.

| Split From | Branch | SHA | Base | Diffstat | Ready Title | Notes |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| #353 | [`fix-edge-crossings-symmetry`](https://github.com/rsned/geo/tree/fix-edge-crossings-symmetry) | `4dfb3dd` | stacked on `fix-precisevector-intersections` (`d9c2fd8`) | 2 files changed, 359 insertions(+), 74 deletions(-) | `s2: fix intersection antipode sign, symmetry, and collinear fallback` | Wait for `#353` merge (stacked on `#353`), then open PR |
| #353 | [`cleanup-rounding-epsilon`](https://github.com/rsned/geo/tree/cleanup-rounding-epsilon) | `5f3764f` | `master` (`6f3754a`) | 3 files changed, 2 insertions(+), 84 deletions(-) | `s2: replace roundingEpsilon with unitRoundoff64` | Standalone off `master`; ready after open PRs drain |
| #357 | [`fix-loop-encode-decode-fuzzed-test`](https://github.com/rsned/geo/tree/fix-loop-encode-decode-fuzzed-test) | `daa20fc` | `master` (`6f3754a`) | 1 file changed, 17 insertions(+), 15 deletions(-) | `s2: fix TestLoopEncodeDecodeFuzzed to validate Loop roundtrips` | Included as parent commit of `#357` (or can merge first independently) |
| #357 | [`fix-polygon-oriented-loop-validation`](https://github.com/rsned/geo/tree/fix-polygon-oriented-loop-validation) | `5d87215` | `master` (`6f3754a`) | 2 files changed, 74 insertions(+), 4 deletions(-) | `s2: report inconsistent loop orientations in PolygonFromOrientedLoops` | Standalone off `master`; ready after open PRs drain |
| #358 | [`fix-r2-rect-from-points-empty`](https://github.com/rsned/geo/tree/fix-r2-rect-from-points-empty) | `e560553` | `master` (`6f3754a`) | 2 files changed, 4 insertions(+), 1 deletion(-) | `r2: return EmptyRect from RectFromPoints with no arguments` | Standalone off `master`; ready after open PRs drain |
| #358 | [`fix-s1-interval-addpoint-nan`](https://github.com/rsned/geo/tree/fix-s1-interval-addpoint-nan) | `a3bc26a` | `master` (`6f3754a`) | 2 files changed, 7 insertions(+), 2 deletions(-) | `s1: ignore NaN and out-of-range values in Interval.AddPoint` | Standalone off `master`; ready after open PRs drain |
| #358 | [`fix-s2-stuv-rounding-clamp`](https://github.com/rsned/geo/tree/fix-s2-stuv-rounding-clamp) | `373b94b` | `master` (`6f3754a`) | 2 files changed, 75 insertions(+), 8 deletions(-) | `s2: fix rounding and non-finite clamping in stToSiTi and stToIJ` | Standalone off `master`; ready after open PRs drain |
| #358 | [`fix-s2-metric-level-bounds`](https://github.com/rsned/geo/tree/fix-s2-metric-level-bounds) | `0139453` | `master` (`6f3754a`) | 2 files changed, 51 insertions(+), 3 deletions(-) | `s2: guard non-positive, NaN, and underflow in Metric level methods` | Standalone off `master`; ready after open PRs drain |
| #359 | [`fix-polyline-alignment-warppath`](https://github.com/rsned/geo/tree/fix-polyline-alignment-warppath) | `124930a` | `master` (`6f3754a`) | 2 files changed, 6 insertions(+), 1 deletion(-) | `s2: reverse warpPath before returning from dynamicTimewarp` | Standalone off `master`; ready after open PRs drain |
| #360 | [`fix-distance-targets-chordangle-math`](https://github.com/rsned/geo/tree/fix-distance-targets-chordangle-math) | `a637ace` | `master` (`6f3754a`) | 4 files changed, 141 insertions(+), 3 deletions(-) | `s2: use spherical ChordAngle arithmetic in minDistance and maxDistance` | Standalone off `master`; land before/alongside EdgeQuery perf PRs |
| #360 | [`fix-edge-query-conservative-limits`](https://github.com/rsned/geo/tree/fix-edge-query-conservative-limits) | `2074823` | `master` (`6f3754a`) | 4 files changed, 108 insertions(+), 5 deletions(-) | `s2: include boundary distances in conservative EdgeQuery limits` | Standalone off `master`; ready after open PRs drain |
| #361 | [`fix-edge-distances-project`](https://github.com/rsned/geo/tree/fix-edge-distances-project) | `c8cb087` | stacked on `fix-edge-distances-tessellator` (`750154b`) | 2 files changed, 102 insertions(+), 8 deletions(-) | `s2: stabilize Project and handle shared vertices in edge-pair distances` | Wait for `#361` merge (stacked on `#361`), then open PR |
| #361 | [`fix-edge-tessellator-hardening`](https://github.com/rsned/geo/tree/fix-edge-tessellator-hardening) | `b354d0b` | `master` (`6f3754a`) | 2 files changed, 263 insertions(+), 20 deletions(-) | `s2: harden EdgeTessellator against NaN, antipodes, and deep recursion` | Standalone off `master`; ready after open PRs drain |
| #362 | [`fix-pointcompression-decode-bounds`](https://github.com/rsned/geo/tree/fix-pointcompression-decode-bounds) | `a2aa389` | `master` (`6f3754a`) | 2 files changed, 75 insertions(+) | `s2: validate level and coordinate bounds in decodePointsCompressed` | Standalone off `master`; ready after open PRs drain |
| #362 | [`fix-polyline-encode-limits`](https://github.com/rsned/geo/tree/fix-polyline-encode-limits) | `601d1d8` | `master` (`6f3754a`) | 2 files changed, 104 insertions(+), 2 deletions(-) | `s2: enforce maxEncodedVertices and preserve encoder errors in Polyline` | Standalone off `master`; ready after open PRs drain |
| #363 | [`fix-snapper-constructor-clamping`](https://github.com/rsned/geo/tree/fix-snapper-constructor-clamping) | `86069ac` | `master` (`6f3754a`) | 2 files changed, 59 insertions(+), 2 deletions(-) | `s2: clamp out-of-range level and exponent in snapper constructors` | Standalone off `master`; ready after open PRs drain |
| #365 | [`bench-s2-coords-cells`](https://github.com/rsned/geo/tree/bench-s2-coords-cells) | `682fc3f` | `master` (`6f3754a`) | 4 files changed, 452 insertions(+) | `s2: add coordinate, CellID, and Cell benchmarks` | Standalone off `master`; ready after open PRs drain |
| #365 | [`bench-s2-region-primitives`](https://github.com/rsned/geo/tree/bench-s2-region-primitives) | `f5bd373` | `master` (`6f3754a`) | 4 files changed, 457 insertions(+), 3 deletions(-) | `s2: add CellUnion, Cap, and Rect benchmarks` | Standalone off `master`; ready after open PRs drain |
| #366 | [`bench-s2-edge-crosser-clipping`](https://github.com/rsned/geo/tree/bench-s2-edge-crosser-clipping) | `2b37746` | `master` (`6f3754a`) | 2 files changed, 382 insertions(+) | `s2: add EdgeCrosser and edge clipping benchmarks` | Standalone off `master`; ready after open PRs drain |
| #366 | [`bench-s2-edge-crossings-distances`](https://github.com/rsned/geo/tree/bench-s2-edge-crossings-distances) | `6af08ca` | `master` (`6f3754a`) | 2 files changed, 303 insertions(+) | `s2: add edge intersection and distance benchmarks` | Standalone off `master`; ready after open PRs drain |
| #366 | [`bench-s2-codecs-lexicons`](https://github.com/rsned/geo/tree/bench-s2-codecs-lexicons) | `1bfca03` | `master` (`6f3754a`) | 3 files changed, 349 insertions(+), 2 deletions(-) | `s2: add codec, point compression, and lexicon benchmarks` | Standalone off `master`; ready after open PRs drain |
| #367 | [`bench-s2-polyline-point-crossing-queries`](https://github.com/rsned/geo/tree/bench-s2-polyline-point-crossing-queries) | `59998e8` | `master` (`6f3754a`) | 4 files changed, 368 insertions(+) | `s2: add Polyline, ContainsPointQuery, and CrossingEdgeQuery benchmarks` | Standalone off `master`; ready after open PRs drain |
| #367 | [`bench-s2-indexes-coverer`](https://github.com/rsned/geo/tree/bench-s2-indexes-coverer) | `1887b85` | `master` (`6f3754a`) | 4 files changed, 341 insertions(+), 1 deletion(-) | `s2: add ShapeIndex, CellIndex, and RegionCoverer benchmarks` | Standalone off `master`; ready after open PRs drain |
| #367 | [`bench-s2-edge-query`](https://github.com/rsned/geo/tree/bench-s2-edge-query) | `d252be1` | `master` (`6f3754a`) | 3 files changed, 579 insertions(+), 110 deletions(-) | `s2: add ClosestEdgeQuery and FurthestEdgeQuery benchmarks` | Standalone off `master`; note dependency on `#360` for `avoidDuplicates` |
| #368 | [`fix-predicates-triage-error-abs`](https://github.com/rsned/geo/tree/fix-predicates-triage-error-abs) | `eb2d182` | `master` (`6f3754a`) | 2 files changed, 53 insertions(+), 2 deletions(-) | `s2: take absolute value in triage distance error bounds` | Prod `math.Abs` lines already in `#368`; rebase after `#368` if obtuse tests wanted |
| #368 | [`fix-predicates-max-determinant-error`](https://github.com/rsned/geo/tree/fix-predicates-max-determinant-error) | `90ace8e` | `master` (`6f3754a`) | 2 files changed, 54 insertions(+), 8 deletions(-) | `s2: double maxDeterminantError for unnormalized vectors` | Standalone off `master`; ready after open PRs drain |
| #368 | [`fix-predicates-comparedistance-fastpath`](https://github.com/rsned/geo/tree/fix-predicates-comparedistance-fastpath) | `d6d3058` | `master` (`6f3754a`) | 2 files changed, 36 insertions(+) | `s2: short-circuit CompareDistance for zero distance on equal points` | Standalone off `master`; ready after open PRs drain |
| #369 | [`fix-shapeindex-linear-space`](https://github.com/rsned/geo/tree/fix-shapeindex-linear-space) | `682e519` | `master` (`6f3754a`) | 2 files changed, 120 insertions(+), 15 deletions(-) | `shapeindex: enforce minShortEdgeFraction in makeIndexCell` | Change `shapeindex:` prefix -> `s2:` before opening PR |
| #370 | [`fix-crossing-edge-query`](https://github.com/rsned/geo/tree/fix-crossing-edge-query) | `e8ebe6e` | `master` (`6f3754a`) | 2 files changed, 124 insertions(+), 16 deletions(-) | `s2: fix CrossingEdgeQuery shape lookup and getCells padding` | Standalone off `master`; ready after open PRs drain |
| #370 | [`fix-s2intersect-ordering-and-clone`](https://github.com/rsned/geo/tree/fix-s2intersect-ordering-and-clone) | `3662fbd` | `master` (`6f3754a`) | 2 files changed, 115 insertions(+), 5 deletions(-) | `s2intersect: fix collapseLimits ordering and clone input CellUnions` | Standalone off `master`; ready after open PRs drain |

### Ready Titles & Bodies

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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; land before/alongside EdgeQuery perf PRs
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Prod `math.Abs` lines already in `#368`; rebase after `#368` if obtuse tests wanted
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Change `shapeindex:` prefix -> `s2:` before opening PR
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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
- **Notes**: Standalone off `master`; ready after open PRs drain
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

## 4. Parked Split-Out & Prerequisite Branches from `> 370` (22 Branches — Saved on Fork, No PRs Yet)

Every slice split out of `#371`–`#394` is cleaned, `-race` verified, and pushed to `origin` (`rsned/geo`) for safekeeping.

| Split From | Branch | SHA | Base | Diffstat | Ready Title | Notes |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| #371 | [`fix-rect-capbound-and-lat-edge`](https://github.com/rsned/geo/tree/fix-rect-capbound-and-lat-edge) | `0191b53` | `master` (`6f3754a`) | 2 files changed, 77 insertions(+), 6 deletions(-) | `s2: fix Rect.CapBound, Vertex modulo, and intersectsLatEdge pole guard` | Standalone off `master`; falsifiable polar-edge & `CapBound` tests included |
| #371 | [`fix-rect-bounder-asin-clamp`](https://github.com/rsned/geo/tree/fix-rect-bounder-asin-clamp) | `3c86d30` | `master` (`6f3754a`) | 2 files changed, 16 insertions(+), 1 deletion(-) | `s2: clamp latBudgetZ in RectBounder.AddPoint to avoid Asin NaN` | Standalone off `master`; ready after open PRs drain |
| #371 | [`fix-latlng-nonfinite-and-negzero`](https://github.com/rsned/geo/tree/fix-latlng-nonfinite-and-negzero) | `05481d5` | `master` (`6f3754a`) | 3 files changed, 54 insertions(+), 7 deletions(-) | `s2: handle non-finite inputs and negative zero in LatLng` | Standalone off `master`; rebased past `#351` with `math.Signbit` tests |
| #371 | [`fix-cell-index-mask-and-bounds`](https://github.com/rsned/geo/tree/fix-cell-index-mask-and-bounds) | `1155cb7` | `master` (`6f3754a`) | 2 files changed, 42 insertions(+), 3 deletions(-) | `s2: mask Cell vertex/edge indices mod 4 and guard invalid RectBound` | Standalone off `master`; guards `!c.id.IsValid()` in `RectBound` |
| #371 | [`fix-cellid-expanded-uv-empty`](https://github.com/rsned/geo/tree/fix-cellid-expanded-uv-empty) | `d84526f` | `master` (`6f3754a`) | 2 files changed, 50 insertions(+), 5 deletions(-) | `s2: return EmptyRect when expandedByDistanceUV collapses an axis` | Standalone off `master`; documents intentional C++ improvement |
| #372 | [`perf-loop-lazy-index`](https://github.com/rsned/geo/tree/perf-loop-lazy-index) | `6e6527d` | `master` (`6f3754a`) | 2 files changed, 183 insertions(+), 14 deletions(-) | `s2: defer Loop index build during initial ContainsPoint` | Standalone off `master`; race-free `*atomic.Int32` + C++ single-builder count-up |
| #372 | [`perf-polygon-edge-binary-search`](https://github.com/rsned/geo/tree/perf-polygon-edge-binary-search) | `23a31a5` | `master` (`6f3754a`) | 2 files changed, 114 insertions(+), 33 deletions(-) | `s2: use binary search in Polygon.Edge and ChainPosition` | Standalone off `master`; zero conflicts with other open PRs |
| #374 | [`perf-cellid-tokens-and-tables`](https://github.com/rsned/geo/tree/perf-cellid-tokens-and-tables) | `cefb22a` | `master` (`6f3754a`) | 2 files changed, 97 insertions(+), 25 deletions(-) | `s2: optimize CellID token conversion and shrink lookup tables` | Standalone off `master`; 100% `CellIDFromToken` branch coverage |
| #374 | [`perf-cap-cell-predicates`](https://github.com/rsned/geo/tree/perf-cap-cell-predicates) | `e657dd8` | `master` (`6f3754a`) | 2 files changed, 19 insertions(+), 1 deletion(-) | `s2: use EdgeRaw and empty/full fast paths in Cap cell checks` | Standalone off `master`; also covers `#394`'s `Cap.intersects` `EdgeRaw` optimization |
| #379 | [`fix-zero-value-polygon`](https://github.com/rsned/geo/tree/fix-zero-value-polygon) | `cfb3d09` | `master` (`6f3754a`) | 2 files changed, 83 insertions(+), 4 deletions(-) | `s2: treat zero-value Polygon as empty across all region methods` | Standalone off `master`; guards `Contains`/`Intersects`/`encodeLossless` too |
| #379 | [`fix-edge-iterator-after-remove`](https://github.com/rsned/geo/tree/fix-edge-iterator-after-remove) | `e92c5cc` | `master` (`6f3754a`) | 2 files changed, 54 insertions(+), 8 deletions(-) | `s2: iterate up to nextID in EdgeIterator after shape removal` | Standalone off `master`; covers first/middle/last/all/`FullPolygon` |
| #379 | [`fix-cell-index-range-advance`](https://github.com/rsned/geo/tree/fix-cell-index-range-advance) | `53ada62` | `master` (`6f3754a`) | 2 files changed, 134 insertions(+), 3 deletions(-) | `s2: fix nonEmpty and negative steps in CellIndexRangeIterator.Advance` | Standalone off `master`; covers `!nonEmpty` & exact `StartID()` |
| #381 | [`test-s2-random-ast-guardrail`](https://github.com/rsned/geo/tree/test-s2-random-ast-guardrail) | `f09b621` | `master` (`6f3754a`) | 1 file changed, 515 insertions(+) | `s2: add AST test guarding against unseeded global math/rand calls` | Wait for `#381` merge (flags 4 pre-`#381` files on `master`; 14/14 synthetic tests pass) |
| #382 | [`fix-cap-cell-union-bound-empty`](https://github.com/rsned/geo/tree/fix-cap-cell-union-bound-empty) | `3abf74d` | `master` (`6f3754a`) | 2 files changed, 10 insertions(+) | `s2: return empty CellUnionBound for empty Cap` | Standalone off `master`; fixes `EmptyCap().CellUnionBound()` returning 4 level-29 cells |
| #383 | [`test-edge-query-equivalence-and-reset`](https://github.com/rsned/geo/tree/test-edge-query-equivalence-and-reset) | `e0ddcde` | `master` (`6f3754a`) | 2 files changed, 193 insertions(+) | `s2: add EdgeQuery brute-force equivalence and Reset tests` | Standalone off `master`; `> 30`-edge non-vacuous `Reset()` test, no global RNG leak |
| #383 | [`test-snapper-separation-bounds`](https://github.com/rsned/geo/tree/test-snapper-separation-bounds) | `d698235` | `master` (`6f3754a`) | 1 file changed, 73 insertions(+) | `s2: add Snapper separation bound tests` | Standalone off `master`; covers minimum & larger `snapRadius` |
| #383 | [`test-encode-io-errors`](https://github.com/rsned/geo/tree/test-encode-io-errors) | `152f70f` | `master` (`6f3754a`) | 1 file changed, 157 insertions(+) | `s2: add encoder and decoder I/O error propagation tests` | Standalone off `master`; public `Encode`/`Decode` error propagation |
| #383 | [`test-public-api-parity-gaps`](https://github.com/rsned/geo/tree/test-public-api-parity-gaps) | `f6bcb67` | `master` (`6f3754a`) | 9 files changed, 313 insertions(+) | `s1, r2, s2: add unit tests for uncovered public API methods` | Standalone off `master`; package-scoped `s1`/`r2`/`s2` tests |
| #384 | [`fuzz-s2-geometry-and-queries`](https://github.com/rsned/geo/tree/fuzz-s2-geometry-and-queries) | `91fabff` | `master` (`6f3754a`) | 2 files changed, 385 insertions(+) | `s2: add geometry and query invariant fuzz targets` | Standalone off `master`; all 6 targets pass 2s active fuzzing |
| #388 | [`perf-cell-distance-to-cell`](https://github.com/rsned/geo/tree/perf-cell-distance-to-cell) | `ec3f7f9` | `master` (`6f3754a`) | 2 files changed, 343 insertions(+), 16 deletions(-) | `s2: prune facing edges in Cell.DistanceToCell and MaxDistanceToCell` | Standalone off `master`; radian-tolerance tests, coordinate with `#394` |
| #390 | [`s2-shapeindex-num-shape-ids`](https://github.com/rsned/geo/tree/s2-shapeindex-num-shape-ids) | `5eb25c8` | `master` (`6f3754a`) | 2 files changed, 58 insertions(+) | `s2: export ShapeIndex.NumShapeIDs` | Included as parent commit of `#390` (or can merge first independently) |
| #392 | [`s2-edge-query-find-edge-project`](https://github.com/rsned/geo/tree/s2-edge-query-find-edge-project) | `8d27c99` | `master` (`6f3754a`) | 3 files changed, 195 insertions(+), 4 deletions(-) | `s2: export EdgeQuery.FindEdge, Edge, and Project` | Included as parent commit of `#392` (or can merge first independently) |

### Ready Titles & Bodies

<details>
<summary><strong><code>fix-rect-capbound-and-lat-edge</code></strong> (from #371, <code>0191b53</code>) — s2: fix Rect.CapBound, Vertex modulo, and intersectsLatEdge pole guard</summary>

- **Branch**: [`fix-rect-capbound-and-lat-edge`](https://github.com/rsned/geo/tree/fix-rect-capbound-and-lat-edge)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 77 insertions(+), 6 deletions(-)
- **Notes**: Standalone off `master`; falsifiable polar-edge & `CapBound` tests included
- **Title**: `s2: fix Rect.CapBound, Vertex modulo, and intersectsLatEdge pole guard`

```text
Fix three correctness issues in latitude-longitude rectangle operations:

- Expand the polar cap candidate in CapBound by (1 + 2*eps) to remain
  conservative under angle conversion rounding, check longitude span via
  Lng.Length() so antimeridian-crossing rects <= 180 degrees can use the
  tighter midpoint cap, and add all four rectangle vertices to the
  midpoint cap.
- Reduce Rect.Vertex indices modulo 4 with bitmasking (and document the
  wraparound) so out-of-range indices do not return a zero LatLng.
- Reject |lat| >= pi/2 in intersectsLatEdge so floating-point rounding
  that pushes unnormalized x.Z above 1.0 cannot report false crossings
  at the poles.
```
</details>

<details>
<summary><strong><code>fix-rect-bounder-asin-clamp</code></strong> (from #371, <code>3c86d30</code>) — s2: clamp latBudgetZ in RectBounder.AddPoint to avoid Asin NaN</summary>

- **Branch**: [`fix-rect-bounder-asin-clamp`](https://github.com/rsned/geo/tree/fix-rect-bounder-asin-clamp)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 16 insertions(+), 1 deletion(-)
- **Notes**: Standalone off `master`; ready after open PRs drain
- **Title**: `s2: clamp latBudgetZ in RectBounder.AddPoint to avoid Asin NaN`

```text
For nearly antipodal points that are unit length only within
floating-point tolerance, 0.5 * (a - b).Norm() * sin(maxLat) can
slightly exceed 1.0, causing math.Asin to return NaN and corrupt the
resulting latitude bound.

Scale the budget argument by (1 + 4*eps) to remain conservative against
rounding error and clamp it to 1.0 before calling math.Asin.
```
</details>

<details>
<summary><strong><code>fix-latlng-nonfinite-and-negzero</code></strong> (from #371, <code>05481d5</code>) — s2: handle non-finite inputs and negative zero in LatLng</summary>

- **Branch**: [`fix-latlng-nonfinite-and-negzero`](https://github.com/rsned/geo/tree/fix-latlng-nonfinite-and-negzero)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 3 files changed, 54 insertions(+), 7 deletions(-)
- **Notes**: Standalone off `master`; rebased past `#351` with `math.Signbit` tests
- **Title**: `s2: handle non-finite inputs and negative zero in LatLng`

```text
Calling Normalized on a LatLng with infinite latitude previously clamped
the latitude to +/-90 degrees and returned a valid LatLng instead of
preserving invalidity. Guard against NaN and infinite coordinates so
Normalized returns an invalid LatLng for any non-finite input.

Also canonicalize -0.0 to +0.0 before passing coordinates to math.Atan2
when computing latitude and longitude from a Point, so points that are
equal under Go's == operator always produce identical LatLng values
without sign-bit or +/-pi discrepancies. Update the expected formatted
strings in the textformat roundtrip edge-case tests from -180 to 180 to
reflect canonical +0.0 handling on the antimeridian.
```
</details>

<details>
<summary><strong><code>fix-cell-index-mask-and-bounds</code></strong> (from #371, <code>1155cb7</code>) — s2: mask Cell vertex/edge indices mod 4 and guard invalid RectBound</summary>

- **Branch**: [`fix-cell-index-mask-and-bounds`](https://github.com/rsned/geo/tree/fix-cell-index-mask-and-bounds)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 42 insertions(+), 3 deletions(-)
- **Notes**: Standalone off `master`; guards `!c.id.IsValid()` in `RectBound`
- **Title**: `s2: mask Cell vertex/edge indices mod 4 and guard invalid RectBound`

```text
Out-of-range or negative edge/vertex indices previously panicked in
VertexRaw and UVCoordOfEdge (because Go's % operator preserves negative
remainders) or silently returned the left edge in EdgeRaw. Mask indices
with k & 3 across VertexRaw, EdgeRaw, and UVCoordOfEdge and document the
modulo-4 reduction consistently.

Also guard RectBound against invalid CellIDs (including zero-value Cells
and out-of-range face indices) so it returns EmptyRect instead of
panicking or producing bogus bounds.
```
</details>

<details>
<summary><strong><code>fix-cellid-expanded-uv-empty</code></strong> (from #371, <code>d84526f</code>) — s2: return EmptyRect when expandedByDistanceUV collapses an axis</summary>

- **Branch**: [`fix-cellid-expanded-uv-empty`](https://github.com/rsned/geo/tree/fix-cellid-expanded-uv-empty)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 50 insertions(+), 5 deletions(-)
- **Notes**: Standalone off `master`; documents intentional C++ improvement
- **Title**: `s2: return EmptyRect when expandedByDistanceUV collapses an axis`

```text
When expandedByDistanceUV is called with a negative distance large enough
to collapse one axis while leaving the other non-empty, constructing an
r2.Rect directly produced a half-empty, invalid rectangle.

Return r2.EmptyRect() whenever either resulting interval is empty so the
returned rectangle always satisfies r2.Rect invariants and excludes
points on the original boundary. This is an intentional improvement over
the C++ reference implementation, which can leave one axis non-empty
when over-shrunk.
```
</details>

<details>
<summary><strong><code>perf-loop-lazy-index</code></strong> (from #372, <code>6e6527d</code>) — s2: defer Loop index build during initial ContainsPoint</summary>

- **Branch**: [`perf-loop-lazy-index`](https://github.com/rsned/geo/tree/perf-loop-lazy-index)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 183 insertions(+), 14 deletions(-)
- **Notes**: Standalone off `master`; race-free `*atomic.Int32` + C++ single-builder count-up
- **Title**: `s2: defer Loop index build during initial ContainsPoint`

```text
Constructing or decoding a large loop and performing only a few point
containment checks previously built the full spatial index on the first
call, even when brute-force edge crossing checks are far cheaper than
indexing. Loop initialization also discarded and reallocated the spatial
index already created by its constructors.

Count unindexed containment queries atomically and defer building the
spatial index until the 20th call, allowing concurrent callers to keep
using lock-free brute force while a single caller builds the index. Store
the counter behind a pointer allocated only for loops above the
brute-force vertex threshold so small loops avoid extra allocations and
value-receiver methods such as Encode do not race with concurrent queries.
Reuse the constructor's spatial index during loop initialization.
```
</details>

<details>
<summary><strong><code>perf-polygon-edge-binary-search</code></strong> (from #372, <code>23a31a5</code>) — s2: use binary search in Polygon.Edge and ChainPosition</summary>

- **Branch**: [`perf-polygon-edge-binary-search`](https://github.com/rsned/geo/tree/perf-polygon-edge-binary-search)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 114 insertions(+), 33 deletions(-)
- **Notes**: Standalone off `master`; zero conflicts with other open PRs
- **Title**: `s2: use binary search in Polygon.Edge and ChainPosition`

```text
Polygons with many loops precompute a cumulative edge offset table, but
both edge lookup and chain position lookup still scanned that table
linearly, duplicating the lookup logic and scaling linearly with the
number of loops.

Extract a shared loop lookup helper that binary searches the cumulative
edge offset table in O(log N) time while keeping the linear fallback for
small polygons, and use it from both Edge and ChainPosition.
```
</details>

<details>
<summary><strong><code>perf-cellid-tokens-and-tables</code></strong> (from #374, <code>cefb22a</code>) — s2: optimize CellID token conversion and shrink lookup tables</summary>

- **Branch**: [`perf-cellid-tokens-and-tables`](https://github.com/rsned/geo/tree/perf-cellid-tokens-and-tables)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 97 insertions(+), 25 deletions(-)
- **Notes**: Standalone off `master`; 100% `CellIDFromToken` branch coverage
- **Title**: `s2: optimize CellID token conversion and shrink lookup tables`

```text
CellID token conversion previously formatted through fmt.Sprintf with
trailing-zero trimming and parsed through strconv.ParseUint, adding
allocations and parsing overhead. The Hilbert lookup tables used 8-byte
int entries (16 KiB total) even though values fit in 10 bits, and
sorting slices of CellIDs boxed the slice through sort.Sort.

Shrink the Hilbert lookup tables to uint16 entries (4 KiB total) to
improve cache locality, encode and decode hex tokens with inline loops
using bits.TrailingZeros64, and sort CellID slices directly with
slices.Sort.
```
</details>

<details>
<summary><strong><code>perf-cap-cell-predicates</code></strong> (from #374, <code>e657dd8</code>) — s2: use EdgeRaw and empty/full fast paths in Cap cell checks</summary>

- **Branch**: [`perf-cap-cell-predicates`](https://github.com/rsned/geo/tree/perf-cap-cell-predicates)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 19 insertions(+), 1 deletion(-)
- **Notes**: Standalone off `master`; also covers `#394`'s `Cap.intersects` `EdgeRaw` optimization
- **Title**: `s2: use EdgeRaw and empty/full fast paths in Cap cell checks`

```text
Cap cell containment and intersection checks previously computed and
normalized all four cell vertices even for empty or full caps. When
checking edge intersections, Cap.intersects also normalized each cell
edge vector even though its distance comparison already scales by
edge.Norm2().

Return immediately on empty and full caps in ContainsCell and
IntersectsCell, and use unnormalized EdgeRaw vectors in Cap.intersects.
```
</details>

<details>
<summary><strong><code>fix-zero-value-polygon</code></strong> (from #379, <code>cfb3d09</code>) — s2: treat zero-value Polygon as empty across all region methods</summary>

- **Branch**: [`fix-zero-value-polygon`](https://github.com/rsned/geo/tree/fix-zero-value-polygon)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 83 insertions(+), 4 deletions(-)
- **Notes**: Standalone off `master`; guards `Contains`/`Intersects`/`encodeLossless` too
- **Title**: `s2: treat zero-value Polygon as empty across all region methods`

```text
A zero-value &Polygon{} has no loops, a nil ShapeIndex, and a zero Rect
representing the single point (0, 0) rather than EmptyRect. Previously,
calling ContainsPoint, ContainsCell, or IntersectsCell panicked on the
nil index, RectBound and CapBound returned non-empty bounds at (0, 0),
Contains returned false for farPoly.Contains(&Polygon{}) due to the bogus
subregion bound check, and lossless encoding wrote the zero Rect.

Guard empty polygons and nil indexes consistently across RectBound,
CapBound, ContainsPoint, ContainsCell, IntersectsCell, Contains,
Intersects, and encodeLossless so zero-value polygons behave identically
to PolygonFromLoops(nil).
```
</details>

<details>
<summary><strong><code>fix-edge-iterator-after-remove</code></strong> (from #379, <code>e92c5cc</code>) — s2: iterate up to nextID in EdgeIterator after shape removal</summary>

- **Branch**: [`fix-edge-iterator-after-remove`](https://github.com/rsned/geo/tree/fix-edge-iterator-after-remove)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 54 insertions(+), 8 deletions(-)
- **Notes**: Standalone off `master`; covers first/middle/last/all/`FullPolygon`
- **Title**: `s2: iterate up to nextID in EdgeIterator after shape removal`

```text
Removing a shape from a ShapeIndex deletes its map entry without
compacting higher shape IDs, so len(index.shapes) becomes smaller than
the highest valid shape ID. Because EdgeIterator checked shapeID against
len(index.shapes), removing any shape caused the iterator to terminate
early and skip remaining shapes at the tail of the index.

Bound Done and Next against index.nextID instead, and update the test
helper to assert exact edge counts and cover removals at the start,
middle, end, full removal, and zero-edge full polygons.
```
</details>

<details>
<summary><strong><code>fix-cell-index-range-advance</code></strong> (from #379, <code>53ada62</code>) — s2: fix nonEmpty and negative steps in CellIndexRangeIterator.Advance</summary>

- **Branch**: [`fix-cell-index-range-advance`](https://github.com/rsned/geo/tree/fix-cell-index-range-advance)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 134 insertions(+), 3 deletions(-)
- **Notes**: Standalone off `master`; covers `!nonEmpty` & exact `StartID()`
- **Title**: `s2: fix nonEmpty and negative steps in CellIndexRangeIterator.Advance`

```text
CellIndexRangeIterator.Advance previously added n directly to pos without
checking for negative steps, Done() state, or the nonEmpty flag. A
negative n could move pos before the start of rangeNodes and panic on
subsequent reads, and a non-empty iterator could land on an empty range.

Reject negative steps and Done() iterators without modifying position,
and advance non-empty iterators via Next while restoring the original
position if stepping reaches the end.
```
</details>

<details>
<summary><strong><code>test-s2-random-ast-guardrail</code></strong> (from #381, <code>f09b621</code>) — s2: add AST test guarding against unseeded global math/rand calls</summary>

- **Branch**: [`test-s2-random-ast-guardrail`](https://github.com/rsned/geo/tree/test-s2-random-ast-guardrail)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 1 file changed, 515 insertions(+)
- **Notes**: Wait for `#381` merge (flags 4 pre-`#381` files on `master`; 14/14 synthetic tests pass)
- **Title**: `s2: add AST test guarding against unseeded global math/rand calls`

```text
Once tests are migrated to the seeded harness, regressions that call
global math/rand functions, import alternative unseeded RNG packages, or
reassign the shared generator can silently break seed reproducibility.

Add a parser-based test over the package test directory that walks
lexical scopes across function parameters, local declarations, nested
blocks, closures, and range loops so locally shadowed identifiers do not
trigger false positives while unshadowed global calls and mutations are
rejected. Skip package-level generator checks for external test packages
and include unit tests covering both violations and valid shadowing.
```
</details>

<details>
<summary><strong><code>fix-cap-cell-union-bound-empty</code></strong> (from #382, <code>3abf74d</code>) — s2: return empty CellUnionBound for empty Cap</summary>

- **Branch**: [`fix-cap-cell-union-bound-empty`](https://github.com/rsned/geo/tree/fix-cap-cell-union-bound-empty)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 10 insertions(+)
- **Notes**: Standalone off `master`; fixes `EmptyCap().CellUnionBound()` returning 4 level-29 cells
- **Title**: `s2: return empty CellUnionBound for empty Cap`

```text
Cap.CellUnionBound previously fell through to computing vertex neighbors
even when the cap was empty, returning a non-empty covering for empty
caps (and for empty loops and polygons that delegate to it).

Return nil early when the cap is empty, matching the C++ reference, and
add a regression test verifying that an empty cap produces an empty cell
union bound.
```
</details>

<details>
<summary><strong><code>test-edge-query-equivalence-and-reset</code></strong> (from #383, <code>e0ddcde</code>) — s2: add EdgeQuery brute-force equivalence and Reset tests</summary>

- **Branch**: [`test-edge-query-equivalence-and-reset`](https://github.com/rsned/geo/tree/test-edge-query-equivalence-and-reset)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 193 insertions(+)
- **Notes**: Standalone off `master`; `> 30`-edge non-vacuous `Reset()` test, no global RNG leak
- **Title**: `s2: add EdgeQuery brute-force equivalence and Reset tests`

```text
Indexed edge queries over more than thirty edges use a cached cell
covering and priority-queue traversal that can diverge from brute-force
evaluation or return stale results after the underlying index is rebuilt
if cached state is not cleared.

Add deterministic brute-force equivalence tests for both closest and
furthest edge queries across regular loops, multi-loop polygons, and
point clouds comparing full result structs, along with Reset tests over
indexes above the brute-force threshold verifying observable query
results after predicate calls and index mutations.
```
</details>

<details>
<summary><strong><code>test-snapper-separation-bounds</code></strong> (from #383, <code>d698235</code>) — s2: add Snapper separation bound tests</summary>

- **Branch**: [`test-snapper-separation-bounds`](https://github.com/rsned/geo/tree/test-snapper-separation-bounds)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 1 file changed, 73 insertions(+)
- **Notes**: Standalone off `master`; covers minimum & larger `snapRadius`
- **Title**: `s2: add Snapper separation bound tests`

```text
The vertex and edge-vertex separation bound methods on CellIDSnapper and
IntLatLngSnapper had no unit test coverage across cell levels, integer
exponents, or snap radii larger than the per-level minimum.

Add analytic bound tests verifying minimum vertex separation and minimum
edge-vertex separation invariants for every valid cell level and integer
exponent, covering both minimum snap radii and larger snap radii up to
the maximum supported radius.
```
</details>

<details>
<summary><strong><code>test-encode-io-errors</code></strong> (from #383, <code>152f70f</code>) — s2: add encoder and decoder I/O error propagation tests</summary>

- **Branch**: [`test-encode-io-errors`](https://github.com/rsned/geo/tree/test-encode-io-errors)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 1 file changed, 157 insertions(+)
- **Notes**: Standalone off `master`; public `Encode`/`Decode` error propagation
- **Title**: `s2: add encoder and decoder I/O error propagation tests`

```text
The internal binary encoder and decoder record a sticky error to avoid
repeating error checks at every field write or read, but public Encode
and Decode paths lacked tests verifying that I/O errors propagate cleanly
and short-circuit subsequent writes or reads.

Add table-driven tests over public geometry types exercising failing
writers, truncated readers, and failing byte readers at stream start and
mid-stream cut points, verifying that injected and EOF errors are
returned and no further underlying writes or reads occur after a failure.
```
</details>

<details>
<summary><strong><code>test-public-api-parity-gaps</code></strong> (from #383, <code>f6bcb67</code>) — s1, r2, s2: add unit tests for uncovered public API methods</summary>

- **Branch**: [`test-public-api-parity-gaps`](https://github.com/rsned/geo/tree/test-public-api-parity-gaps)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 9 files changed, 313 insertions(+)
- **Notes**: Standalone off `master`; package-scoped `s1`/`r2`/`s2` tests
- **Title**: `s1, r2, s2: add unit tests for uncovered public API methods`

```text
Several public methods across the interval, planar rectangle, and
spherical geometry packages had no direct unit test coverage, leaving
edge cases in inversion, multi-cell area and containment, cell space
coordinates, edge predicates, undirected Hausdorff distance, and index
iterator clearing unchecked.

Add focused unit tests with literal expected oracles directly in each
type's canonical test file covering interval inversion, planar rectangle
upper-bound corners, polyline equality and chain indexing, multi-cell
union areas and containment, cell and cell-ID coordinate bounds, shape
edge comparisons and orientation helpers, symmetric rectangle Hausdorff
distances, and cell-index contents iterator clearing.
```
</details>

<details>
<summary><strong><code>fuzz-s2-geometry-and-queries</code></strong> (from #384, <code>91fabff</code>) — s2: add geometry and query invariant fuzz targets</summary>

- **Branch**: [`fuzz-s2-geometry-and-queries`](https://github.com/rsned/geo/tree/fuzz-s2-geometry-and-queries)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 385 insertions(+)
- **Notes**: Standalone off `master`; all 6 targets pass 2s active fuzzing
- **Title**: `s2: add geometry and query invariant fuzz targets`

```text
Core spherical predicates, edge operations, tessellation, region covering,
and closest-edge queries rely on subtle floating-point and index invariants
that hand-written unit tests rarely stress across degenerate or boundary
configurations.

Add Go fuzz targets and unit-vector/LatLng domain helpers checking sign and
distance-comparison symmetries, crossing and intersection invariants on
non-antipodal edges, segment distance and projection agreement, planar and
spherical tessellation endpoints across the antimeridian, covering
canonicality and containment, and indexed vs. brute-force closest-edge
agreement above the brute-force edge threshold.
```
</details>

<details>
<summary><strong><code>perf-cell-distance-to-cell</code></strong> (from #388, <code>ec3f7f9</code>) — s2: prune facing edges in Cell.DistanceToCell and MaxDistanceToCell</summary>

- **Branch**: [`perf-cell-distance-to-cell`](https://github.com/rsned/geo/tree/perf-cell-distance-to-cell)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 343 insertions(+), 16 deletions(-)
- **Notes**: Standalone off `master`; radian-tolerance tests, coordinate with `#394`
- **Title**: `s2: prune facing edges in Cell.DistanceToCell and MaxDistanceToCell`

```text
Cell.DistanceToCell previously tested all 32 vertex-to-edge pairs even for
disjoint cells on the same cube face, and re-checked all 16 vertex-to-vertex
endpoints on the second pass. Cell.MaxDistanceToCell likewise ran all 32
full edge checks even when the two cells lie within a single hemisphere.

Because each cube face is geodesically convex, disjoint same-face cells
only need to test their facing edges (4 checks for single-axis separation
and 12 for diagonal separation). On cross-face pairs, the second pass now
uses UpdateMinInteriorDistance since all vertex-to-vertex endpoints were
already evaluated on the first pass.

In MaxDistanceToCell, evaluate the 16 vertex-to-vertex pairs first and
return immediately when the maximum is at most pi/2, since convexity
guarantees the maximum is attained at a vertex pair. When the maximum
exceeds pi/2, the fallback still runs the 32 edge checks using the vertex
maximum as its initial lower bound, trading 16 extra squared-distance
checks on > pi/2 pairs to avoid all edge-distance work on <= pi/2 pairs.
```
</details>

<details>
<summary><strong><code>s2-shapeindex-num-shape-ids</code></strong> (from #390, <code>5eb25c8</code>) — s2: export ShapeIndex.NumShapeIDs</summary>

- **Branch**: [`s2-shapeindex-num-shape-ids`](https://github.com/rsned/geo/tree/s2-shapeindex-num-shape-ids)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 2 files changed, 58 insertions(+)
- **Notes**: Included as parent commit of `#390` (or can merge first independently)
- **Title**: `s2: export ShapeIndex.NumShapeIDs`

```text
Callers outside package s2 need to iterate over all shapes in a ShapeIndex
in ascending ID order without assuming IDs are contiguous after removals or
scanning until Len() non-nil entries are found (which stalls if a nil shape
is present).

Expose the upper bound on assigned shape IDs matching C++
S2ShapeIndex::num_shape_ids(), together with unit tests covering empty,
added, removed, and reset states.
```
</details>

<details>
<summary><strong><code>s2-edge-query-find-edge-project</code></strong> (from #392, <code>8d27c99</code>) — s2: export EdgeQuery.FindEdge, Edge, and Project</summary>

- **Branch**: [`s2-edge-query-find-edge-project`](https://github.com/rsned/geo/tree/s2-edge-query-find-edge-project)
- **Base**: `master` (`6f3754a`) | **Diffstat**: 3 files changed, 195 insertions(+), 4 deletions(-)
- **Notes**: Included as parent commit of `#392` (or can merge first independently)
- **Title**: `s2: export EdgeQuery.FindEdge, Edge, and Project`

```text
Callers building higher-level spatial queries (such as discrete Hausdorff
distance) need single-result edge lookup, result-to-edge resolution, and
point projection onto matched closest edges or polygon interiors, matching
C++ S2ClosestEdgeQuery::FindClosestEdge, GetEdge, and Project.

Export these three methods on EdgeQuery with documented preconditions
(including closest-edge-only usage for projection and interior result
semantics) and unit tests covering closest and furthest queries, empty and
distance-limited results, option preservation, multi-shape lookups, and
edge/endpoint/interior/point projection.
```
</details>

---

## 5. Unopened Feature / Perf / CI Branches (21 Branches — Saved on Fork, No PRs Yet)

All branches below are backed up on `origin` (`rsned/geo`) and queued for strict `/review` + split before opening PRs.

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
| [`phase5-shapeindex-buffered-region`](https://github.com/rsned/geo/tree/phase5-shapeindex-buffered-region) | `14b6d2b` | 2 | `2ea687f` (2 commits over `master`) | 31 files changed, 1291 insertions(+), 209 deletions(-) | `s2: implement ShapeIndexBufferedRegion` | Stacked on `phase3-shapeindex-region` (`#380` — rebase onto new `#380` before opening) |
| [`phase5-value-lexicon`](https://github.com/rsned/geo/tree/phase5-value-lexicon) | `5c021bb` | 1 | `master` (`6f3754a`) | 2 files changed, 674 insertions(+) | `s2: implement generic ValueLexicon and CustomValueLexicon` | Saved on fork; pending strict `/review` before opening PR |
| [`phase5-winding-and-buffer-operation`](https://github.com/rsned/geo/tree/phase5-winding-and-buffer-operation) | `63a40eb` | 6 | stacked on `phase5-builder-layers` (`a2f54e5`) | 18 files changed, 8836 insertions(+) | `s2: add LaxPolygonLayer, WindingOperation, and BufferOperation (Tier 3A)` | Saved on fork; pending strict `/review` before opening PR |

### Current Titles & Bodies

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
- **Base**: `2ea687f` (2 commits over `master`) | **Diffstat**: 31 files changed, 1291 insertions(+), 209 deletions(-)
- **Notes**: Stacked on `phase3-shapeindex-region` (`#380` — rebase onto new `#380` before opening)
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

## 6. Recently Merged & Legacy Open PRs (Reference)

| PR | Branch | State | Title |
| :--- | :--- | :--- | :--- |
| [#351](https://github.com/golang/geo/pull/351) | `bench-phase0-fix-existing` | Merged (`923c918`) | `s2: fix measurement bugs and modernize existing benchmarks to b.Loop` |
| [#364](https://github.com/golang/geo/pull/364) | `cleanup-cpp-type-names-in-comments` | Merged (`1d09a00`) | `s2: replace C++ type names with Go type names in comments` |
| [#180](https://github.com/golang/geo/pull/180) | `internal` | Legacy Open (not local) | `Add incidentEdgeTracker and indexCellData types and tests` |
| [#182](https://github.com/golang/geo/pull/182) | `builder-foundations` | Legacy Open (not local) | `Builder foundation work` |
