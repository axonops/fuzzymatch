# Phase 10: Extract API — Research

**Researched:** 2026-05-21
**Domain:** One-to-many search surface — `fuzzymatch.Extract` / `fuzzymatch.ExtractOne` at root package scope
**Confidence:** HIGH (every load-bearing question is settled in CONTEXT.md; this research enumerates source-of-truth pointers, established analogs, and the minimum-coverage matrix the planner consumes)

---

## Source-of-truth pointers

> Annotated map. Each entry: one line on what the planner uses it for. The planner MUST treat all of these as primary; nothing in this RESEARCH.md replaces them.

### Authoritative specifications

- `.planning/phases/10-extract-api/10-CONTEXT.md` — **THE authoritative input.** D-01..D-19 are LOCKED. Plan slicing recommendation in §4 (D-17). Mandatory coverage in §6 + §7. Claude's-Discretion items in §5. SPEC OVERRIDE pattern + spec-amendment payload outlined in §1 + §4 + §"Specifics". The planner re-reads this verbatim for each plan it writes.
- `.planning/ROADMAP.md` (lines 214–222) — Phase 10 goal, depends, 4 success criteria. Tie-breaking `(Score desc, Index asc)` LOCKED here. Phase 11 (line 224) consumes Phase 10's `Extract` symbol in `axonops/audit`.
- `.planning/REQUIREMENTS.md` lines 90–96 — EXTRACT-01..05 traceability ledger. Line 264 — EXTRACT-05 DoS-warning success criterion. Line 104 lists `extract-default.json` in the cross-platform golden inventory.
- `.planning/PROJECT.md` Key Decisions table — `Extract / ExtractOne in v1.0 scope (added 2026-05-13)` is the scope-flip; `docs/requirements.md §4` must be amended in plan 10-01 to reflect it (D-18).

### Specification anchors

- `docs/requirements.md` §4 line 115 — **REMOVE** the "Fuzzy-search-style ‘find similar to one query against a corpus’" out-of-scope bullet (D-18, plan 10-01 commit).
- `docs/requirements.md` §6 + §6.A — AlgoID identifier naming + data-vs-parameter validation framework (Phase 8.5 Q2). Underwrites D-12 / D-13 / D-14 strict-vs-lenient splits.
- `docs/requirements.md` §8 — Scorer surface that Extract composes against (D-04, D-10, D-11). §8.6 ScoreAll behaviour informs D-06's `Scorer.ScoreAndAll` selection when `WithBreakdown()` is set.
- `docs/requirements.md` §9 — Normalisation pipeline. Extract does NOT call `Normalise` directly (D-07 separate-concerns precedent from Phase 9); the Scorer / dispatch function does it internally.
- `docs/requirements.md` §12 (lines 1278–1530) — **Structural template** for the new §13 Extract definition (plan 10-01). Mirror §12.1 (public API) / §12.4 (determinism) / §12.5 (token-bucket / not applicable for Extract / replaced with worst-case complexity) / §12.6 (performance) / §12.7 (repository layout). Match the depth and the SPEC OVERRIDE annotation style.
- `docs/requirements.md` §13 (current, line 1533) — Determinism guarantees Extract is bound by (algorithm score stability, no map iteration on output, cross-platform byte-identical goldens). Numbering: when plan 10-01 inserts new "§13 Extract" after §12 Scan, the existing §13 Determinism shifts to §14 — verify with the planner before committing the renumber; alternative is to insert the new Extract section as §12.A or §12B to avoid section renumbering across the file. **Open planner question — see §"Risks/unknowns".**
- `docs/requirements.md` §14 (current) — Performance budgets. Extract's per-choice cost = `Scorer.Score` (or single-algo dispatch) cost; composes linearly. DoS warning is the consumer-facing artefact.
- `docs/requirements.md` §15 — BDD coverage discipline (`extract.feature` per §15.6).

### Prior-phase precedent files

- `.planning/phases/08-composite-scorer/08-CONTEXT.md` §1 — SPEC OVERRIDE pattern (ScoreAll typed-key override). Same pattern, same sign-off discipline applies to plan 10-01.
- `.planning/phases/08-composite-scorer/08-CONTEXT.md` §2 — WithThreshold mandatory rationale (informs D-11 contextual default — Scorer's threshold is the natural fallback).
- `.planning/phases/08-composite-scorer/08-CONTEXT.md` §5 — Float-determinism reduction pattern (explicit parens, AlgoID-sorted iteration); inherited by Scorer.Score, transparent to Extract.
- `.planning/phases/08.5-review-remediation-gate/08.5-CONTEXT.md` Q2 — Data-vs-parameter validation framework. D-12 / D-13 / D-14 apply Q2: Cutoff/Limit/scorer-selection are parameters (strict); `query` is comparison data (lenient); `Choice.Name` is corpus-data-but-strict (consumer-curated).
- `.planning/phases/08.5-review-remediation-gate/08.5-CONTEXT.md` Q4 — 4-section sentinel godoc template. Carries verbatim to the 5 new Extract sentinels.
- `.planning/phases/09-collection-scan-sub-package/09-CONTEXT.md` §1 (`Warning.Scores` typed-AlgoID override) + §2 D-03/D-05/D-06 (errors.Join collect-all) + §4 D-07 (no internal Validate call) + §5 D-08 (YAGNI private-constant tuning knobs) — Extract inherits ALL of these patterns. Specifically the errors.Join discipline for D-14's `Choice.Name`-empty validation.
- `.planning/phases/09-collection-scan-sub-package/09-RESEARCH.md` — The structural template for this file. Mirror its section ordering and tone.

### Existing code the planner must map

- `scorer.go` — exported surface used by Extract:
  - `Scorer.Score(a, b string) float64` (line 352) — per-choice call without `WithBreakdown()`.
  - `Scorer.Match(a, b string) bool` (line 398) — **NOT used by Extract** (Extract uses Score + local cutoff comparison per D-10).
  - `Scorer.Threshold() float64` (line 447) — D-11 contextual cutoff default when `WithScorer + no WithCutoff`.
  - `Scorer.Algorithms() []ScorerAlgorithm` (line 466) — capacity hint for `Hit.Scores` allocation in `WithScorer + WithBreakdown()` mode.
  - `Scorer.NormalisationOptions() (NormalisationOptions, bool)` (line 513, Phase 9-added) — NOT consumed by Extract (Extract does not normalise; passes raw strings to Scorer.Score and Scorer handles it internally).
  - `Scorer.ScoreAll(a, b string) map[AlgoID]float64` (line 546) — NOT consumed directly by Extract; `ScoreAndAll` is the right call when breakdown is needed.
  - `Scorer.ScoreAndAll(a, b string) (float64, map[AlgoID]float64)` (line 588, Phase 9 CI-fix addition) — per-choice call **when** `WithBreakdown()` is set (D-06).
- `scan/scan.go` — pattern references:
  - `scan.Item` struct (line 91) — exact field-shape reference for `Choice` (Name string; Group string; SilenceLint bool; Tag any). Extract's `Choice` is `scan.Item` minus `Group` and `SilenceLint` per D-01 / D-12 rejection.
  - `scan.Config` struct (line 133) — reference for option-validation pipeline structure.
  - `scan.Warning` struct (line 224) — SPEC OVERRIDE annotation style for `Scores map[fuzzymatch.AlgoID]float64`. Extract's `Hit` reuses this typed-key discipline (D-03 / D-06).
  - `scan.DefaultConfig(s *fuzzymatch.Scorer) Config` (line 297) — helper-precedent pattern. **NOT required for Extract** (CONTEXT.md "Established Patterns" — no opinionated `DefaultExtractOptions()` because the only defaults are RapidFuzz-conventional cutoff=0 / limit=0).
  - `scan.Check` (line 455) — separate-concerns reference (D-07 precedent — Check does NOT call Validate internally; Extract follows verbatim).
- `algoid.go` — AlgoID surface:
  - `type AlgoID int` (line 47).
  - Const block (line 53+).
  - `numAlgorithms` (line 187) — `dispatch[]` array size guard.
  - `AlgoID.String() string` (line 213) — CamelCase stringification for `Hit.Scores` keys in display contexts (e.g. `extract-default.json`).
  - `AlgoIDs() []AlgoID` (line 312) — canonical iteration order; reference for sorted-iteration of `Hit.Scores` if consumers want deterministic display.
  - `dispatch [numAlgorithms]func(a, b string) float64` (line 354) — `WithAlgo(id)` mode reads `dispatch[id]` directly per choice. Out-of-range / nil-entry checks gate via `int(id) >= numAlgorithms || dispatch[id] == nil` returning `ErrInvalidAlgoID` (existing root sentinel, line 124 of errors.go).
- `errors.go` — sentinel-template reference:
  - 4-section godoc template (Phase 8.5 Q4): purpose + common causes + resolution + example. Every new Phase 10 sentinel follows this verbatim.
  - Existing sentinels relevant to Extract: `ErrInvalidAlgoID` (line 124) — re-used by `WithAlgo(id)` validation; NOT re-declared in Phase 10. `ErrMissingThreshold` (line 211) — NOT relevant to Extract (Cutoff is separate from Scorer.Threshold per D-10). `ErrInternalInvariantViolated` (line 240) — used by the post-sort completeness assertion if Extract gains one (Claude's Discretion — see "Risks/unknowns").
- `validate.go` — `Validate` + `Warning` + `WarnKind` surface. Extract does NOT call Validate (D-07 / Phase 9 precedent); reference only for the broader root-package conventions.
- `tests/bdd/features/scan.feature` — structural pattern for `extract.feature`: feature comment block enumerating mandatory scenarios, `@tag` taxonomy, `Background` / `Given` / `When` / `Then` shape, datatable rows. Mirror this exactly.
- `tests/bdd/steps/scan_steps.go` — `ScanContext` struct + `InitScanSteps(ctx)` + step regex registrations. Extract gets `tests/bdd/steps/extract_steps.go` with `ExtractContext` + `InitExtractSteps(ctx)`. `tests/bdd/steps/algorithms_steps.go` wires the new init call into `InitializeScenario` (same insertion pattern Phase 9 used at line ~1593).
- `examples/scan-demo/main.go` + `examples/scan-demo/main_test.go` + `examples/scan-demo/go.mod` — runnable-example shape with stdout meta-test. Extract gets `examples/extract-demo/{main.go, main_test.go, go.mod}` in the same shape. Section structure: (1) `WithScorer + WithCutoff + WithLimit` happy path; (2) `WithAlgo` single-algorithm mode; (3) `WithBreakdown()` showing the breakdown map; (4) `ExtractOne` happy + no-match. Deterministic fixed-width column rendering + `%.4f` float formatting.
- `testdata/golden/scan-default.json` — golden-file schema (`json.MarshalIndent(v,"","  ")` + sorted struct). Extract gets `testdata/golden/extract-default.json` in the same schema. Joins the cross-platform CI golden inventory; `verify-determinism` Makefile target picks it up automatically if the target enumerates `testdata/golden/*.json` (verify — see "Risks/unknowns").
- `docs/scan.md` (509 lines) — full-feature docs template for `docs/extract.md`: overview + quick start + Public API + Validation table + Tie-breaking + Determinism + Performance + Security considerations + FAQ. Mirror the section ordering.
- `docs/scorer.md` (341 lines) — Scorer-side cross-reference; plan 10-05 adds a "See also: Extract for one-to-many" pointer.
- `docs/tuning.md` line 178 — already references Extract in the optimisation guidance; plan 10-05 adds a back-link once `docs/extract.md` exists.
- `docs/extract.md` — **DOES NOT EXIST.** CONTEXT.md §1 line 26 claims "populated; not currently a scaffold" — this is **inaccurate at research time** (2026-05-21). Plan 10-05 authors the file from scratch. The planner should not assume an existing scaffold to populate.
- `llms.txt` line 15 — placeholder text "Extract one-to-many search API lands at v1.0.0." Plan 10-05 replaces with actual symbol entries for `Extract`, `ExtractOne`, `Choice`, `Hit`, `ExtractOption`, `WithScorer`, `WithAlgo`, `WithCutoff`, `WithLimit`, `WithBreakdown`, and the 5 new sentinels.
- `llms-full.txt` line 19 — same placeholder, full version. Plan 10-05 syncs.
- `CHANGELOG.md` — `[Unreleased]` block. Plan 10-05 adds Phase 10 entries (Added section for symbols; one Spec line for §4 removal + new section addition).

### Skills

- `.claude/skills/algorithm-correctness-standards/SKILL.md` — Sort + cutoff filter determinism invariants; applies to Extract's sort step and the cutoff inclusive boundary.
- `.claude/skills/determinism-standards/SKILL.md` — No-map-iteration-on-output; float stability for cutoff comparison; sort-key completeness; cross-platform golden gate. LOAD-BEARING for `extract-default.json` and the four property tests.
- `.claude/skills/go-coding-standards/SKILL.md` — `errors.Is` / `errors.Join` patterns; no-cgo; dependency rules (Extract introduces zero new runtime deps).
- `.claude/skills/go-testing-standards/SKILL.md` — Coverage targets (≥95% overall / ≥90% per file / 100% public API); property test discipline; BDD coverage rule.
- `.claude/skills/performance-standards/SKILL.md` — Allocation budgets; benchstat regression. Extract's per-choice cost composes linearly with Scorer.Score; benchmark fixture mandatory in plan 10-04.
- `.claude/skills/documentation-standards/SKILL.md` — godoc Example per public function; `docs/extract.md` new authored doc.
- `.claude/skills/fuzzymatch-review-protocol/SKILL.md` — Agent gate sequence per `.claude/agents/`. **`api-ergonomics-reviewer` is THE gating reviewer for Phase 10.**

### User-memory load-bearing items

- `feedback_review_during_execution` — D-19 makes per-plan reviewer engagement non-negotiable.
- `feedback_yagni_for_tuning_knobs` — Heap-of-K threshold (Claude's Discretion) lands as private constant.
- `feedback_phase_execution_serial` — Plans 10-01..10-05 serial; no parallel waves.
- `feedback_ci_before_verification_gate` — Origin CI green before verification.
- `feedback_run_tests_locally_first` — `make check` locally before push.
- `feedback_push_cadence` — Push to origin at phase boundaries.
- `project_no_github_issues` — Skip `issue-writer` / `issue-closer` / `commit-message-reviewer` issue-ref findings.

---

## Project Constraints (from CLAUDE.md)

- **Zero non-stdlib runtime deps in root `go.mod`** (only `golang.org/x/text`). Extract lives in root package — adding any non-stdlib dep would break `make verify-deps-allowlist`. Enforced.
- **No cgo anywhere.** `CGO_ENABLED=0 go build ./...` must pass for the Extract surface.
- **No testify in root tests.** Permitted only in `tests/bdd/` (already imported there). Phase 10 root tests use stdlib `testing` only.
- **No goroutines / channels / mutexes in library code.** Extract is pure-function (D-01 ff). `goleak.VerifyTestMain` (already wired in `tests/bdd/bdd_test.go`) catches regressions.
- **No `init()` doing non-trivial work.** No lookup tables in Phase 10 anyway.
- **No map iteration on output paths.** `Hit.Scores` map's iteration order is non-deterministic per Go semantics; consumers requiring stable order sort keys themselves (same documented contract as `Scorer.ScoreAll` and `scan.Warning.Scores`).
- **No transcendental float ops** (`math.Pow`/`Log`/`Exp`/`FMA`). Extract does no float arithmetic of its own beyond the cutoff `>=` comparison.
- **CI-only releases.** Phase 10 ships nothing tagged; v1.0.0 is Phase 11.
- **Mandatory agent gates per plan (D-19).** Every plan's `reviewers:` frontmatter MUST list the relevant project-agents. Skip `commit-message-reviewer` issue-ref findings and `issue-writer` / `issue-closer` per `project_no_github_issues`.
- **British English.** "normalise" not "normalize", "behaviour" not "behavior" — across `.go` files and docs.
- **Serial phase execution** — Phase 10 plans run one at a time.
- **SDK wave-mapping caveat** — read `wave:` from each plan's frontmatter directly; don't trust the aggregate.

---

## Summary

Phase 10 ships the one-to-many search surface — `fuzzymatch.Extract` and `fuzzymatch.ExtractOne` — at the root package. The phase is **largely additive** — no new algorithms, no float-arithmetic battles (Scorer and dispatch functions own all scoring), no primary-source citations. CONTEXT.md has LOCKED nineteen decisions (D-01..D-19); the planner's job is to slice and sequence — not to re-litigate.

The risk surface is concentrated in three areas:

1. **Spec-amendment lockstep (D-18):** plan 10-01 must amend `docs/requirements.md` (§4 line 115 removal + new §13 addition) in the same commit as the foundation types land. Failure to land both in lockstep is the Phase 8 / Phase 9 precedent for SPEC OVERRIDE PR-review confusion. Section renumbering (new §13 pushes existing §13 Determinism to §14) is the planner's call — confirm before commit.

2. **`api-ergonomics-reviewer` sign-off recording (D-19):** the foundation plan's PR description must record sign-off — Phase 7 plan 07-02 / Phase 8 plan 08-03 / Phase 9 plan 09-01 precedent. The `WithAlgo` name (D-04) is the most likely friction point because it deliberately abbreviates around the existing `WithAlgorithm(AlgoID, float64) ScorerOption` arity collision; if `api-ergonomics-reviewer` pushes back, the fallback is `WithAlgorithmID(AlgoID)`.

3. **Per-plan reviewer engagement (D-19):** every plan's `reviewers:` frontmatter must list project-agents. Past phases regressed when this was deferred to end-of-phase tidy-up; D-19 makes it non-negotiable for Phase 10.

**Primary recommendation:** Adopt the **5-plan starting shape** from CONTEXT.md D-17 verbatim — `10-01 foundation` (errors + types + spec amendment + reviewer sign-off) → `10-02 options + validation pipeline` → `10-03 Extract core` → `10-04 ExtractOne + property + fuzz + bench` → `10-05 golden + BDD + example + docs + finalisation`. The planner may split 10-05 into 10-05 / 10-06 if BDD + docs growth justifies it; D-17 explicitly permits.

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Option-validation (Cutoff / Limit / WithScorer-XOR-WithAlgo) | Extract pre-flight pass | — | Parameter-strict per Q2 framework; fail-fast |
| Choice validation (empty `Choice.Name`) | Extract pre-flight pass | — | Corpus-strict per Q2 framework; collect-all via errors.Join (D-14) |
| Per-pair similarity computation | Scorer (root pkg) `Scorer.Score` / `Scorer.ScoreAndAll` | Extract inner loop | float arithmetic is Phase 8 territory; Extract calls Score(s) once per choice |
| Single-algo dispatch | `dispatch[id]` (algoid.go) | Extract inner loop | `WithAlgo(id)` mode bypasses Scorer; Extract calls `dispatch[id](query, choice.Name)` directly per choice |
| Normalisation of query and Choice.Name | Scorer / dispatch internals | — | Extract does NOT normalise (D-07 separate-concerns); raw strings flow into Scorer.Score / dispatch[id] |
| Cutoff filter | Extract inner loop | — | `score >= effectiveCutoff` per D-10 / D-12 (inclusive) |
| Sort | Extract post-pass | — | `sort.SliceStable` on `(Score desc, Index asc)` per D-16; Index uniqueness by construction makes the key complete |
| Limit | Extract post-sort (or heap-of-K hybrid) | — | Truncates sorted slice to `min(N, len(filtered))` |
| Determinism (cross-platform golden) | Extract + Scorer + CI matrix | — | `testdata/golden/extract-default.json` joins the existing 5-file inventory |
| DoS-warning surfacing | Extract godoc + docs/extract.md + example comment block | — | Most exposed one-to-many surface per ROADMAP success criterion 4 (EXTRACT-05) |

---

## Decision summary (D-01..D-19, verbatim from CONTEXT)

> Re-listed in plan-relevant clusters. **All nineteen are LOCKED.** This section is a planner cheat-sheet — the authoritative form is CONTEXT.md §1–§4.

### Cluster A — Types (D-01, D-02, D-03, D-09)

- **D-01:** `Choices = []Choice` where `Choice = struct { Name string; Tag any }` — mirrors `scan.Item` minus `Group` / `SilenceLint`. Generic `Extract[T]` rejected for v1.0.
- **D-02:** Result struct is `Hit`, not `Match` (Scorer.Match exists as a method; reusing the name creates grep noise). `Hit` matches Elasticsearch / Algolia convention.
- **D-03:** `Hit{Score float64; Choice Choice; Index int; Scores map[AlgoID]float64}` — nested, with explicit `Index` for tie-break; `Scores` nil unless `WithBreakdown()`.
- **D-09:** `Choice` exported, plain struct, no constructor. Consumers build via struct literal. No `Choice.SilenceLint`, no `Choice.Excluded`.

### Cluster B — Options + validation (D-04, D-05, D-06, D-07, D-12, D-13, D-14, D-15)

- **D-04:** Pluggable scoring via options; single function. `WithScorer` XOR `WithAlgo` — `ErrMissingScorer` if neither, `ErrConflictingScorer` if both. Name `WithAlgo` chosen to dodge existing `WithAlgorithm(AlgoID, float64) ScorerOption` arity collision.
- **D-05:** `ExtractOne` returns `(Hit, bool, error)` — error first, then comma-ok pair.
- **D-06:** `Hit.Scores` populated only when `WithBreakdown()` in option set. Default path: `Scorer.Score` once per choice (no map alloc). With breakdown: `Scorer.ScoreAndAll`. `WithAlgo + WithBreakdown` populates single-entry map.
- **D-07:** `WithBreakdown()` no-arg; presence enables breakdown (symmetric with `Scorer.WithoutNormalisation()`).
- **D-12:** Cutoff inclusive (`>=`); cutoff validation parameter-strict — `WithCutoff(t)` rejects NaN, ±Inf, `t < 0`, `t > 1` with `ErrInvalidCutoff`.
- **D-13:** `WithLimit` default = `0 = unlimited`. Negative → `ErrInvalidLimit`. Limit > matches → return all matches, no error, no padding.
- **D-14:** Empty `Choice.Name` strict — `ErrInvalidChoice`, all offending indices via `errors.Join` (Phase 9 D-03/D-05/D-06 pattern). Empty `query` lenient — scoring proceeds, algorithm's empty-string rule applies.
- **D-15:** Duplicate `Choice` entries accepted silently. Each gets its own `Hit` with its own `Index`. Sort key unique by construction (Index unique).

### Cluster C — Cutoff vs Threshold (D-10, D-11)

- **D-10:** `WithCutoff` overrides `Scorer.Threshold` inside Extract. Extract uses `Scorer.Score` (or `ScoreAndAll`), NOT `Scorer.Match`. Mental model: Cutoff is Extract's filter; Threshold is Scorer's `Match()` predicate.
- **D-11:** Contextual default for effective cutoff when `WithCutoff` absent:
  - `WithScorer(s)` + no `WithCutoff` → `s.Threshold()`.
  - `WithAlgo(id)` + no `WithCutoff` → `0.0` (return everything sorted).

### Cluster D — Determinism (D-08, D-16)

- **D-08:** `Extract` returns `[]Hit{}` (non-nil empty slice) on no-matches. Matches Phase 9 `scan.Check`'s convention.
- **D-16:** Tie-breaking `(Score desc, Index asc)` — LOCKED by ROADMAP success criterion 2. Property test `PropExtract_TieBreakingStable` is the load-bearing acceptance test.

### Cluster E — Spec amendment + plan slicing (D-17, D-18)

- **D-17:** Phase 10 ships as 5+ plans in fine-grain Phase 9 shape. Recommended starting points: 10-01 errors + types + spec; 10-02 options + validation; 10-03 Extract core; 10-04 ExtractOne + property + fuzz + bench; 10-05 finalisation. Planner may split 10-05 if it grows.
- **D-18:** Spec amendment lands in plan 10-01's commit. Phase 8 plan 08-03 + Phase 9 plan 09-01 precedent. SPEC OVERRIDE annotation in godoc of `Extract`, `ExtractOne`, `Choice`, `Hit` with back-reference to CONTEXT.md.

### Cluster F — Agent engagement (D-19) — LOAD-BEARING

- **D-19:** Every plan invokes the relevant project agents from `.claude/agents/` during execution, NOT post-hoc. Agent map by activity is in CONTEXT.md §5 (verbatim). Planner records reviewer list in PLAN.md `reviewers:` frontmatter. This is not optional.

---

## Plan slicing recommendation (5-plan starting shape per D-17)

> **The planner has discretion to refine boundaries** but cannot drop the spec amendment lockstep (D-18) or the per-plan reviewer-list discipline (D-19).

### Plan 10-01 — Foundation (errors + types + spec amendment)

| Field | Value |
|-------|-------|
| Wave | 1 |
| Depends on | — |
| Files created | `extract.go` (Choice + Hit type declarations + stubs only — Extract / ExtractOne bodies in 10-03), `extract_test.go` (type-presence assertions only) |
| Files modified | `errors.go` (add `ErrMissingScorer`, `ErrConflictingScorer`, `ErrInvalidCutoff`, `ErrInvalidLimit`, `ErrInvalidChoice` — 5 new sentinels, 4-section godoc each per Phase 8.5 Q4), `docs/requirements.md` (§4 line 115 removal + new §13 Extract addition with SPEC OVERRIDE annotation), `CHANGELOG.md` (Added section: Choice, Hit, 5 sentinels; Spec line: §4 amendment), `llms.txt` (placeholder line 15 → actual entries), `llms-full.txt` (placeholder line 19 → actual entries) |
| Symbols created | `type Choice struct { Name string; Tag any }`, `type Hit struct { Score float64; Choice Choice; Index int; Scores map[AlgoID]float64 }`, 5 sentinel `var Err* = errors.New(...)` lines, function stubs `func Extract(query string, choices []Choice, opts ...ExtractOption) ([]Hit, error)` and `func ExtractOne(...) (Hit, bool, error)` returning placeholder errors |
| Reviewers (D-19) | `api-ergonomics-reviewer` (sign-off recorded in PR description per Phase 7 / 8 / 9 precedent), `algorithm-licensing-reviewer` (no patent concern, but sentinel naming + spec amendment touches the licensing-adjacent surface), `code-reviewer`, `docs-writer` (spec amendment + llms sync), `user-guide-reviewer` (consumer-perspective on new §13 wording), `go-quality`, `commit-message-reviewer` (skip issue-ref finding per `project_no_github_issues`) |
| Mandatory tests | Compile-only assertion in `extract_test.go` that the types and stubs exist; sentinel `errors.Is` discrimination tests (Phase 8.5 Q4 pattern); spec amendment syntax-checked via existing `make lint` + `markdownlint-cli2 docs/requirements.md` |

### Plan 10-02 — Options + validation pipeline

| Field | Value |
|-------|-------|
| Wave | 2 |
| Depends on | 10-01 |
| Files created | `extract_options.go` (`ExtractOption` type + 5 With* constructors + internal `extractConfig` struct + validation pipeline), `extract_options_test.go` (per-option validation tests) |
| Files modified | — |
| Symbols created | `type ExtractOption func(*extractConfig) error`, `func WithScorer(s *Scorer) ExtractOption`, `func WithAlgo(id AlgoID) ExtractOption`, `func WithCutoff(t float64) ExtractOption`, `func WithLimit(n int) ExtractOption`, `func WithBreakdown() ExtractOption`, internal `extractConfig` struct (unexported) |
| Reviewers (D-19) | `api-ergonomics-reviewer` (verifies WithAlgo name choice per D-04; if pushback, fallback `WithAlgorithmID(AlgoID)` is the next-best), `code-reviewer`, `security-reviewer` (validation surface review — DoS-input handling), `go-quality`, `test-writer` (option-validation tests are unit-level), `determinism-reviewer` (Cutoff NaN/Inf/range validation pattern review) |
| Mandatory tests | Per-option unit tests covering: NaN cutoff, ±Inf cutoff, cutoff `< 0`, cutoff `> 1`, negative limit, zero limit equals unlimited, `WithScorer` + `WithAlgo` together returns `ErrConflictingScorer`, neither returns `ErrMissingScorer`, `WithBreakdown()` presence flips internal flag. The "exactly one of WithScorer/WithAlgo" XOR check is the load-bearing pre-flight gate. |

### Plan 10-03 — Extract core implementation

| Field | Value |
|-------|-------|
| Wave | 3 |
| Depends on | 10-02 |
| Files created | — |
| Files modified | `extract.go` (Extract function body: validation runner → contextual cutoff resolution per D-11 → scoring loop → cutoff filter (inclusive `>=` per D-12) → sort by `(Score desc, Index asc)` (D-16) → limit truncation → in-line sort-stability assertion → return), `extract_test.go` (extensive unit coverage) |
| Symbols modified | `Extract` body becomes complete (was stub in 10-01) |
| Reviewers (D-19) | `api-ergonomics-reviewer` (final signature lock), `algorithm-correctness-reviewer` (sort determinism + cutoff inclusive boundary + tie-break invariant), `algorithm-performance-reviewer` (per-choice cost composition with Scorer.Score; heap-of-K vs full-sort threshold — Claude's Discretion private constant per Phase 9 D-08 YAGNI precedent), `determinism-reviewer` (no map iteration on output, float stability of cutoff comparison, sort-key completeness), `security-reviewer` (DoS warning + panic-safety on malformed UTF-8 — Extract is the most exposed one-to-many surface), `code-reviewer`, `go-quality` |
| Mandatory tests | Unit tests covering every CONTEXT §6 golden row (12 rows). Add per-D-15 duplicate-Choice tests. Per-D-14 collect-all empty-Choice.Name tests. Per-D-11 contextual cutoff (Scorer mode + Algo mode). Per-D-10 cutoff overrides Threshold. Coverage gate ≥ 90% per file; ≥ 95% overall. |

### Plan 10-04 — ExtractOne + property + fuzz + benchmarks

| Field | Value |
|-------|-------|
| Wave | 4 |
| Depends on | 10-03 |
| Files created | `extract_property_test.go` (`PropExtract_DeterministicAcrossRuns`, `PropExtract_TieBreakingStable`, `PropExtract_CutoffInclusive`, `PropExtract_LimitMonotone`), `extract_fuzz_test.go` (`FuzzExtract` harness — query + N choices as fuzz inputs), `extract_bench_test.go` (`BenchmarkExtract_DefaultScorer_Choices100`, `BenchmarkExtract_DefaultScorer_Choices1000`, `BenchmarkExtract_WithBreakdown_Choices100`, `BenchmarkExtract_WithoutBreakdown_Choices100` delta, `BenchmarkExtract_SortCost_Choices1000`, `BenchmarkExtractOne_Choices1000`) |
| Files modified | `extract.go` (ExtractOne body — thin wrapper over Extract with `WithLimit(1)` plus the `(Hit, bool, error)` adapter per D-05), `extract_test.go` (ExtractOne happy + no-match + config-invalid coverage), `bench.txt` (extended with Extract benchmarks committed) |
| Symbols modified | `ExtractOne` body becomes complete |
| Reviewers (D-19) | `algorithm-correctness-reviewer` (property invariants), `algorithm-performance-reviewer` (benchmark coverage + heap-of-K decision sign-off — crossover constant lands in this plan if Phase 9 D-08 YAGNI pattern picks "private const updated empirically"), `determinism-reviewer` (`PropExtract_DeterministicAcrossRuns` + `PropExtract_TieBreakingStable`), `test-writer` (full test infrastructure), `security-reviewer` (FuzzExtract harness — pathological-input panic-safety), `code-reviewer`, `go-quality` |
| Mandatory tests | Four property tests above. `FuzzExtract` with seed corpus including: empty query, empty choices slice, single-choice corpus, N=1000 duplicate-Name choices, NaN-free comparison. Benchmark suite per the file list. The "WithBreakdown delta" benchmark MUST show `WithBreakdown` cost ≤ ~2× `WithoutBreakdown` cost (per CONTEXT.md "Performance note" in D-06). |

### Plan 10-05 — Golden + BDD + example + docs + finalisation

| Field | Value |
|-------|-------|
| Wave | 5 |
| Depends on | 10-04 |
| Files created | `testdata/golden/_staging/extract.json` (staging file pattern per existing convention), `testdata/golden/extract-default.json` (merged golden corpus — CONTEXT.md §6 rows 1–12 minimum plus planner-discretion edge entries), `extract_golden_test.go` (golden-file diff test pattern from `scorer_golden_test.go` / `scan_golden_test.go`), `tests/bdd/features/extract.feature` (CONTEXT.md §7 minimum 19 scenarios plus planner-discretion edges), `tests/bdd/steps/extract_steps.go` (ExtractContext + step regex registrations + `InitExtractSteps(ctx)`), `examples/extract-demo/main.go` (runnable demo — 4 sections: WithScorer happy, WithAlgo, WithBreakdown, ExtractOne), `examples/extract-demo/main_test.go` (stdout meta-test), `examples/extract-demo/go.mod` (separate module per existing convention), `docs/extract.md` (full population from scratch — does NOT exist at research time; CONTEXT.md §1 line 26 claim is inaccurate) |
| Files modified | `tests/bdd/steps/algorithms_steps.go` (add `InitExtractSteps(ctx)` call at the existing init-cluster line ~1593), `docs/scorer.md` (cross-reference paragraph pointing to docs/extract.md), `docs/tuning.md` line 178 (back-link to docs/extract.md), `README.md` (quickstart section: Extract + ExtractOne snippets), `llms.txt` + `llms-full.txt` (final sync — every new public symbol present; `make verify-llms-sync` green), `CHANGELOG.md` (`[Unreleased]` Added section finalised; Phase 10 entries grouped), `.planning/REQUIREMENTS.md` (flip EXTRACT-01..05 to Complete), `Makefile` (if `verify-determinism` hard-codes filenames — see "Risks/unknowns") |
| Symbols modified | None — finalisation only |
| Reviewers (D-19) | `docs-writer` (docs/extract.md authored from scratch), `user-guide-reviewer` (consumer-perspective polish — load-bearing per Design Principle 13), `bdd-scenario-reviewer` (scenario count + tag taxonomy), `determinism-reviewer` (golden-file cross-platform gate), `security-reviewer` (final DoS-warning wording + placement in docs + godoc + example comment block), `test-writer` (BDD step definitions + meta-test), `algorithm-performance-reviewer` (final bench.txt confirmation), `code-reviewer`, `go-quality`, `devops` (verify Makefile + CI matrix picks up extract-default.json) |
| Mandatory tests | Golden-file diff test green across CI matrix. All 19 CONTEXT.md §7 BDD scenarios pass. `examples/extract-demo/main_test.go` stdout meta-test green. `make verify-llms-sync` green. `make verify-determinism` green. `make check` + `make test-bdd` green on origin/main CI before phase verification gate (per `feedback_ci_before_verification_gate`). |

**Planner discretion:** if plan 10-05's surface feels too large (golden + BDD + example + docs is four sub-deliverables), split into:

- **10-05** — golden + BDD (testing finalisation).
- **10-06** — example + docs + llms + CHANGELOG + REQUIREMENTS flip (documentation finalisation).

Both serial; same dependency on 10-04. CONTEXT.md D-17 explicitly permits this split.

---

## RapidFuzz `process.extract` API reference

> The Extract surface is RapidFuzz `process.extract`-equivalent at the **behavioural** level — same conceptual API. The implementation is fresh-written from the CONTEXT.md decisions, not derived from RapidFuzz code. (Fresh implementation per CLAUDE.md "Algorithm Correctness Discipline" — though Extract is not strictly an algorithm.)

| RapidFuzz behaviour | fuzzymatch.Extract equivalent | Notes |
|---------------------|-------------------------------|-------|
| `process.extract(query, choices, scorer=fuzz.WRatio, score_cutoff=0, limit=5)` | `Extract(query, choices, WithScorer(s), WithCutoff(0), WithLimit(5))` | Multi-option functional form per D-04 |
| `score_cutoff` inclusive boundary (`score >= score_cutoff`) | `WithCutoff(t)` inclusive (`>=`) per D-12 | Matches RapidFuzz default semantics |
| Result ordered score-desc, ties stable-sorted by input position | `(Score desc, Index asc)` per D-16 | LOCKED by ROADMAP success criterion 2 |
| Empty result on no matches above cutoff | `[]Hit{}` (non-nil empty slice) per D-08 | Phase 9 `scan.Check` convention |
| `limit=None` (Python) returns all matches | `WithLimit(0)` (default) returns all per D-13 | Idiomatic Go zero-value-is-default |
| `process.extractOne(query, choices, ...) -> (choice, score, index) | None` (returns None on no match) | `ExtractOne(query, choices, opts) (Hit, bool, error)` per D-05 | Go idiom — comma-ok pair + error channel for config validation |

**Citations:** RapidFuzz docs at `https://rapidfuzz.github.io/RapidFuzz/Usage/process.html` — referenced for behavioural equivalence only; no code copied. [CITED]

---

## Existing-pattern map for the planner

| Phase 10 element | Established analog in repo | File:line |
|------------------|----------------------------|-----------|
| `Choice.Tag any` | `scan.Item.Tag any` | `scan/scan.go:109-118` (godoc lines 109–117 verbatim — security note about Tag never appearing in error messages is directly portable) |
| `Choice` struct | `scan.Item` struct | `scan/scan.go:91-119` (mirror minus Group + SilenceLint per D-12 rejection) |
| `Hit.Scores map[AlgoID]float64` SPEC OVERRIDE | `scan.Warning.Scores map[fuzzymatch.AlgoID]float64` | `scan/scan.go:254-263` (verbatim SPEC OVERRIDE annotation pattern; copy the godoc block and adapt names) |
| `ExtractOption` functional type | `ScorerOption` (Phase 8) + `Config` (Phase 9, struct-based) | `scorer_options.go` + `scan/scan.go:133` (Extract uses the Phase 8 functional-option flavour, not the Phase 9 struct flavour) |
| `errors.Join` collect-all for `Choice.Name` empty | `scan.validateItems` collect-all for empty Item.Name | `scan/validate.go` (Phase 9 D-03 implementation) — copy the pattern verbatim |
| Sentinel error 4-section godoc | All root-pkg sentinels | `errors.go:43-67` (`ErrInvalidQGramSize`), `errors.go:155-170` (`ErrInvalidInnerAlgo`), etc. — Phase 8.5 Q4 template |
| Cutoff inclusive `>=` boundary | `Scorer.Match`'s inclusive boundary | `scorer.go:398-400` (Match comment: "boundary is inclusive — see scorer.go Match godoc") |
| `Scorer.Score` per-pair invocation | Already in scorer.go | `scorer.go:352-389` (used by Extract per D-10 / D-11) |
| `Scorer.ScoreAndAll` per-pair invocation (breakdown path) | Phase 9 CI-fix addition | `scorer.go:588-608` (used by Extract per D-06) |
| `dispatch[id]` single-algo invocation | algoid.go dispatch array | `algoid.go:340-354` (used by `WithAlgo(id)` mode per D-04) |
| `ErrInvalidAlgoID` for unregistered AlgoID | Existing root sentinel | `errors.go:124` (re-used by `WithAlgo(id)` validation; NOT re-declared) |
| Sort `(Score desc, Index asc)` | `scan.Check` sort `(Kind, NameA, NameB, GroupA, GroupB)` | `scan/scan.go` (Phase 9 D-06 sort step; same `sort.SliceStable` pattern) |
| In-line sort completeness assertion | `scan.assertSortKeyComplete` | `scan/scan.go:793` (`ErrInternalInvariantViolated`-wrapped panic; portable to Extract if planner opts in — Claude's Discretion) |
| Golden file schema | `testdata/golden/scan-default.json` | `testdata/golden/scan-default.json` (`json.MarshalIndent(v,"","  ")` + sorted struct keys) |
| Golden file diff test | `scorer_golden_test.go` + `scan_golden_test.go` | (read either for the exact `-update` flag + diff-on-fail pattern) |
| BDD feature file structure | `tests/bdd/features/scan.feature` | `tests/bdd/features/scan.feature:1-60+` (mandatory-scenario header comment + `@tag` taxonomy + Scenario blocks) |
| BDD step definitions structure | `tests/bdd/steps/scan_steps.go` | (full file — ScanContext struct + InitScanSteps pattern) |
| Example program structure | `examples/scan-demo/main.go` + `main_test.go` + `go.mod` | `examples/scan-demo/main.go:1-80+` (section comment block + deterministic fixed-width rendering + %.4f float formatting) |
| Docs page structure | `docs/scan.md` | `docs/scan.md` (full file — overview + quick start + Public API + Validation table + Tie-breaking + Determinism + Performance + Security + FAQ) |
| `llms.txt` symbol entry shape | Phase 8 / 9 entries | `llms.txt` (search for `Scorer` or `scan` blocks for the line format) |
| Spec amendment SPEC OVERRIDE annotation | Phase 9 D-01 / D-02 amendments | `docs/requirements.md:1320-1356` (the `// SPEC OVERRIDE (Phase 9): …` block style) |

---

## Risks / unknowns the planner must close (Claude's Discretion items as planner questions)

> These are NOT re-decisions of D-01..D-19. CONTEXT.md §5 explicitly delegates them to the planner / executor / agent panel. The planner picks; the relevant agent signs off.

### Q1. Heap-of-K crossover threshold (CONTEXT.md §5 "Internal sort strategy")

**The question:** When `WithLimit(N)` is small and `len(choices)` is large, a heap-of-K maintains the top-N candidates at O(N log K) total — cheaper than O(N log N) full-sort. Where is the crossover?

**Planner action:** Default to full-sort for v1.0 (YAGNI per `feedback_yagni_for_tuning_knobs`). If `algorithm-performance-reviewer` shows benchmark evidence of pathological cost, add `extractHeapThreshold = 1024` (or empirically-determined value) as a private package constant per Phase 9 D-08 precedent — `bucketThreshold = 50` model. Never expose as `Config.HeapThreshold` field.

**Reviewer:** `algorithm-performance-reviewer` signs off in plan 10-04 PR description with the empirical numbers if a constant lands.

### Q2. Empty `choices` slice handling (CONTEXT.md §5)

**The question:** Does `Extract(q, []Choice{}, …)` return `(nil, nil)` / `([]Hit{}, nil)` / `(nil, ErrEmptyChoices)`?

**Planner action:** Extend D-08 ("no-matches returns `[]Hit{}`") to empty input. Recommended: `Extract(q, []Choice{}, validOpts)` returns `([]Hit{}, nil)` — same no-match path. **Do NOT** add `ErrEmptyChoices` as a sixth sentinel (the locked-decisions sentinel set is 5). If RapidFuzz survey shows inconsistency justifying the extra sentinel, escalate to `api-ergonomics-reviewer` — they decide. Document the chosen behaviour in `Extract`'s godoc.

**Reviewer:** `api-ergonomics-reviewer` confirms in plan 10-03 (the body lands here).

### Q3. Validation gate ordering (CONTEXT.md §5)

**The question:** Inside the pre-flight pipeline, what order do the validation gates run?

**Planner action:** Use the CONTEXT.md-suggested order: **scorer-presence-XOR (one and only one)** → **Cutoff range** → **Limit range** → **empty `Choice.Name` collect-all via errors.Join** → **empty `choices` slice per Q2 above**. Each gate fails fast within itself; only the Choice.Name pass uses collect-all. Cheapest checks first; most-informative-for-consumer error returned. Empty-`choices` is last so consumer first sees parameter errors (Cutoff / Limit / Scorer) before data-shape errors.

**Reviewer:** `code-reviewer` + `security-reviewer` in plan 10-02 PR.

### Q4. `WithBreakdown` branching strategy (CONTEXT.md §5)

**The question:** Does Extract call `Scorer.ScoreAndAll` everywhere and discard the map when breakdown isn't requested, or does it branch at the option-parsing stage and call `Scorer.Score` in the non-breakdown path?

**Planner action:** Branch at option-parsing. The benchmark (`BenchmarkExtract_WithoutBreakdown_Choices100` vs `BenchmarkExtract_WithBreakdown_Choices100`) MUST show the non-breakdown path is faster — that's the cost-recovery handle CONTEXT.md D-06 promises ("Without it, the hot path matches RapidFuzz process.extract throughput"). Always-call-ScoreAndAll-and-discard would defeat that promise.

**Reviewer:** `algorithm-performance-reviewer` in plan 10-04 PR with benchmark numbers.

### Q5. In-line sort-stability assertion (CONTEXT.md §1 + Phase 9 precedent)

**The question:** Does Extract's post-sort step add an in-line completeness assertion (Phase 9 D-06 precedent — `assertSortKeyComplete` panicking with `ErrInternalInvariantViolated` if duplicate sort keys remain)? Or is the assertion only in the property test?

**Planner action:** Add the in-line assertion. D-15 + D-16 together guarantee Index uniqueness → sort key complete; the assertion is defence-in-depth, copying the Phase 9 pattern. Reuse the existing `fuzzymatch.ErrInternalInvariantViolated` sentinel — do NOT add a new one.

**Reviewer:** `algorithm-correctness-reviewer` + `determinism-reviewer` in plan 10-03 PR.

### Q6. Spec section numbering after new §13 insertion

**The question:** Inserting new §13 Extract after current §12 Scan pushes existing §13 Determinism → §14, §14 Performance → §15, §15 Testing → §16, etc. — a wide rename across `docs/requirements.md` cross-references. Alternative: insert as §12.A (Extract sub-section under Scan) or §12B (sibling) to avoid renumbering.

**Planner action:** Insert as **new §13 Extract**, full renumber. The phase precedent in `.planning/REQUIREMENTS.md` line 92 already references "Section 4" + "Section 13" + "Section 14" — verify these cross-references survive the renumber. Inspect `docs/requirements.md` for all `§N` references that shift; update them in the same plan 10-01 commit. The §12A alternative (sub-section) misrepresents Extract's standalone nature (it's a peer of scan, not a sub-feature) and would set a confusing precedent for future v1.x additions.

**Reviewer:** `docs-writer` + `user-guide-reviewer` in plan 10-01 PR.

### Q7. Makefile `verify-determinism` filename enumeration

**The question:** Does `make verify-determinism` enumerate `testdata/golden/*.json` automatically, or hard-code filenames? If hard-coded, `extract-default.json` must be added explicitly in plan 10-05.

**Planner action:** Inspect `Makefile` (lines 26–60 per Phase 9 research). If hard-coded, add `extract-default.json` in plan 10-05; if globbed, no Makefile change needed. Verify either way that the cross-platform CI matrix runs the new golden on linux/{amd64,arm64} + darwin/{amd64,arm64} + windows/amd64.

**Reviewer:** `devops` in plan 10-05 PR.

### Q8. `docs/extract.md` does NOT exist (CONTEXT.md inaccuracy)

**The question:** CONTEXT.md §1 line 26 states `docs/extract.md` is "populated; not currently a scaffold." Verification at research time (2026-05-21) shows the file does not exist.

**Planner action:** Plan 10-05 authors `docs/extract.md` from scratch (no scaffold to populate). Use `docs/scan.md` (509 lines) as the structural template. Section ordering and section headers should mirror `docs/scan.md` so the documentation suite is consistent. No CONTEXT.md amendment needed — the planner can proceed with the corrected understanding directly.

**Reviewer:** `docs-writer` + `user-guide-reviewer` in plan 10-05 PR.

---

## Mandatory tests the planner must list

### Golden corpus (`testdata/golden/extract-default.json`) — CONTEXT.md §6

12 mandatory rows verbatim (CONTEXT.md §6):

1. Identity — `query="hello"`, `choices=[{"hello"}]`, `WithAlgo(AlgoLevenshtein)` → one Hit, score 1.0.
2. One-of-many — `query="user_id"`, `choices=[{"userId"}, {"unrelated"}, {"USER_ID"}]`, `WithScorer(DefaultScorer())` → Hits sorted score-desc.
3. Below-cutoff — same choices, `WithCutoff(0.99)` → empty `[]Hit{}`.
4. Limit applied — same choices, `WithLimit(1)` → exactly one Hit (the top).
5. Tie-break — crafted choices where two entries score identically; Index-asc ordering verified.
6. WithBreakdown — `WithScorer(DefaultScorer()) + WithBreakdown()` → Hit.Scores populated with AlgoID keys.
7. WithAlgo + WithBreakdown — Hit.Scores has exactly one entry (the chosen AlgoID).
8. Tag passthrough — `choices=[{Name: "x", Tag: 42}]` → `Hit.Choice.Tag == 42`.
9. Empty query — `query=""`, `choices=[{"hello"}]`, `WithAlgo(AlgoLevenshtein)` — pin the actual score (≈0.0 for Levenshtein).
10. Cutoff inclusive boundary — pair whose composite is exactly the Cutoff value → included.
11. WithScorer + no WithCutoff — demonstrates D-11 contextual default (uses `s.Threshold()`).
12. WithAlgo + no WithCutoff — demonstrates D-11 contextual default (uses 0.0).

Planner adds threshold-edge entries beyond these as needed (e.g. NaN/Inf-rejection scenarios are unit-test territory — they fail before reaching scoring — so they do NOT belong in the golden).

Regenerate via `go test -run TestExtractGolden -update ./...` per Phase 1 D-13.

### BDD coverage (`tests/bdd/features/extract.feature`) — CONTEXT.md §7

19 minimum scenarios verbatim (CONTEXT.md §7):

1. Happy path: `Extract` with `WithScorer + WithLimit + WithCutoff` returns expected top-N.
2. `WithAlgo` single-algorithm path.
3. `WithCutoff` overrides `Scorer.Threshold` (D-10).
4. `WithCutoff` absent + `WithScorer` falls back to `Scorer.Threshold()` (D-11).
5. `WithCutoff` absent + `WithAlgo` falls back to 0.0 (D-11).
6. `WithLimit(0)` returns unlimited.
7. `WithLimit(N > len(choices))` returns all without error.
8. Tie-break: equal-score Hits sorted by ascending Index (D-16).
9. `ExtractOne` no-match path: `(zero-Hit, false, nil)`.
10. `ExtractOne` happy path: `(populated-Hit, true, nil)`.
11. `WithBreakdown()` populates `Hit.Scores`; absence leaves it nil.
12. Empty `Choice.Name` returns `ErrInvalidChoice` with collect-all-indices error chain (D-14).
13. Negative `WithLimit` returns `ErrInvalidLimit`.
14. `WithCutoff(NaN | ±Inf | < 0 | > 1)` returns `ErrInvalidCutoff` (D-12).
15. Both `WithScorer` and `WithAlgo` → `ErrConflictingScorer` (D-04).
16. Neither `WithScorer` nor `WithAlgo` → `ErrMissingScorer` (D-04).
17. Tag passthrough: `Hit.Choice.Tag` round-trips unchanged.
18. Duplicate `Choice.Name` entries (different `Tag`) both appear in `[]Hit` (D-15).
19. `goleak.VerifyTestMain(m)` confirms no goroutine leaks.

`bdd-scenario-reviewer` finalises count; minimum coverage above.

### Property tests (`extract_property_test.go`)

| Property | What it verifies | Rationale |
|----------|------------------|-----------|
| `PropExtract_DeterministicAcrossRuns` | Two `Extract` calls with same input return byte-identical output | DET-01 + DET-03 |
| `PropExtract_TieBreakingStable` | Equal-score Hits ordered by ascending Index | D-16 (ROADMAP success criterion 2) — LOAD-BEARING |
| `PropExtract_CutoffInclusive` | Hit with score exactly equal to Cutoff is included | D-12 |
| `PropExtract_LimitMonotone` | `len(Extract(...))` is monotonically non-decreasing as `WithLimit(N)` increases | D-13 |

`testing/quick` (stdlib) per CLAUDE.md "Property tests via `testing/quick` (stdlib)" constraint.

### Benchmarks (`extract_bench_test.go`)

| Benchmark | Purpose |
|-----------|---------|
| `BenchmarkExtract_DefaultScorer_Choices100` | Per-choice cost composition with Scorer.Score |
| `BenchmarkExtract_DefaultScorer_Choices1000` | Same at higher cardinality |
| `BenchmarkExtract_WithBreakdown_Choices100` | Breakdown path cost |
| `BenchmarkExtract_WithoutBreakdown_Choices100` | Non-breakdown path cost (delta against above; Q4) |
| `BenchmarkExtract_SortCost_Choices1000` | Sort step cost (heap-of-K vs full-sort decision; Q1) |
| `BenchmarkExtractOne_Choices1000` | ExtractOne wrapper overhead |

Committed to `bench.txt` in plan 10-04. `benchstat` regression detection per spec §14.4.

### Fuzz target (`extract_fuzz_test.go`)

`FuzzExtract` harness shape:

- Inputs: `query string`, opaque-byte-encoded `[]Choice` (planner shapes the encoding — recommended: length-prefixed `Name` + `Tag` as `string` bytes; not stressed for tag-payload semantics).
- Seed corpus: empty query / single-choice / N=1000 duplicate-Name choices / NaN-rejection scenarios.
- Properties checked: no panic on any input; cutoff comparison never returns NaN; sort never produces inconsistent ordering.

`go test -fuzz` (native, stdlib) per CLAUDE.md "Native Go fuzz" constraint.

---

## Spec-amendment payload for plan 10-01

### Removal — `docs/requirements.md` §4 line 115

**REMOVE this bullet verbatim:**

```
- **Fuzzy-search-style "find similar to one query against a corpus".** Different problem class from collection-pairwise scanning. The provided `scan` sub-package (section 12) scans all pairs in a collection; a query-vs-corpus search optimised for one-to-many lookups (with indexing, prefix trees, BK-trees, or similar) is out of scope for v1. May become a future `fuzzymatch/search` sub-package if demand surfaces.
```

**Replace with an updated bullet acknowledging the in-scope move:**

```
- **Sub-O(N) indexed search (BK-trees, prefix tries, vantage-point indices) for the one-to-many search surface.** The `Extract` and `ExtractOne` surface in section 13 ships in v1.0 with naive O(|choices|) evaluation; indexed acceleration is out of scope for v1 and may become a future `fuzzymatch/search` sub-package if demand surfaces.
```

(The planner refines exact wording with `docs-writer` + `user-guide-reviewer`; the load-bearing change is removing the v1-out-of-scope claim for `Extract` itself.)

### Addition — new §13 Extract section

> Draft outline only. The planner finalises wording with `docs-writer` + `user-guide-reviewer` + `api-ergonomics-reviewer` (final signature lock per D-19). Mirror §12 Scan structurally; reduce where Extract has no equivalent (no within/cross-group passes, no token-bucket, no suppression).

```markdown
## 13. Layer 2.5 — One-to-many search surface (Extract / ExtractOne)

> *Reminder: the `Choice`, `Hit`, `ExtractOption`, `Extract`, and `ExtractOne` shapes
> below are illustrative. The `api-ergonomics-reviewer` and `user-guide-reviewer`
> agents determine the final API. The behavioural contract (Score-desc / Index-asc
> tie-break; cutoff inclusive `>=`; non-nil empty slice on no-matches; collect-all
> Choice.Name validation via errors.Join; DoS warning) is a requirement.*

The `fuzzymatch.Extract` and `fuzzymatch.ExtractOne` functions provide a one-to-many
search surface — find the top-N candidates in a list most similar to a query string.
RapidFuzz `process.extract`-equivalent at the behavioural level. Layered atop the
Phase 8 `*Scorer` (composite mode) AND direct `AlgoID` dispatch (single-algorithm
mode).

Extract is **not** a sub-package — it lives in the root `fuzzymatch` package, alongside
`Validate`, `NewScorer`, and `DefaultScorer`. The root-package placement keeps the
import story minimal for the common consumer case.

### 13.1 Public API

[Code block: Choice, Hit, ExtractOption, WithScorer, WithAlgo, WithCutoff, WithLimit,
WithBreakdown, Extract, ExtractOne signatures with SPEC OVERRIDE annotations per
10-CONTEXT.md §1 + §4 verbatim.]

### 13.2 Cutoff vs Scorer threshold

Cutoff (`WithCutoff`) is Extract's emission filter. Scorer threshold is the Scorer's
`Match()` predicate. They are related but distinct (10-CONTEXT.md §2 D-10).

[Table: contextual default per Scorer mode vs Algo mode per D-11.]

### 13.3 Validation surface

[Table: parameter-strict vs corpus-strict vs lenient per Q2 framework — Cutoff/Limit
strict, Choice.Name strict (collect-all), query lenient.]

### 13.4 Determinism

Extract output is deterministic. Two `Extract` calls on the same input and same option
set produce byte-identical output. Output is sorted by `(Score desc, Index asc)`.
Index uniqueness (D-15) makes the sort key complete by construction; the in-line
completeness assertion is defence-in-depth.

`testdata/golden/extract-default.json` joins the cross-platform CI golden inventory.

Property test `PropExtract_DeterministicAcrossRuns` (in `extract_property_test.go`)
verifies byte-identical output across runs on randomised input.

### 13.5 Performance and worst-case complexity

Worst-case time: O(|choices| · per-pair scoring cost). For 1,000 choices against a
6-algorithm Scorer at ~30 µs per pair, expect ~30 ms total. Linear in `|choices|`;
linear in the Scorer's algorithm cardinality.

### 13.6 Adversarial input — DoS warning [LOAD-BEARING for EXTRACT-05]

> Extract evaluates every choice; its worst-case time is O(|choices| · per-pair
> scoring cost). Consumers exposing Extract to untrusted input (e.g. as a search
> endpoint backend) MUST cap |choices| and the Scorer's algorithm cardinality,
> AND should apply a wall-clock budget to the call.

[Same DoS-warning paragraph appears verbatim in: `Extract` godoc as the SECOND
paragraph after the one-line summary; `docs/extract.md` as a top-level "Security
considerations" section; `examples/extract-demo/main.go` comment block.]

### 13.7 Tie-breaking invariant

Hits ordered by `(Score desc, Index asc)` per 10-CONTEXT.md D-16. Index uniqueness
makes the sort key complete. Property test `PropExtract_TieBreakingStable` verifies
the invariant.

### 13.8 Repository layout

[Code block: extract.go, extract_options.go, extract_test.go, extract_options_test.go,
extract_property_test.go, extract_fuzz_test.go, extract_bench_test.go, examples/
extract-demo/, docs/extract.md, tests/bdd/features/extract.feature, tests/bdd/steps/
extract_steps.go, testdata/golden/extract-default.json]
```

### SPEC OVERRIDE annotations in source godoc

Add to the godoc of each of: `Extract`, `ExtractOne`, `Choice`, `Hit`:

```go
// SPEC OVERRIDE (Phase 10): the API surface defined in this declaration is
// the LOCKED form per .planning/phases/10-extract-api/10-CONTEXT.md (D-01..D-19,
// 2026-05-21). The previously-out-of-scope status in docs/requirements.md §4
// was removed in the same commit; the new §13 Extract section was added in
// lockstep. The api-ergonomics-reviewer sign-off is recorded in plan 10-01's
// PR description.
```

(Customise the field-specific text — D-01 + D-02 + D-03 for `Choice` + `Hit`; D-04 + D-05 + D-08 for `Extract` + `ExtractOne`.)

---

## Code Examples (verified patterns from existing project code)

### Sentinel error declaration (4-section godoc per Phase 8.5 Q4)

```go
// errors.go — pattern copied verbatim from existing ErrInvalidAlgoID etc.

// ErrInvalidCutoff indicates a WithCutoff option was constructed with a
// value outside [0.0, 1.0], or with NaN / ±Inf. The cutoff is Extract's
// emission filter; the value must be finite and in the same range as a
// composite Scorer.Score result.
//
// Common causes: passing a percentage value (e.g. 85.0) in the mistaken
// belief that the cutoff is in [0, 100]; passing a NaN computed by an
// upstream arithmetic step; passing a negative tuning parameter.
//
// Resolution: pass a value in [0.0, 1.0] (e.g. 0.85). For the contextual
// default behaviour — falling back to the Scorer's threshold or 0.0
// depending on whether WithScorer or WithAlgo is set — omit WithCutoff
// entirely; see Extract godoc for the contextual default rule.
//
// Example:
//
//	_, err := fuzzymatch.Extract(query, choices,
//	    fuzzymatch.WithScorer(s),
//	    fuzzymatch.WithCutoff(0.85),
//	)
//	if errors.Is(err, fuzzymatch.ErrInvalidCutoff) { /* diagnostic */ }
var ErrInvalidCutoff = errors.New("fuzzymatch: invalid cutoff (must be finite, in [0.0, 1.0])")
```

(Replicate for `ErrMissingScorer`, `ErrConflictingScorer`, `ErrInvalidLimit`, `ErrInvalidChoice`.)

### Choice + Hit type declarations (mirroring scan.Item + scan.Warning)

```go
// extract.go

// Choice is one candidate string in an Extract or ExtractOne call.
// Consumers build via struct literal:
//
//	choices := []fuzzymatch.Choice{
//	    {Name: "user_id", Tag: column1},
//	    {Name: "userId",  Tag: column2},
//	}
//
// Concurrency: Choice is a plain data struct with no methods and no
// internal synchronisation. Consumers are responsible for not mutating
// a Choice that Extract is currently reading.
//
// SPEC OVERRIDE (Phase 10): see plan 10-01's PR for the
// api-ergonomics-reviewer sign-off.
type Choice struct {
    // Name is the candidate string being compared against the query.
    // Required, non-empty — Extract returns ErrInvalidChoice (wrapped
    // with the offending index, joined via errors.Join across the
    // whole choices slice) when Name is the empty string.
    Name string

    // Tag is opaque consumer data. The library does not interpret it;
    // it appears unchanged in Hit.Choice.Tag. Use it to carry the
    // consumer's domain object reference, source-file line numbers,
    // schema paths, or any other context useful in downstream code.
    //
    // Security note: Tag is never stringified inside error messages
    // or panic values. Only the int index of an offending Choice
    // appears in validation errors. Consumers may safely store
    // sensitive data in Tag without risking leakage through the
    // error surface.
    Tag any
}

// Hit is one matched candidate returned by Extract or ExtractOne.
//
// SPEC OVERRIDE (Phase 10): Scores is map[fuzzymatch.AlgoID]float64
// (typed enum keys), extending the Phase 8 ScoreAll override
// (§8.3 + §8.6) and the Phase 9 Warning.Scores override (§12.1) for
// the same typed-enum-keys rationale. The map is nil unless the
// Extract call included the WithBreakdown() option; see WithBreakdown
// godoc. See 10-CONTEXT.md §1 D-03 and the api-ergonomics-reviewer
// sign-off recorded in plan 10-01's PR.
//
// Concurrency: Hit is a plain data struct. The map in Scores is
// freshly allocated by Extract for each emitted Hit; consumers may
// mutate it freely without affecting other Hit values.
type Hit struct {
    // Score is the composite (WithScorer mode) or single-algorithm
    // (WithAlgo mode) similarity score in [0.0, 1.0].
    Score float64

    // Choice is the original Choice as passed in the choices slice,
    // round-tripped intact. Tag identity (pointer or value) is
    // preserved.
    Choice Choice

    // Index is the position of this Choice in the input choices slice.
    // Used as the tie-break secondary key (Score desc, Index asc) per
    // 10-CONTEXT.md D-16. Useful for consumers wanting to mutate the
    // source slice based on Extract output.
    Index int

    // Scores carries the per-algorithm breakdown from
    // Scorer.ScoreAndAll(query, Choice.Name) — populated only when
    // the Extract call included WithBreakdown(). nil otherwise.
    //
    // SPEC OVERRIDE (Phase 10): map[fuzzymatch.AlgoID]float64 (typed
    // enum keys) per 10-CONTEXT.md §1 D-03. Iteration order is
    // non-deterministic per Go map semantics; consumers requiring
    // stable order MUST sort the keys themselves (typically via
    // fuzzymatch.AlgoIDs() then key-lookup).
    Scores map[AlgoID]float64
}
```

---

## Common Pitfalls (load-bearing — to be addressed in plan reviews)

### Pitfall 1: Calling `Scorer.Match` for cutoff comparison

**What goes wrong:** Implementing the inner loop with `if s.Match(q, c.Name)` instead of `if s.Score(q, c.Name) >= effectiveCutoff`. `Match` uses `Scorer.Threshold`, not the effective Extract cutoff — breaks D-10.

**How to avoid:** Always call `s.Score(q, c.Name)` and compare against the locally-computed `effectiveCutoff` per D-11. Document in inner-loop comment block.

**Warning signs:** BDD scenario "WithCutoff overrides Scorer.Threshold" (D-10) fails.

### Pitfall 2: Index reassignment after sort

**What goes wrong:** Implementing the sort step to rewrite `Hit.Index` to the post-sort position rather than preserving the original input position.

**How to avoid:** `Hit.Index` is the **input** index, set once at scoring time and never modified. The sort step reorders Hits; their `Index` fields stay attached.

**Warning signs:** Property test `PropExtract_TieBreakingStable` fails; consumers report "I sorted my source slice by Hit.Index and got back what looked like the same slice."

### Pitfall 3: Re-allocating Hit.Scores when WithBreakdown is off

**What goes wrong:** Always calling `Scorer.ScoreAndAll` and discarding the map. Defeats the cost-recovery handle D-06 promises.

**How to avoid:** Branch at option-parsing per Q4. Two distinct scoring paths: `Scorer.Score` (no map alloc) and `Scorer.ScoreAndAll` (one map alloc per emitted Hit).

**Warning signs:** Benchmark `BenchmarkExtract_WithoutBreakdown_Choices100` shows the same alloc count as `BenchmarkExtract_WithBreakdown_Choices100`.

### Pitfall 4: Forgetting empty `query` is lenient

**What goes wrong:** Adding `if query == "" { return nil, ErrInvalidQuery }` at the validation gate. Violates D-14 (query is comparison data, lenient; algorithm's per-input empty-string rule applies).

**How to avoid:** Do NOT validate `query` for emptiness. Pass to Scorer.Score / dispatch[id] unchanged. Document explicitly in Extract godoc.

**Warning signs:** BDD scenario "empty query proceeds with algorithm-specific empty-string rule" fails (this would be a new scenario beyond CONTEXT §7's 19 — add if `bdd-scenario-reviewer` requests).

### Pitfall 5: WithLimit truncating before sort

**What goes wrong:** Truncating the candidate slice to `WithLimit(N)` entries before sorting. Sort gives correct top-N only if applied to ALL candidates.

**How to avoid:** Sort first, then truncate. (Or use heap-of-K hybrid if Q1 plumbing lands.)

**Warning signs:** Property test `PropExtract_LimitMonotone` fails; consumers report "I asked for top-5 and got the first 5 alphabetical matches, not the 5 highest-scoring."

### Pitfall 6: Map iteration leaking into Hit.Scores ordering

**What goes wrong:** Consumer assumes deterministic ordering when iterating `Hit.Scores`. Go map iteration is randomised.

**How to avoid:** Document explicitly in Hit.Scores godoc: "iteration order is non-deterministic; sort keys via `fuzzymatch.AlgoIDs()` for stable display." Same contract as `Scorer.ScoreAll` and `scan.Warning.Scores`.

**Warning signs:** Consumer prints `Hit.Scores` in golden test; values vary across runs.

### Pitfall 7: DoS warning buried

**What goes wrong:** DoS warning placed in a `docs/extract.md` "Notes" section near the bottom, where consumers scanning a search-API docs page never reach it.

**How to avoid:** DoS warning is the **second paragraph** of `Extract`'s godoc (right after the one-line summary), the **first top-level section** in `docs/extract.md` Security considerations heading, and a **comment block at the top** of `examples/extract-demo/main.go`. `security-reviewer` signs off in plan 10-05.

**Warning signs:** ROADMAP success criterion 4 fails the verification gate ("adversarial-input DoS warning appears prominently").

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Validation-error accumulation | Custom multi-error type | `errors.Join` from stdlib | Phase 9 D-03 / D-05 / D-06 precedent; `errors.Is`/`errors.As` walk `Unwrap() []error` automatically |
| Stable sort of `[]Hit` | hand-rolled mergesort/quicksort | `sort.SliceStable` | Stable, deterministic across platforms; project's existing pattern |
| Score-desc + Index-asc compound key | manual two-pass sort | Single `sort.SliceStable` with `Score > || (Score == && Index <)` predicate | Standard pattern |
| Heap-of-K top-N | bespoke priority queue | `container/heap` (stdlib) **if** Q1 picks heap-of-K | YAGNI — full-sort is fine for v1.0 |
| Per-pair similarity | hand-rolled scoring loop | `Scorer.Score` / `Scorer.ScoreAndAll` / `dispatch[id]` | Phase 8's FMA-defeating double-cast lives there; Extract defers entirely |
| Cutoff filter | bespoke filtering | `if score >= effectiveCutoff { append(...) }` | Standard pattern; inline in the scoring loop is idiomatic Go |

**Key insight:** Extract is **scaffolding around Phase 8** — pre-flight validation, per-choice scoring delegation, cutoff filter, sort, limit. Every line of float arithmetic should be a delegated call. The risk surface is highest in the option-validation pipeline (5 sentinels, 4 strict-vs-lenient rules per Q2 framework) and the sort step (determinism gate). The benchmark gate is non-negotiable for the WithBreakdown delta.

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `docs/requirements.md` §4 line 115 "Fuzzy-search-style …" out-of-scope | Extract / ExtractOne in v1.0 scope (D-18 amends spec §4 in plan 10-01) | 2026-05-13 (PROJECT.md Key Decisions) | Spec amendment in plan 10-01 commit; new §13 added in lockstep |
| Spec illustrative `Match` result struct | LOCKED as `Hit` per D-02 | 10-CONTEXT.md 2026-05-21 | Avoids Scorer.Match grep collision; matches Elasticsearch/Algolia convention |
| RapidFuzz Python `(choice, score, index) | None` for extractOne | `(Hit, bool, error)` Go idiom per D-05 | 10-CONTEXT.md 2026-05-21 | Error channel separates "no match" from "config invalid"; comma-ok core preserved |

**Deprecated / outdated:**

- `docs/requirements.md` §4 line 115 bullet — REMOVE in plan 10-01.
- `llms.txt` line 15 placeholder + `llms-full.txt` line 19 placeholder — REPLACE with actual symbol entries in plan 10-05.
- `docs/tuning.md` line 178 reference to "the one-to-many `Extract` API" — already present (no change), add back-link to `docs/extract.md` once that file exists (plan 10-05).

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `docs/extract.md` does not exist at research time, despite CONTEXT.md §1 line 26 claiming it is "populated" | Q8 + Plan 10-05 | LOW — plan 10-05 authors from scratch using `docs/scan.md` as template; the CONTEXT.md inaccuracy is documented here so the planner does not waste time looking for a non-existent scaffold. **[VERIFIED: `ls docs/extract.md` returned non-existent at research time 2026-05-21]** |
| A2 | `Scorer.NormalisationOptions() (NormalisationOptions, bool)` accessor (Phase 9 addition) is present and stable | Existing-pattern map; not consumed by Extract | NONE — Extract does not normalise. **[VERIFIED: scorer.go:513]** |
| A3 | `Scorer.ScoreAndAll(a, b) (float64, map[AlgoID]float64)` (Phase 9 CI-fix) is present and used by Extract WithBreakdown path | D-06; Q4 | HIGH — D-06 names `ScoreAndAll` explicitly. **[VERIFIED: scorer.go:588]** |
| A4 | `dispatch[id]` is reachable for `WithAlgo(id)` mode and returns `func(a, b string) float64` matching Scorer.Score's signature | D-04; Pattern X | NONE — Phase 7 populated all 23 slots. **[VERIFIED: algoid.go:340-354]** |
| A5 | `ErrInvalidAlgoID` (existing root sentinel) is reusable by `WithAlgo(id)` validation; Phase 10 does NOT add a sixth sentinel for this | Plan 10-01; Existing-pattern map | NONE — Phase 8 + 9 use this sentinel for the same `int(id) >= numAlgorithms || dispatch[id] == nil` gate. **[VERIFIED: errors.go:124]** |
| A6 | `ErrInternalInvariantViolated` (existing root sentinel) is reusable by Extract's in-line sort-stability assertion; Phase 10 does NOT add another sentinel for the assertion | Q5; Plan 10-03 | NONE — Phase 9 D-06 used this for `assertSortKeyComplete`. **[VERIFIED: errors.go:240 + scan/scan.go:793]** |
| A7 | The cross-platform CI matrix (linux/{amd64,arm64} + darwin/{amd64,arm64} + windows/amd64) covers the new `testdata/golden/extract-default.json` automatically because `verify-determinism` Makefile target iterates `testdata/golden/*.json` | Q7 | LOW — if hard-coded, plan 10-05 adds the file in the Makefile. **[ASSUMED]** until inspected. |
| A8 | `WithLimit(0) = unlimited` is the idiomatic Go default (vs `WithLimit(-1)` or absent-option-required) | D-13 | NONE — D-13 LOCKED. **[VERIFIED: CONTEXT.md D-13 verbatim]** |
| A9 | Spec section renumbering from inserting new §13 (existing §13 Determinism → §14, §14 Performance → §15, §15 Testing → §16) is the right choice over a §12.A sub-section | Q6 | LOW-MEDIUM — alternative is §12.A but misrepresents Extract's standalone nature. Planner decides with docs-writer + user-guide-reviewer in plan 10-01 PR. **[ASSUMED]** — recommended path. |
| A10 | The `WithAlgo(AlgoID)` name (D-04 abbreviation to dodge `WithAlgorithm(AlgoID, float64) ScorerOption` arity collision) will pass `api-ergonomics-reviewer` review; fallback is `WithAlgorithmID(AlgoID)` | D-04; Plan 10-01 | LOW — `api-ergonomics-reviewer` may push back; CONTEXT.md "Specifics" line 304 acknowledges the fallback. **[ASSUMED]** — planner records reviewer's call in plan 10-01 PR. |

---

## Validation Architecture

`workflow.nyquist_validation == true` (`.planning/config.json` per Phase 9 research). This section is REQUIRED.

### Test Framework

| Property | Value |
|----------|-------|
| Framework | stdlib `testing` (root tests); `cucumber/godog v0.15.0` + `testify v1.10.0` + `goleak v1.3.0` (BDD) |
| Config file | none — `go test ./...` is sufficient at root; `tests/bdd/go.mod` is the BDD harness module |
| Quick run command | `go test -race -shuffle=on -count=1 ./...` (root unit + property + fuzz seed) |
| Full suite command | `make check && make test-bdd && make verify-determinism` |

### Phase Requirements → Test Map

| Req ID | Behaviour | Test Type | Automated Command | File Exists? |
|--------|-----------|-----------|-------------------|--------------|
| EXTRACT-01 | `Extract(q, choices, opts) []Hit` returns top-N | unit + BDD | `go test -run TestExtract_HappyPath ./... && cd tests/bdd && go test -run TestBDDSuite -godog.tags @extract ./...` | ❌ Wave 0 |
| EXTRACT-02 | `ExtractOne(q, choices, opts) (Hit, bool, error)` | unit + BDD | `go test -run TestExtractOne_.* ./... && cd tests/bdd && go test -run TestBDDSuite -godog.tags @extract @extractone ./...` | ❌ Wave 0 |
| EXTRACT-03 | Pluggable scorer (`WithScorer` XOR `WithAlgo`) + cutoff + limit | unit + BDD | `go test -run "TestExtract_.*Scorer\|TestExtract_.*Algo\|TestExtract_Cutoff\|TestExtract_Limit" ./...` | ❌ Wave 0 |
| EXTRACT-04 | Deterministic tie-break (`Score desc, Index asc`) | property + golden | `go test -run "TestPropExtract_TieBreakingStable\|TestExtractGolden" ./...` | ❌ Wave 0 |
| EXTRACT-05 | Worst-case complexity + DoS warning documented | manual review + grep | `grep -r "DoS\|adversarial" docs/extract.md extract.go examples/extract-demo/main.go` returns ≥ 3 hits | ❌ Wave 0 |
| DET-04 | NaN/Inf/-0 handling | property | `go test -run "TestPropExtract_NoNaN\|TestPropExtract_NoInf" ./...` (trivially holds — Extract does no float arithmetic) | ❌ Wave 0 |
| DET-05 | Golden inventory covers extract-default.json | golden | `ls testdata/golden/extract-default.json && go test -run TestExtractGolden ./...` | ❌ Wave 0 |
| TEST-05 | BDD scope incl. extract.feature | godog | `cd tests/bdd && go test ./...` | ❌ Wave 0 (feature file) |
| DX-02 | godoc Example per public func | example test | `go test -run "Example.*" ./...` | ❌ Wave 0 |
| DX-04 | docs/extract.md populated | manual review | `markdownlint-cli2 docs/extract.md && grep -L 'TBD' docs/extract.md` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `go test -race -shuffle=on -count=1 ./...` (quick run); the changed file's test target if granular.
- **Per wave merge:** `make check && make test-bdd` (full root + BDD suite).
- **Phase gate:** `make check && make test-bdd && make verify-determinism` ALL green on origin/main CI before the verification gate (per `feedback_ci_before_verification_gate`). Verify via `gh run list` post-push; do NOT approve the gate while origin CI is red.

### Wave 0 Gaps

The Extract surface does not yet exist. ALL test infrastructure is created by Phase 10 plans (file list verbatim from the plan-slicing table above):

- [ ] `extract.go` — Choice, Hit, Extract, ExtractOne
- [ ] `extract_options.go` — ExtractOption + 5 With* + extractConfig + validation pipeline
- [ ] `extract_test.go` — black-box unit tests
- [ ] `extract_options_test.go` — option-validation tests
- [ ] `extract_property_test.go` — 4 property tests
- [ ] `extract_fuzz_test.go` — FuzzExtract
- [ ] `extract_bench_test.go` — benchmark suite (6 benchmarks)
- [ ] `extract_golden_test.go` — golden-file diff test
- [ ] `testdata/golden/_staging/extract.json` — staging file
- [ ] `testdata/golden/extract-default.json` — golden corpus (12+ rows)
- [ ] `tests/bdd/features/extract.feature` — BDD scenarios (19+ scenarios)
- [ ] `tests/bdd/steps/extract_steps.go` — step definitions + ExtractContext + InitExtractSteps
- [ ] `examples/extract-demo/main.go` + `main_test.go` + `go.mod` — runnable demo + meta-test
- [ ] `docs/extract.md` — full population from scratch
- [ ] `bench.txt` — extended with extract benchmarks
- [ ] `llms.txt` + `llms-full.txt` — synced (`make verify-llms-sync` green)
- [ ] `CHANGELOG.md` — Phase 10 entries under `[Unreleased]`
- [ ] `.planning/REQUIREMENTS.md` — EXTRACT-01..05 flipped to Complete
- [ ] `docs/requirements.md` — §4 line 115 removed + new §13 added in plan 10-01

---

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | Extract is a pure-function library; no identity context |
| V3 Session Management | no | no session state |
| V4 Access Control | no | no access boundaries; consumer enforces |
| V5 Input Validation | yes | D-12 (Cutoff strict NaN/Inf/range), D-13 (Limit strict), D-14 (Choice.Name strict via errors.Join), D-04 (scorer-XOR-algo). Five strict gates + one lenient (query) per Q2 framework. |
| V6 Cryptography | no | no crypto |
| V7 Error Handling | yes | Five sentinels with 4-section godoc; `errors.Is`/`errors.Join` discrimination; in-line completeness assertion panic with `ErrInternalInvariantViolated` (defence-in-depth, unreachable in correct usage per D-15 + D-16). |
| V9 Communication | no | no I/O |
| V12 Resource Files | no | no file I/O |

### Known Threat Patterns for Extract

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Adversarial input — large `|choices|` with low cutoff and unlimited Limit causing extended evaluation | Denial of Service | **EXTRACT-05 LOAD-BEARING.** DoS warning as: (a) Extract godoc 2nd paragraph; (b) docs/extract.md top-level Security considerations section; (c) examples/extract-demo/main.go comment block. Consumer responsibility: cap \|choices\|; cap algorithm cardinality; apply wall-clock budget. `security-reviewer` signs off final wording in plan 10-05. |
| Pathological per-pair cost (long strings × high algorithm cardinality) | Denial of Service | `validatePathologicalThreshold = 65,536` (validate.go:73) already applies at the per-pair `Validate` surface; Scorer.Score inherits implicitly. Extract documents the linear-in-\|choices\| × per-pair-cost composition. |
| Panic on malformed UTF-8 in query or Choice.Name | Tampering / DoS | Pure-Go stdlib `unicode/utf8` is panic-safe; algorithms tested with non-UTF-8 byte sequences in FuzzExtract (plan 10-04). No panic on any consumer-supplied input. |
| Tag field carrying sensitive data leaking into errors | Information Disclosure | `Tag any` is consumer-supplied; Extract never stringifies it inside error messages or panics. Error wraps include `choices[i].Name` (already consumer-supplied; same surface) and indices — Tag never appears. Documented in `Choice.Tag` godoc verbatim from `scan.Item.Tag` precedent. |
| In-line completeness assertion panic killing consumer's process | Tampering / DoS | Reachable only on a library bug (D-15 + D-16 + Index uniqueness make the panic unreachable in correct usage). Wraps `ErrInternalInvariantViolated`; consumer can recover via `errors.Is(r.(error), fuzzymatch.ErrInternalInvariantViolated)`. Phase 9 D-06 precedent. |
| Map iteration leaking ordering via Hit.Scores | Information Disclosure (weak) | Documented in Hit.Scores godoc; consumer sorts keys themselves. Same contract as Scorer.ScoreAll / scan.Warning.Scores. |

**STRIDE summary:** Extract's threat surface is dominated by DoS (input size × per-pair cost) and one Information Disclosure pattern (Tag in error messages, ruled out by design). The project-wide threat model from Phases 8 + 9 fully covers the Scorer / scan sides; Extract adds the one-to-many enumeration layer with the prominent DoS warning as the load-bearing security artefact (EXTRACT-05).

---

## Sources

### Primary (HIGH confidence)

- `.planning/phases/10-extract-api/10-CONTEXT.md` — 19 LOCKED decisions D-01..D-19 + Claude's Discretion + mandatory coverage (§6, §7) + Deferred Ideas + Specifics + Canonical References block
- `.planning/phases/10-extract-api/10-DISCUSSION-LOG.md` — audit trail
- `.planning/ROADMAP.md` Phase 10 section (lines 214–222)
- `.planning/REQUIREMENTS.md` lines 90–96 + line 264 + line 104
- `.planning/PROJECT.md` Key Decisions table — Extract scope-flip 2026-05-13
- `docs/requirements.md` §4 (line 115 to amend), §6, §6.A, §8, §9, §12 (structural template), §13 (current Determinism), §14, §15
- `.planning/phases/08-composite-scorer/08-CONTEXT.md` §1, §2, §5
- `.planning/phases/09-collection-scan-sub-package/09-CONTEXT.md` §1, §2 D-03/D-05/D-06, §4 D-07, §5 D-08, Code Context
- `.planning/phases/09-collection-scan-sub-package/09-RESEARCH.md` — structural template for this file
- `.planning/phases/08.5-review-remediation-gate/08.5-CONTEXT.md` Q2, Q4, Q6b
- `scorer.go` (lines 75–308 NewScorer; 352–389 Score; 398–402 Match; 447–449 Threshold; 466–472 Algorithms; 513+ NormalisationOptions; 546+ ScoreAll; 588–608 ScoreAndAll; 634+ DefaultScorerOptions; 677–679 DefaultScorer)
- `scan/scan.go` (lines 85–119 Item; 133–200 Config; 224–264 Warning; 297–305 DefaultConfig; 455+ Check; 793 assertSortKeyComplete)
- `algoid.go` (line 47 AlgoID; 187 numAlgorithms; 213 String; 312 AlgoIDs; 340–354 dispatch)
- `errors.go` (line 67 ErrInvalidQGramSize 4-section template; 124 ErrInvalidAlgoID re-use; 211 ErrMissingThreshold; 240 ErrInternalInvariantViolated)
- `validate.go` (line 73 validatePathologicalThreshold)
- `tests/bdd/features/scan.feature` (lines 1–60) — feature-file pattern
- `tests/bdd/steps/scan_steps.go` (full) — step-definitions pattern
- `examples/scan-demo/main.go` (full) — example pattern
- `testdata/golden/scan-default.json` — golden schema
- `docs/scan.md` (full) — docs structure template
- `docs/scorer.md` (full) — Scorer docs cross-reference target
- `docs/tuning.md` line 178 — existing Extract back-link

### Secondary (HIGH-MEDIUM confidence)

- RapidFuzz `process.extract` docs at `https://rapidfuzz.github.io/RapidFuzz/Usage/process.html` — behavioural equivalence reference [CITED]
- `.claude/skills/algorithm-correctness-standards/SKILL.md`
- `.claude/skills/determinism-standards/SKILL.md`
- `.claude/skills/algorithm-licensing-standards/SKILL.md`
- `.claude/skills/go-coding-standards/SKILL.md`
- `.claude/skills/go-testing-standards/SKILL.md`
- `.claude/skills/performance-standards/SKILL.md`
- `.claude/skills/documentation-standards/SKILL.md`
- `.claude/skills/fuzzymatch-review-protocol/SKILL.md`
- `CLAUDE.md` (root) — Project Skills directory; agent gates; British English; CI-only releases
- User-memory `feedback_review_during_execution` — Per-plan reviewer engagement
- User-memory `feedback_phase_execution_serial` — Serial plan execution
- User-memory `project_no_github_issues` — Skip issue-related findings
- User-memory `feedback_ci_before_verification_gate` — Origin CI green before gate
- User-memory `feedback_yagni_for_tuning_knobs` — Heap-of-K threshold private constant
- User-memory `project_sdk_wave_mapping_bug` — Read wave from plan frontmatter

### Tertiary (MEDIUM-LOW confidence)

- The cross-platform behaviour of `sort.SliceStable` on identical input on Go 1.26.3 — assumed deterministic from Go stdlib semantics. Verified empirically by existing scorer-default.json / algorithms.json / scan-default.json passing on the CI matrix; same expectation applies to extract-default.json.
- Whether the Makefile `verify-determinism` target enumerates `testdata/golden/*.json` automatically or hard-codes filenames — needs inspection in plan 10-05 (Q7).
- `docs/extract.md` status — CONTEXT.md §1 line 26 claims "populated"; verification at research time shows file does not exist. Plan 10-05 authors from scratch (Q8 / A1).

## Metadata

**Confidence breakdown:**

- **Decision summary (D-01..D-19):** HIGH — verbatim from CONTEXT.md; nothing inferred.
- **Source-of-truth pointers:** HIGH — every entry verified by `grep` / `Read` / `ls` at research time.
- **Plan slicing (5-plan starting shape):** HIGH — derived from CONTEXT.md D-17 verbatim + Phase 9's 8-plan precedent scaled to Phase 10's smaller surface area.
- **Mandatory tests (golden + BDD + property + bench + fuzz):** HIGH — verbatim from CONTEXT.md §6 + §7 + plan-slicing recommendation.
- **Existing-pattern map:** HIGH — every cross-reference verified against the cited file:line.
- **Spec-amendment payload:** HIGH on the removal (§4 line 115 verbatim); MEDIUM-HIGH on the new §13 draft (planner finalises wording per Q6).
- **Risks/unknowns Q1–Q8:** HIGH — each is a Claude's-Discretion item explicitly delegated by CONTEXT.md §5 + the planner question form derived directly.
- **Assumptions A1..A10:** MEDIUM-HIGH — A1 (docs/extract.md non-existent), A7 (Makefile globbing), A9 (spec renumbering), A10 (WithAlgo name) flagged for inspection / reviewer confirmation; A2..A6, A8 verified.

**Research date:** 2026-05-21
**Valid until:** 2026-06-20 (30-day stable horizon; CONTEXT.md is the locked input, so research is structurally stable as long as Phase 10 is the next phase to execute).

---

*Phase: 10 — Extract API*
*Research synthesised: 2026-05-21*
