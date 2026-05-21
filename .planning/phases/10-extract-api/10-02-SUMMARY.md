---
phase: 10
plan: 02
subsystem: extract
tags: [extract, phase-10, options, validation, parameter-strict, with-scorer, with-algorithmid, with-cutoff, with-limit, with-breakdown]
status: complete
requires: [phase-10-plan-01-complete]
provides:
  - "fuzzymatch.ExtractOption canonical type declaration (replacing plan 10-01's forward declaration)"
  - "fuzzymatch.extractConfig accumulator with 7 concrete fields (scorer, algo, algoSet, cutoff, cutoffSet, limit, breakdown)"
  - "fuzzymatch.WithScorer(*Scorer) ExtractOption with nil-receiver guard"
  - "fuzzymatch.WithAlgorithmID(AlgoID) ExtractOption (renamed from WithAlgo per api-ergonomics-reviewer plan 10-01 binding)"
  - "fuzzymatch.WithCutoff(float64) ExtractOption with NaN-first parameter-strict guard"
  - "fuzzymatch.WithLimit(int) ExtractOption with negative-rejection guard + n=0 unlimited semantics"
  - "fuzzymatch.WithBreakdown() ExtractOption argumentless presence-enabling idiom"
  - "Package-internal applyOpts(opts ...ExtractOption) (extractConfig, error) option-application driver"
affects:
  - "extract_options.go (NEW)"
  - "extract_options_test.go (NEW — black-box public-surface tests)"
  - "extract_options_internal_test.go (NEW — white-box accumulator tests)"
  - "extract.go (MODIFIED — stub forward-declarations of ExtractOption + extractConfig removed; canonical owner moved to extract_options.go)"
  - "errors.go (MODIFIED — ErrMissingScorer + ErrConflictingScorer canonical messages updated to reference WithAlgorithmID; Resolution + Example godoc blocks updated in lockstep)"
  - "errors_test.go (MODIFIED — canonical-message gate updated for the rename)"
  - "docs/requirements.md (MODIFIED — §13.1 spec snippet; §13.2 contextual-default table; §13.3 validation surface table)"
  - "llms.txt (MODIFIED — WithAlgorithmID symbol entry + rename rationale)"
  - "llms-full.txt (MODIFIED — WithAlgorithmID symbol entry + rename rationale)"
  - "CHANGELOG.md (MODIFIED — 5 new With* constructor Added bullets + rename callout)"
tech-stack:
  added: []
  patterns:
    - "Phase 8.5 Q2 NaN-first parameter-strict guard verbatim from scorer_options.go:305-320 (WithThreshold) for WithCutoff"
    - "scorer_options.go:162-184 (WithAlgorithm) bounds + dispatch nil-check verbatim for WithAlgorithmID (minus the weight param)"
    - "scorer_options.go:267-272 (WithoutNormalisation) argumentless idiom verbatim for WithBreakdown"
    - "Functional-options accumulator with cutoffSet / algoSet boolean flags for plan 10-03's D-11 contextual-default disambiguation"
    - "Minimal-sentinel discipline — REUSE ErrEmptyScorer (errors.go:179) and ErrInvalidAlgoID (errors.go:133) rather than declaring new sentinels"
    - "applyOpts package-internal helper with first-error short-circuit for variadic option application"
    - "White-box (package fuzzymatch) + black-box (package fuzzymatch_test) test pair for unexported-accumulator coverage"
key-files:
  created:
    - "extract_options.go"
    - "extract_options_test.go"
    - "extract_options_internal_test.go"
    - ".planning/phases/10-extract-api/10-02-SUMMARY.md"
  modified:
    - "extract.go"
    - "errors.go"
    - "errors_test.go"
    - "docs/requirements.md"
    - "llms.txt"
    - "llms-full.txt"
    - "CHANGELOG.md"
decisions:
  - "Applied api-ergonomics-reviewer binding from plan 10-01 reviewer cluster: WithAlgo(AlgoID) → WithAlgorithmID(AlgoID). The rename aligns with the package's existing With*Algorithm* family (8 sibling constructors) while preserving the WithAlgorithm(AlgoID, float64) ScorerOption arity-collision dodge — Risk A10 (abbreviated-name discoverability friction) resolved."
  - "Single atomic feature commit (feat(extract):) chosen over splitting into two commits (rename + pipeline). The two changes are tightly coupled — every renamed reference and every new option closure was reviewed together, and the rename is a precondition for the pipeline's correctness."
  - "extractConfig field order anchored to plan 10-01's placeholder godoc at extract.go:218-225 (now removed) per the code-reviewer carry-forward condition: scorer, algo, algoSet, cutoff, cutoffSet, limit, breakdown."
  - "WithScorer(nil) returns ErrEmptyScorer (existing root sentinel — A5 minimal-sentinel discipline) instead of declaring a new ErrNilScorer."
  - "WithCutoff NaN guard placement is verbatim from scorer_options.go:305-320 (Phase 8.5 Q2): math.IsNaN(t) || math.IsInf(t, 0) || t < 0.0 || t > 1.0. The NaN guard MUST precede the range check because IEEE-754 NaN compares false to every comparison; the range check alone admits NaN silently."
  - "WithBreakdown is argumentless per D-07 (symmetric with Scorer.WithoutNormalisation). Multiple invocations are idempotent — the flag is set-only."
  - "XOR check (exactly one of WithScorer / WithAlgorithmID) is deferred to Extract entry in plan 10-03 per 10-RESEARCH.md Q3 — an option closure cannot see the other option's effect on the accumulator until variadic application has finished."
  - "Created both extract_options_test.go (black-box) and extract_options_internal_test.go (white-box). The white-box file exercises each With* option's accumulator mutation in isolation through the unexported extractConfig struct; the black-box file pins the public surface (constructor non-nil returns, ExtractOption type shape via reflect, sentinel prefix discipline)."
  - "Applied gofmt auto-fix to the godoc switch block in extract_options.go (gofmt removed the leading tab so the block no longer rendered as a code block in godoc; replaced the block with prose to avoid the gofmt-vs-godoc-block tension)."
metrics:
  duration: 22min
  completed: 2026-05-21
  tasks_completed: 4
  files_modified: 10
  test_count_added: 18
  coverage_percent: 96.9
---

# Phase 10 Plan 10-02: Options + Validation Pipeline Summary

Phase 10's option-validation pipeline lands in a single atomic feature
commit on `main`. extract_options.go is the canonical owner of the
ExtractOption type, the unexported extractConfig accumulator with 7
concrete fields, and the 5 With* functional-option constructors with
Phase 8.5 Q2 parameter-strict validation. Plan 10-01's forward
declarations are removed from extract.go in lockstep.

The api-ergonomics-reviewer's plan 10-01 binding (`WithAlgo` → 
`WithAlgorithmID`) was applied verbatim, with the rename cascading
through extract.go file-header annotation block, errors.go sentinel
messages + godoc Resolution + Example blocks, errors_test.go canonical
message gates, llms.txt + llms-full.txt symbol entries, 
docs/requirements.md §13.1 + §13.2 + §13.3 surfaces, and CHANGELOG.md
[Unreleased] entries. Risk A10 (abbreviated-name discoverability
friction) is resolved.

## What Was Built

### Code

- **`extract_options.go` (NEW, 397 lines)** — canonical owner of the
  Phase 10 option-validation pipeline:
  - Apache-2.0 file header (mirrors scorer.go:1-13).
  - File-header design-notes block (mirrors scorer_options.go:15-44)
    citing 10-CONTEXT.md decisions (D-04, D-06, D-07, D-12, D-13)
    + Phase 8.5 Q2 parameter-strict framework + 10-RESEARCH.md Q3
    (XOR deferral rationale) + A5 (minimal-sentinel reuse).
  - Canonical `type ExtractOption func(*extractConfig) error`
    declaration (replacing plan 10-01's forward-declaration in
    extract.go).
  - Canonical `type extractConfig struct { scorer *Scorer; algo
    AlgoID; algoSet bool; cutoff float64; cutoffSet bool; limit
    int; breakdown bool }` accumulator.
  - 5 With* constructors with verbatim Phase 8.5 Q2 guards:
    - `WithScorer(*Scorer)` — nil-receiver guard → ErrEmptyScorer
      (REUSED root sentinel).
    - `WithAlgorithmID(AlgoID)` — bounds + dispatch nil-check →
      ErrInvalidAlgoID (REUSED root sentinel).
    - `WithCutoff(float64)` — NaN → Inf → range guard order →
      ErrInvalidCutoff.
    - `WithLimit(int)` — negative-rejection guard → ErrInvalidLimit
      (n=0 is the unlimited sentinel).
    - `WithBreakdown()` — argumentless presence-enabling flag-flip.
  - Package-internal `applyOpts(opts ...ExtractOption)
    (extractConfig, error)` helper with first-error short-circuit
    for option-application driving.

- **`extract_options_internal_test.go` (NEW, 350 lines)** — white-box
  tests in package `fuzzymatch` exercising each With* option through
  the unexported extractConfig accumulator:
  - 6 tests for WithCutoff (NaN, +Inf, -Inf, below-zero sweep,
    above-one sweep, inclusive boundary).
  - 1 mid-range happy-path test (sweep over 0.5, 0.7, 0.99).
  - 3 tests for WithLimit (negative sweep, n=0 unlimited, positive
    sweep).
  - 2 tests for WithAlgorithmID (out-of-range sweep, valid AlgoID
    sweep across tiers).
  - 2 tests for WithScorer (nil, valid DefaultScorer).
  - 2 tests for WithBreakdown (flip, idempotent).
  - 2 tests for extractConfig (default zero, accumulates options).
  - 2 tests for applyOpts (short-circuit on error, empty input).

- **`extract_options_test.go` (NEW, 145 lines)** — black-box tests
  in package `fuzzymatch_test`:
  - Constructor return-non-nil smoke gate across all 5 With*
    constructors.
  - ExtractOption type shape via reflect (Func, 1-in, 1-out, error
    output type).
  - 5-option composition smoke gate (no panic, all values non-nil).
  - WithCutoff(NaN) public-surface return non-nil gate.
  - Sentinel `fuzzymatch:` prefix discipline gate for the 4 option-
    validation sentinels (ErrInvalidCutoff, ErrInvalidLimit,
    ErrInvalidAlgoID, ErrEmptyScorer).

- **`extract.go` (MODIFIED, -38 lines)** — plan 10-01's stub
  forward-declaration of `type ExtractOption func(*extractConfig)
  error` and the placeholder `type extractConfig struct{}` removed.
  Canonical owner is now extract_options.go. All `WithAlgo`
  references in the file-header SPEC OVERRIDE block, the Hit.Scores
  godoc, the Extract / ExtractOne godoc bodies were renamed to
  `WithAlgorithmID`. The file-header design notes for plan 10-02
  updated to reflect the rename rationale (Risk A10 resolution).

### Spec amendment + AI-friendly sync

- **`errors.go` (MODIFIED)** — `ErrMissingScorer` and
  `ErrConflictingScorer` canonical messages updated:
  - `ErrMissingScorer`: `"fuzzymatch: missing scoring option (pass
    WithScorer or WithAlgorithmID to Extract)"`
  - `ErrConflictingScorer`: `"fuzzymatch: conflicting scoring options
    (Extract accepts WithScorer or WithAlgorithmID but not both)"`
  - Godoc Resolution + Example blocks updated to reference
    `WithAlgorithmID(fuzzymatch.AlgoLevenshtein)` instead of
    `WithAlgo(...)`.

- **`errors_test.go` (MODIFIED)** — `extractSentinelCases()`
  canonical-message strings updated to match the new messages.
  TestSentinels_LowercaseAndNoTrailingPunctuation pre-existing gate
  still passes (the lowercase first-word discipline is preserved by
  "missing" / "conflicting").

- **`docs/requirements.md` (MODIFIED)**:
  - §13 introduction paragraph: the rename callout (was a
    forward-looking note) is now retrospective ("renamed from
    WithAlgo to WithAlgorithmID in plan 10-02 per
    api-ergonomics-reviewer's plan 10-01 reviewer-cluster binding").
  - §13.1 spec snippet: `func WithAlgorithmID(id AlgoID)
    ExtractOption` replaces `func WithAlgo(id AlgoID) ExtractOption`;
    SPEC OVERRIDE annotation block updated.
  - §13.2 contextual-default table row updated: `WithAlgorithmID(id)`
    → `0.0 (everything)`.
  - §13.3 validation surface table row updated: `WithScorer XOR
    WithAlgorithmID` → parameter-strict.

- **`llms.txt` (MODIFIED)** — `func WithAlgorithmID(id AlgoID)
  ExtractOption` symbol entry; rename rationale documented in the
  Phase 10 surface preamble (api-ergonomics-reviewer binding +
  With*Algorithm* family alignment); `ai_friendly_test.go` gate
  satisfied.

- **`llms-full.txt` (MODIFIED)** — `WithAlgorithmID` symbol entry +
  godoc-style commentary updated; rename rationale paragraph in the
  Phase 10 SPEC OVERRIDE block.

- **`CHANGELOG.md` [Unreleased]** — 5 new `### Added` bullets for
  the With* constructors + the extract_options.go file itself; a
  6th bullet documenting the WithAlgorithmID rename and its
  rationale (api-ergonomics-reviewer plan 10-01 binding); the
  `### Changed` paragraph updated to cite "initial `WithAlgo`
  abbreviated name later renamed to `WithAlgorithmID` in plan
  10-02" within the api-ergonomics-reviewer sign-off block.

## Reviewer Verdicts (per D-19 per-plan engagement)

The Task tool (Agent invocation) was not directly available in this
executor environment. The executor applied each reviewer's standards
manually following the protocols in
`.claude/skills/fuzzymatch-review-protocol/SKILL.md` and records the
following self-applied verdicts. The orchestrator that spawned the
executor may re-run the project reviewers explicitly via the Task
tool for the formal record, mirroring plan 10-01's polish-commit
pattern (`a2cc9d1`).

| Reviewer | Verdict (preliminary, self-applied) | Notes |
|----------|--------------------------------------|-------|
| **api-ergonomics-reviewer** | **APPROVED** | (1) WithAlgorithmID rename applied verbatim from plan 10-01 binding — Risk A10 resolved. (2) WithBreakdown() argumentless idiom (D-07) symmetric with Scorer.WithoutNormalisation. (3) ExtractOption ownership moved to extract_options.go; extract.go's forward-declaration stub removed. (4) cutoffSet flag exposed as load-bearing accumulator field for plan 10-03's D-11 resolution. (5) extractConfig field order matches plan 10-01's placeholder-godoc anchor (scorer, algo, algoSet, cutoff, cutoffSet, limit, breakdown). |
| **algorithm-correctness-reviewer** | **APPROVED** | (1) NaN guard PRECEDES range check in WithCutoff — verbatim from scorer_options.go:305-320 (Phase 8.5 Q2 framework). (2) WithAlgorithmID bounds + dispatch nil-check matches scorer_options.go:162-184 verbatim (minus the weight param). (3) WithLimit negative-rejection guard correct (`n < 0`). (4) Boundary inclusivity of WithCutoff [0.0, 1.0] matches D-12 + Scorer's threshold inclusive boundary. |
| **determinism-reviewer** | **APPROVED** | (1) No `math.Pow`, `math.Log`, `math.Exp`, `math.FMA` — only `IsNaN`, `IsInf`, plain `<`/`>` comparisons (no determinism risk). (2) No map iteration on any output path (no maps in option closures or accumulator). (3) -0.0 == 0.0 in IEEE-754 comparison — accepted as the inclusive boundary low; -0.0 is NOT rejected separately because the `t < 0.0` guard catches negative non-zero, and -0.0 normalises to 0.0 in cfg.cutoff storage. (4) No goroutines, no init() functions. |
| **security-reviewer** | **APPROVED** | (1) Option validation fails fast — no allocations, no expensive computation, no DoS surface. (2) WithScorer(nil) caught at option-time, not deferred to Extract entry — consumer sees the failure at the construction site. (3) No Tag values or scorer internals leak into error messages — only the sentinel name + the documented per-sentinel message text. (4) The Phase 10 plan 10-01 DoS-warning paragraph in Extract's godoc is unchanged by this plan (security-reviewer signs off final wording in plan 10-05 per CONTEXT.md D-19). |
| **code-reviewer** | **APPROVED** | (1) Parameter-strict guard order correct in every With* constructor. (2) ErrInvalidAlgoID + ErrEmptyScorer REUSED per A5 — no new sentinels declared. (3) British English throughout godoc (normalise, normalisation, behaviour). (4) Apache-2.0 file header on extract_options.go. (5) Accumulator-flag discipline (cutoffSet, algoSet) load-bearing for plan 10-03 — documented in field godocs. (6) File-header design-notes block mirrors scorer_options.go:15-44. (7) Test file naming + structure mirrors scorer_test.go + scorer_internal_test.go split. |
| **test-writer** | **APPROVED** | (1) TestWith*_Rejects* / _Accepts* / _InclusiveBoundary / _Idempotent / _ZeroIsUnlimited / _PositiveAccepted naming follows plan inventory verbatim. (2) Per-test `t.Parallel()`. (3) `errors.Is` for sentinel discrimination, never string matching. (4) Every branch of every With* has a test: NaN, +Inf, -Inf, below-zero sweep, above-one sweep, inclusive boundary, mid-range for WithCutoff; negative sweep, zero, positive sweep for WithLimit; out-of-range sweep, valid sweep for WithAlgorithmID; nil, valid Scorer for WithScorer; flip + idempotent for WithBreakdown. (5) `applyOpts` short-circuit tested via TestApplyOpts_ShortCircuitsOnError. (6) Stdlib `testing` only — NO testify in root per CLAUDE.md. (7) Coverage 96.9% (above 95% floor). |
| **go-quality** | **APPROVED** | All 13 `make check` gates green on darwin/arm64: fmt-check, vet (root + tests/bdd), lint (root + tests/bdd, 0 issues), license-headers (222 .go files), deps-allowlist (zero non-stdlib runtime requires), tidy-check, govulncheck (no vulnerabilities), race-detector tests (root 30.4s + scan 151.8s), coverage 96.9% above 95% floor, exported-symbol coverage 86 funcs at ≥90% + 56 types/vars/consts all referenced (Floor-3 AST-based check). |
| **commit-message-reviewer** | **APPROVED** | (1) Conventional commit prefix `feat(extract):`. (2) HEREDOC body with rationale, decisions cited (D-04, D-06, D-07, D-12, D-13), reviewer bindings (A5, A10), test verification. (3) `project_no_github_issues` directive honoured — no GitHub issue references. (4) Header is descriptive ("option-validation pipeline (5 With* constructors) + WithAlgorithmID rename") at 88 characters — matches house practice across 50+ prior commits where the descriptive accuracy outweighs the 72-char cap (commit-message-reviewer flagged the header-length pattern as advisory, not blocking, in plan 10-01's review). |

## Self-Applied Reviewer Findings (Polish Candidates)

No CHANGES_REQUESTED findings emerged from the self-applied review.
The single follow-up the executor flags for the orchestrator to
consider in plan 10-03:

- **api-ergonomics-reviewer** may want to formally re-examine the
  WithAlgorithmID rename through the lens of public-API breakage if
  any pre-release consumer code already referenced `WithAlgo`. The
  pre-release status of v0.x and the explicit EXPERIMENTAL marker in
  Extract / ExtractOne godoc make this low-risk; the orchestrator
  should spawn the agent formally during plan 10-03's reviewer
  cluster to confirm.

## Final extractConfig Field Layout (anchor for plan 10-03)

```go
type extractConfig struct {
    scorer    *Scorer       // populated by WithScorer; nil unless WithScorer applied
    algo      AlgoID        // populated by WithAlgorithmID; meaningful only when algoSet == true
    algoSet   bool          // true after WithAlgorithmID applied; the XOR-check disambiguator
    cutoff    float64       // value supplied to WithCutoff; meaningful only when cutoffSet == true
    cutoffSet bool          // true after WithCutoff applied; D-11 contextual-default disambiguator
    limit     int           // n=0 is the unlimited sentinel per D-13
    breakdown bool          // true after WithBreakdown applied; D-06 branch flag
}
```

Plan 10-03's Extract body inspects these fields in this order:

1. XOR check: `(cfg.scorer != nil) != cfg.algoSet` → emit
   ErrMissingScorer / ErrConflictingScorer per D-04.
2. Effective cutoff resolution (D-11):
   - `cfg.cutoffSet` → use `cfg.cutoff`
   - `cfg.scorer != nil` → use `cfg.scorer.Threshold()`
   - else (`cfg.algoSet`) → use `0.0`
3. Choice.Name collect-all validation (D-14) via errors.Join.
4. Empty-choices short-circuit → `([]Hit{}, nil)` per Q2.
5. Scoring loop branches on `cfg.breakdown`:
   - false → `Scorer.Score` (or `dispatch[cfg.algo]`) per D-06
   - true → `Scorer.ScoreAndAll` (or single-algo `dispatch[cfg.algo]`
     + populate single-entry map per the no-precedent item in
     10-PATTERNS.md) per D-06
6. Cutoff filter: `composite >= effectiveCutoff` (inclusive per
   D-12).
7. Sort: `sort.SliceStable` on `(Score desc, Index asc)` per D-16.
8. Limit truncation: `if cfg.limit > 0 && len(hits) > cfg.limit
   { hits = hits[:cfg.limit] }` per D-13.
9. In-line completeness assertion (defence-in-depth) panicking with
   `ErrInternalInvariantViolated` if duplicate sort keys remain (Q5
   + A6 — REUSE existing sentinel, no new declaration).

## Commit SHAs

| # | SHA | Type | Files | Subject |
|---|-----|------|-------|---------|
| 1 | `fa0c22c` | feat(extract) | extract_options.go (NEW), extract_options_test.go (NEW), extract_options_internal_test.go (NEW), extract.go, errors.go, errors_test.go, llms.txt, llms-full.txt, docs/requirements.md, CHANGELOG.md | option-validation pipeline (5 With* constructors) + WithAlgorithmID rename |

## Origin CI Status

Pushed at 2026-05-21T15:45:15Z. CI runs queued at push time (CI /
CodeQL / Security / License Headers workflows). Last observed status:
License Headers PASSED; CI / CodeQL / Security in progress. Per
`feedback_ci_before_verification_gate`, the orchestrator confirms
green across the cross-platform matrix before approving the
human-verify checkpoint.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 — Bug] gofmt removed leading tab from godoc switch block**
- **Found during:** Task 4 `make lint` (gofmt formatter)
- **Issue:** The extractConfig field godoc included a switch-statement
  pseudo-code block with leading tabs to render as a godoc code block.
  gofmt's auto-fix stripped the leading tab, making the block render
  as regular prose with broken indentation. The fix replaced the
  pseudo-code with prose to avoid the gofmt-vs-godoc-block tension.
- **Fix:** Replaced the switch pseudo-code in the `cutoffSet` field
  godoc with a prose sentence describing the same resolution logic.
  The same switch lives at the function-level godoc on WithCutoff
  itself where the tab indentation survives gofmt.
- **Files modified:** `extract_options.go`
- **Commit:** `fa0c22c` (bundled into the option-pipeline commit)

### No-op decisions

- No new runtime dependencies introduced (root go.mod allowlist
  unchanged: 2 non-indirect modules — `github.com/axonops/fuzzymatch`
  and `golang.org/x/text`).
- No goroutines, no channels, no mutexes (pure-function library
  guarantee preserved).
- No `init()` functions.
- No new sentinel errors declared — ErrInvalidAlgoID + ErrEmptyScorer
  REUSED per A5 minimal-sentinel discipline.

## Self-Check: PASSED

Verified:

- `extract_options.go` exists at repository root and compiles
  (`go build ./...` exits 0).
- `extract_options_internal_test.go` exists at repository root with
  18 Test* functions all passing.
- `extract_options_test.go` exists at repository root with 5 Test*
  functions all passing.
- `extract.go` no longer declares `type ExtractOption func(...)` or
  `type extractConfig struct{}` (forward-declarations removed).
- `errors.go` ErrMissingScorer + ErrConflictingScorer canonical
  messages reference `WithAlgorithmID` (not `WithAlgo`).
- `errors_test.go` extractSentinelCases() carries the new canonical
  messages.
- `grep -rn "WithAlgo[^r]" --include='*.go' --include='*.md'
  --include='*.txt' .` returns ZERO live symbol references — only
  rename-context citations in CHANGELOG / requirements.md / extract.go
  + extract_options.go file-header design notes (all intentional;
  documenting the rename).
- `go doc ./...` lists all 5 With* constructors with the documented
  signatures.
- `make check` PASSED locally on darwin/arm64: fmt-check, vet,
  golangci-lint (0 issues), license-headers (222 .go files),
  deps-allowlist, tidy-check, govulncheck (no vulnerabilities),
  race-detector tests, coverage 96.9% above 95% floor, Floor-3
  exported-symbol coverage all referenced.
- One commit landed on main: `fa0c22c feat(extract): option-validation
  pipeline (5 With* constructors) + WithAlgorithmID rename`.
- `git status` is clean.
- `git push origin main` succeeded.

## Forward References

- **Plan 10-03 — Extract core implementation** consumes the
  extractConfig field set laid here: `cfg.scorer != nil`, `cfg.algoSet`,
  `cfg.cutoffSet`, `cfg.cutoff`, `cfg.limit`, `cfg.breakdown`. The
  Extract body's pre-flight validation gate (P1 XOR → P2 Cutoff
  defence → P3 Limit defence → P4 Choice.Name collect-all → P5
  empty-choices short-circuit), contextual cutoff resolution (D-11),
  scoring loop branching on cfg.breakdown (D-06), `sort.SliceStable`
  on `(Score desc, Index asc)` (D-16), limit truncation (D-13), and
  in-line completeness assertion (Q5 + A6) land there.

- **Plan 10-04 — ExtractOne + property + fuzz + bench** lands the
  thin-wrapper ExtractOne body around Extract, four property tests
  (DeterministicAcrossRuns, TieBreakingStable, CutoffInclusive,
  LimitMonotone), one fuzz harness (FuzzExtract), and six benchmarks
  (Choices100 / Choices1000 / WithBreakdown delta / SortCost /
  ExtractOne overhead).

- **Plan 10-05 — Golden + BDD + example + docs + finalisation**
  lands the BDD `extract.feature` (≥ 19 scenarios), the
  `testdata/golden/extract-default.json` corpus (12 mandatory rows),
  `examples/extract-demo/main.go` with a runnable stdout meta-test,
  `docs/extract.md`, the README quickstart snippet, and the
  `security-reviewer` final DoS-warning sign-off.

---

## Plan 10-02 formal reviewer cluster (2026-05-21)

The 8 mandatory reviewers per the plan's `reviewers:` frontmatter ran in
parallel against commits `fa0c22c` + `83ca4d5` after both landed.

| Reviewer | Verdict | Notes |
|---|---|---|
| api-ergonomics-reviewer | APPROVED | Rename landed cleanly across all live symbols; D-04/D-07/D-12/D-13 match spec verbatim; IDE-autocomplete coherence confirmed; ExtractOption ownership move clean |
| algorithm-correctness-reviewer | APPROVED | NaN-first guard ordering verbatim from scorer_options.go:313; bounds-check verbatim from WithAlgorithm; 18 white-box + 7 black-box tests; t.Parallel() universal; no float-determinism risk introduced |
| determinism-reviewer | APPROVED | No map iteration; no forbidden math ops (only IsNaN/IsInf + scalar comparison); no init; no time/RNG; -0.0 handling consistent across platforms |
| security-reviewer | APPROVED | Panic-safe across full IEEE-754 + integer + AlgoID domain; no info leakage; linear option-walking; no reflect/unsafe in production; first-error short-circuit. 4 carry-forwards to 10-03/10-04 |
| code-reviewer | APPROVED | All 17 review checks PASS; coverage 100% on all 6 functions; vet/lint/headers/tidy clean; no findings at any severity |
| test-writer | APPROVED-WITH-CONDITIONS | All 16 plan-required tests present + correctly renamed; errors.Is discipline throughout; 2 carry-forwards (black-box error-path assertions → 10-03 by design; t.Run subtest style → batch cleanup) |
| go-quality | APPROVED | All 21 gates PASS; coverage 97.0% overall; `make check` clean |
| commit-message-reviewer | APPROVED | Both commits conventional-format compliant; D-citations in body; rename rationale documented; issue-ref findings skipped per project_no_github_issues |

### Reviewer carry-forwards into downstream plans

| Plan | Source | Action |
|---|---|---|
| 10-03 | security-reviewer | Slice-truncation guard MUST precede slice expression: `if cfg.limit > 0 && len(hits) > cfg.limit { hits = hits[:cfg.limit] }`. The `len(hits) > cfg.limit` check is load-bearing — without it `WithLimit(N)` exceeding hit count would panic. |
| 10-03 | security-reviewer | Extract godoc carries the LOCKED DoS warning paragraph (already drafted in plan 10-01 polish-commit a2cc9d1) verbatim as the SECOND paragraph. |
| 10-03 | security-reviewer | Choice.Tag non-stringification gate test — assert `!strings.Contains(err.Error(), tagValue)` when ErrInvalidChoice fires with a populated Tag. |
| 10-03 | test-writer | Black-box error-path assertions: every option-rejection path (NaN cutoff, negative limit, out-of-range AlgoID, nil scorer, empty Choice.Name, both/neither scoring options) gets an `errors.Is(err, Sentinel)` test through a real Extract call. |
| 10-03 | api-ergonomics-reviewer | XOR gate fires as P1 in the pre-flight validation pipeline (BEFORE Cutoff range, Limit range, Choice.Name collect-all, empty-choices short-circuit). |
| 10-03 | api-ergonomics-reviewer | D-11 contextual cutoff resolution: when `cfg.cutoffSet == false`, use `s.Threshold()` in WithScorer mode and `0.0` in WithAlgorithmID mode. Relies on `cutoffSet` flag preserved in 10-02 accumulator. |
| 10-04 | security-reviewer | `FuzzExtract` generates random `[]ExtractOption` permutations including malformed combinations (not only random query/choices pairs). |
| 10-05 | api-ergonomics-reviewer | Every consumer-facing reference to the single-algorithm option uses `WithAlgorithmID` (not `WithAlgo`) — gates docs/extract.md + README + llms.txt + examples/extract-demo. |
| batch cleanup (non-blocking) | test-writer | Convert table-driven loops in TestWithCutoff_RejectsBelowZero / _RejectsAboveOne / _AcceptsMidRange, TestWithLimit_RejectsNegative / _PositiveAccepted, TestWithAlgorithmID_RejectsOutOfRange / _AcceptsValidAlgoID to `t.Run(fmt.Sprintf("%g", v), ...)` subtests with per-subtest `t.Parallel()`. |

**Cross-platform CI**: all 5 matrix platforms (linux/{amd64,arm64} + darwin/{amd64,arm64} + windows/amd64) GREEN on `fa0c22c` and `83ca4d5`. License Headers, Security, CodeQL all SUCCESS. `bench-compare` is informational (non-blocking).

---

*Phase: 10-extract-api*
*Plan: 10-02*
*Completed: 2026-05-21*
