# Phase 10: Extract API - Pattern Map

**Mapped:** 2026-05-21
**Files analysed:** 13 new (root package + tests + BDD + example + golden + docs), 8 modified (root, docs, llms, CHANGELOG, BDD wiring)
**Analogs found:** 13 / 13 (every new file has at least one in-tree analog; 3 carry no-precedent gaps explicitly enumerated below)

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `extract.go` (NEW) | public types + Extract / ExtractOne entry-points | request-response (string + slice in, slice + err out) | `scorer.go` (Score / ScoreAndAll / accessors) + `scan/scan.go` (Item / Warning / Check) | exact (composite — types from scan.go, entry-point shape from scorer.go) |
| `extract_options.go` (NEW) | ExtractOption type + 5 With* constructors + extractConfig + validation pipeline | transform (option → cfg-mutation, validation per option) | `scorer_options.go` (verbatim — `ScorerOption func(*scorerConfig) error` template) | exact |
| `extract_test.go` (NEW) | black-box unit tests | request-response (table-driven) | `scorer_test.go` (stdlib testing, table-driven `Test*`, sub-tests with `t.Parallel()`) | exact |
| `extract_options_test.go` (NEW) | per-option validation tests | request-response | `scorer_test.go` lines 49–104 (TestNewScorer_MissingThreshold / EmptyScorer / InvalidWeightPropagates patterns — scorer has no separate options-test file, lives inline) | role-match (no separate `scorer_options_test.go` exists in the repo — fold-in is the convention; planner may keep `extract_options_test.go` separate per option-density) |
| `extract_property_test.go` (NEW) | property tests via `testing/quick` | n/a | `scorer_test.go:1032–1185` (TestProp_Scorer_* family) + `scan/props_test.go` (parallel structure under sub-package) | exact (scorer is the in-tree analog because Extract lives at root; scan/props_test.go is a structural sibling) |
| `extract_fuzz_test.go` (NEW) | native Go fuzz `FuzzExtract` | n/a | `scorer_fuzz_test.go:89` (FuzzScorer_Score / ScoreAll / Match) + `scan/fuzz_test.go:42` (FuzzCheck — panic-freedom harness) | exact |
| `extract_bench_test.go` (NEW) | benchmark suite (6 benchmarks) | n/a | `scorer_bench_test.go:84` (BenchmarkDefaultScorer_Score_ASCII_Short pattern — sized inputs, b.ReportAllocs, sink-gate) + `scan/scan_bench_test.go:248` (BenchmarkScanCheck_* sized-sweep) | exact |
| `extract_golden_test.go` (NEW) | golden-file diff test | n/a | `scorer_golden_test.go:325` (TestGolden_ScorerDefault) + `scan/scan_golden_test.go:387` (TestGolden_ScanDefault) | exact |
| `tests/bdd/features/extract.feature` (NEW) | Gherkin scenarios (19+) | n/a | `tests/bdd/features/scan.feature` (Phase 9 — header comment block + @tag taxonomy + Background/Given/When/Then) | exact |
| `tests/bdd/steps/extract_steps.go` (NEW) | godog step definitions | event-driven (per-step closure on ExtractContext) | `tests/bdd/steps/scan_steps.go` (verbatim — ScanContext + InitScanSteps + ctx.Step regex) | exact |
| `testdata/golden/extract-default.json` (NEW) | golden corpus | n/a | `testdata/golden/scan-default.json` (`_metadata` envelope + sorted entries + AlgoID.String() map keys) | exact |
| `testdata/golden/_staging/extract.json` (NEW) | staging file (pre-merge) | n/a | `testdata/golden/_staging/scan.json` (existing staging convention) | exact |
| `examples/extract-demo/main.go` (NEW) | runnable demo | request-response | `examples/scan-demo/main.go` (file-header godoc with sections + var-init Scorer + printWarning/printHeader fixed-width %.4f rendering) | exact |
| `examples/extract-demo/main_test.go` (NEW) | stdout meta-test | n/a | `examples/scan-demo/main_test.go` (committed `want` constant + os.Pipe redirect + line-by-line diff with strconv.Itoa numbering) | exact |
| `examples/extract-demo/go.mod` (NEW) | per-example module | n/a | `examples/scan-demo/go.mod` (verbatim 4-line shape with `replace ../..`) | exact |
| `docs/extract.md` (NEW — does NOT exist at research time per 10-RESEARCH.md Q8 + A1) | user-facing docs | n/a | `docs/scan.md` (509-line consumer guide — Quickstart → Public API → suppression / passes → Validation → Determinism → Performance → Security → FAQ) | exact (authored from scratch; mirror `docs/scan.md` ordering) |
| `errors.go` (MODIFIED) | add 5 sentinels (ErrMissingScorer, ErrConflictingScorer, ErrInvalidCutoff, ErrInvalidLimit, ErrInvalidChoice) | n/a | `errors.go:41-67` (ErrInvalidQGramSize — canonical 4-section Phase 8.5 Q4 template) + lines 157-170 (ErrEmptyScorer — most compact form) | exact (verbatim 4-section template; new sentinels are sibling declarations in the same file) |
| `docs/requirements.md` (MODIFIED) | §4 line 115 removal + new §13 Extract addition with SPEC OVERRIDE annotations + downstream renumber (§13 Determinism → §14 etc.) | n/a | Phase 9 amendment trail (`docs/requirements.md:1280-1530` §12 Scan as the structural template + §12.1 line 1320-1356 SPEC OVERRIDE annotation style) | role-match |
| `docs/scorer.md` (MODIFIED) | add Extract cross-reference paragraph | n/a | `docs/scorer.md` § "See also" (existing pattern at the end of `docs/scan.md`) | exact (one-paragraph back-reference) |
| `docs/tuning.md` (MODIFIED) | line 178 — back-link to `docs/extract.md` (already mentions Extract) | n/a | `docs/tuning.md:175-180` (existing 3-item optimisation list mentioning Extract verbatim) | exact (minimal — add link target only) |
| `README.md` (MODIFIED) | quickstart Extract + ExtractOne snippets | n/a | `README.md` existing Scorer / scan quickstart sections | role-match (planner finalises section placement with `docs-writer`) |
| `CHANGELOG.md` (MODIFIED) | `[Unreleased]` Added entries for symbols + Spec line for §4 removal + new §13 | n/a | `CHANGELOG.md:22-30` (Phase 9 entries — scan / NormalisationOptions / scan-default.json / scan.feature / scan-demo / docs/scan.md) | exact |
| `llms.txt` (MODIFIED) | replace line 15 placeholder with actual symbol entries | n/a | `llms.txt` existing Scorer / scan blocks | exact |
| `llms-full.txt` (MODIFIED) | replace line 19 placeholder + add full symbol entries | n/a | `llms-full.txt` existing Scorer / scan blocks | exact |
| `tests/bdd/steps/algorithms_steps.go` (MODIFIED) | add `InitExtractSteps(ctx)` call at line ~1617 (next to InitScanSteps) | event-driven wiring | `tests/bdd/steps/algorithms_steps.go:1586` (InitScorerSteps) / `:1593` (InitValidateSteps) / `:1600` (InitNormalisationSteps) / `:1617` (InitScanSteps) | exact (one-line insertion at the existing init cluster) |
| `bench.txt` (MODIFIED) | append Extract benchmark baselines (6 entries) | n/a | existing per-phase append discipline | exact |

**Note on the Makefile (Q7 in RESEARCH.md):** `Makefile:203-204` `verify-determinism` target runs `$(GO) test -run TestGolden_ ./...` which **globs all `TestGolden_*` symbols across packages** — `extract-default.json` is picked up automatically once `TestGolden_ExtractDefault` exists. No Makefile change needed (verified at research time; A7 resolved).

---

## Pattern Assignments

### `extract.go` — public types + Extract / ExtractOne entry-points

**Closest analog (types):** `scan/scan.go:91-119` `Item` (Choice mirror minus Group + SilenceLint per D-01 / D-12) and `scan/scan.go:224-264` `Warning` (Hit mirror with SPEC OVERRIDE annotation pattern from line 211-219).

**Closest analog (entry-points):** `scorer.go:352-389` `Score` (per-pair invocation pattern that Extract calls in its inner loop per D-10) and `scan/scan.go:455-715` `Check` (validation gate → scoring loop → sort → in-line completeness assertion pattern that Extract mirrors at the entry-point level).

**Pattern 1 — File-header design-notes block** (analog: `scan/scan.go:1-84` package header):

Copy the Phase 9 file-header design-notes structure verbatim:
- Apache-2.0 boilerplate (lines 1-13).
- One-paragraph file purpose (lines 15-25).
- `SPEC OVERRIDE (Phase 10)` block citing 10-CONTEXT.md §1 D-01..D-03 + D-04..D-09 + api-ergonomics-reviewer sign-off in plan 10-01's PR.
- Design notes block citing locked decisions (validation pipeline order; cutoff vs threshold; tie-break; DoS warning).

**Pattern 2 — Choice struct mirroring scan.Item** (analog: `scan/scan.go:91-119`):

```go
// scan/scan.go:109-118 — exact pattern for Choice.Tag (verbatim
// godoc including the security-note paragraph about Tag never
// appearing in error messages):
//
//   // Tag is opaque consumer data. The library does not interpret it;
//   // it appears unchanged in Warning.TagA / Warning.TagB. ...
//   // Security note: Tag is never stringified inside error messages or
//   // panic values. Only the int index of an offending Item appears in
//   // validation errors. Consumers may safely store sensitive data in
//   // Tag without risking leakage through the error surface.
//   Tag any
```

Drop the `Group string` (lines 97-102) and `SilenceLint bool` (lines 104-107) fields per D-12 (rejected) and D-01 (Group not needed). `Choice.Name` carries the validation-strict godoc from `scan/scan.go:92-95` verbatim (replace "Check" → "Extract" and "ErrInvalidItem" → "ErrInvalidChoice").

**Pattern 3 — Hit struct with SPEC OVERRIDE annotation** (analog: `scan/scan.go:202-264`):

The Phase 9 `Warning.Scores` SPEC OVERRIDE block at `scan/scan.go:211-219` + `:254-263` is the verbatim template:

```go
// scan/scan.go:211-219 — verbatim SPEC OVERRIDE template, adapt to Hit:
//
//   // SPEC OVERRIDE (Phase 9): Scores is map[fuzzymatch.AlgoID]float64
//   // (typed enum keys), NOT map[string]float64 as docs/requirements.md
//   // §12.1 line 1337 originally specified. Extends the Phase 8 ScoreAll
//   // override at §8.3 + §8.6 for the same typed-enum-keys rationale:
//   // the rest of the library exposes AlgoID and gives consumers
//   // compile-time key safety. ...
```

For Phase 10: copy the structure, replace `Phase 9 → Phase 10`, cite 10-CONTEXT.md §1 D-03 (instead of 09-CONTEXT.md §1 D-01), and chain the override back to Phase 8 §8.3 + Phase 9 §12.1 (third-link override chain). Hit.Scores is `map[AlgoID]float64` since Extract is in the root package (no `fuzzymatch.` package qualifier needed).

**Pattern 4 — Extract entry-point structure mirroring scan.Check** (analog: `scan/scan.go:455-715`):

```go
// scan/scan.go:455-461 — validation gate at the top.
func Check(items []Item, cfg Config) ([]Warning, error) {
    if err := validateCheck(items, cfg); err != nil {
        return nil, err
    }
    if len(items) < 2 {
        return nil, nil
    }
    // ... normalise once, build groups, score, sort, assert, return.
}
```

For Extract per 10-RESEARCH.md plan 10-03:
- Validation runner (calls into `extract_options.go`'s applyOptions + validate pipeline).
- Contextual cutoff resolution per D-11 (`if cfg.cutoffSet { … } else if cfg.scorer != nil { effectiveCutoff = cfg.scorer.Threshold() } else { effectiveCutoff = 0.0 }`).
- Scoring loop (branch on `cfg.breakdown`: call `Scorer.Score` OR `Scorer.ScoreAndAll` OR `dispatch[id]` per Q4 decision in RESEARCH).
- Cutoff filter (inclusive `>=` per D-12) inline in the scoring loop.
- Sort step (see Pattern 5).
- Limit truncation (post-sort: `if cfg.limit > 0 && len(hits) > cfg.limit { hits = hits[:cfg.limit] }`).
- In-line completeness assertion (see Pattern 6).
- Return `hits` (non-nil empty slice on no matches per D-08).

**Pattern 5 — sort.SliceStable on (Score desc, Index asc) sort key** (analog: `scan/scan.go:685-705`):

```go
// scan/scan.go:691-705 — pattern for Extract's sort step:
sort.SliceStable(warnings, func(i, j int) bool {
    if warnings[i].Kind != warnings[j].Kind {
        return warnings[i].Kind < warnings[j].Kind
    }
    if warnings[i].NameA != warnings[j].NameA {
        return warnings[i].NameA < warnings[j].NameA
    }
    // ... 5-tuple ladder
})
```

For Extract per D-16 (2-tuple key):

```go
sort.SliceStable(hits, func(i, j int) bool {
    if hits[i].Score != hits[j].Score {
        return hits[i].Score > hits[j].Score // score-desc
    }
    return hits[i].Index < hits[j].Index // index-asc
})
```

`Index` uniqueness by construction (D-15) makes the 2-tuple key a strict total order; `sort.SliceStable` is belt-and-braces.

**Pattern 6 — In-line completeness assertion** (analog: `scan/scan.go:707-713` + `:793-807`):

Reuse `fuzzymatch.ErrInternalInvariantViolated` (root, `errors.go:240`) per A6. Phase 9's `assertSortKeyComplete` at `scan/scan.go:793-807` is the structural template:

```go
// scan/scan.go:793-807 — verbatim Phase 9 pattern; Extract's adapter:
func assertExtractSortKeyComplete(hits []Hit) {
    for i := 1; i < len(hits); i++ {
        if hits[i-1].Index == hits[i].Index {
            panic(fmt.Errorf(
                "extract: duplicate Index at sorted position %d (Index=%d Score=%.6f) — Choice validation should have prevented this: %w",
                i, hits[i].Index, hits[i].Score, ErrInternalInvariantViolated,
            ))
        }
    }
}
```

Per Q5 in 10-RESEARCH.md: planner adds the assertion (defence-in-depth); reuses `ErrInternalInvariantViolated` — does NOT add a 6th sentinel.

**Pattern 7 — ExtractOne wrapper** (no exact in-tree analog — see "No-precedent items").

Closest structural lookup: `Scorer.Match` at `scorer.go:398-400` is a one-line wrapper around `Score` — analogous shape for ExtractOne wrapping Extract. Implementation per 10-RESEARCH.md plan 10-04:

```go
// Internal: call Extract with effective WithLimit(1) override, then
// adapt the (Hit, bool, error) return per D-05.
func ExtractOne(query string, choices []Choice, opts ...ExtractOption) (Hit, bool, error) {
    // Append WithLimit(1) so partial config (no Limit set) still
    // caps at one; existing WithLimit(N) wins per validation rule (or
    // implementer decides — see Claude's Discretion).
    // ... config-validation error → (Hit{}, false, err)
    // ... empty hits → (Hit{}, false, nil)
    // ... populated hits → (hits[0], true, nil)
}
```

**Pattern 8 — DoS warning surfacing** (LOAD-BEARING per EXTRACT-05):

No exact analog; closest is `validate.go:60-73` `validatePathologicalThreshold` (per-pair input-size guard) — Extract's analog is at the |choices| × per-pair-cost level. Per 10-RESEARCH.md Pitfall 7, the warning paragraph MUST appear in three places verbatim:
- `Extract` godoc as the SECOND paragraph (right after the one-line summary).
- `docs/extract.md` as a top-level "Security considerations" section.
- `examples/extract-demo/main.go` comment block.

`security-reviewer` signs off final wording in plan 10-05. Suggested wording in 10-RESEARCH.md "Specific Ideas" line 303.

---

### `extract_options.go` — ExtractOption + 5 With* + extractConfig + validation pipeline

**Closest analog:** `scorer_options.go` (verbatim shape — functional-options type, unexported config accumulator, per-option validation with sentinel error returns).

**Pattern 1 — ExtractOption type declaration** (analog: `scorer_options.go:67`):

```go
// scorer_options.go:50-67 — verbatim pattern for ExtractOption.
type ScorerOption func(*scorerConfig) error
```

For Phase 10:

```go
type ExtractOption func(*extractConfig) error
```

The unexported `extractConfig` accumulator mirrors `scorer_options.go:69-83` `scorerEntry` + the full scorerConfig struct (search `scorer_options.go` for the struct decl — it lives lower in the file).

**Pattern 2 — WithCutoff validation (Phase 8.5 Q2 parameter-strict)** (analog: `scorer_options.go:305-320` `WithThreshold`):

```go
// scorer_options.go:305-320 — VERBATIM pattern for WithCutoff:
func WithThreshold(t float64) ScorerOption {
    return func(cfg *scorerConfig) error {
        // Phase 8.5 Q2 — NaN guard MUST come first; NaN compares
        // false to both `t < 0.0` and `t > 1.0` so the range check
        // alone admits NaN. ±Inf is rejected explicitly even though
        // the range check happens to catch both...
        if math.IsNaN(t) || math.IsInf(t, 0) || t < 0.0 || t > 1.0 {
            return ErrInvalidThreshold
        }
        cfg.threshold = t
        cfg.thresholdSet = true
        return nil
    }
}
```

For Phase 10 D-12:

```go
func WithCutoff(t float64) ExtractOption {
    return func(cfg *extractConfig) error {
        if math.IsNaN(t) || math.IsInf(t, 0) || t < 0.0 || t > 1.0 {
            return ErrInvalidCutoff
        }
        cfg.cutoff = t
        cfg.cutoffSet = true // important for D-11 contextual-default detection
        return nil
    }
}
```

Note the `cutoffSet` flag — mirrors `scorer_options.go:317` `thresholdSet` and is used by D-11's contextual-default resolution in `extract.go`.

**Pattern 3 — WithAlgo validation** (analog: `scorer_options.go:162-184` `WithAlgorithm`):

```go
// scorer_options.go:162-184 — Pattern for AlgoID bounds + dispatch nil-check.
// Phase 10's WithAlgo is structurally identical minus the weight param.
if int(algo) < 0 || int(algo) >= numAlgorithms || dispatch[algo] == nil {
    return ErrInvalidAlgoID
}
```

For Phase 10 per A5: `WithAlgo` reuses existing `ErrInvalidAlgoID` (root, `errors.go:124`) — does NOT add a new sentinel.

**Pattern 4 — WithBreakdown argumentless idiom** (analog: `scorer_options.go:267-272` `WithoutNormalisation`):

```go
// scorer_options.go:267-272 — argumentless-option idiom for D-07:
func WithoutNormalisation() ScorerOption {
    return func(cfg *scorerConfig) error {
        cfg.applyNorm = false
        return nil
    }
}
```

For Phase 10:

```go
func WithBreakdown() ExtractOption {
    return func(cfg *extractConfig) error {
        cfg.breakdown = true
        return nil
    }
}
```

**Pattern 5 — WithScorer XOR WithAlgo validation** (no exact analog — see "No-precedent items"). Closest structural template: `scorer_options.go:171-176` (WithAlgorithm's two-step weight + AlgoID validation). The XOR check fires in the `Extract()` body's pre-flight gate (not in WithScorer/WithAlgo individually) because Go's option-time application can't see the other option. Per Q3 in 10-RESEARCH.md, validation order at Extract entry:

```
1. scorer-presence XOR (cfg.scorer != nil) != (cfg.algoSet)
   → ErrMissingScorer if neither, ErrConflictingScorer if both
2. Cutoff range (already validated at option-time; re-verify defensively)
3. Limit range (already validated at option-time; re-verify defensively)
4. Empty Choice.Name collect-all via errors.Join → ErrInvalidChoice
5. Empty choices slice → returns ([]Hit{}, nil) per Q2 in RESEARCH (no sentinel)
```

**Pattern 6 — errors.Join collect-all for Choice.Name validation** (analog: `scan/validate.go` Phase 9 D-03 pattern — drop-in template at 09-PATTERNS.md line 308-334; CHANGELOG.md entry for Phase 9 documents the `errors.Join` collect-all semantics for `ErrInvalidItem`):

```go
// scan/validate.go Phase 9 D-03 — verbatim drop-in for Extract D-14:
var errs []error
for i, c := range choices {
    if c.Name == "" {
        errs = append(errs, fmt.Errorf(
            "fuzzymatch: invalid choice at index %d: empty name: %w",
            i, ErrInvalidChoice,
        ))
    }
}
return errors.Join(errs...)
```

Per CONTEXT.md D-14 + 10-RESEARCH.md cluster B: query is lenient (NOT validated for emptiness — Pitfall 4 in RESEARCH); `Choice.Name` is strict + collect-all.

---

### `errors.go` (MODIFIED) — add 5 sentinels

**Closest analog:** `errors.go:41-67` `ErrInvalidQGramSize` (the most fully-fleshed 4-section template) and `errors.go:157-170` `ErrEmptyScorer` (the most compact 4-section template).

**Pattern — 4-section godoc per Phase 8.5 Q4** (analog: `errors.go:41-67`):

```go
// errors.go:41-67 — VERBATIM 4-section template. Section markers:
//
// SECTION 1 (What): one paragraph stating the condition.
//   // ErrInvalidQGramSize indicates a q-gram-based algorithm option was
//   // constructed with n < 1 — q-gram extraction requires a positive
//   // window length...
//
// SECTION 2 (Common causes): bullet list of typical mistakes.
//   // Common causes: passing n = 0 to WithQGramJaccardAlgorithm /
//   // WithSorensenDiceAlgorithm...
//
// SECTION 3 (Resolution): what the caller does to fix it.
//   // Resolution: pass n ≥ 1. The dispatch default for the q-gram tier
//   // is n = 3 (the trigram convention from Ukkonen 1992)...
//
// SECTION 4 (Example): errors.Is snippet.
//   // Example:
//   //
//   //	_, err := fuzzymatch.NewScorer(
//   //	    fuzzymatch.WithQGramJaccardAlgorithm(1.0, 3),
//   //	    fuzzymatch.WithThreshold(0.85),
//   //	)
//   //	if errors.Is(err, fuzzymatch.ErrInvalidQGramSize) {
//   //	    // diagnostic
//   //	}
var ErrInvalidQGramSize = errors.New("fuzzymatch: invalid q-gram size")
```

For Phase 10's 5 new sentinels, 10-RESEARCH.md lines 593-620 provides a drop-in `ErrInvalidCutoff` template that follows the verbatim 4-section pattern. Replicate for the other four:

| Sentinel | Analog template | Phase 10 wording source |
|---|---|---|
| `ErrInvalidCutoff` | `errors.go:41-67` | 10-RESEARCH.md:597-617 |
| `ErrInvalidLimit` | `errors.go:172-183` (ErrInvalidWeight — parameter-strict + ≤ 0 guard) | new — D-13 |
| `ErrInvalidChoice` | `errors.go:157-170` (ErrEmptyScorer — most compact form) | new — D-14 + errors.Join discriminator note |
| `ErrMissingScorer` | `errors.go:197-211` (ErrMissingThreshold — "required parameter, no safe default" semantic) | new — D-04 |
| `ErrConflictingScorer` | no exact analog — see "No-precedent items" | new — D-04 "XOR" |

All five emit at the `fuzzymatch:` package prefix (matching the existing root-package sentinel convention at `errors.go:67`, `:93`, `:124`, etc.) NOT the `scan:` prefix (which is sub-package-only). Each sentinel includes a `Discriminate via errors.Is(err, fuzzymatch.ErrX)` line in the resolution / example block (`errors.go:168-169` pattern).

---

### `extract_test.go` + `extract_options_test.go` — black-box unit tests

**Closest analog:** `scorer_test.go` (stdlib `testing` only, table-driven `Test*`, sub-tests with `t.Parallel()`, no testify per CLAUDE.md).

**Pattern — Test function naming + black-box package** (analog: `scorer_test.go` header — `package fuzzymatch_test` for the bulk of tests + targeted `package fuzzymatch` internal tests in a separate file):

For Extract, internal tests (`extractConfig` accumulator, contextual-cutoff resolution helper, in-line assertion) live in `extract_test.go` with `package fuzzymatch` (since Extract is in the root package); black-box tests use `package fuzzymatch_test`. Mirror `scorer_test.go` (root) + `scorer_internal_test.go` (root) split.

**Concrete test inventory** (CONTEXT.md §6 + §7 — 12 mandatory golden rows + 19 mandatory BDD scenarios mirrored as unit tests):

| Test | Analog | What it verifies |
|---|---|---|
| `TestExtract_HappyPath` | `TestScorer_Score_AsciiPair` (scorer_test.go:145) | Top-N return per D-04 / D-08 |
| `TestExtract_WithCutoff_InclusiveBoundary` | `TestScorer_Match_ThresholdInclusive` (scorer_test.go:205) | D-12 `>=` boundary |
| `TestExtract_WithCutoff_BelowThreshold` | `TestScorer_Match_BelowThreshold` (scorer_test.go:225) | Below-cutoff returns `[]Hit{}` |
| `TestExtract_WithLimit_Zero_Unlimited` | new — D-13 | `WithLimit(0)` returns all |
| `TestExtract_WithLimit_Truncation` | new — D-13 | `WithLimit(N)` caps at N |
| `TestExtract_TieBreak_IndexAsc` | new — D-16 | Equal-Score Hits sorted by Index asc |
| `TestExtract_WithBreakdown_PopulatesScores` | `TestScorer_ScoreAll_Keys` (scorer_test.go:602) | D-06 + AlgoID-keyed map |
| `TestExtract_WithoutBreakdown_NilScores` | new — D-06 | Hit.Scores is nil when WithBreakdown absent |
| `TestExtract_ContextualCutoff_Scorer` | new — D-11 | `s.Threshold()` fallback |
| `TestExtract_ContextualCutoff_Algo` | new — D-11 | `0.0` fallback |
| `TestExtract_EmptyChoiceName_ErrInvalidChoice_CollectAll` | new — D-14 | errors.Join + every offending index |
| `TestExtract_EmptyChoices_ReturnsEmpty` | new — Q2 | `Extract(q, []Choice{}, …)` → `([]Hit{}, nil)` |
| `TestExtract_EmptyQuery_LenientScoring` | new — D-14 (lenient half) + Pitfall 4 | Query lenient; scoring proceeds |
| `TestExtract_DuplicateChoiceNames_BothEmitted` | new — D-15 | Same-Name-different-Tag both appear |
| `TestExtract_TagPassthrough` | new — D-09 | `Hit.Choice.Tag` round-trips |
| `TestExtractOne_HappyPath` | new — D-05 | `(populated-Hit, true, nil)` |
| `TestExtractOne_NoMatch` | new — D-05 | `(zero-Hit, false, nil)` |
| `TestExtractOne_ConfigInvalid` | new — D-05 | `(zero-Hit, false, err)` |
| `TestWithCutoff_RejectsNaN`, `TestWithCutoff_RejectsInf`, `TestWithCutoff_RejectsOutOfRange` | `TestNewScorer_MissingThreshold` (scorer_test.go:49) shape | Parameter-strict guards per D-12 |
| `TestWithLimit_RejectsNegative` | `TestNewScorer_InvalidWeightPropagates` (scorer_test.go:104) | D-13 |
| `TestExtract_BothScorerAndAlgo_ErrConflictingScorer` | new — D-04 | XOR-failure |
| `TestExtract_NoScorerNoAlgo_ErrMissingScorer` | new — D-04 | XOR-failure |

**No separate `scorer_options_test.go` exists in the repo** — option tests live inline in `scorer_test.go`. The planner may keep `extract_options_test.go` separate per the 5-option density, or fold into `extract_test.go` per scorer's convention. Either is defensible; `bdd-scenario-reviewer` + `code-reviewer` confirm.

---

### `extract_property_test.go` — property tests via `testing/quick`

**Closest analog:** `scorer_test.go:1032-1185` (`TestProp_Scorer_DeterministicAcrossRuns`, `TestProp_Scorer_WeightSumOne`, `TestProp_Scorer_ScoreInRange`, `TestProp_Scorer_NoNaN_NoInf`) + `scan/props_test.go` (parallel sub-package shape).

**Pattern — `quick.Check` with `quick.Config{MaxCount: N}`** (analog: `scorer_test.go:1032+`):

```go
// scorer_test.go:1032-1054 — drop-in pattern for Extract property tests.
func TestProp_Scorer_DeterministicAcrossRuns(t *testing.T) {
    t.Parallel()
    f := func(a, b string) bool {
        s1 := fuzzymatch.DefaultScorer()
        s2 := fuzzymatch.DefaultScorer()
        return s1.Score(a, b) == s2.Score(a, b)
    }
    if err := quick.Check(f, nil); err != nil {
        t.Errorf("PropScorer_DeterministicAcrossRuns: %v", err)
    }
}
```

**Required Phase 10 properties** (CONTEXT.md §7 + 10-RESEARCH.md):

| Property | Analog | Invariant |
|---|---|---|
| `PropExtract_DeterministicAcrossRuns` | `scorer_test.go:1032` (TestProp_Scorer_DeterministicAcrossRuns) | DET-01 + DET-03; two calls byte-identical |
| `PropExtract_TieBreakingStable` | `scan/props_test.go:291` (TestPropCheck_DeterministicAcrossRuns + 5-tuple completeness) | D-16 LOCKED (ROADMAP success criterion 2) — LOAD-BEARING |
| `PropExtract_CutoffInclusive` | new — D-12 | Hit at exact cutoff is included |
| `PropExtract_LimitMonotone` | new — D-13 | `len(Extract(N1)) ≤ len(Extract(N2))` when `N1 ≤ N2` |

The PropExtract_CutoffInclusive and PropExtract_LimitMonotone have no in-tree analog with the same invariant shape — see "No-precedent items".

---

### `extract_fuzz_test.go` — native Go fuzz

**Closest analog:** `scorer_fuzz_test.go:86-150` (FuzzScorer_Score / ScoreAll / Match — three fuzzers per surface) + `scan/fuzz_test.go:42` (FuzzCheck — panic-freedom invariant).

**Pattern — FuzzX with seed corpus + panic-freedom invariant** (analog: `scan/fuzz_test.go`):

```go
// scan/fuzz_test.go:42 — pattern for FuzzExtract.
//   - seed corpus added via f.Add(...)
//   - invariant: "no panic on any consumer-supplied input"
//   - error returns are acceptable
```

Per 10-RESEARCH.md plan 10-04: `FuzzExtract` shape with `query string` + opaque-byte-encoded `[]Choice`. Seed corpus includes empty query, single-choice, N=1000 duplicate-Name, NaN-rejection scenarios. Single fuzzer (NOT three like scorer_fuzz — Extract has one entry-point surface; `ExtractOne` is a thin wrapper covered by `FuzzExtract`'s invariant transitively).

---

### `extract_bench_test.go` — benchmark suite

**Closest analog:** `scorer_bench_test.go:84+` (`BenchmarkDefaultScorer_Score_ASCII_Short` — sized inputs, `b.ReportAllocs()`, sink-gate, construction outside `b.ResetTimer()`) + `scan/scan_bench_test.go:248+` (`BenchmarkScanCheck_BucketVsNaive_GroupSize10..200` sized sweep).

**Pattern — Sized benchmark sweep + b.ReportAllocs** (analog: `scorer_bench_test.go`):

```go
// scorer_bench_test.go:84+ — pattern for Extract benchmarks.
//   - per-benchmark budget documented in file header
//   - b.ReportAllocs() on every benchmark
//   - sink-gate to defeat compiler DCE
//   - construction OUTSIDE b.ResetTimer()
```

**Required Phase 10 benchmarks** (10-RESEARCH.md plan 10-04):

| Benchmark | Analog | Purpose |
|---|---|---|
| `BenchmarkExtract_DefaultScorer_Choices100` | `BenchmarkDefaultScorer_Score_ASCII_Short` (scorer_bench_test.go:84) | Per-choice cost composition |
| `BenchmarkExtract_DefaultScorer_Choices1000` | `BenchmarkScanCheck_DefaultScorer_10k` (scan_bench_test.go:289) | High-cardinality |
| `BenchmarkExtract_WithBreakdown_Choices100` | `BenchmarkDefaultScorer_ScoreAll_ASCII_Short` (scorer_bench_test.go:156) | Breakdown path |
| `BenchmarkExtract_WithoutBreakdown_Choices100` | new — Q4 delta | Non-breakdown path (delta vs above MUST show non-breakdown is faster per CONTEXT D-06) |
| `BenchmarkExtract_SortCost_Choices1000` | new — Q1 heap-of-K decision | Sort step isolation |
| `BenchmarkExtractOne_Choices1000` | new — D-05 wrapper overhead | ExtractOne thin-wrapper validation |

Results commit to `bench.txt`; `benchstat` regression detection per spec §14.4.

---

### `extract_golden_test.go` — golden-file diff test

**Closest analog:** `scorer_golden_test.go:325` (`TestGolden_ScorerDefault`) + `scan/scan_golden_test.go:387` (`TestGolden_ScanDefault`) — both use the canonical envelope + `-update` flag + sorted-key JSON.

**Pattern 1 — Test function naming + `-update` flag** (analog: `scorer_golden_test.go:311-325`):

```go
// scorer_golden_test.go:311-325 — header + -update pattern:
//   go test -run TestGolden_ScorerDefault -update ./...
//
// For Phase 10: TestGolden_ExtractDefault, regenerate via
//   go test -run TestGolden_ExtractDefault -update ./...
```

Per Makefile A7 verification: `verify-determinism:` target globs `TestGolden_` so `TestGolden_ExtractDefault` is picked up automatically — no Makefile edit needed.

**Pattern 2 — Entry struct + envelope + AlgoID.String() map keys** (analog: `scan/scan_golden_test.go` entry struct):

```go
// scan/scan-default.json schema (testdata/golden/scan-default.json:1-30):
{
  "_metadata": {
    "phase": 9,
    "scanner_signature": "DefaultConfig-2026-05-20"
  },
  "entries": [
    {
      "config": "...",
      "items": [...],
      "warnings": [
        {
          "kind": "WithinGroup",
          "scores": {
            "DamerauLevenshteinOSA": 1,
            ...
          }
        }
      ]
    }
  ]
}
```

For Phase 10 `extract-default.json`:
- `_metadata.phase: 10`, `_metadata.signature: "ExtractDefault-2026-MM-DD"`.
- `entries[]` per CONTEXT §6's 12 mandatory rows.
- Each entry: `{config, query, choices: [{name, tag?}], hits: [{score, index, choice: {name, tag?}, scores?}]}`.
- `hits[].scores` keys are `AlgoID.String()` (CamelCase) matching `scan-default.json:39-45` shape.
- NO `generated_at` field (byte-identical CI matrix gate per Phase 1 D-12).

---

### `tests/bdd/features/extract.feature` — Gherkin scenarios

**Closest analog:** `tests/bdd/features/scan.feature` (Phase 9 — 280 lines, 11+ scenarios with `@tag` taxonomy and Background block; header comment block enumerating mandatory scenario classes against CONTEXT.md decisions).

**Pattern — File-header docstring + @tag discipline + per-scenario CONTEXT.md citation** (analog: `tests/bdd/features/scan.feature:1-33`):

```gherkin
# Phase 9 BDD coverage: collection-scan sub-package (scan.Check).
#
# Mandatory scenario classes per 09-CONTEXT.md (one per locked
# decision + sort determinism + bucket smoke):
#
#   1. Within-group happy path        -> "Within-group scan finds similar names"
#   2. Within-group below threshold   -> "Within-group scan respects threshold"
#   ...
#
@scan
Feature: Collection scan (Phase 9)
  The scan sub-package finds pairs of similar names...
```

For Phase 10, mirror the header comment + tag taxonomy + scenarios mapping to CONTEXT.md §7's 19 mandatory scenarios. `@extract` is the top-level tag (mirrors `@scan` for scan). Per-scenario tags: `@extract @happy`, `@extract @cutoff`, `@extract @limit`, `@extract @breakdown`, `@extract @validation`, `@extract @extractone`, etc.

**Scenario coverage matrix** (CONTEXT.md §7 19 scenarios verbatim → see 10-RESEARCH.md lines 410-430). `bdd-scenario-reviewer` finalises count; the 19 are the minimum.

---

### `tests/bdd/steps/extract_steps.go` — godog step definitions

**Closest analog:** `tests/bdd/steps/scan_steps.go` (verbatim shape — ScanContext struct + ctx.Step regex + InitScanSteps function).

**Pattern 1 — Context struct + Init function** (analog: `tests/bdd/steps/scan_steps.go:82` + `:682`):

```go
// tests/bdd/steps/scan_steps.go:82 — pattern for ExtractContext.
type ScanContext struct {
    items    []scan.Item
    cfg      scan.Config
    warnings []scan.Warning
    err      error
}

// tests/bdd/steps/scan_steps.go:682 — pattern for InitExtractSteps.
func InitScanSteps(ctx *godog.ScenarioContext) {
    sc := &ScanContext{}
    ctx.Step(`^I have a scan items list$`, sc.iHaveAScanItemsList)
    // ... etc
}
```

For Phase 10:

```go
type ExtractContext struct {
    query   string
    choices []fuzzymatch.Choice
    opts    []fuzzymatch.ExtractOption
    hits    []fuzzymatch.Hit
    hit     fuzzymatch.Hit
    ok      bool
    err     error
}

func InitExtractSteps(ctx *godog.ScenarioContext) { ... }
```

**Pattern 2 — Wire into algorithms_steps.go's InitializeScenario** (analog: `tests/bdd/steps/algorithms_steps.go:1617`):

```go
// tests/bdd/steps/algorithms_steps.go:1586-1617 — append InitExtractSteps(ctx) at the bottom:
InitScorerSteps(ctx)         // line 1586
InitValidateSteps(ctx)       // line 1593
InitNormalisationSteps(ctx)  // line 1600
InitScanSteps(ctx)           // line 1617
InitExtractSteps(ctx)        // ← Phase 10 addition
```

**testify is permitted in BDD step files per CLAUDE.md** (`tests/bdd/` ONLY; root tests forbid it). `goleak.VerifyTestMain` in `tests/bdd/bdd_test.go` covers Extract inherently — Extract is pure-function with no goroutines (CONTEXT.md §7 scenario 19).

---

### `examples/extract-demo/main.go` + `main_test.go` + `go.mod`

**Closest analog:** `examples/scan-demo/main.go` (191 lines) + `examples/scan-demo/main_test.go` (153 lines) + `examples/scan-demo/go.mod` (4 lines).

**Pattern 1 — File header + section structure + run command** (analog: `examples/scan-demo/main.go:15-45`):

```go
// examples/scan-demo/main.go:15-45 — file-header godoc template:
//   - one-paragraph purpose
//   - bullet list of demo sections (Section 1, Section 2, Section 3)
//   - "Run with: go run ./examples/extract-demo/" footer
```

For Phase 10 per 10-RESEARCH.md plan 10-05, 4 sections (extends scan-demo's 3 sections):
1. `WithScorer + WithCutoff + WithLimit` happy path.
2. `WithAlgo` single-algorithm mode.
3. `WithBreakdown()` showing the breakdown map.
4. `ExtractOne` happy + no-match.

**Pattern 2 — Fixed-width column rendering + %.4f scores** (analog: `examples/scan-demo/main.go:62-80`):

```go
// examples/scan-demo/main.go:73-76 — verbatim pattern:
func printWarning(w scan.Warning) {
    fmt.Printf("  %-12s %-18s %-18s %-10s %-10s %.4f\n",
        w.Kind, w.NameA, w.NameB, w.GroupA, w.GroupB, w.Score)
}
```

For Phase 10's `printHit`:

```go
func printHit(h fuzzymatch.Hit) {
    fmt.Printf("  [%3d]  %-24s  %.4f\n", h.Index, h.Choice.Name, h.Score)
}
```

**Pattern 3 — DoS warning comment block at top of file** (LOAD-BEARING per EXTRACT-05). No exact analog in scan-demo (scan doesn't have a per-program DoS warning). Per Pitfall 7 in 10-RESEARCH.md, place the warning paragraph as a comment block right above the `var defaultS = ...` declaration so it's the first thing a reader sees after the section overview.

**Pattern 4 — Stdout meta-test with committed `want` constant** (analog: `examples/scan-demo/main_test.go:42-68`):

```go
// examples/scan-demo/main_test.go:42-60 — verbatim pattern:
package main

import (
    "bytes"
    "io"
    "os"
    "strconv"
    "strings"
    "testing"
)

const want = `Section 1: within-group only (default Scorer + DefaultConfig)
...`
```

Regeneration workflow: write `const want = ""` placeholder, `go test`, copy "got" lines into `want`, re-run.

**Pattern 5 — Per-example module shape** (analog: `examples/scan-demo/go.mod` verbatim 4-line shape):

```text
module github.com/axonops/fuzzymatch/examples/extract-demo

go 1.26.3

replace github.com/axonops/fuzzymatch => ../..

require github.com/axonops/fuzzymatch v0.0.0-00010101000000-000000000000

require golang.org/x/text v0.37.0 // indirect
```

---

### `docs/extract.md` (NEW — authored from scratch)

**Closest analog:** `docs/scan.md` (509 lines — Quickstart → Public API → suppression / passes → Validation → Determinism → Performance → Security considerations → FAQ).

**Pattern — Section ordering** (analog: `docs/scan.md:1-80`):

For Phase 10 per 10-RESEARCH.md Q8 (`docs/extract.md` does NOT exist at research time — A1 verified):

```markdown
# Extract / ExtractOne (one-to-many search)

[One-paragraph intro positioning Extract at the root package, contrasting with scan's sub-package.]

## Quickstart

[Two minimal examples — Extract + ExtractOne — that compile + run + appear in example_test.go.]

## Public API

[Choice, Hit, ExtractOption, WithScorer, WithAlgo, WithCutoff, WithLimit, WithBreakdown, Extract, ExtractOne table.]

## Cutoff vs Scorer threshold

[D-10 + D-11 contextual defaults table.]

## Validation surface

[Q2 framework — parameter-strict vs corpus-strict vs lenient table; errors.Join behaviour for ErrInvalidChoice.]

## Tie-breaking

[D-16 (Score desc, Index asc); D-15 duplicate-Choice acceptance; D-08 non-nil empty slice.]

## Determinism

[Sort key completeness; golden file location; PropExtract_DeterministicAcrossRuns reference.]

## Performance and worst-case complexity

[Linear in |choices| × per-pair cost; benchmark numbers; WithBreakdown delta.]

## Security considerations (DoS warning — LOAD-BEARING)

[EXTRACT-05 verbatim paragraph + consumer mitigation: cap |choices|, cap algorithm cardinality, wall-clock budget.]

## See also

[docs/scorer.md, docs/scan.md, docs/tuning.md cross-references.]
```

**Pattern note:** CONTEXT.md §1 line 26 claims docs/extract.md is "populated; not currently a scaffold" — research confirmed this is inaccurate (Q8 + A1). Plan 10-05 authors from scratch using `docs/scan.md` as the structural template.

---

### `scorer.go` / `scan/scan.go` / `algoid.go` consumption

**Extract consumes** (verified file:line):

| Symbol | File:line | Used by |
|---|---|---|
| `Scorer.Score(a, b string) float64` | `scorer.go:352-389` | Extract inner loop when `cfg.scorer != nil && !cfg.breakdown` |
| `Scorer.ScoreAndAll(a, b) (float64, map[AlgoID]float64)` | `scorer.go:588-608` | Extract inner loop when `cfg.scorer != nil && cfg.breakdown` (D-06) |
| `Scorer.Threshold() float64` | `scorer.go:447-449` | D-11 contextual-cutoff fallback when `WithScorer + no WithCutoff` |
| `Scorer.Algorithms() []ScorerAlgorithm` | `scorer.go:466-472` | `Hit.Scores` capacity hint (`len(s.Algorithms())`) when `WithScorer + WithBreakdown` |
| `dispatch[id]` array | `algoid.go:354` | Extract inner loop when `cfg.algoSet` (single-algo mode); accessed via package-internal lookup; `int(id) >= numAlgorithms \|\| dispatch[id] == nil` guard returns `ErrInvalidAlgoID` per A4 + A5 |
| `numAlgorithms` | `algoid.go:187` | `WithAlgo` bounds guard |
| `AlgoID.String() string` | `algoid.go:213` | `extract-default.json` map-key stringification + display contexts |
| `ErrInternalInvariantViolated` | `errors.go:240` | In-line completeness assertion (Q5 + A6 — NO new sentinel) |
| `ErrInvalidAlgoID` | `errors.go:124` | `WithAlgo(id)` bounds-check returns this; NOT re-declared (A5) |

**Extract does NOT consume:**
- `Scorer.Match` (D-10 — Extract uses Score + local cutoff comparison; Pitfall 1).
- `Scorer.ScoreAll` (D-06 — `ScoreAndAll` is the correct call when breakdown is needed; `ScoreAll` discards the composite which Extract needs for the cutoff filter).
- `Scorer.NormalisationOptions()` (Extract does NOT normalise; raw strings flow to `Scorer.Score` / `dispatch[id]` which handle normalisation internally — Phase 9 D-07 separate-concerns precedent).
- `Validate` (Phase 9 D-07 precedent; consumers compose Validate-then-Extract or Extract-then-Validate themselves; documented in `docs/extract.md`).

---

## Shared Patterns

### Error Handling

**Source:** `errors.go:15-35` file-header godoc + `errors.go:41-67` `ErrInvalidQGramSize` 4-section template.

**Apply to:** `errors.go` (5 new sentinels: `ErrMissingScorer`, `ErrConflictingScorer`, `ErrInvalidCutoff`, `ErrInvalidLimit`, `ErrInvalidChoice`), `extract.go` (in-line completeness assertion panic with `ErrInternalInvariantViolated`), `extract_options.go` + `extract.go` (errors.Join collect-all for empty `Choice.Name`).

**Concrete excerpt** (errors.go:41-67) — already shown above in §`errors.go` (MODIFIED). Apply verbatim with the `fuzzymatch:` package prefix.

**errors.Join collect-all** — Phase 9 D-03 / D-05 / D-06 precedent; 09-PATTERNS.md lines 308-334 has the drop-in template. Index-ascending order is implicit because the for-loop walks `choices[]` in slice order; no post-sort needed.

### Determinism

**Source:** `scorer.go:362-388` (FMA-defeating double-cast reduction in `Scorer.Score`) + `scan/scan.go:685-705` (sort.SliceStable 5-tuple) + `scan/scan.go:793-807` (`assertSortKeyComplete` in-line completeness assertion) + `algoid.go:213` (`AlgoID.String()` for stable JSON keys).

**Apply to:**
- `extract.go` sort step (Score-desc + Index-asc 2-tuple — see Pattern 5 above).
- `extract.go` in-line `assertExtractSortKeyComplete` (mirrors `scan/scan.go:793-807` — see Pattern 6).
- `extract_golden_test.go` (`AlgoID.String()` keys; no `generated_at` field; canonical envelope).
- `testdata/golden/extract-default.json` (CamelCase `scores` keys).
- `extract_property_test.go` `PropExtract_DeterministicAcrossRuns` (analog: `scorer_test.go:1032`).

**Key constraint reminder:** Extract does NO float arithmetic of its own beyond the cutoff `>=` comparison. The FMA-defeating discipline lives in `Scorer.Score` (scorer.go:386); Extract inherits transparently.

### Concurrency Safety

**Source:** `scorer.go:348-351` (per-method "safe for concurrent use" guarantee on `Score`) + `scan/scan.go:88-90` (per-struct concurrency godoc on Item).

**Apply to:** `extract.go` Extract / ExtractOne godoc + Choice + Hit struct godocs.

**Concrete excerpt** (scorer.go:348-351):

```go
// Concurrency: Score is safe for concurrent use from any number of
// goroutines on the same *Scorer without external synchronisation. The
// Scorer is immutable after NewScorer returns; this method does no
// writes to the receiver's state.
```

For Extract:

```go
// Concurrency: Extract is safe for concurrent invocation on DISJOINT
// inputs (different query / choices slices). It is a pure function: no
// goroutines, no channels, no mutexes. The Scorer (when supplied via
// WithScorer) is itself concurrent-safe (Phase 8 guarantee). The choices
// slice must not be mutated during a concurrent invocation; the
// underlying strings are read but not copied.
```

### Logging / Observability

**N/A.** Extract is a pure-function library with no logging. Consumer observes via the returned `[]Hit` and `error`.

### Authentication / Authorization

**N/A.** Extract has no identity context, no session state, no access boundaries. Consumer enforces all auth upstream.

---

## Reviewer-pattern lifts (per D-19 per-plan reviewer engagement)

CONTEXT.md §5 maps reviewers to plans. The reviewer-frontmatter discipline mirrors Phase 9 plans. Use these structural templates:

| Phase 10 plan | Mirrors Phase 9 plan | reviewers frontmatter source |
|---|---|---|
| **10-01** Foundation (errors + types + spec amendment) | **09-01** Foundation (Item / Config / Warning / Kind / errors / NormalisationOptions accessor + spec amendment) | `.planning/phases/09-collection-scan-sub-package/09-01-PLAN.md` reviewers list (api-ergonomics-reviewer, algorithm-licensing-reviewer, code-reviewer, docs-writer, user-guide-reviewer, go-quality, commit-message-reviewer with `project_no_github_issues` skip) |
| **10-02** Options + validation pipeline | **09-02 / 09-03** validation pipeline (D-03/D-05/D-06) | api-ergonomics-reviewer, code-reviewer, security-reviewer, determinism-reviewer (NaN/Inf guard), test-writer, go-quality |
| **10-03** Extract core implementation | **09-03 / 09-04 / 09-06** Check body + sort + completeness assertion | api-ergonomics-reviewer (final signature lock), algorithm-correctness-reviewer (sort + cutoff invariants), algorithm-performance-reviewer (heap-of-K decision per Q1), determinism-reviewer, security-reviewer (DoS + UTF-8), code-reviewer, go-quality |
| **10-04** ExtractOne + property + fuzz + bench | **09-04 + 09-06** benchmarks + property tests | algorithm-correctness-reviewer, algorithm-performance-reviewer, determinism-reviewer, test-writer, security-reviewer (FuzzExtract harness), code-reviewer, go-quality |
| **10-05** Golden + BDD + example + docs + finalisation | **09-06 + 09-07 + 09-08** golden + BDD + example + docs | docs-writer, user-guide-reviewer, bdd-scenario-reviewer, determinism-reviewer, security-reviewer (final DoS wording), test-writer, algorithm-performance-reviewer (bench.txt confirmation), code-reviewer, go-quality, devops |

**Skip per `project_no_github_issues`:** `issue-writer`, `issue-closer`, and `commit-message-reviewer` findings about issue references — user memory directive.

---

## No-precedent items

Three Phase 10 elements have no exact in-tree analog. The composite analogs are explicitly flagged:

### 1. `WithScorer` XOR `WithAlgo` validation pattern

**What's new:** "Exactly one of two options is required" — neither produces `ErrMissingScorer`, both produces `ErrConflictingScorer`. Closest analog is `scorer_options.go:171-176` `WithAlgorithm`'s sequential weight + AlgoID validation, but that's "both-or-neither parameters of the same option" not "exactly-one-of-two-options".

**Closest composite analog:** `scorer.go:130-200` NewScorer's validation pipeline (which checks "WithThreshold MUST be present" → `ErrMissingThreshold` at `errors.go:211`). The "MUST be present" sentinel discipline transfers; the XOR layer is new.

**Pattern recommendation per Q3 in 10-RESEARCH.md:** the XOR check fires in `Extract()`'s pre-flight gate (NOT in WithScorer/WithAlgo individually) because Go's option-time application can't see the other option. Both options write into the same `extractConfig` accumulator; Extract inspects `(cfg.scorer != nil)` and `(cfg.algoSet)` and emits the appropriate sentinel.

### 2. `Hit.Scores` single-entry map in `WithAlgo + WithBreakdown` mode

**What's new:** D-06 specifies that `WithAlgo(id) + WithBreakdown()` populates a `map[AlgoID]float64{id: score}` — a deliberately single-entry map for symmetry with `WithScorer + WithBreakdown`'s multi-entry map.

**Closest analog:** `scan/scan.go:254-263` `Warning.Scores` is always multi-entry (one entry per Scorer's algorithm) — the single-entry shape is new.

**Pattern recommendation:** allocate `make(map[AlgoID]float64, 1)` in the `WithAlgo + WithBreakdown` path explicitly. The capacity hint of 1 is the optimal allocation. Document the single-entry guarantee in `Hit.Scores` godoc + `docs/extract.md` so consumers know to expect one key when iterating in `WithAlgo` mode.

### 3. Contextual default cutoff (D-11)

**What's new:** The effective cutoff falls back to `s.Threshold()` in Scorer mode but `0.0` in Algo mode — two distinct contextual defaults driven by the option set, not by an explicit user-supplied value.

**Closest analog:** `scorer.go:447-449` `Scorer.Threshold()` is a static accessor; CONTEXT D-11 applies it at a different boundary (Extract's filter, not Scorer's Match predicate). There is no existing "contextual default driven by option-presence pattern" in the repo — `DefaultScorer` / `DefaultConfig` bake in fixed defaults; they don't dispatch on the option set.

**Pattern recommendation:** resolve the effective cutoff inside `Extract()`'s body AFTER option-validation succeeds, BEFORE the scoring loop:

```go
var effectiveCutoff float64
switch {
case cfg.cutoffSet:
    effectiveCutoff = cfg.cutoff
case cfg.scorer != nil:
    effectiveCutoff = cfg.scorer.Threshold() // D-11 Scorer fallback
default: // cfg.algoSet
    effectiveCutoff = 0.0 // D-11 Algo fallback
}
```

`cfg.cutoffSet` is the bool flag in `extractConfig` mirroring `scorer_options.go:317` `cfg.thresholdSet` (set inside `WithCutoff` per Pattern 2 above). Document the contextual default rule prominently in `Extract`'s godoc + `WithCutoff`'s godoc + `docs/extract.md` (per Pitfall 1 in 10-RESEARCH.md).

### 4. Additional flag: `WithBreakdown()` cost-recovery delta benchmark

**What's new (planning constraint, not code precedent):** the Q4 benchmark delta requirement (`BenchmarkExtract_WithoutBreakdown_Choices100` must be measurably faster than `BenchmarkExtract_WithBreakdown_Choices100`) has no precedent in `bench.txt`. Phase 8's `Scorer.ScoreAll` vs `Scorer.Score` benchmarks (`scorer_bench_test.go:84` vs `:156`) are the closest in-tree comparison. Plan 10-04 commits both numbers; `algorithm-performance-reviewer` signs off the delta in the PR description.

---

## Metadata

**Analog search scope:**
- Root pkg `.go` files: `scorer.go`, `scorer_options.go`, `validate.go`, `warn_kind.go`, `errors.go`, `algoid.go`, `tokenise.go`, `normalise.go`
- Root pkg test files: `scorer_test.go`, `scorer_internal_test.go`, `scorer_bench_test.go`, `scorer_fuzz_test.go`, `scorer_golden_test.go`, `ai_friendly_test.go`
- Sub-package `scan/`: `scan.go`, `kind.go`, `errors.go`, `validate.go`, `bucket.go`, `suppress.go`, `doc.go`, `props_test.go`, `fuzz_test.go`, `scan_golden_test.go`, `scan_bench_test.go`, `example_test.go`
- `tests/bdd/features/`: `scan.feature` (280 lines), `scorer.feature`, `validate.feature`, `suppression.feature` (277 lines)
- `tests/bdd/steps/`: `scan_steps.go` (778 lines), `algorithms_steps.go` (line ~1617 init cluster)
- `examples/`: `scan-demo/{main.go, main_test.go, go.mod}` + `scorer-composition/`
- `testdata/golden/`: `scan-default.json` (envelope shape) + `_staging/` directory
- `docs/`: `scan.md` (509 lines, full template) + `scorer.md` (341 lines) + `tuning.md:178` (existing Extract reference) + `requirements.md` §12 lines 1280-1530 (structural template for new §13)
- Top-level: `llms.txt:15` placeholder, `llms-full.txt:19` placeholder, `CHANGELOG.md` `[Unreleased]` block, `Makefile:201-204` verify-determinism (globbed)

**Files scanned:** 28 source files read in targeted ranges; 4 directories listed; every file:line citation verified by `grep` / `Read` at mapping time.

**Pattern extraction date:** 2026-05-21

**Confidence:** HIGH — every cited file:line verified at mapping time; the three no-precedent items are explicitly flagged with structural-closest composite analogs and pattern recommendations rather than asserted as direct copies.

**Verified inaccuracies in upstream context:**

- CONTEXT.md §1 line 26 claims `docs/extract.md` is "populated; not currently a scaffold" — file does not exist at mapping time; plan 10-05 authors from scratch (Q8 + A1 in 10-RESEARCH.md).
- CONTEXT.md "Existing code the planner should map" lists `scan/scan_options.go` indirectly — no such file exists; scan uses struct-based Config, not functional options. Phase 10 follows scorer_options.go's functional-options template, not scan's.
- 10-RESEARCH.md "Existing-pattern map" line 295 references `scan/validate.go` for collect-all — file exists; verified.

---

*Phase: 10 — Extract API*
*Pattern mapping: 2026-05-21*
