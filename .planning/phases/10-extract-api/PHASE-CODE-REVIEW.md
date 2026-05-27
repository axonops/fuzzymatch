---
phase: 10-extract-api
reviewed: 2026-05-27T00:00:00Z
depth: deep
scope: phase-wide cross-plan review (4bc60bc..fd3dba2)
files_reviewed: 17
files_reviewed_list:
  - extract.go
  - extract_options.go
  - errors.go
  - extract_test.go
  - extract_options_test.go
  - extract_options_internal_test.go
  - extract_internal_test.go
  - extract_property_test.go
  - extract_fuzz_test.go
  - extract_bench_test.go
  - extract_golden_test.go
  - testdata/golden/extract-default.json
  - testdata/golden/_staging/extract.json
  - tests/bdd/features/extract.feature
  - tests/bdd/steps/extract_steps.go
  - examples/extract-demo/main.go
  - examples/extract-demo/main_test.go
findings:
  blocker: 0
  warning: 0
  improvement: 2
  nit: 2
  total: 4
status: clean
---

# Phase 10: Code Review Report (phase-wide)

**Reviewed:** 2026-05-27
**Depth:** deep (cross-plan, cross-file)
**Files reviewed:** 17 (Phase 10 changed source files; planning artefacts + CHANGELOG.md excluded per scope)
**Status:** clean for close — no Critical or Important findings

---

## Summary

Phase 10 ships a tightly-scoped, well-validated one-to-many search surface (`Extract` / `ExtractOne` + `Choice` + `Hit` + 5 `With*` options + 5 new sentinels). The cross-plan diff is internally consistent: the locked pipeline godoc in `extract.go` matches the actual gate order in the function body; the `extractConfig` accumulator field set matches the four-branch scoring loop; the `(Score desc, Index asc)` sort key matches the `assertExtractSortKeyComplete` invariant; the spec §13 surface in `docs/requirements.md` matches the implemented public API verbatim; the `Hit.Scores map[AlgoID]float64` shape is pinned by reflect test plus a JSON projection in the golden file.

The XOR scorer-selection gate, the `errors.Join` collect-all for empty `Choice.Name`, the inclusive `>=` cutoff boundary, the `cutoffSet` / `algoSet` flag discipline disambiguating "absent" from "explicitly zero", and the `WithLimit(0)` unlimited sentinel are all exercised by black-box tests, white-box accumulator-mutation tests, property tests (including the load-bearing `PropExtract_TieBreakingStable` with its meta-gate on equal-score observations), the FuzzExtract harness with 7-axis seed coverage, golden file pinning, and 20 BDD scenarios. NaN cannot reach the sort step because `composite >= effectiveCutoff` filters it out before sorting and `WithCutoff` rejects NaN at option-time. `Choice.Tag` is never stringified in the validation error chain (confirmed both by direct code inspection at extract.go:264-275 and by the `TestExtract_TagNotStringifiedInErrorChain` security regression test).

Cross-cutting consistency with Phase 9 `scan.Check` is solid: the `//nolint:gocyclo // LOCKED pipeline` directive mirrors `scan.Check`'s; the `errors.Join` collect-all pattern is reused identically for `ErrInvalidChoice`; the "Tag never leaks" security guarantee is documented and tested in the same shape; the golden-file JSON projection follows the same canonical-form convention as `scan-default.json`.

No bugs, no security gaps, no determinism risks, no correctness drift. The two `Improvement` items below are doc-only ergonomics gaps; the two `Nit` items are cosmetic.

---

## Critical Issues

None.

## Warnings (Important)

None.

## Improvements

### IMP-01: `WithAlgorithmID` bypasses Scorer-level Unicode normalisation; not flagged in `docs/extract.md`

**File:** `docs/extract.md:148-200` (and the `WithAlgorithmID` godoc at `extract_options.go:204-248`)
**Issue:**
`Extract(..., WithScorer(DefaultScorer()))` applies `fuzzymatch.Normalise` to both `query` and each `Choice.Name` inside the Scorer (NFC + case-fold + diacritic strip + token-split, per the configured `NormalisationOptions`). `Extract(..., WithAlgorithmID(AlgoLevenshtein))` calls `dispatch[AlgoLevenshtein]` directly with the raw strings — no normalisation step is interposed.

The `extract-demo` output makes this directly observable but unannotated:

- Section 1 (`WithScorer(DefaultScorer())`): `user_id`, `userId`, and `USER_ID` all score `1.0000` (normalisation collapses them).
- Section 2 (`WithAlgorithmID(AlgoLevenshtein)`): `user_id` scores `1.0000`, `userId` scores `0.7143`, `USER_ID` is not even in the top three.

The behaviour is correct and matches the library's design (single-algorithm functions are pure character/q-gram/token operations on raw bytes/runes; the Scorer is the layer that owns normalisation policy). The gap is that consumers reaching for `WithAlgorithmID` for a "lighter" Extract may be surprised when same-cased identifiers no longer collide. The `WithAlgorithmID` godoc at `extract_options.go:204-248` does not mention normalisation either way.

**Fix:**
Add a one-paragraph callout to `docs/extract.md` under the option table (or in the "Cutoff vs Scorer threshold" section) and to the `WithAlgorithmID` godoc:

```go
// Normalisation: WithAlgorithmID scores raw bytes/runes — no Unicode
// normalisation, case-folding, or token-splitting is applied. To get
// normalisation, use WithScorer with a Scorer constructed via
// NewScorer(..., WithNormalisation(...)) or via DefaultScorer (which
// normalises by default). See docs/normalisation.md for the
// normalisation policy options.
```

This is documentation polish; consumers who already understand Phase 8 layering will not be misled, but new consumers shopping the Extract surface in `WithAlgorithmID` mode without reading the Scorer documentation could be.

### IMP-02: DoS-warning verbatim wording diverges at the destination doc

**File:** `docs/extract.md:347` vs `extract.go:201-207` / `examples/extract-demo/main.go:43` / `docs/requirements.md:1675`
**Issue:**
The Phase 10 DoS warning is documented as "LOCKED wording" and "appears verbatim in three places" (`docs/requirements.md:1677`). The first sentence (`Extract evaluates every choice; its worst-case time is O(|choices| · per-pair scoring cost). Consumers exposing Extract to untrusted input...wall-clock deadline via context cancellation or an explicit timeout wrapper.`) IS byte-identical across all four locations.

The cross-reference tail diverges:

- `extract.go`, `examples/extract-demo/main.go`, `docs/requirements.md`: end with `See docs/extract.md "Security considerations" for concrete cap recommendations.`
- `docs/extract.md:347`: ends with `Concrete cap recommendations follow below.`

This is a defensible morph (the destination doc cannot self-link), but it does mean "verbatim in three places" is technically violated at the comma boundary. The spec language could be tightened to "the locked first sentence appears verbatim; the cross-reference clause adapts to the destination".

**Fix (pick one):**

- Tighten `docs/requirements.md:1677` to acknowledge the cross-reference clause is the only mutable part of the paragraph; OR
- Make `docs/extract.md:347` end with the same `See "Security considerations" below for concrete cap recommendations.` form (the section header anchor matches).

Either is acceptable. Cosmetic, low-priority.

---

## Nits

### NIT-01: `sort.SliceStable` is belt-and-braces (already acknowledged in godoc)

**File:** `extract.go:365-370`
**Issue:**
Because `Index` uniqueness across the input choices slice is guaranteed (D-15), the `(Score, Index)` sort key is a strict total order by construction. `sort.SliceStable` is slightly more expensive than `sort.Slice` (it preserves equal-element relative order; here there are no equal elements). The godoc at `extract.go:360-364` and the spec §13.7 both acknowledge this is "belt-and-braces". The `assertExtractSortKeyComplete` defence-in-depth check catches any future invariant break.

Keep as-is — the cost differential is negligible on realistic corpora and the defence-in-depth reading aid is worth more than the saved cycles.

### NIT-02: `Hit.Scores` godoc says "freshly allocated by Extract" but the composite-breakdown path inherits the map from `Scorer.ScoreAndAll`

**File:** `extract.go:155-156`
**Issue:**
The godoc reads: *"The map in Scores is freshly allocated by Extract for each emitted Hit (when WithBreakdown is set); consumers may mutate it freely without affecting other Hit values."*

In the composite + breakdown branch (`extract.go:306-318`), the map comes directly from `cfg.scorer.ScoreAndAll(query, c.Name)` — Extract assigns it to `Hit.Scores` without copying. `ScoreAndAll` does freshly `make` the map on every call (`scorer.go:595`), so the practical guarantee holds (each Hit gets its own map; mutation is safe), but the "by Extract" attribution is imprecise.

**Fix:** Tweak the godoc to `"The map in Scores is freshly allocated for each emitted Hit (when WithBreakdown is set); consumers may mutate it freely without affecting other Hit values."` (drop "by Extract").

---

## Phase-wide observations (no findings)

These are deliberate design choices verified during review; recorded here for the phase-close audit trail.

1. **XOR gate placement.** `cfg.scorer != nil` vs `cfg.algoSet` is checked at `extract.go:250-257` AFTER `applyOpts` returns. This cannot live inside an option closure because closures cannot observe sibling-option state. The placement matches the Phase 8 NewScorer XOR-style checks and the `extract_options.go:62-67` design-note correctly explains the rationale.

2. **`extractConfig` field order is load-bearing.** The four flags `algoSet`, `cutoffSet` (and the absence of corresponding flags for `scorer`/`breakdown`/`limit` — which use nil-pointer / zero-value disambiguation directly) are necessary to distinguish "user explicitly set to zero" from "option absent". Specifically, `cfg.cutoff == 0.0` is meaningful only when `cutoffSet == true`. This is exercised by `TestExtract_ContextualCutoff` and pinned by `TestExtractConfig_DefaultZero` + `TestExtractConfig_AccumulatesOptions`.

3. **Slice-bounds defence at `extract.go:376`.** The `if cfg.limit > 0 && len(hits) > cfg.limit` guard short-circuits before `hits[:cfg.limit]` evaluates, defeating the `WithLimit(math.MaxInt)` slice-bounds panic. `TestExtract_WithLimit_MaxInt` pins this; `FuzzExtract` seeds `math.MaxInt` and `math.MinInt` explicitly. ✓

4. **NaN cannot reach the sort step.** Path A: `WithCutoff` rejects NaN at option-time. Path B: any algorithm/Scorer that returned a NaN composite would fail the inclusive cutoff check (`NaN >= 0.0` is false), so NaN scores are filtered before sorting. The sort comparator at `extract.go:365-370` would otherwise violate the strict weak ordering on a NaN. Defended in depth.

5. **`Choice.Tag` security guarantee.** Direct inspection of every error-construction site in `extract.go` (line 268) confirms only `i` (int index) and the wrapped `ErrInvalidChoice` are interpolated. `Tag` is never read into the error chain. `TestExtract_TagNotStringifiedInErrorChain` is a regression test with a secret-marker probe. ✓

6. **`ExtractOne` is a true thin wrapper.** No validation duplication, no scoring-loop duplication, no sort duplication. Appending `WithLimit(1)` LAST exploits `applyOpts`'s last-write-wins discipline to override any caller-supplied `WithLimit(N>1)` (or fail on `WithLimit(-1)` before reaching the override). Round-trip identity with `Extract(...)[0]` under `WithLimit(1)` is pinned by `TestExtractOne_Limit1Consistency`. ✓

7. **`assertExtractSortKeyComplete` panic message is leak-safe.** Format string at `extract.go:423-426` interpolates only `i`, `Index`, `Score` — `Choice.Name`, `Choice.Tag`, and `query` are absent by construction. Documented and verified.

8. **Cross-platform float determinism.** The 14-entry golden corpus `testdata/golden/extract-default.json` is byte-identical to its staging twin `_staging/extract.json` (`cmp -s` exit 0) and is automatically picked up by `make verify-determinism` via the `TestGolden_` prefix. `_metadata.generated_at` is omitted to keep regen idempotent. The Scorer's FMA-defending reduction loop (`scorer.go:600-606`) carries through unchanged.

9. **Test coverage adequacy.**
   - Black-box (extract_test.go): 30+ tests covering happy path, cutoff inclusive/below-threshold/NaN, limit-zero/truncation/larger-than-matches/MaxInt, tie-break, breakdown with-Scorer/with-Algo/without/single-entry-map, contextual cutoff (Scorer + Algo modes), cutoff-overrides-threshold, empty-name collect-all, empty-choices, empty-query lenient, duplicate names, Tag passthrough, XOR (both + neither), single-algorithm path parity vs LevenshteinScore, Tag non-leakage, stable sort, all 7 ExtractOne return states, reflect-pinning of Choice/Hit/ExtractOption shapes.
   - White-box (extract_options_internal_test.go + extract_internal_test.go): per-option parameter-strict guards, accumulator state machine, applyOpts short-circuit, assertExtractSortKeyComplete panic-on-duplicate + no-panic-on-unique/empty/singleton.
   - Property (extract_property_test.go): 4 properties + meta-gate on equal-score observation count.
   - Fuzz (extract_fuzz_test.go): 7-axis seed corpus including invalid UTF-8, embedded NULs, 8KB query, 10000-choice corpus, AlgoID/Cutoff/Limit boundary values.
   - Golden (extract_golden_test.go): 14 entries covering every D-XX behavioural shape.
   - BDD (tests/bdd/features/extract.feature): 20 scenarios under @extract tag.

10. **Code-comment internal-planning references** (10-CONTEXT.md, D-XX, Q-XX, plan 10-0N, carry-forward, etc.) are present in extract.go (20), extract_options.go (25), errors.go (12). This matches the existing convention in scan.go (44) and is not regression-flagged. The recent commit `06485d0 docs(extract): partial 10-06 reviewer polish — WIP, scrub incomplete` indicates trimming is an in-progress separate concern.

---

_Reviewed: 2026-05-27_
_Reviewer: Claude (gsd-code-reviewer, phase-wide pass)_
_Depth: deep — cross-plan, cross-file, with adversarial trace of XOR gate, sort comparator under NaN, slice-bounds guard, Tag leak surface, ExtractOne wrapper transitivity, and verbatim-DoS-paragraph parity across four sites_
