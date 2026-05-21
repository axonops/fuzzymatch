# Extract API

`Extract` is fuzzymatch's one-to-many search primitive: given a single
query string and a slice of candidate `Choice` values, it returns the
top-N best matches under a caller-supplied [`Scorer`](scorer.md) (or a
single algorithm). It is Layer 2.5 of the public API — sitting between
the raw `Scorer.Score` two-string call (Layer 2) and the `scan`
collection-scan sub-package (Layer 3) — and it is the recommended shape
for autocomplete, deduplication-by-query, "did you mean", and any other
workload where one query is matched against a list of choices.

This document is the consumer reference for `Extract`. The
authoritative specification lives in
[`docs/requirements.md`](requirements.md) §13 (Layer 2.5 — Extract API).
Source: [extract.go](../extract.go),
[extract_options.go](../extract_options.go). Runnable end-to-end demo:
[`examples/extract-demo/`](../examples/extract-demo/).

---

## Contents

- [When to use Extract (vs. Scorer.Score, vs. scan)](#when-to-use-extract)
- [Quickstart](#quickstart)
- [Public API](#public-api)
- [Cutoff vs Scorer threshold](#cutoff-vs-scorer-threshold)
- [Validation surface](#validation-surface)
- [Tie-breaking](#tie-breaking)
- [Determinism](#determinism)
- [Performance and worst-case complexity](#performance-and-worst-case-complexity)
- [Security considerations](#security-considerations)
- [Concurrency](#concurrency)
- [See also](#see-also)

---

## When to use Extract

Pick the layer that matches your shape:

| Shape | API | Returns | Use when |
|---|---|---|---|
| Two-string compare | [`Scorer.Score(a, b)`](scorer.md) | single `float64` | You already know the pair to compare. |
| One query → many choices, top-N | `Extract(query, choices, opts...)` | `[]Hit` (length ≤ Limit) | Autocomplete, "did you mean", search-suggest, single-shot match. |
| One query → single best match | `ExtractOne(query, choices, opts...)` | `(Hit, bool, error)` | When you only need the top match and want a clean no-match path. |
| All-pairs in a collection | [`scan.Check`](scan.md) | grouped warnings | Deduplication, near-duplicate audit, cluster discovery. |

`Extract` is **stateless**, **deterministic** for a fixed input, and
**concurrent-safe** in the sense that distinct goroutines may call
`Extract` with the same (or different) `*Scorer` simultaneously without
synchronisation.

If your query set is larger than one, just call `Extract` in a loop —
the function does not amortise across queries by design (no shared
mutable state, no implicit cache). For all-pairs collection scans use
the `scan` sub-package.

---

## Quickstart

Two minimal compile-and-runnable examples. Both work against the
opinionated `DefaultScorer()`.

### Extract — top-N

```go
package main

import (
    "fmt"

    "github.com/axonops/fuzzymatch"
)

func main() {
    s := fuzzymatch.DefaultScorer()
    choices := []fuzzymatch.Choice{
        {Name: "user_id"},
        {Name: "userId"},
        {Name: "USER_ID"},
        {Name: "unrelated_field"},
        {Name: "user_id_v2"},
    }
    hits, err := fuzzymatch.Extract("user_id", choices,
        fuzzymatch.WithScorer(s),
        fuzzymatch.WithCutoff(0.5),
        fuzzymatch.WithLimit(3),
    )
    if err != nil {
        panic(err)
    }
    for _, h := range hits {
        fmt.Printf("[%d] %-15s score=%.4f\n", h.Index, h.Choice.Name, h.Score)
    }
}
```

### ExtractOne — single best, with a clean no-match path

```go
hit, ok, err := fuzzymatch.ExtractOne(
    "user_id",
    choices,
    fuzzymatch.WithScorer(s),
)
if err != nil {
    // configuration error
}
if !ok {
    // no choice passed the effective cutoff
}
fmt.Printf("best: %s (score=%.4f)\n", hit.Choice.Name, hit.Score)
```

For a more thorough runnable demonstration (four sections: composite
Scorer with cutoff + limit, single-algorithm mode, breakdown map, and
`ExtractOne` happy + no-match), see
[`examples/extract-demo/`](../examples/extract-demo/).

---

## Public API

The full public surface for one-to-many search lives in the root
`fuzzymatch` package — no separate import.

### Types

| Type | Signature | Description |
|---|---|---|
| `Choice` | `struct { Name string; Tag any }` | One candidate string + opaque caller-supplied label (D-01). |
| `Hit` | `struct { Score float64; Choice Choice; Index int; Scores map[AlgoID]float64 }` | One result row. `Scores` is `nil` unless `WithBreakdown` was set (D-03 + D-06). |
| `ExtractOption` | `func(*extractConfig) error` | Functional-options type for the With\* constructors below. |

### Functions

| Function | Signature | Description |
|---|---|---|
| `Extract` | `func Extract(query string, choices []Choice, opts ...ExtractOption) ([]Hit, error)` | Returns top-N best matches sorted by `(Score desc, Index asc)`; non-nil empty slice on no-match (D-08). |
| `ExtractOne` | `func ExtractOne(query string, choices []Choice, opts ...ExtractOption) (Hit, bool, error)` | Returns the single best `Hit`; `(zero-Hit, false, nil)` on no-match, `(zero-Hit, false, err)` on config error (D-05). |

### Options

| Constructor | Signature | Purpose |
|---|---|---|
| `WithScorer` | `func WithScorer(s *Scorer) ExtractOption` | Composite-scoring mode using a `*Scorer`. Nil receiver rejected at option-time with `ErrEmptyScorer`. |
| `WithAlgorithmID` | `func WithAlgorithmID(id AlgoID) ExtractOption` | Single-algorithm mode using one `AlgoID`. Out-of-range/uninitialised dispatch returns `ErrInvalidAlgoID`. |
| `WithCutoff` | `func WithCutoff(t float64) ExtractOption` | Emission filter, `composite >= t` (inclusive). NaN/±Inf/out-of-range rejected with `ErrInvalidCutoff`. |
| `WithLimit` | `func WithLimit(n int) ExtractOption` | Result-count cap. `n=0` is the unlimited sentinel; negative `n` returns `ErrInvalidLimit`. |
| `WithBreakdown` | `func WithBreakdown() ExtractOption` | Argumentless — populate `Hit.Scores` per algorithm. Absence leaves `Hit.Scores == nil`. |

### Sentinel errors (root `errors.go`)

| Sentinel | When it fires |
|---|---|
| `ErrMissingScorer` | Neither `WithScorer` nor `WithAlgorithmID` was passed. |
| `ErrConflictingScorer` | Both `WithScorer` and `WithAlgorithmID` were passed. |
| `ErrInvalidCutoff` | `WithCutoff(t)` received NaN, ±Inf, or `t` outside `[0.0, 1.0]`. |
| `ErrInvalidLimit` | `WithLimit(n)` received `n < 0`. |
| `ErrInvalidChoice` | One or more `Choice.Name` values were empty. Wrapped via `errors.Join` so every offending index appears in the chain. |
| `ErrEmptyScorer` | `WithScorer(nil)` (existing root sentinel reused — no new sentinel). |
| `ErrInvalidAlgoID` | `WithAlgorithmID(id)` with `id` out of range or no dispatch entry (existing root sentinel reused). |
| `ErrInternalInvariantViolated` | Library-internal panic on sort-key drift — unreachable under correct usage; file a bug if you see it. |

All sentinels are discriminated via `errors.Is(err, fuzzymatch.ErrX)`.
Never match the error message string.

### Stability

The surface above — `Extract`, `ExtractOne`, `Choice`, `Hit`,
`WithScorer`, `WithAlgorithmID`, `WithCutoff`, `WithLimit`,
`WithBreakdown`, and the five new sentinels — was settled by the
`api-ergonomics-reviewer` agent across Phase 10. The single-algorithm
option name is canonically `WithAlgorithmID` (renamed from the earlier
abbreviated `WithAlgo` in plan 10-02 for With\*Algorithm\* family
alignment).

---

## Cutoff vs Scorer threshold

`WithCutoff` is **Extract's emission filter**. `Scorer.Threshold` is
the **Scorer's `Match()` predicate**. They are related but distinct.

Extract calls `Scorer.Score` (or `Scorer.ScoreAndAll` when
`WithBreakdown` is set) and compares each composite score against the
**effective cutoff** via `composite >= effectiveCutoff` (inclusive).
`Scorer.Match` is never consulted by Extract.

**Contextual default cutoff** (D-11) — when `WithCutoff` is absent:

| Configuration | Effective cutoff |
|---|---|
| `WithScorer(s)` + `WithCutoff(t)` | `t` |
| `WithScorer(s)` + no `WithCutoff` | `s.Threshold()` |
| `WithAlgorithmID(id)` + `WithCutoff(t)` | `t` |
| `WithAlgorithmID(id)` + no `WithCutoff` | `0.0` (every choice passes; cap output with `WithLimit`) |

To override and emit every choice sorted by score, pass
`fuzzymatch.WithCutoff(0.0)` explicitly. Single-algorithm mode behaves
the inverse — `fuzzymatch.WithAlgorithmID(id)` alone emits everything
sorted; cap output with `WithLimit(N)` or filter with `WithCutoff(t)`.

---

## Validation surface

Each parameter and each data element is classified under the
data-vs-parameter framework (Phase 8.5 Q2): **parameter-strict** inputs
fail fast at option-time; **corpus-strict** inputs collect all
offending indices and report via `errors.Join`; **lenient** inputs pass
through without error and are scored normally.

| Input | Classification | Sentinel | Notes |
|---|---|---|---|
| `WithScorer` / `WithAlgorithmID` (exactly one) | parameter-strict | `ErrMissingScorer` (neither) / `ErrConflictingScorer` (both) | XOR check at Extract entry — D-04. |
| `WithCutoff(t)` | parameter-strict | `ErrInvalidCutoff` | NaN-first guard precedes range check (NaN compares false to every range op). |
| `WithLimit(n)` | parameter-strict | `ErrInvalidLimit` | Negative rejected; `n=0` is unlimited (RapidFuzz convention). |
| `WithAlgorithmID(id)` | parameter-strict | `ErrInvalidAlgoID` | Out-of-range / nil-dispatch rejected at option-time. |
| `WithScorer(s)` | parameter-strict | `ErrEmptyScorer` | `nil` receiver rejected at option-time. |
| `choices[].Name` empty | corpus-strict | `ErrInvalidChoice` via `errors.Join` | Every offending index appears in the joined error chain. |
| `query` (empty) | lenient | n/a | Algorithm's per-input empty-string rule applies (most return 0.0; identity returns 1.0). |
| `choices` (empty or nil) | lenient | n/a | Returns `([]Hit{}, nil)` — non-nil empty slice per D-08. |

The collect-all behaviour for `ErrInvalidChoice` mirrors Phase 9 D-03 /
D-05 / D-06: a single Extract call with multiple empty-Name Choices
produces a single joined error wrapping every offending index. Walk
the chain via `errors.Is` + `Unwrap() []error` (Go 1.20+).

**Tag opaqueness — security callout.** `Choice.Tag` is NEVER
stringified into error messages or panic values. Only the int index
appears in validation errors. Consumers may safely store sensitive
data (auth tokens, internal IDs, opaque handles) in `Tag` without
risking leakage through the error surface. This mirrors the guarantee
documented on the `Choice.Tag` field in extract.go and is the same
security contract as `scan.Item.Tag`.

---

## Tie-breaking

`Extract` sorts hits by a **complete, byte-stable sort key** so that
two runs on the same input — on any platform, with any Go minor
version that the project supports — produce byte-identical output.

The sort key is `(Score desc, Index asc)` per D-16 (locked by ROADMAP
Phase 10 success criterion 2):

1. **Score (descending).** Higher composite score comes first.
2. **Index (ascending).** Tie-breaker: lower input-slice position
   wins. Index is the position of the Choice in the input `choices`
   slice and is set once at scoring time; the sort step never
   modifies it.

`sort.SliceStable` is used. The `Index` field is unique by
construction (D-15 — every Choice gets its own Hit with its own
Index, even when Names duplicate), which makes the 2-tuple sort key a
strict total order on every valid input. The
`assertExtractSortKeyComplete` helper in extract.go panics with a
value wrapping `ErrInternalInvariantViolated` if two adjacent hits
ever share the same Index after sort — this is unreachable under
correct usage and exists as defence-in-depth (see `errors.go` for the
sentinel godoc). The property test `TestPropExtract_TieBreakingStable`
is the LOAD-BEARING regression gate for D-16.

---

## Determinism

Extract output is deterministic. Two `Extract` calls with the same
input and the same option set produce byte-identical `[]Hit` output.

- **Sort key complete by construction.** Index uniqueness (D-15)
  makes `(Score desc, Index asc)` a strict total order on every
  valid input.
- **Golden file.** `testdata/golden/extract-default.json` joins the
  cross-platform CI golden inventory; `make verify-determinism`
  runs `TestGolden_ExtractDefault` on every CI platform
  (linux/amd64, linux/arm64, darwin/amd64, darwin/arm64,
  windows/amd64).
- **Property test.** `TestPropExtract_DeterministicAcrossRuns`
  verifies byte-identical output across repeated runs on randomised
  input. `TestPropExtract_TieBreakingStable` verifies D-16 invariant
  under randomised tie-inducing distributions.
- **No map iteration on output paths.** The `Hit.Scores` map's
  iteration order is non-deterministic per Go semantics; consumers
  requiring stable ordering sort the AlgoID keys themselves (e.g.
  via `fuzzymatch.AlgoIDs()` for canonical iteration).

For background on the determinism guarantee see
[`.claude/skills/determinism-standards/SKILL.md`](../.claude/skills/determinism-standards/SKILL.md)
and `docs/requirements.md` §14 (Determinism Guarantees).

---

## Performance and worst-case complexity

Worst-case time:

```
T(Extract) = T(Scorer.Score) × len(choices)   + O(len(choices) · log K)
```

For 1,000 choices against a 6-algorithm Scorer at ~30 µs per pair,
expect ~30 ms total. The cost is **linear in `len(choices)`** and
**linear in the Scorer's algorithm cardinality**; the K-element sort
is negligible for the K ≤ 100 typical case.

There is no shared-state cache between successive calls. If you want
amortisation across many queries against the same fixed choice list,
build the Scorer once and call `Extract` in a loop — the overhead is
the per-call result-slice allocation only.

### WithBreakdown delta

`WithBreakdown` populates `Hit.Scores` per emitted Hit. The
non-breakdown path skips the per-Hit map allocation entirely (Q4
branching at the option-parsing stage). Empirical numbers from
`BenchmarkExtract_*` (`bench.txt`):

| Path | Wall-time | Allocations |
|---|---|---|
| `WithoutBreakdown_Choices100` | ~313 µs | 2,791 allocs |
| `WithBreakdown_Choices100` | ~324 µs | 2,991 allocs (+ one map per Hit) |

The non-breakdown path is ≈ 3.3% faster and saves ~200 allocations on
the 100-choice corpus. Reach for `WithBreakdown` only when you need
the per-algorithm contribution (typically for calibration or display).

### ExtractOne wrapper overhead

`ExtractOne` is a thin wrapper appending `WithLimit(1)` to opts and
returning `(hits[0], true, nil)` on a non-empty result. Wrapper
overhead is +3 allocations (the slice append + the (Hit, bool, error)
packaging) and well under 1% wall-time over `Extract` at K=1000 —
negligible.

If you need to extract from millions of choices, do not call `Extract`
once with the whole slice. Pre-filter (e.g. via a coarse first-pass
algorithm or a token-index sieve) and call `Extract` on the survivors.
The library deliberately ships no built-in coarse pre-filter for
Extract; the `scan` sub-package's bucket optimisation is the closest
equivalent for the all-pairs shape.

---

## Security considerations

Extract evaluates every choice; its worst-case time is O(|choices| · per-pair scoring cost). Consumers exposing Extract to untrusted input (e.g. as a search endpoint backend) MUST cap |choices| and the Scorer's algorithm cardinality before calling Extract, AND should apply a wall-clock deadline via context cancellation or an explicit timeout wrapper. See docs/extract.md "Security considerations" for concrete cap recommendations.

### Concrete cap recommendations

These are starting points calibrated against the project's per-pair
benchmark numbers (`bench.txt`) and the per-algorithm budgets in
`docs/requirements.md` §15. Validate against your own benchmarks
before deploying.

| Scorer shape | Suggested `len(choices)` cap | Suggested per-call deadline |
|---|---|---|
| 1 algorithm (e.g. `WithAlgorithmID(AlgoJaroWinkler)`) | ≤ 100,000 | ≤ 1 s |
| 3 algorithms (small composite) | ≤ 30,000 | ≤ 1 s |
| 6 algorithms (DefaultScorer) | ≤ 10,000 (≈ 300 ms at the ~30 µs-per-pair budget) | ≤ 1 s |
| 10+ algorithms (full catalogue subset) | ≤ 3,000 | ≤ 1 s |

Wrap externally-facing calls in `context.WithTimeout` and run `Extract`
on a worker goroutine, returning the result via channel; if the
context fires first, abandon the goroutine's result. Extract itself
is pure-function and short — there is nothing for the caller to cancel
internally — so the cancellation lives at the wrapper level.

```go
ctx, cancel := context.WithTimeout(parent, 800*time.Millisecond)
defer cancel()

type result struct {
    hits []fuzzymatch.Hit
    err  error
}
ch := make(chan result, 1)
go func() {
    h, err := fuzzymatch.Extract(query, capped, scorer, opts...)
    ch <- result{h, err}
}()
select {
case r := <-ch:
    return r.hits, r.err
case <-ctx.Done():
    return nil, ctx.Err()
}
```

Reject query lengths above an application-specific cap (e.g. 256
bytes) **before** calling `Extract`; long queries amplify the per-pair
scoring cost for any algorithm whose complexity grows with the query
length.

### What Extract does NOT do

Extract has no internal rate limiter, no internal worker pool, no
sampling, no early-termination heuristic. It scores every choice
exactly once, deterministically. Security caps are the caller's
responsibility.

### LOAD-BEARING DoS-warning placement

The verbatim DoS-warning paragraph appears in three load-bearing
placements:

1. The `Extract` godoc as the second paragraph
   ([extract.go](../extract.go) — security-reviewer signed off in
   plan 10-03).
2. This section of `docs/extract.md`.
3. The top-of-file comment block in
   [`examples/extract-demo/main.go`](../examples/extract-demo/main.go).

These three placements are byte-identical and `security-reviewer`
verifies the consistency in the plan 10-06 review. The
`docs/requirements.md` §13.6 anchor reproduces the same paragraph in
the spec.

---

## Concurrency

`Extract` is a pure function with respect to its arguments. Two
goroutines may call `Extract` simultaneously — with the same `*Scorer`,
the same `choices` slice, or different ones — without synchronisation.
The `*Scorer` itself is **immutable after construction** (Phase 8
guarantee — see [`scorer.md`](scorer.md)) and safe for concurrent use.

`Extract` allocates a fresh result slice per call; it never mutates the
input `choices` slice. Callers may concurrently mutate `choices` from
other goroutines **only if** they also synchronise that mutation
against the `Extract` call (the slice is read by `Extract` during
scoring). The recommended pattern is snapshot-then-call when the
choice list is mutable.

`ExtractOne` inherits all of Extract's concurrency guarantees.

---

## See also

- [`scorer.md`](scorer.md) — composite Scorer that Extract consumes
  via `WithScorer`.
- [`scan.md`](scan.md) — collection-scan sub-package; pick this when
  you have no single query but want all near-duplicate pairs from a
  list.
- [`tuning.md`](tuning.md) — picking algorithm weights, thresholds,
  and normalisation settings; the same advice applies to the Scorer
  you hand to Extract.
- [`algorithms.md`](algorithms.md) — per-algorithm catalogue and the
  `AlgoID` constants accepted by `WithAlgorithmID`.
- [`performance.md`](performance.md) — allocation budgets and
  benchmark conventions referenced above.
- [`faq.md`](faq.md) — common Extract questions.
- [`../examples/extract-demo/`](../examples/extract-demo/) —
  runnable demonstration with a meta-test.
- Source files: [`extract.go`](../extract.go),
  [`extract_options.go`](../extract_options.go).
- Authoritative spec: `docs/requirements.md` §13 (Layer 2.5 — Extract
  API). The LOAD-BEARING DoS-warning anchor lives at §13.6.
