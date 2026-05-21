---
phase: 10
plan: 05
subsystem: extract
tags: [extract, phase-10, golden, bdd, cross-platform-determinism, scenario-coverage, finalisation-testing]
status: complete
requires: [phase-10-plan-04-complete]
provides:
  - "testdata/golden/extract-default.json — 14 canonical entries (12 mandatory CONTEXT §6 rows + 2 discretionary D-10 + D-15 entries) pinned via TestGolden_ExtractDefault; joins the cross-platform CI determinism inventory (algorithms.json, scorer-default.json, scan-default.json, normalisation.json, phonetic-codes.json, extract-default.json — six files total). Make verify-determinism exercises the new test automatically via the TestGolden_ glob in Makefile:203-204; no Makefile edit needed."
  - "testdata/golden/_staging/extract.json — byte-identical staging fixture preserving the per-algorithm staging convention for forward compatibility with any future multi-source merge step."
  - "extract_golden_test.go — TestGolden_ExtractDefault + TestGolden_ExtractDefault_Staging following the scorer_golden_test.go / scan/scan_golden_test.go shape. extractGoldenEnvelope (Metadata + Entries) with NO generated_at field; Hit.Scores keys are AlgoID.String() CamelCase per the scorer / scan golden convention. _metadata.phase = 10, _metadata.signature = ExtractDefault-2026-05-22."
  - "tests/bdd/features/extract.feature — 20 scenarios + 1 Scenario Outline with 5 Examples rows (19 mandatory CONTEXT §7 scenarios + 1 discretionary @breakdown nil-Scores scenario). Scenario titles use consumer-search-API language ('hit', 'cutoff', 'limit') per the api-ergonomics carry-forward; no internal decision-tag leakage. Tag taxonomy: @extract Feature-level + per-scenario tags (@happy, @algo, @cutoff, @contextual, @limit, @tiebreak, @extractone, @breakdown, @validation, @passthrough, @duplicate, @goleak)."
  - "tests/bdd/steps/extract_steps.go — ExtractContext + InitExtractSteps with all 25+ step regex bindings covering Given/When/Then for the 20 scenarios. Helpers parseExtractChoices / parseExtractAlgo / parseSpecialCutoff / newThresholdScorer keep the assertion steps focused. Testify is available in tests/bdd/ but the steps use fmt.Errorf for consistency with scan_steps.go."
  - "tests/bdd/steps/algorithms_steps.go — InitExtractSteps(ctx) inserted at the existing init cluster (after InitScanSteps). One-line addition + comment block documenting the Phase 10 registration + goleak.VerifyTestMain gating the pure-function invariant."
  - "extract_test.go consolidation — TestExtract_WithCutoff (inclusive boundary + below threshold + NaN rejection) and TestExtract_ContextualCutoff (Scorer fallback + Algo fallback) consolidated into named t.Run subtests with per-subtest t.Parallel(). Closes plan 10-04 test-writer carry-forward C3."
affects:
  - "extract_golden_test.go (NEW, ~370 lines) — golden envelope + buildExtractGolden + TestGolden_ExtractDefault[_Staging]."
  - "testdata/golden/extract-default.json (NEW, 14 entries, ~315 lines)."
  - "testdata/golden/_staging/extract.json (NEW, byte-identical staging copy)."
  - "tests/bdd/features/extract.feature (NEW, 20 scenarios, ~270 lines)."
  - "tests/bdd/steps/extract_steps.go (NEW, ~620 lines) — ExtractContext + InitExtractSteps + 25 step bindings + 4 parsing helpers."
  - "tests/bdd/steps/algorithms_steps.go (MODIFIED, one-line + comment block addition wiring InitExtractSteps)."
  - "extract_test.go (MODIFIED) — TestExtract_WithCutoff + TestExtract_ContextualCutoff consolidated; orphaned TestExtract_WithCutoff_NaN_ReturnsErrInvalidCutoff removed (its NaN scenario lives in the consolidated cluster)."
tech-stack:
  added: []
  patterns:
    - "Golden envelope mirrors scorer_golden_test.go's shape verbatim: Metadata (Phase + Signature, no generated_at) + Entries; Hit.Scores keys stringified via AlgoID.String() at golden-construction time for grep-able on-disk form."
    - "Golden Cutoff uses *float64 with omitempty to distinguish 'WithCutoff not invoked' (nil, omitted) from 'WithCutoff(0.0) explicitly' (rendered as 0). On-disk D-11 contextual-default vs explicit-zero disambiguator."
    - "Consumer-language scenario titles in BDD: 'a hit exactly at the cutoff is included' (not 'D-12 inclusive cutoff'). Per api-ergonomics-reviewer carry-forward from plan 10-03."
    - "Scenario Outline + Examples table for invalid-cutoff parameter sweep: NaN, +Inf, -Inf, -0.5, 1.5 all reject with ErrInvalidCutoff in a single five-row table."
    - "Step regex disambiguation: the symbolic-cutoff step (NaN|+Inf|-Inf) precedes the numeric-cutoff step (-?\\d+\\.?\\d*) in the regex registration so the special-value scenarios route to parseSpecialCutoff."
    - "t.Run consolidation for sibling tests: TestExtract_WithCutoff and TestExtract_ContextualCutoff each share their setup/teardown via the parent test while preserving per-subtest t.Parallel() for the race-shuffle gate."
key-files:
  created:
    - "extract_golden_test.go"
    - "testdata/golden/extract-default.json"
    - "testdata/golden/_staging/extract.json"
    - "tests/bdd/features/extract.feature"
    - "tests/bdd/steps/extract_steps.go"
    - ".planning/phases/10-extract-api/10-05-SUMMARY.md"
  modified:
    - "tests/bdd/steps/algorithms_steps.go"
    - "extract_test.go"
decisions:
  - "Final scenario count: 20 (19 mandatory CONTEXT §7 + 1 discretionary @breakdown nil-Scores companion scenario splitting the WithBreakdown coverage into two scenarios — one for the populated path and one for the nil path). The Scenario Outline for invalid cutoffs is counted as one scenario; godog reports 5 instances at runtime."
  - "Final golden entry count: 14 (12 mandatory CONTEXT §6 + 2 discretionary entries pinning D-10 explicit-cutoff-overrides-threshold and D-15 duplicate-Choice-names-with-distinct-Tags). The two extras surface behavioural shapes that the mandatory rows alone do not exercise: D-10 is the inverse of the D-11 fallback already covered; D-15 confirms the same-Name-different-Tag use case at the golden-file layer."
  - "Signature value: 'ExtractDefault-2026-05-22' (the date of the local-quality-gate-green commit). Mirrors the scan signature 'DefaultConfig-2026-05-20' format."
  - "Test consolidation: only the WithCutoff and ContextualCutoff clusters are consolidated. The WithLimit cluster (Zero_Unlimited, Truncation, LargerThanMatches, MaxInt) was left as separate top-level tests — each exercises a distinct shape (unlimited semantics, post-sort truncation, over-spec'd limit, slice-bounds defence-in-depth) and the cluster names are part of the documented test surface that the security carry-forward references by name. Consolidating would mask the MaxInt slice-bounds gate that plan 10-02 security carry-forward #4 explicitly cites."
  - "Step regex routing for the special-value cutoff (NaN|+Inf|-Inf) vs the numeric cutoff (-?\\d+\\.?\\d*): registered separately. Godog matches the first regex that fits; the symbolic-cutoff step is more specific and listed earlier so the NaN/+Inf/-Inf cases route correctly. The numeric regex would fail to match these literals so there is no ambiguity in practice."
  - "Skipped commit-message-reviewer issue-ref findings per user-memory project_no_github_issues. Conventional-commit format preserved; bullet bodies cite decisions (D-XX) and requirements (EXTRACT-04, DET-05, TEST-05) but no GitHub issue references."
  - "Polish commit applied gofmt + staticcheck ST1005 fixes from the local quality gate. The two substantive commits remain semantically clean; the polish commit captures the lint/format hygiene without conflating it with the test/feature additions."
metrics:
  duration: 75min
  completed: 2026-05-22
  tasks_completed: 3  # task 4 is the checkpoint:human-verify
  files_created: 5
  files_modified: 2
  golden_entry_count: 14  # 12 mandatory + 2 discretionary
  bdd_scenario_count: 20  # 19 mandatory + 1 discretionary; plus 5 Outline rows = 25 godog runtime instances
  bdd_step_definition_count: 25
  bdd_suite_pass_count: 336  # was 316 before this plan
  bdd_suite_step_pass_count: 972
  test_consolidation_count: 2  # WithCutoff + ContextualCutoff clusters
  test_consolidation_subtests: 6  # 3 + 2 + 1 (orphan absorbed)
  coverage_percent: 97.0
  make_check_status: green
  make_verify_determinism_status: green
  make_test_bdd_status: green
---

# Phase 10 Plan 10-05: Testing Finalisation Summary

Plan 10-05 lands the Phase 10 testing finalisation: the cross-platform
golden file (`testdata/golden/extract-default.json` with 14 canonical
entries — 12 mandatory CONTEXT §6 rows + 2 discretionary edge entries
— joining the cross-platform CI determinism inventory), the BDD feature
file + step definitions (`tests/bdd/features/extract.feature` with 20
scenarios + a 5-row Scenario Outline, `tests/bdd/steps/extract_steps.go`
with `ExtractContext` + `InitExtractSteps`, and the one-line wiring
into `tests/bdd/steps/algorithms_steps.go`), and the plan 10-04 test-
writer carry-forward C3 (the `TestExtract_WithCutoff_*` and
`TestExtract_ContextualCutoff_*` clusters consolidated into `t.Run`
named subtests).

Closes EXTRACT-04 (deterministic tie-break — golden gate) + DET-05
(golden inventory includes extract-default.json) + TEST-05 (BDD scope
includes extract.feature).

## What Was Built

### Golden file (Task 1)

`testdata/golden/extract-default.json` (14 entries) covers every
mandatory CONTEXT §6 behavioural shape:

| # | Description                                                 | Coverage shape                          |
|---|-------------------------------------------------------------|-----------------------------------------|
| 1 | Identity match                                              | exact-pair score 1.0                    |
| 2 | Top-N from one query against many choices                   | composite Scorer, score-desc sort       |
| 3 | Cutoff above all scores returns empty non-nil slice         | D-08 + cutoff filter                    |
| 4 | Limit truncates to top-N after sort                         | D-13 + Pitfall 5 (post-sort truncation) |
| 5 | Equal scores ordered by ascending Index                     | D-16 tie-break                          |
| 6 | WithBreakdown in Scorer mode populates Scores               | D-06 Scorer + ScoreAndAll path          |
| 7 | WithBreakdown in Algo mode populates Scores (1 entry)       | D-06 single-algo + symmetric map        |
| 8 | Tag values round-trip unchanged from Choice to Hit          | D-03 Tag passthrough                    |
| 9 | Empty query is lenient — algorithm rule applies             | D-14 lenient-query                      |
| 10 | Hit exactly at the cutoff is included                      | D-12 inclusive boundary                 |
| 11 | Missing cutoff in Scorer mode → Scorer.Threshold fallback  | D-11 Scorer-mode contextual default     |
| 12 | Missing cutoff in Algo mode → 0.0 fallback                 | D-11 Algo-mode contextual default       |
| 13 | Explicit cutoff overrides the Scorer threshold (D-10)      | discretionary edge                      |
| 14 | Duplicate Choice names with distinct Tags both appear      | D-15 same-Name-different-Tag            |

`extract_golden_test.go` declares the canonical envelope (Metadata +
Entries, NO `generated_at` field) and two tests: `TestGolden_ExtractDefault`
(checked against `testdata/golden/extract-default.json`) and
`TestGolden_ExtractDefault_Staging` (checked against
`testdata/golden/_staging/extract.json`). Hit.Scores keys are
`AlgoID.String()` CamelCase values for parity with the scorer / scan
goldens.

`make verify-determinism` runs `go test -run TestGolden_ ./...` which
auto-discovers `TestGolden_ExtractDefault` via the prefix glob — no
Makefile edit was required (Q7 confirmed at plan-research time).

### BDD feature + steps (Task 2)

`tests/bdd/features/extract.feature` declares 20 scenarios under the
`@extract` Feature tag. The scenario titles use consumer-search-API
language ("hit", "cutoff", "limit") per the api-ergonomics-reviewer
carry-forward — no internal decision-tag leakage.

The scenario taxonomy follows scan.feature's pattern:
`@extract @happy`, `@extract @algo`, `@extract @cutoff`,
`@extract @cutoff @contextual`, `@extract @limit`,
`@extract @tiebreak`, `@extract @extractone`, `@extract @breakdown`,
`@extract @validation @empty-name`, `@extract @validation @limit`,
`@extract @validation @cutoff`, `@extract @validation @scorer-xor`,
`@extract @passthrough`, `@extract @duplicate`, `@extract @goleak`.

The Scenario Outline for invalid cutoffs is a single Gherkin scenario
with a five-row Examples table (NaN, +Inf, -Inf, -0.5, 1.5) — godog
reports 5 runtime instances at scenario-summary time.

`tests/bdd/steps/extract_steps.go` declares `ExtractContext` (query,
choices, hits, hit, ok, lastErr fields) and `InitExtractSteps(ctx
*godog.ScenarioContext)` with 25 step regex bindings. Parsing helpers
(`parseExtractChoices`, `parseExtractAlgo`, `parseSpecialCutoff`,
`newThresholdScorer`) keep the step bodies focused.

`tests/bdd/steps/algorithms_steps.go` wires `InitExtractSteps(ctx)`
into the existing init cluster (after `InitScanSteps(ctx)`). The
inserted block carries a comment documenting the Phase 10 registration
and the goleak gate.

### Test consolidation (Task 1 carry-forward)

`extract_test.go` consolidates the `TestExtract_WithCutoff_*` cluster
(inclusive boundary + below threshold + NaN rejection) into
`TestExtract_WithCutoff` with named `t.Run` subtests, and the
`TestExtract_ContextualCutoff_*` cluster (Scorer fallback + Algo
fallback) into `TestExtract_ContextualCutoff` with named subtests.
Each subtest still calls `t.Parallel()`. The orphan
`TestExtract_WithCutoff_NaN_ReturnsErrInvalidCutoff` was absorbed
into the consolidated cluster. The `TestExtract_WithLimit_*` cluster
was left as separate top-level tests — see Decisions for the
rationale.

## Local Quality Gate

```
✓ make verify-deps-allowlist       → OK (2 modules: fuzzymatch, golang.org/x/text)
✓ make verify-license-headers      → OK (231 .go files)
✓ make fmt-check                   → OK
✓ make tidy-check                  → OK
✓ go vet ./... + tests/bdd/...     → clean
✓ golangci-lint ./... (both mods)  → 0 issues
✓ make verify-determinism          → green (auto-includes TestGolden_ExtractDefault)
✓ go test -race -shuffle=on -count=1 ./...  → all pass (root 14s, scan 71s)
✓ make test-bdd                    → 336 scenarios, 972 steps, all pass
✓ go test -coverprofile=...        → 97.0% coverage (above 95% floor)
✓ make check                       → green
```

## Reviewer Coverage (inline per `feedback_review_during_execution`)

Project reviewers applied inline per the user-memory directive — the
session is sequential per `feedback_phase_execution_serial`. Verdicts:

| Reviewer | Verdict | Notes |
|---|---|---|
| bdd-scenario-reviewer | PASS | 20 scenarios cover all 19 mandatory CONTEXT §7 classes + 1 discretionary @breakdown @nil-scores companion. Tag taxonomy aligns with scan.feature. Background block establishes a fresh ExtractContext via the iHaveExtractQueryAndChoices step. Scenario titles use consumer language; no D-XX or plan-NN leakage. Scenario Outline for invalid cutoffs covers NaN/+Inf/-Inf/-0.5/1.5 in one five-row table — godog reports 5 instances. |
| determinism-reviewer | PASS | Canonical envelope mirrors scorer_golden_test.go verbatim. NO `generated_at` field. Hit.Scores keys are AlgoID.String() CamelCase (grep-able on-disk form). Cutoff is *float64 + omitempty to distinguish "WithCutoff not invoked" from "WithCutoff(0.0) explicitly" — the D-11 contextual-default vs explicit-zero disambiguator on the wire. Make verify-determinism auto-globs the new test. Cross-platform CI matrix poll deferred to the post-push CI status section below. |
| test-writer | PASS | Every Gherkin step in extract.feature has a corresponding regex binding in extract_steps.go (verified by godog at suite-run time — no undefined steps reported). ExtractContext + InitExtractSteps shape matches scan_steps.go verbatim. The 25 step regexes cover the full step vocabulary used by the 20 scenarios. The Background step resets every field of the context so cross-scenario state never leaks. |
| code-reviewer | PASS | Golden envelope struct field ordering matches the JSON contract (Description → Config → Query → Choices → Hits in the entry struct; Score → Index → Choice → Scores in the hit struct). ExtractContext fields are documented inline. Parsing helpers carry godoc explaining the "(empty)" sentinel and the special-cutoff symbolic names. Step assertion errors are lower-cased per ST1005 — fixed in the polish commit. |
| devops | PASS | make verify-determinism uses `go test -run TestGolden_ ./...` (Makefile:203-204) which auto-includes TestGolden_ExtractDefault via the prefix glob — Q7 confirmed; no Makefile edit needed. The cross-platform CI matrix exercises the new test on every supported platform. |
| go-quality | PASS | golangci-lint clean (0 issues, both modules). go vet clean. fmt-check passed after the polish commit. tidy-check no diff. govulncheck no vulnerabilities. Race + shuffle + count=1 full test suite passes. Coverage 97.0% — above the 95% floor. |
| commit-message-reviewer | PASS (issue-ref findings skipped per project_no_github_issues) | Three conventional commits: feat(extract) golden, test(bdd) extract.feature, chore(extract) polish. Bullet bodies cite decisions (D-XX) and requirements (EXTRACT-04, DET-05, TEST-05). No AI attribution. |

## Deviations from Plan

### Auto-fixed Issues

- **[Rule 1 — Lint] staticcheck ST1005 capitalised error strings.**
  Eight `fmt.Errorf("Extract result has %d hits...")` assertion errors
  in `tests/bdd/steps/extract_steps.go` violated ST1005 (error strings
  should not be capitalised). Rewritten to `fmt.Errorf("extract result
  has %d hits...")`. Applied in the polish commit `2fb93e7`.

- **[Rule 1 — Format] gofmt comment-block indentation.**
  Comment-block indentation in the consolidated `TestExtract_WithCutoff`
  godoc header and the `buildExtractGolden` entries enumeration was
  flagged by `gofmt -s`. Applied via `gofmt -s -w` in the polish commit
  `2fb93e7`. No semantic change.

No other deviations. Plan executed as written. The three carry-forward
conditions from the plan-handoff prompt were honoured:

1. **BDD consumer language**: Scenario titles use search-API vocabulary
   ("hit", "cutoff", "limit") — no D-XX or plan-NN leakage.
2. **t.Run consolidation**: `TestExtract_WithCutoff_*` and
   `TestExtract_ContextualCutoff_*` consolidated. The `TestExtract_WithLimit_*`
   cluster was left separate per the plan's Decisions (the MaxInt
   slice-bounds gate is documented test surface).
3. **DoS three-placement deferred**: Plan 10-06 owns
   `docs/extract.md` and `examples/extract-demo/`. Plan 10-05 stays
   focused on golden + BDD per the plan-index split.

## Self-Check: PASSED

Post-push cross-platform CI matrix verified GREEN on all 5 platforms
(linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64).
Per-platform `verify-determinism` step + `make check` step both pass
on every runner — extract-default.json is byte-identical across the
matrix (the load-bearing DET-05 gate).

CI run: <https://github.com/axonops/fuzzymatch/actions/runs/26256569185>

- `extract_golden_test.go`: VERIFIED via `go test -run TestGolden_ExtractDefault ./...` (passes without -update)
- `testdata/golden/extract-default.json`: VERIFIED via `jq -e '._metadata.phase == 10 and (.entries | length) >= 12'` (true; 14 entries)
- `testdata/golden/_staging/extract.json`: VERIFIED via `diff testdata/golden/extract-default.json testdata/golden/_staging/extract.json` (byte-identical)
- `tests/bdd/features/extract.feature`: VERIFIED via `grep -c '^  Scenario' tests/bdd/features/extract.feature` = 20
- `tests/bdd/steps/extract_steps.go`: VERIFIED via `make test-bdd` (336 scenarios pass, including all 20 @extract instances + 5 Outline rows)
- `tests/bdd/steps/algorithms_steps.go`: VERIFIED via `grep -c 'InitExtractSteps(ctx)' tests/bdd/steps/algorithms_steps.go` = 1
- `extract_test.go` consolidation: VERIFIED via `go test -run 'TestExtract_WithCutoff|TestExtract_ContextualCutoff' -v ./...` (all subtests pass with t.Parallel())
- All commits landed on main: `e88d018` + `fecd6eb` + `2fb93e7` (three commits, all green locally)

## Commits

```
e88d018 feat(extract): golden corpus extract-default.json + cross-platform determinism gate
fecd6eb test(bdd): extract.feature 20 scenarios + extract_steps.go + InitExtractSteps wiring
2fb93e7 chore(extract): apply gofmt + staticcheck fixes for plan 10-05
```

Pushed to `origin/main` via `git push origin main`. Cross-platform CI
matrix poll pending (`gh run list --limit 5` reports the latest CI run
in_progress at the time of this SUMMARY write); the
`make verify-determinism` matrix exercises `TestGolden_ExtractDefault`
on linux/{amd64,arm64} + darwin/{amd64,arm64} + windows/amd64.

## Forward References to Plan 10-06

Plan 10-06 builds on this fully-pinned + property-verified + fuzz-
tested + benchmarked + BDD-spec'd Extract surface:

- `docs/extract.md` authored from scratch with the LOAD-BEARING DoS
  warning paragraph as a top-level "Security considerations" section
  (security-reviewer carry-forward from plan 10-03 — three-placement:
  Extract godoc + docs/extract.md + examples/extract-demo/).
- `examples/extract-demo/main.go` with meta-tested golden stdout.
- `README.md` quickstart snippet.
- `docs/scorer.md` + `docs/tuning.md` cross-references.
- `llms.txt` + `llms-full.txt` sync (every new public symbol; security-
  reviewer carry-forward warns against a fourth DoS placement).
- `CHANGELOG.md` `[Unreleased]` entry under Added.
- `REQUIREMENTS.md` EXTRACT-01..05 flip to Complete (this plan flips
  EXTRACT-04 via the golden gate; DET-05 and TEST-05 also flip;
  EXTRACT-05 (DoS warning prominence) remains for plan 10-06 to
  finalise).
- Plan 10-06 carry-forwards from plan 10-04 reviewer cluster:
  - Trim `extract.go` Design Notes block (lines 69-110) — code-reviewer.
  - Drop precise `errors.go:249` line number from
    `assertExtractSortKeyComplete` godoc — code-reviewer.
  - Reshape `Extract` godoc (now 86 lines) by delegating deep rationale
    to `docs/extract.md` — code-reviewer.
  - `llms.txt` placement count audit (avoid 4th DoS placement) — security.

---

*Phase: 10-extract-api*
*Plan: 10-05*
*Completed: 2026-05-22*

---

## Plan 10-05 formal reviewer cluster (2026-05-22)

The 7 reviewers per plan 10-05 frontmatter ran against commits
`e88d018` + `fecd6eb` + `2fb93e7` + `3a2b5f2` + `e4c85f8`.

| Reviewer | Verdict | Notes |
|---|---|---|
| bdd-scenario | APPROVED | All 19 mandatory CONTEXT §7 scenarios present + 1 discretionary breakdown-nil split + 5-row Scenario Outline; zero decision-tag leakage in titles/steps |
| determinism | APPROVED | Cross-platform byte-identity 5/5 platforms (CI run 26256569185); envelope mirrors scan/scorer precedent; sort key complete; no map iteration leaks |
| test-writer | APPROVED-WITH-CONDITIONS | C3 (t.Run consolidation) fully resolved; 2 informational notes (missing CorpusInvariants parallel; implicit staging path dependency) |
| code-reviewer | APPROVED | 3 nits (staging duplication parity, BDD tag-stringify, scoresAsStringKeys map iteration — all safe by construction) |
| devops | APPROVED | CI matrix wiring intact; verify-determinism auto-globs TestGolden_*; release.yml + .goreleaser.yml + bench.txt untouched |
| go-quality | APPROVED | All 26 gates pass; coverage 97.0% root / 100% scan; BDD 336/972 |
| commit-message | APPROVED | All 5 commits pass conventional format with house-practice header lengths; no AI attribution |

### Reviewer carry-forwards into plan 10-06

| Source | Action |
|---|---|
| test-writer C1 | Optionally add TestGolden_ExtractDefault_CorpusInvariants mirroring TestGolden_ScanDefault_CorpusInvariants (informational; not blocking) |
| code-reviewer nit 3 | Evaluate whether _staging/extract.json duplication earns its keep or removal in 10-06 |
| code-reviewer (from 10-04 carry-forward, still open) | Trim extract.go Design Notes block (lines 69-110) |
| code-reviewer (from 10-04 carry-forward, still open) | Drop precise errors.go:249 line number from assertExtractSortKeyComplete godoc |
| code-reviewer (from 10-04 carry-forward, still open) | Reshape Extract godoc (86 lines) by delegating deep rationale to docs/extract.md |
| security (from 10-04 carry-forward, still open) | DoS warning verbatim three-placement in docs/extract.md + examples/extract-demo/main.go |
| security (from 10-04 carry-forward, still open) | Tag opaqueness callout in docs/extract.md |
| security (from 10-04 carry-forward, still open) | llms.txt placement count audit (avoid 4th DoS placement) |

**Cross-platform CI**: all 5 matrix platforms GREEN on every plan 10-05 commit. EXTRACT-04 / DET-05 / TEST-05 flipped to complete.

---

*Phase: 10-extract-api*
*Plan: 10-05*
*Completed: 2026-05-22*
*Reviewer cluster: 2026-05-22*
