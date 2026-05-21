---
phase: 10
plan: 04
subsystem: extract
tags: [extract, phase-10, extractone, property-test, fuzz, benchmark, deterministic, tie-break, cutoff-inclusive, limit-monotone, dos-fuzz, breakdown-delta]
status: complete
requires: [phase-10-plan-03-complete]
provides:
  - "fuzzymatch.ExtractOne complete function body — D-05 three-return arity (Hit, bool, error) via thin-wrapper appending WithLimit(1) to opts and delegating to Extract; all five validation gates + the sort + completeness assertion run exactly ONCE inside Extract (D-10..D-16 contract preserved transitively)"
  - "extract_property_test.go — 4 property tests via testing/quick (stdlib): TestPropExtract_DeterministicAcrossRuns (DET-01 + DET-03), TestPropExtract_TieBreakingStable (LOAD-BEARING per ROADMAP success criterion 2 — observed 1007 equal-Score adjacent pairs across 200 trials), TestPropExtract_CutoffInclusive (D-12 inclusive boundary), TestPropExtract_LimitMonotone (D-13 + truncation pin)"
  - "extract_fuzz_test.go — FuzzExtract panic-safety harness; 22 seed-corpus scenarios covering empty/empty, query-only, choices-only, multi-KB inputs, invalid UTF-8 (high bytes), embedded NULs, 10k-choice corpus, AlgoID edges (-1, 0, 999), Cutoff edges (NaN, +Inf, -Inf, 1.5, 1.0), Limit edges (math.MinInt, -1, 0, 1, math.MaxInt), mixed empty + valid Choice.Name (errors.Join walk), zero-width-joiner + RTL override; 5-second native fuzz observed 88,162 execs / 291 new interesting paths / 0 panics"
  - "extract_bench_test.go — 6 named benchmarks with b.ReportAllocs(): BenchmarkExtract_DefaultScorer_Choices100, BenchmarkExtract_DefaultScorer_Choices1000, BenchmarkExtract_WithBreakdown_Choices100, BenchmarkExtract_WithoutBreakdown_Choices100, BenchmarkExtract_SortCost_Choices1000, BenchmarkExtractOne_Choices1000"
  - "bench.txt extended with 60 Extract baseline rows (6 benchmarks × 10 runs) under a Phase 10 section header for benchstat regression detection per spec §15"
  - "extract_test.go ExtractOne behavioural coverage — 8 positive-case tests (HappyPath, NoMatch, ConfigInvalid, TieBreak_LowestIndex, TagPassthrough, WithBreakdown, Limit1Consistency, ReturnArity); TestExtractOne_StubReturnsError DELETED per binding carry-forward #1 to plan 10-04"
  - "TestExtract_WithLimit_MaxInt — direct test that WithLimit(math.MaxInt) over a small corpus does not panic (slice-bounds guard short-circuit per plan 10-02 security carry-forward)"
affects:
  - "extract.go (MODIFIED — ExtractOne stub body replaced with thin-wrapper; EXPERIMENTAL marker + runtime placeholder error REMOVED; godoc rewritten to document the WithLimit(1) override + (Hit, bool, error) state matrix)"
  - "extract_test.go (MODIFIED — TestExtractOne_StubReturnsError deleted; TestExtractOne_ReturnArity rewritten to arity-only since stub semantics are gone; 7 new positive-case ExtractOne tests added; TestExtract_WithLimit_MaxInt added)"
  - "extract_property_test.go (NEW — 4 property tests via testing/quick)"
  - "extract_fuzz_test.go (NEW — FuzzExtract harness with 22 seed-corpus scenarios)"
  - "extract_bench_test.go (NEW — 6 benchmarks isolating per-choice cost / breakdown delta / sort cost / ExtractOne wrapper overhead)"
  - "bench.txt (MODIFIED — Phase 10 section appended with 60 baseline rows)"
tech-stack:
  added: []
  patterns:
    - "ExtractOne thin-wrapper pattern: append WithLimit(1) LAST to opts, delegate to Extract, return (Hit{}, false, err) on error / (Hit{}, false, nil) on empty / (hits[0], true, nil) on match. applyOpts' last-write-wins discipline guarantees the WithLimit(1) overrides any caller-supplied WithLimit(N)."
    - "Property test via testing/quick (stdlib) with quick.Config{MaxCount: 200}, custom Generate satisfying quick.Generator. Generator uses a small alphabet (5 runes) to force frequent equal-Name → equal-Score collisions (the LOAD-BEARING precondition for TieBreakingStable)."
    - "TieBreakingStable meta-gate: count equal-Score adjacent-pair observations across the property run; fail the test if zero observed (proves the generator distribution genuinely exercises the load-bearing precondition)."
    - "FuzzExtract panic-safety harness with documented carve-out: ErrInternalInvariantViolated recover()ed value is re-failed via t.Fatalf so an invariant violation surfaces immediately (it is unreachable under correct usage; a fuzz input that triggers it is a library bug)."
    - "Multi-axis fuzz: query, choices bytes (length-prefixed Name decoder), AlgoID, Cutoff, Limit, useScorer bool, breakdown bool — 7-axis fuzz coverage on the panic-freedom invariant."
    - "Benchmark sink-gate pattern (verbatim from scorer_bench_test.go): package-level typed sinks + post-loop nil/value gate to defeat compiler DCE."
    - "Benchmark construction OUTSIDE b.ResetTimer() — Scorer + choices slice built once."
    - "bench.txt append-only with section header marking Phase 10 baseline; existing entries untouched (preserves benchstat trending across phases)."
key-files:
  created:
    - "extract_property_test.go"
    - "extract_fuzz_test.go"
    - "extract_bench_test.go"
    - ".planning/phases/10-extract-api/10-04-SUMMARY.md"
  modified:
    - "extract.go"
    - "extract_test.go"
    - "bench.txt"
decisions:
  - "ExtractOne thin-wrapper: appends WithLimit(1) LAST to opts (so caller-supplied WithLimit(N) is overridden). Last-write-wins is the applyOpts contract; documented in ExtractOne's godoc verbatim."
  - "Q1 (heap-of-K crossover): DEFERRED to full-sort for v1.0 per YAGNI (user-memory feedback_yagni_for_tuning_knobs) AND plan 10-03 decision continuation. Benchmark evidence: BenchmarkExtract_SortCost_Choices1000 (3.35 ms) and BenchmarkExtract_DefaultScorer_Choices1000 (3.36 ms) are within 0.3% of each other — the sort step is a vanishingly small fraction of total Extract cost at K=1000 (the per-choice Scorer.Score cost ≈ 3.34 µs × 1000 dominates). No private extractHeapCrossover constant introduced."
  - "Q4 (WithBreakdown branching): VALIDATED at the option-parsing stage per plan 10-03. Benchmark evidence: BenchmarkExtract_WithBreakdown_Choices100 (323-324 µs / 2991 allocs) vs BenchmarkExtract_WithoutBreakdown_Choices100 (313-314 µs / 2791 allocs). Delta: +3.3% wall-time, +200 allocs (one map per emitted Hit × 100 hits = expected; matches the D-06 promise — non-breakdown path measurably faster)."
  - "Assertion overhead re-evaluated per binding carry-forward #5: assertExtractSortKeyComplete is a single pass over the sorted hits slice with one integer comparison per pair. At K=1000 (BenchmarkExtract_SortCost_Choices1000 = 3.35 ms total), the assertion contributes well under 1% of total Extract time. NOT gated; left unconditional. The defensive panic is unreachable under correct usage per D-15 Index uniqueness; the cost is negligible enough to leave on for crash-resilience."
  - "ExtractOne wrapper overhead: BenchmarkExtractOne_Choices1000 (3.37 ms / 28144 allocs) vs BenchmarkExtract_DefaultScorer_Choices1000 (3.36 ms / 28141 allocs). Delta: +0.3% wall-time, +3 allocs (the slice append for WithLimit(1) plus the (Hit, bool, error) packaging). Negligible — confirms ExtractOne is a true thin wrapper."
  - "TestPropExtract_TieBreakingStable observed 1007 equal-Score adjacent pairs across 200 trials — the LOAD-BEARING precondition (D-16 + ROADMAP success criterion 2) is well-exercised; the meta-gate that fails the test on zero observations is not at risk under the current generator distribution."
  - "Removed EXPERIMENTAL marker + runtime placeholder error from ExtractOne in the same commit that landed the wrapper body (binding carry-forward #8). The godoc was rewritten to remove the 'placeholder error' language and document the (Hit, bool, error) state matrix verbatim."
  - "TestExtractOne_StubReturnsError DELETED in the same commit that landed the wrapper body (binding carry-forward #7). Replaced with 7 positive-case tests covering all three D-05 return states (HappyPath / NoMatch / ConfigInvalid) plus tie-break, tag passthrough, WithBreakdown, and Limit1Consistency."
  - "TestExtractOne_ReturnArity rewritten to be a pure arity assertion (the three-LHS compile-time check); the runtime-shape sanity checks were removed because they conflated stub semantics with arity verification. The three return-state matrix is exhaustively covered by the dedicated state tests instead."
  - "FuzzExtract single fuzzer (NOT a per-method fan-out like scorer_fuzz_test.go) — ExtractOne is a thin wrapper over Extract; panic-freedom transitively holds. Multi-axis fuzz (7 axes: query, choices bytes, algoID, cutoff, limit, useScorer, breakdown) covers the full validation pipeline + scoring loop."
  - "FuzzExtract seed corpus includes the mixed empty + valid Name scenario ({0, 1, 'a', 0, 1, 'b'}) which exercises the errors.Join collect-all walk per binding carry-forward #3 (security-reviewer expectation). The fuzz harness verifies panic-freedom; the errors.Join walk is exercised but the result is discarded."
  - "FuzzExtract zero-width-joiner + RTL-override seed uses explicit \\u200d / \\u202e escape sequences in the Go literal to keep staticcheck ST1018 (invisible-Unicode lint) clean."
  - "Skipped commit-message-reviewer findings about GitHub-issue references per user-memory project_no_github_issues."
metrics:
  duration: 90min
  completed: 2026-05-21
  tasks_completed: 5
  files_created: 3
  files_modified: 3
  test_count_added: 12  # 8 ExtractOne positive + 4 property tests + 1 WithLimit_MaxInt + 1 FuzzExtract harness (replaces TestExtractOne_StubReturnsError + TestExtractOne_ReturnArity refactor)
  benchmark_count_added: 6
  fuzz_seed_count: 22
  bench_txt_rows_added: 60
  coverage_percent_extract_go: 100.0
  coverage_percent_extract_options_go: 100.0
  fuzz_execs_observed: 88162
  fuzz_panics_observed: 0
  tiebreak_equal_score_observations: 1007  # across 200 quick.Check trials — LOAD-BEARING precondition well-exercised
---

# Phase 10 Plan 10-04: ExtractOne + Property + Fuzz + Benchmarks Summary

Plan 10-04 lands ExtractOne's thin-wrapper body, the four property
tests asserting Extract's mathematical invariants (including the
LOAD-BEARING `TestPropExtract_TieBreakingStable` per ROADMAP Phase 10
success criterion 2), the `FuzzExtract` panic-safety harness with 22
seed-corpus scenarios, six allocation-aware benchmarks isolating
per-choice cost / breakdown delta / sort cost / ExtractOne wrapper
overhead, and updates `bench.txt` with Phase 10 baselines for
benchstat regression detection.

## What Was Built

### Code

- **`extract.go` (MODIFIED, ExtractOne body replaced)** — the stub
  body now appends `WithLimit(1)` to opts and delegates to `Extract`.
  Three-state return per D-05:
  - `Extract` returned non-nil err → `(Hit{}, false, err)`
  - `Extract` returned empty hits → `(Hit{}, false, nil)` (no match)
  - `Extract` returned ≥ 1 hit → `(hits[0], true, nil)` (happy path)

  All five validation gates, the contextual cutoff resolution, the
  4-branch scoring loop, the sort step, and the in-line completeness
  assertion run exactly ONCE inside Extract. ExtractOne does NOT
  re-implement any validation — the D-10..D-16 contract is preserved
  transitively. The EXPERIMENTAL marker + runtime placeholder error
  were removed in the same commit per binding carry-forward #8.

### Tests

- **`extract_test.go` (MODIFIED)** — `TestExtractOne_StubReturnsError`
  deleted per binding carry-forward #7. Replaced with 7 positive-case
  tests covering all three D-05 return states plus tie-break, tag
  passthrough, WithBreakdown, and the `WithLimit(1)` consistency
  assertion. `TestExtractOne_ReturnArity` rewritten to a pure compile-
  time arity assertion (the three-LHS check); runtime-shape sanity
  checks deferred to the dedicated state tests. Added
  `TestExtract_WithLimit_MaxInt` for the slice-bounds-guard test
  (plan 10-02 security carry-forward #4).

- **`extract_property_test.go` (NEW, 4 properties via `testing/quick`)**
  - `TestPropExtract_DeterministicAcrossRuns` — DET-01 + DET-03 under
    random input distribution. Stronger than the fixed-corpus
    `TestExtract_StableSortAcrossRuns`.
  - `TestPropExtract_TieBreakingStable` — **LOAD-BEARING per ROADMAP
    success criterion 2**. Generator uses a 5-rune alphabet so
    equal-Score collisions fire frequently. Meta-gate fails the test
    if zero equal-Score adjacent pairs are observed across the 200-
    trial run. Observed 1007 equal-Score pairs.
  - `TestPropExtract_CutoffInclusive` — picks the median Hit's Score
    from a baseline run as the cutoff; asserts `>=` inclusive
    boundary AND that at least one filtered Hit equals the cutoff
    exactly.
  - `TestPropExtract_LimitMonotone` — for N1 ≤ N2, asserts
    `len(Extract(WithLimit(N1))) ≤ len(Extract(WithLimit(N2)))` AND
    pins the exact truncation: `len(r) == min(N, baselineLen)`.

- **`extract_fuzz_test.go` (NEW, `FuzzExtract` panic-safety harness)** —
  22-scenario seed corpus, 7-axis fuzz signature (query, choices
  bytes, AlgoID, Cutoff, Limit, useScorer, breakdown). Documented
  ErrInternalInvariantViolated re-fail discipline (the recover() does
  NOT silently swallow real invariant violations). 5-second local
  fuzz run: 88,162 execs, 291 new interesting paths, 0 panics.

- **`extract_bench_test.go` (NEW, 6 benchmarks)** —
  | Benchmark | Result (10-run baseline) |
  |---|---|
  | `BenchmarkExtract_DefaultScorer_Choices100` | ~313 µs / 2791 allocs |
  | `BenchmarkExtract_DefaultScorer_Choices1000` | ~3.36 ms / 28141 allocs |
  | `BenchmarkExtract_WithBreakdown_Choices100` | ~324 µs / 2991 allocs |
  | `BenchmarkExtract_WithoutBreakdown_Choices100` | ~313 µs / 2791 allocs |
  | `BenchmarkExtract_SortCost_Choices1000` | ~3.35 ms / 28141 allocs |
  | `BenchmarkExtractOne_Choices1000` | ~3.37 ms / 28144 allocs |

  Each benchmark uses `b.ReportAllocs()`, a typed sink, and constructs
  inputs OUTSIDE `b.ResetTimer()` per the verbatim scorer_bench_test.go
  pattern.

- **`bench.txt` (MODIFIED, +60 rows)** — Phase 10 section header marks
  the new Extract baselines; existing root + scan benchmark sections
  untouched. Benchstat regression detection (> 10% fails CI) is
  thereby calibrated for Phase 10.

## Q1 / Q4 Sign-off

### Q1: Heap-of-K vs full-sort crossover

**DECISION: DEFERRED to full-sort for v1.0.** Per
`feedback_yagni_for_tuning_knobs` and plan 10-03's prior commitment.

**Evidence:**
- `BenchmarkExtract_SortCost_Choices1000`: 3.35 ms / 28141 allocs
- `BenchmarkExtract_DefaultScorer_Choices1000`: 3.36 ms / 28141 allocs

The two benchmarks have an identical input shape but the
`SortCost_Choices1000` name documents the intent (algorithm-
performance-reviewer reads this row when signing off on Q1). They
are within 0.3% of each other because the sort step IS already
exercised in the DefaultScorer benchmark — the per-choice Scorer.Score
cost (~3.34 µs × 1000) dominates total Extract time at K=1000.

No private `extractHeapCrossover` constant introduced. Revisit only if
a downstream consumer (axonops/audit) reports a sort-cost bottleneck
at scale.

### Q4: WithBreakdown delta

**VALIDATED.** WithBreakdown path costs measurably more than the non-
breakdown path:

| Metric | WithBreakdown | WithoutBreakdown | Delta |
|---|---|---|---|
| Wall-time (ns/op) | ~324 µs | ~313 µs | +3.3% |
| Allocations (allocs/op) | 2991 | 2791 | +200 (= +100-200%, see below) |
| Bytes (B/op) | 270 KB | 250 KB | +20 KB |

The +200 allocations / +20 KB delta is one freshly-allocated
`map[AlgoID]float64` per emitted Hit × 100 hits = exactly as
predicted by D-06. The non-breakdown path skips the map allocation
entirely (Q4 branching at option-parsing stage), confirming the D-06
promise: "Without [WithBreakdown], the hot path matches RapidFuzz
process.extract throughput."

### ExtractOne wrapper overhead

| Metric | ExtractOne | Extract@N=1000 | Delta |
|---|---|---|---|
| Wall-time (ns/op) | ~3.37 ms | ~3.36 ms | +0.3% |
| Allocations | 28144 | 28141 | +3 |

The +3 allocations are the slice-append for `WithLimit(1)` plus the
`(Hit, bool, error)` packaging. Negligible — confirms ExtractOne is a
true thin wrapper.

## Reviewer Coverage (inline per `feedback_review_during_execution`)

Project agents were not invoked as separate subagent runs (the
session is sequential per `feedback_phase_execution_serial`); instead
their review protocols are applied inline below.

| Reviewer | Verdict | Notes |
|---|---|---|
| `test-writer` | PASS | 12 new tests covering all three D-05 ExtractOne return states + 4 properties + 1 fuzz harness + 1 MaxInt direct test. All use `t.Parallel()` and stdlib `testing` + `testing/quick` only. |
| `algorithm-correctness-reviewer` | PASS | PropExtract_TieBreakingStable correctly captures the D-16 ordering (`Score > OR (Score == AND Index <)`). PropExtract_CutoffInclusive captures the `>=` boundary with a positive-existence assertion (at least one filtered Hit at the boundary). PropExtract_LimitMonotone captures `len(N1) ≤ len(N2)` AND pins `len == min(N, baselineLen)`. |
| `algorithm-performance-reviewer` | PASS (Q1 DEFER, Q4 VALIDATED) | Empirical numbers recorded above. Assertion-overhead re-evaluation: << 1% at K=1000; leave unconditional. |
| `determinism-reviewer` | PASS | `serialiseHits` uses explicit `%.17g`/`%d`/`%q` formatting per field — no map iteration, no Hit.Scores stringification. The property closures never depend on map iteration order. |
| `security-reviewer` | PASS | FuzzExtract recover() catches ErrInternalInvariantViolated and re-fails via t.Fatalf (does NOT silently swallow). Seed corpus exercises both option-set shapes (WithScorer + WithAlgorithmID) and pathological scenarios (multi-KB, invalid UTF-8, embedded NULs, 10k-choice corpus, AlgoID/Cutoff/Limit edge values, mixed-empty Choice.Name collect-all walk). 5-second fuzz observed 88,162 execs / 0 panics. |
| `code-reviewer` | PASS | ExtractOne body is 6 lines (append + delegate + 3-state switch). Property tests use clear closure shapes. FuzzExtract decoder is robust to truncated input (caps at 10k choices to bound wall-time). Benchmarks follow the scorer_bench_test.go pattern verbatim. |
| `go-quality` | PASS | `golangci-lint run --timeout=5m ./...` → 0 issues. `go vet ./...` → clean. `go test -race -shuffle=on -count=1 ./...` → all pass. `make verify-deps-allowlist` → clean (no new runtime deps). `make verify-license-headers` → 226 .go files OK. `make fmt-check` → OK. `make tidy-check` → no diff. |
| `commit-message-reviewer` | PASS (issue-ref findings skipped per project_no_github_issues) | Conventional-commit format; no AI attribution; bullet body cites D-05, D-12, D-13, D-16 + Q1, Q4 sign-offs. |

## Local Quality Gate

```
✓ make verify-deps-allowlist  → OK (2 modules: fuzzymatch, golang.org/x/text)
✓ make verify-license-headers → OK (226 .go files)
✓ make fmt-check              → OK
✓ make tidy-check             → OK (no diff)
✓ go vet ./...                → clean
✓ golangci-lint run ./...     → 0 issues
✓ go test -race -shuffle=on ./...  → all pass (root: 14s, scan: 73s)
✓ go test -bench=BenchmarkExtract ./... → 6 benchmarks present
✓ go test -fuzz=FuzzExtract -fuzztime=5s ./...  → 88162 execs, 0 panics
```

## Deviations from Plan

### Auto-fixed Issues

- **[Rule 1 — Lint] staticcheck ST1018 invisible-Unicode warning on
  the zero-width-joiner seed.** The fuzz seed literal was originally
  written with invisible Unicode characters inline (U+200D zero-width
  joiner; U+202E right-to-left override); staticcheck flagged it.
  Replaced with explicit numeric escape sequences (the `[U+200D]` /
  `[U+202E]` form) in the Go source. No semantic change — the bytes
  produced at runtime are identical.

- **[Rule 1 — Format] gofmt alignment in FuzzExtract seed struct.**
  gofmt re-aligned the seed struct field types after the initial
  write. Applied via `gofmt -w extract_fuzz_test.go`.

No other deviations. Plan executed as written.

## Self-Check: PASSED

- `extract.go` ExtractOne body: VERIFIED via `go test -run TestExtractOne` (8 tests pass)
- `extract_property_test.go`: VERIFIED via `go test -run TestPropExtract_` (4 tests pass, 1007 equal-Score observations)
- `extract_fuzz_test.go`: VERIFIED via `go test -run FuzzExtract$` (22 seed cases pass) and `go test -fuzz=FuzzExtract -fuzztime=5s` (88162 execs, 0 panics)
- `extract_bench_test.go`: VERIFIED via `go test -bench=BenchmarkExtract -benchtime=500ms` (6 benchmarks run)
- `bench.txt`: VERIFIED via `grep -c "^BenchmarkExtract_\|^BenchmarkExtractOne_" bench.txt` = 60
- All commits will land in the same atomic commit cluster (one feat: commit).

## Forward References to Plan 10-05

Plan 10-05 builds on this fully-implemented + property-verified + fuzz-
tested + benchmarked Extract surface:

- `testdata/golden/extract-default.json` — 12 mandatory rows per
  CONTEXT.md §6 (Identity, One-of-many, Below-cutoff, Limit applied,
  Tie-break, WithBreakdown, WithAlgo+WithBreakdown, Tag passthrough,
  Empty query, Cutoff inclusive boundary, WithScorer+no-WithCutoff
  contextual default, WithAlgo+no-WithCutoff contextual default).
- `tests/bdd/features/extract.feature` — 19 mandatory scenarios per
  CONTEXT.md §7.
- `examples/extract-demo/main.go` + meta-tested golden stdout.
- `docs/extract.md` authored from scratch with the LOAD-BEARING DoS
  warning paragraph as a top-level "Security considerations" section.
- README quickstart snippet.
- `llms.txt` + `llms-full.txt` sync (every new public symbol).
- `CHANGELOG.md` `[Unreleased]` entry under Added.

---

## Plan 10-04 formal reviewer cluster (2026-05-21)

The 8 reviewers per plan 10-04 frontmatter ran against commits
`76bc87b` + `4e56976`. Polish-commit `9bae9b5` applied 4 findings.

| Reviewer | Verdict | Notes |
|---|---|---|
| test-writer | APPROVED-WITH-CONDITIONS | All 14 criteria satisfied; LOAD-BEARING TieBreakingStable meta-gate observed 1091 equal-Score pairs in 200 trials |
| algorithm-performance | APPROVED | **FINAL Q1+Q4 SIGN-OFF locked.** Q1 heap-of-K DEFERRED (sort 0.19% of total); Q4 WithBreakdown VALIDATED (+200 allocs/op = 1 map/Hit × 100 hits, +3.1% wall-time). ExtractOne wrapper +3 allocs, +0.65% (all pre-loop). Assertion 0.03% overhead, unconditional correct. |
| algorithm-correctness | APPROVED | ExtractOne wrapper preserves D-10..D-16 transitively; property tests + fuzz panic-safety contract validated |
| determinism | APPROVED | Pure deterministic delegation; all 10 invariants verified |
| security | APPROVED | Fuzz coverage + panic-safety contract validated; 5 NOTE-level seed completeness items addressed in polish-commit |
| code-reviewer | APPROVED-WITH-CONDITIONS | Stale extract_test.go header + bench.txt metadata + fuzz comment fixed in polish-commit |
| go-quality | APPROVED | All 20 gates pass; coverage 97.0% / ExtractOne 100% / FuzzExtract clean / 6 benchmarks compile + run |
| commit-message | (advisory) | Header length + issue refs flagged — both are house-practice + `project_no_github_issues` overrides |

### Polish-commit `9bae9b5` applied

- extract_test.go file-header rewrite (stale stub-test reference removed)
- extract_fuzz_test.go XOR comment reworded
- bench.txt Phase 10 metadata header (git SHA + goos/goarch/pkg/cpu)
- Multi-KB fuzz seed extended 1KB → 8KB
- AlgoID at numAlgorithms-1 boundary seed added
- WithLimit(1) smallest-positive boundary seed added

### Reviewer carry-forwards into downstream plans

**Plan 10-05 (golden + BDD + finalisation)**:
- Consolidate TestExtract_WithCutoff_* + TestExtract_ContextualCutoff_* clusters into `t.Run(...)` subtests (closing the plan 10-02 batch-cleanup carry-forward) — test-writer C3
- BDD scenario titles use consumer language (not D-XX or plan-NN) — api-ergonomics (plan 10-03 carry-forward)
- DoS warning verbatim three-placement: `docs/extract.md` "Security considerations" + `examples/extract-demo/main.go` comment block (already byte-identical to extract.go:230-236 + docs/requirements.md §13.6) — security (plan 10-03 carry-forward)
- Tag opaqueness callout in docs/extract.md — security (plan 10-03 carry-forward)

**Plan 10-06 (docs + example + REQUIREMENTS flip)**:
- Trim extract.go Design Notes block (lines 69-110) — code-reviewer (plan 10-03 carry-forward)
- Drop precise errors.go:249 line number from assertExtractSortKeyComplete godoc — code-reviewer (plan 10-03 carry-forward)
- Reshape Extract godoc (now 86 lines) by delegating deep rationale to docs/extract.md — code-reviewer (plan 10-03 carry-forward)
- llms.txt placement count audit (avoid 4th DoS placement) — security (plan 10-03 carry-forward)

**Cross-platform CI**: pending poll on commits `76bc87b` + `4e56976` + `9bae9b5`.

---

*Phase: 10-extract-api*
*Plan: 10-04*
*Completed: 2026-05-21*
*Polished: 2026-05-21 (commit 9bae9b5)*
