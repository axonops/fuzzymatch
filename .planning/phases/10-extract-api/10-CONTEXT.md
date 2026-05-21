# Phase 10: Extract API - Context

**Gathered:** 2026-05-21
**Status:** Ready for planning

<domain>
## Phase Boundary

Ship the one-to-many search surface — `fuzzymatch.Extract` and `fuzzymatch.ExtractOne` — RapidFuzz `process.extract`-equivalent for "find the top-N best matches in a candidate list" workflows. Layered atop the Phase 8 `*Scorer` (composite mode) AND direct `AlgoID` dispatch (single-algorithm mode). Lives in the root `fuzzymatch` package (NOT a sub-package — unlike `scan`).

**Public surface delivered (modulo §1 below — exact final form per `api-ergonomics-reviewer` PR sign-off):**

- `type Choice struct { Name string; Tag any }` — one candidate string + opaque consumer payload (mirrors `scan.Item` pattern minus `Group`/`SilenceLint`).
- `type Hit struct { Score float64; Choice Choice; Index int; Scores map[AlgoID]float64 }` — one matched candidate. `Scores` is `nil` unless `WithBreakdown()` was passed.
- `type ExtractOption func(*extractConfig) error` — functional-options type.
- `func WithScorer(s *Scorer) ExtractOption` — scoring via a composite Scorer.
- `func WithAlgo(id AlgoID) ExtractOption` — scoring via a single algorithm (chosen name to dodge the existing `WithAlgorithm(AlgoID, float64) ScorerOption` collision).
- `func WithCutoff(t float64) ExtractOption` — minimum-score filter.
- `func WithLimit(n int) ExtractOption` — result-count cap.
- `func WithBreakdown() ExtractOption` — populate `Hit.Scores` (extra work per choice).
- `func Extract(query string, choices []Choice, opts ...ExtractOption) ([]Hit, error)` — returns score-desc, index-asc sorted Hits; `[]Hit{}` (non-nil) on no matches.
- `func ExtractOne(query string, choices []Choice, opts ...ExtractOption) (Hit, bool, error)` — returns the single best Hit and `true`, or zero-Hit and `false` on no match. (Error precedes the comma-ok pair so consumers can distinguish "no match" from "config invalid".)
- **Sentinel errors** (added to root `errors.go`): `ErrMissingScorer`, `ErrConflictingScorer`, `ErrInvalidCutoff`, `ErrInvalidLimit`, `ErrInvalidChoice`. Possibly `ErrEmptyChoices` if D-09 (empty `choices []` handling) lands strict; see Claude's Discretion below.
- **Determinism artefacts:** `testdata/golden/extract-default.json` (cross-platform byte-identical, joins the five-file golden inventory), `PropExtract_DeterministicAcrossRuns`, `PropExtract_TieBreakingStable`, `PropExtract_CutoffInclusive`, `PropExtract_LimitMonotone`.
- **BDD:** `tests/bdd/features/extract.feature`.
- **Docs:** new `docs/extract.md` (populated; not currently a scaffold), `docs/scorer.md` cross-reference, `docs/tuning.md` "one-to-many" pointer (already references Extract at `docs/tuning.md:178`), `README.md` quickstart snippet, `llms.txt` + `llms-full.txt` sync.
- **Example:** `examples/extract-demo/main.go` runnable + meta-tested (golden stdout).
- **Performance:** worst-case complexity (O(|choices| · per-pair-scoring-cost)) documented in godoc with a prominent **adversarial-input DoS warning** (the most exposed one-to-many surface — load-bearing per ROADMAP success criterion 4).

**Closes:** EXTRACT-01 through EXTRACT-05.

**Spec amendment lands in plan 10-01's commit (Phase 8/9 precedent):**

- `docs/requirements.md` §4: REMOVE the "Fuzzy-search-style 'find similar to one query against a corpus'" out-of-scope bullet (lines ~115).
- `docs/requirements.md` ADD a new section (likely §13, alphabetically/structurally adjacent to scan §12) — formal Extract surface definition mirroring §12's depth.
- SPEC OVERRIDE note in source godoc at the foundation symbols + back-reference to this CONTEXT.md.
- `api-ergonomics-reviewer` sign-off recorded in 10-01's PR description (Phase 7 plan 07-02 / Phase 8 plan 08-03 / Phase 9 plan 09-01 precedent).

**Out of scope:**

- Streaming `iter.Seq[Hit]` Extract variant — V2-API-03.
- Parallel goroutine fan-out — V2-API-04.
- Indexing (BK-trees, prefix tries) for sub-O(N) search — possible `fuzzymatch/search` sub-package post-v1.x; not v1.0.
- New algorithms — catalogue is locked at 23.
- Choice-level suppression (`Choice.SilenceLint` parity with `scan.Item`) — explicitly rejected in D-12 below as scope creep.

</domain>

<decisions>
## Implementation Decisions

### §1. Public surface shape — LOCKED

- **D-01:** **`Choices` is `[]Choice` where `Choice = struct { Name string; Tag any }`** — mirrors `scan.Item`'s `Name`/`Tag` pattern minus `Group` and `SilenceLint`. Consumers attach their domain object via `Tag` and read it back unchanged from `Hit.Choice.Tag`. Plain `[]string` was rejected to preserve tag-passthrough consistency across Layers 2 (Scorer) and 3 (scan, Extract). Generic `Extract[T]` was rejected for v1.0 — too much teaching surface; revisit at v2.

- **D-02:** **Result struct is `Hit`** (not `Match`). `Scorer.Match(a, b) bool` already exists as a predicate method; reusing `Match` as a struct creates documentation grep noise even though Go's namespaces tolerate it. `Hit` is the established search-API convention (Elasticsearch, Algolia) and reads naturally as "top 5 hits".

- **D-03:** **`Hit` fields nested with explicit Index:** `Hit{Score float64; Choice Choice; Index int; Scores map[AlgoID]float64}`. Score is the composite or single-algo score. `Choice` is the original `Choice` struct as-passed (Name + Tag). `Index` is the position in the input `choices` slice — useful for the tie-break invariant AND for consumers that want to mutate their source slice based on Extract output. `Scores` is `nil` unless `WithBreakdown()` was passed (D-06).

- **D-04:** **Pluggable scoring via options, single function:** `Extract(q, choices, WithScorer(s) OR WithAlgo(id), ...)`. Exactly one of `WithScorer` and `WithAlgo` is required — `ErrMissingScorer` if neither, `ErrConflictingScorer` if both. The dual-options approach (vs two separate functions) keeps the entry-point surface small and uses the option-validation pipeline to enforce the "exactly one" invariant. `WithAlgo` is the chosen name because `WithAlgorithm(AlgoID, float64) ScorerOption` already exists at package scope with different arity — Go does not allow function-name overloading regardless of return type. `WithAlgo` is short, clearly distinct, and unambiguous at the call site.

- **D-05:** **`ExtractOne` returns `(Hit, bool, error)` — error first, then the comma-ok pair.** No-match: zero-`Hit`, `false`, `nil`. Match: populated `Hit`, `true`, `nil`. Config invalid: zero-`Hit`, `false`, non-nil error (typically a sentinel from D-04 or D-08). The error precedes the comma-ok pair so consumers can distinguish "no match" from "config invalid" — a single `(Hit, bool)` return would conflate them, and a sentinel error inside the comma-ok payload would force every call to check for `ErrNoMatch` as well as `ok`. This is the only return-arity that handles all three states cleanly.

  *Discussion-time framing:* the question was answered as "(Hit, bool) — comma-ok idiom". The error channel is necessary regardless to surface config validation failures (consistent with `Extract`'s `(... , error)` return), so the actual final shape is `(Hit, bool, error)`. The `(Hit, bool)` core is preserved verbatim — error is the natural addition for parity with `Extract`.

- **D-06:** **`Hit.Scores` is populated only when `WithBreakdown()` is in the option set.** Default: `Extract` calls `Scorer.Score` (or the single-algo dispatch function) once per choice — one float, no map allocation. With `WithBreakdown()`: `Extract` calls `Scorer.ScoreAndAll` (Phase 9-added combined surface) — same compute, plus a freshly-allocated `map[AlgoID]float64` per Hit. `WithAlgo` mode + `WithBreakdown()` populates a single-entry map (the chosen AlgoID → its score) for symmetry.

  *Performance note:* `WithBreakdown()` is the opt-in cost-recovery handle. Without it, the hot path matches RapidFuzz process.extract throughput.

- **D-07:** **No-argument `WithBreakdown()` — presence enables the breakdown.** Symmetric with `Scorer.WithoutNormalisation()`. Cleanest at the call site; no boolean clutter.

- **D-08:** **`Extract` returns `[]Hit{}` (non-nil empty slice) on no-matches** — matches Phase 9 `scan.Check`'s convention. Consistent with the rest of the library; consumers iterating over the result via `range` never branch on nil/empty.

- **D-09:** **`Choice` is exported (root package), plain struct, no constructor.** Consumers build via struct literal: `[]Choice{{Name: "user_id", Tag: column1}, {Name: "userId", Tag: column2}}`. No `Choice.SilenceLint`, no `Choice.Excluded` — consumers filter their corpus pre-Extract if they need to skip entries. Same shape as `scan.Item`'s direct-construction pattern (Phase 9 §5 Claude's Discretion).

### §2. Cutoff vs Scorer.Threshold semantics — LOCKED

- **D-10:** **`WithCutoff` overrides `Scorer.Threshold` inside Extract.** Extract uses `Scorer.Score` (or `Scorer.ScoreAndAll` with D-06), NOT `Scorer.Match`. The composite is computed once per choice and compared to the effective cutoff. The Scorer's threshold is consulted only as a default fallback (D-11). Mental model: **"Cutoff is Extract's filter; Threshold is the Scorer's predicate for `Match()`. They are related but distinct."**

- **D-11:** **Contextual default for the effective cutoff when `WithCutoff` is absent:**
  - `WithScorer(s)` + no `WithCutoff` → effective cutoff is `s.Threshold()`.
  - `WithAlgo(id)` + no `WithCutoff` → effective cutoff is `0.0` (return everything sorted by score).

  Rationale: Phase 8 made Scorer's threshold a load-bearing calibration parameter — it's right there in the Scorer the consumer already constructed; don't ignore it. Single-algo mode has no threshold to inherit, so the RapidFuzz default (0.0 = return everything sorted, governed by `WithLimit`) applies.

- **D-12:** **Cutoff boundary is inclusive (`>=`); cutoff validation is parameter-strict** (Phase 8.5 Q2 framework). `WithCutoff(t)` rejects `NaN`, `±Inf`, `t < 0`, `t > 1` with `ErrInvalidCutoff`. Matches `Scorer.Match`'s inclusive boundary and `Scorer.Threshold`'s [0.0, 1.0] range.

### §3. Defaults & edge-case behaviour — LOCKED

- **D-13:** **`WithLimit` defaults to `0 = unlimited`** — returns every Hit passing the cutoff, sorted score-desc. `WithLimit(0)` is equivalent to omitting `WithLimit`. Negative values → `ErrInvalidLimit` (parameter-strict). `WithLimit(N)` where N exceeds the cutoff-passing-match count → returns all matches (no error, no padding). The DoS warning in `Extract`'s godoc covers the "low cutoff + unlimited" worst case.

- **D-14:** **Empty `Choice.Name` is strict; empty `query` is lenient.**
  - **Empty `Choice.Name` → `ErrInvalidChoice`, all offending indices collected via `errors.Join`** (Phase 9 D-03/D-05/D-06 collect-all pattern). Choices is the consumer's curated corpus; empty entries are almost certainly bugs. Validation runs once at Extract entry, ahead of the scoring loop.
  - **Empty `query` → no error.** Scoring proceeds; the Scorer / algorithm's per-input empty-string rule applies (most return 0.0 for one-empty, 1.0 for both-empty — algorithm-specific, documented per Phase 7 deliverables). Query is comparison data per the Phase 8.5 Q2 framework; lenient by policy.

- **D-15:** **Duplicate `Choice` entries are accepted silently.** Each Choice gets its own `Hit` with its own `Index`, even if `Name` is identical. The sort key `(Score desc, Index asc)` is unique by construction because `Index` is unique. Same-`Name`-different-`Tag` is a legitimate use case (e.g. column `id` in two different tables) and the library does not interfere.

- **D-16:** **Tie-breaking is `(Score desc, Index asc)` — LOCKED by ROADMAP success criterion 2** and re-confirmed here. Property test `PropExtract_TieBreakingStable` is the load-bearing acceptance test.

### §4. Plan decomposition + spec amendment — LOCKED

- **D-17:** **Phase 10 ships as 5+ plans in fine-grain Phase 9 shape.** Exact plan slicing is Claude/planner discretion. Recommended starting point (planner will adjust per research output):
  - 10-01: errors + types (`Choice`, `Hit`) + spec amendment (§4 removal + new §13).
  - 10-02: options (`ExtractOption`, `WithScorer`, `WithAlgo`, `WithCutoff`, `WithLimit`, `WithBreakdown`) + validation pipeline.
  - 10-03: `Extract` core implementation (validation runner + scoring loop + sort + cutoff filter + in-line sort-stability assertion).
  - 10-04: `ExtractOne` wrapper + property tests + fuzz + benchmarks.
  - 10-05: finalisation — `extract-default.json` golden + `extract.feature` BDD + `examples/extract-demo/` + `docs/extract.md` + `README.md` quickstart + `llms.txt` / `llms-full.txt` sync + `CHANGELOG.md` entry.

  Planner may split 10-05 into a sixth plan if it grows unwieldy.

- **D-18:** **Spec amendment lands in plan 10-01's commit.** Mirrors Phase 8 (08-03 / 08-04) and Phase 9 (09-01) precedent. Foundation plan owns:
  - `docs/requirements.md` §4: remove the "Fuzzy-search-style 'find similar to one query against a corpus'" out-of-scope bullet.
  - `docs/requirements.md` new §13 (or wherever fits structurally — likely after §12 scan): formal Extract surface definition, mirroring §12's level of detail. Includes complexity, DoS warning, tie-break rule, validation table.
  - SPEC OVERRIDE annotation in the godoc of `Extract`, `ExtractOne`, `Choice`, `Hit` with a back-reference to this CONTEXT.md.
  - `api-ergonomics-reviewer` sign-off recorded in 10-01's PR description (per the established three-phase precedent).

### §5. Project-agent collaboration during execution — LOAD-BEARING

- **D-19:** **Every plan in Phase 10 invokes the relevant project agents from `.claude/agents/` during execution, not as a post-hoc tidy-up sweep.** This restates user-memory `feedback_review_during_execution` and the user's explicit reminder during this discussion (2026-05-21). Agent map by activity:
  - **Designing or modifying public surfaces (10-01, 10-02):** `api-ergonomics-reviewer` (with veto authority over names / signatures / option shapes per CLAUDE.md "Agent Gates"). `api-ergonomics-reviewer` sign-off must be recorded in 10-01's PR description for the SPEC OVERRIDE.
  - **Algorithm-correctness aspects (10-03 sort, 10-03 cutoff filter, tie-break):** `algorithm-correctness-reviewer` for the determinism + invariants per phase 8 §5 patterns (sorted iteration, explicit parens where applicable).
  - **Performance discipline (10-03, 10-04 benchmarks):** `algorithm-performance-reviewer` — allocation budgets, ASCII fast paths in the per-choice Scorer.Score path, heap-of-K vs sort-all (planner / agent's call — see Claude's Discretion).
  - **Determinism (10-04 property tests, 10-05 golden):** `determinism-reviewer` — no map iteration on output paths, float stability for the cutoff comparison, sort-key completeness, cross-platform golden gate.
  - **Test writing (10-04):** `test-writer` for unit + property + fuzz + benchmark; `bdd-scenario-reviewer` for the `extract.feature` scenario set in 10-05.
  - **Security (10-03, 10-05):** `security-reviewer` — DoS warning prominence, panic-safety on malformed UTF-8 query/choices, algorithmic-complexity attack discipline (the most exposed one-to-many surface).
  - **Code review (every plan):** `code-reviewer` on every changed file before commit.
  - **Documentation (10-05):** `docs-writer` for `docs/extract.md` and `README.md` updates; `user-guide-reviewer` for the consumer-perspective polish.
  - **Quality gate (every plan):** `go-quality` as the final automated gate before commit; `commit-message-reviewer` for every commit message.
  - **Issue lifecycle (skip):** issue-writer / issue-closer remain skipped per user-memory `project_no_github_issues` — project has not adopted GH issues.

  **The planner must explicitly list which agents engage on which plan in PLAN.md's plan-frontmatter `reviewers` field.** This is not optional. Past phases have regressed when reviewers were deferred to the end; per `feedback_review_during_execution`, per-plan engagement is the locked discipline.

### Claude's Discretion

The planner / executor agents have discretion on:

- **Internal sort strategy:** heap-of-K (when `WithLimit(N)` is small and `len(choices)` is large — O(N log K)) vs full-sort (when Limit is unset or large — O(N log N)). The observable output is identical because tie-breaking is locked. `algorithm-performance-reviewer` signs off on the threshold (likely a private constant, per Phase 9 D-08 YAGNI precedent).
- **Whether `WithBreakdown()` shares scoring with the non-breakdown path** (call `ScoreAndAll` everywhere and discard the map when not requested) or branches at the option-parsing stage. The latter saves a `nil` discard per choice; planner picks based on the benchmark.
- **Whether `Extract` is implemented as a closure capturing scorerFn or a method dispatch** at the `extractConfig` level. Internal.
- **Empty `choices` slice handling:** does `Extract([], ...)` return `(nil, nil)` / `([]Hit{}, nil)` / `(nil, ErrEmptyChoices)`? D-08 locks the no-match return as `[]Hit{}`; the planner extends the same rule to empty input as the simplest convention. Adding `ErrEmptyChoices` is a planner option if surveys of `RapidFuzz` show inconsistency.
- **Validation order inside the constructor-time pipeline:** the planner picks the cheapest-first / most-informative gate order. Order suggestion: scorer-presence (one and only one) → Cutoff range → Limit range → empty `Choice.Name` collect-all → empty `choices` slice (depending on prior decision). Each gate fails fast within itself; collect-all-via-errors.Join only inside the Choice.Name pass.
- **Per-algorithm `Hit.Scores` map size hint** when `WithBreakdown()` is used — planner uses `len(s.Algorithms())` (Scorer mode) or `1` (single-algo mode) as the capacity hint.
- **Exact wording of every godoc line** beyond the SPEC OVERRIDE notice on `Extract`, `ExtractOne`, `Choice`, `Hit` and the DoS warning paragraph.
- **`extract-default.json` exact entry count** — driven by which cutoff-edge / limit-edge / tie-break pairs surface during golden generation. Mandatory coverage in §6 below.
- **`extract.feature` BDD scenario count** — bdd-scenario-reviewer's call; minimum coverage in §7 below.
- **Plan slicing precise boundaries** between 10-01..10-05 — D-17 is a recommended starting shape; planner may shift line-items between plans for sequencing reasons.

### §6. `extract-default.json` golden corpus — Mandatory coverage (planner finalises)

The golden file joins the five-file inventory (`algorithms.json`, `scorer-default.json`, `scan-default.json`, `normalisation.json`, `phonetic-codes.json` — wait, that's 5; Extract makes 6). Schema follows Phase 1 D-12 / Phase 8 §6 canonical form (sorted struct + `json.MarshalIndent(v,"","  ")`).

Mandatory coverage rows (planner adds threshold-edge entries beyond these):

1. **Identity:** `query="hello"`, `choices=[{"hello"}]`, `WithAlgo(AlgoLevenshtein)` → one Hit, score 1.0.
2. **One-of-many:** `query="user_id"`, `choices=[{"userId"}, {"unrelated"}, {"USER_ID"}]`, `WithScorer(DefaultScorer())` → Hits sorted score-desc.
3. **Below-cutoff:** same `choices`, `WithCutoff(0.99)` → empty `[]Hit{}`.
4. **Limit applied:** same `choices`, `WithLimit(1)` → exactly one Hit (the top).
5. **Tie-break:** crafted `choices` where two entries score identically — Index-asc ordering verified.
6. **WithBreakdown:** `WithScorer(DefaultScorer()) + WithBreakdown()` → Hit.Scores populated with AlgoID keys.
7. **WithAlgo + WithBreakdown:** Hit.Scores has exactly one entry (the chosen AlgoID).
8. **Tag passthrough:** `choices=[{Name: "x", Tag: 42}]` → `Hit.Choice.Tag == 42`.
9. **Empty query:** `query=""`, `choices=[{"hello"}]`, `WithAlgo(AlgoLevenshtein)` — pin the actual score (≈0.0 for Levenshtein).
10. **Cutoff inclusive boundary:** pair whose composite is exactly the Cutoff value → included.
11. **WithScorer + no WithCutoff:** demonstrates contextual default (D-11) — uses `s.Threshold()`.
12. **WithAlgo + no WithCutoff:** demonstrates contextual default — uses 0.0.

Golden regenerated via `go test -run TestExtractGolden -update ./...` per Phase 1 D-13.

### §7. BDD coverage in `extract.feature` — Minimum scenarios

`bdd-scenario-reviewer` finalises; minimum coverage:

1. Happy path: `Extract` with `WithScorer + WithLimit + WithCutoff` over a small corpus returns expected top-N.
2. `WithAlgo` single-algorithm path: same shape, single dispatch function.
3. `WithCutoff` overrides `Scorer.Threshold` (D-10).
4. `WithCutoff` absent + `WithScorer` falls back to `Scorer.Threshold()` (D-11).
5. `WithCutoff` absent + `WithAlgo` falls back to 0.0 (D-11).
6. `WithLimit(0)` returns unlimited.
7. `WithLimit(N > len(choices))` returns all matches without error.
8. Tie-break: equal-score Hits sorted by ascending Index (D-16).
9. `ExtractOne` no-match path: returns `(zero-Hit, false, nil)`.
10. `ExtractOne` happy path: returns `(populated-Hit, true, nil)`.
11. `WithBreakdown()` populates `Hit.Scores`; absence leaves it nil.
12. Empty `Choice.Name` returns `ErrInvalidChoice` with collect-all-indices error chain (D-14).
13. Negative `WithLimit` returns `ErrInvalidLimit`.
14. `WithCutoff(NaN | ±Inf | < 0 | > 1)` returns `ErrInvalidCutoff` (D-12).
15. Both `WithScorer` and `WithAlgo` → `ErrConflictingScorer` (D-04).
16. Neither `WithScorer` nor `WithAlgo` → `ErrMissingScorer` (D-04).
17. Tag passthrough: `Hit.Choice.Tag` round-trips unchanged.
18. Duplicate `Choice.Name` entries (different `Tag`) both appear in `[]Hit` (D-15).
19. `goleak.VerifyTestMain(m)` confirms no goroutine leaks (extract is pure-function; no concurrency).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Authoritative specs

- `docs/requirements.md` §4 (lines ~115) — **MUST AMEND in plan 10-01**: remove the "Fuzzy-search-style 'find similar to one query against a corpus'" out-of-scope bullet (this is the scope-flip from `pulled into v1 scope 2026-05-13` per PROJECT.md).
- `docs/requirements.md` new §13 (planner adds) — formal Extract surface definition mirroring §12's depth (signature, validation table, complexity, DoS warning, tie-break invariant).
- `docs/requirements.md` §6 + §6.A — AlgoID identifier naming, data-vs-parameter validation framework (Phase 8.5 Q2 — informs D-12 / D-13 / D-14 strict/lenient splits).
- `docs/requirements.md` §8 — Scorer surface that Extract consumes via `WithScorer` (D-04, D-10, D-11). Pay particular attention to §8.6 ScoreAll behaviour (informs D-06 `Scorer.ScoreAndAll` usage when `WithBreakdown()` is set).
- `docs/requirements.md` §9 — Normalisation pipeline (Extract does NOT call `Normalise` directly; Scorer / algorithm internals do — Extract is at the same boundary as `scan.Check`).
- `docs/requirements.md` §13 (current) — Determinism guarantees (algorithm score stability, Scorer composite stability, sort discipline, no-map-iteration-on-output rule, golden file coverage). Extract is bound by all of these.
- `docs/requirements.md` §14 — Performance budgets. Extract's per-choice cost is Scorer.Score (or single-algo dispatch) cost; the budget composes linearly. DoS warning is the consumer-facing artefact.
- `docs/requirements.md` §15 — BDD coverage discipline (Extract gets `extract.feature` per §15.6).
- `.planning/REQUIREMENTS.md` lines 92–96 — EXTRACT-01..05 traceability. EXTRACT-01..05 flip to Met after Phase 10.
- `.planning/REQUIREMENTS.md` line 264 — EXTRACT-05 success criterion (DoS warning).
- `.planning/ROADMAP.md` Phase 10 section — phase goal, dependencies (depends on Phase 9), 4 success criteria. **Tie-breaking rule LOCKED here** (D-16).
- `.planning/PROJECT.md` Key Decisions table — "Extract / ExtractOne in v1.0 scope (added 2026-05-13)".

### Prior-phase decisions that flow forward (MUST read)

- `.planning/phases/08-composite-scorer/08-CONTEXT.md` §1 (LOAD-BEARING) — SPEC OVERRIDE pattern for `ScoreAll` returning `map[AlgoID]float64`. **D-03 in this CONTEXT.md extends the same typed-key discipline to `Hit.Scores`.** Same `api-ergonomics-reviewer` sign-off precedent applies to Phase 10's SPEC OVERRIDE on §4 / new §13.
- `.planning/phases/08-composite-scorer/08-CONTEXT.md` §2 — Mandatory `WithThreshold` rationale (informs D-11 contextual defaults — Scorer's threshold is the natural fallback when `WithCutoff` is absent).
- `.planning/phases/08-composite-scorer/08-CONTEXT.md` §3 — Normalisation flow (Scorer pre-normalises at its boundary; Extract calls `Scorer.Score` and inherits this — no re-normalisation in Extract).
- `.planning/phases/08-composite-scorer/08-CONTEXT.md` §5 — Float-determinism reduction discipline (explicit parens, AlgoID-sorted iteration). Carries to Extract's per-choice loop if any reduction happens; `Scorer.Score` already enforces this internally.
- `.planning/phases/09-collection-scan-sub-package/09-CONTEXT.md` §1 — `Warning.Scores` SPEC OVERRIDE (typed AlgoID keys). **D-03 / D-06 in this CONTEXT.md re-applies the same pattern to `Hit.Scores`.**
- `.planning/phases/09-collection-scan-sub-package/09-CONTEXT.md` §2 D-03 / D-05 / D-06 — errors.Join collect-all-indices pattern. **D-14 applies this verbatim to empty `Choice.Name` validation.**
- `.planning/phases/09-collection-scan-sub-package/09-CONTEXT.md` §4 D-07 — separate-concerns principle (scan does not internally call Validate). **Extract follows the same: it does not internally call Validate; consumers compose Validate before or after.**
- `.planning/phases/09-collection-scan-sub-package/09-CONTEXT.md` §5 D-08 — YAGNI for tuning knobs (private constants for internal thresholds). **Applies to Extract's heap-of-K vs full-sort crossover threshold (Claude's Discretion).**
- `.planning/phases/09-collection-scan-sub-package/09-CONTEXT.md` Code Context — `Scorer.ScoreAndAll` was added in Phase 9's CI fix (`975ab3c`); D-06's `WithBreakdown()` path consumes it.
- `.planning/phases/08.5-review-remediation-gate/08.5-CONTEXT.md` Q2 — data-vs-parameter validation framework. **D-12 / D-13 / D-14 in this CONTEXT.md apply Q2 to Extract's parameters (Cutoff, Limit, scorer/algo selection) and comparison data (query, Choice.Name with the corpus-strictness asymmetry).**
- `.planning/phases/08.5-review-remediation-gate/08.5-CONTEXT.md` Q4 — sentinel hygiene (four-section godoc template). New Phase 10 sentinels (`ErrMissingScorer`, `ErrConflictingScorer`, `ErrInvalidCutoff`, `ErrInvalidLimit`, `ErrInvalidChoice`) carry the same template.
- `.planning/phases/08.5-review-remediation-gate/08.5-CONTEXT.md` Q6b — CamelCase `String()` convention (no immediate Extract surface uses this, but `AlgoID.String()` is what Hit.Scores keys stringify to in display contexts).

### User-memory feedback (load-bearing for planning + execution)

- `feedback_review_during_execution` — spawn project reviewers (code/api/determinism/security/algo/bdd/docs) per plan as it lands. **D-19 makes this LOAD-BEARING for Phase 10.** The user reinforced this directive during this discussion (2026-05-21).
- `feedback_yagni_for_tuning_knobs` — default internal tuning values to private constants. Applies to heap-of-K crossover (Claude's Discretion).
- `feedback_phase_execution_serial` — fuzzymatch phases run one plan at a time. Plan 10-01..10-05 serial dependency, no parallel waves.
- `feedback_ci_before_verification_gate` — CI green across the full cross-platform matrix before phase verification. Applies to Phase 10's eventual verification gate.
- `feedback_run_tests_locally_first` — `make check` locally before push.
- `feedback_decision_fatigue` — push through to finalisation; don't stack nested choices on deferred UAT items.
- `feedback_push_cadence` — commit + push at phase boundaries.
- `project_no_github_issues` — skip issue-writer / issue-closer; skip commit-message-reviewer findings about issue refs.

### Standards skills

- `.claude/skills/algorithm-correctness-standards/SKILL.md` — Extract is not a single-algorithm phase, but the sort + cutoff filter follow the same correctness discipline (deterministic invariants, in-line property assertions).
- `.claude/skills/determinism-standards/SKILL.md` — no-map-iteration-on-output, float stability, golden file gate. Load-bearing for `extract-default.json` and the property tests.
- `.claude/skills/go-coding-standards/SKILL.md` — error patterns (`errors.Is` / `errors.Join`), no-cgo, dependency rules. Extract introduces zero new runtime deps.
- `.claude/skills/go-testing-standards/SKILL.md` — coverage targets (≥95% overall / ≥90% per file / 100% public API), property test discipline, BDD coverage rule.
- `.claude/skills/performance-standards/SKILL.md` — allocation budgets, benchstat regression detection. Extract's per-choice cost composes linearly with Scorer.Score; benchmark fixture mandatory in plan 10-04.
- `.claude/skills/documentation-standards/SKILL.md` — godoc Example per public function, `docs/extract.md` new authored doc.
- `.claude/skills/fuzzymatch-review-protocol/SKILL.md` — agent gate sequence per `.claude/agents/`. **`api-ergonomics-reviewer` is THE gating reviewer for Phase 10.**

### Existing code the planner should map BEFORE writing plans

- `scorer.go` — `Scorer` surface that Extract consumes. `Scorer.Score`, `Scorer.ScoreAndAll` (Phase 9 fix), `Scorer.Threshold`, `Scorer.Algorithms`. D-06 calls `ScoreAndAll` for the WithBreakdown path.
- `scan/scan.go` — pattern reference: `scan.Item` Tag-passthrough shape, `scan.Check` validation pipeline (D-14 pattern), `scan.DefaultConfig` helper precedent.
- `errors.go` — sentinel template. New Phase 10 sentinels carry the four-section godoc block (Phase 8.5 Q4).
- `algoid.go` — `AlgoID` enum, `dispatch[]` array. D-04's `WithAlgo(id AlgoID)` reads `dispatch[id]` directly.
- `validate.go` — `Validate` surface. Extract follows the separate-concerns pattern (Phase 9 D-07): no internal Validate call.
- `tests/bdd/features/scan.feature` + `scorer.feature` — feature-file structural pattern for `extract.feature`.
- `examples/scan-demo/main.go` + `examples/scorer-composition/main.go` — example program shape for `examples/extract-demo/main.go`.
- `testdata/golden/scan-default.json` — golden file schema for `extract-default.json`.
- `docs/scan.md` + `docs/scorer.md` — docs structure for `docs/extract.md`.
- `docs/tuning.md` line 178 — already mentions Extract; planner adds a back-reference once `docs/extract.md` exists.

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets

- **`Scorer.Score`, `Scorer.ScoreAndAll`, `Scorer.Threshold`** — Extract composes against these directly. `Scorer.Score` is the per-choice call when `WithBreakdown()` is NOT set; `Scorer.ScoreAndAll` (Phase 9-added) is the per-choice call when `WithBreakdown()` IS set. `Scorer.Threshold` is consulted as the contextual cutoff fallback per D-11.
- **`dispatch[]` array (algoid.go)** — `WithAlgo(id)` mode invokes `dispatch[id]` for each choice; no Scorer in the loop. Same float-determinism guarantees (each algorithm's primary-source-anchored implementation).
- **`AlgoID.String()` (algoid.go)** — CamelCase rendering for Hit.Scores keys in display contexts (e.g. `extract-default.json` and consumer printing).
- **`scan.Item.Tag any`** — pattern reference for `Choice.Tag any` (D-01). Same opaque-payload contract.
- **`errors.Join` (stdlib)** — used in D-14 collect-all-Choice.Name-indices. Inherits the Phase 9 pattern (`scan/scan.go` validation pipeline).
- **`sort.SliceStable` / `sort.Slice` (stdlib)** — Extract's sort step. The (Score desc, Index asc) sort key is deterministic by D-15 (Index uniqueness).

### Established Patterns

- **Functional-options-with-helper pattern (Phase 8 `DefaultScorer` / Phase 9 `DefaultConfig`)** — Extract does NOT need a `DefaultExtractOptions()` helper because there are no opinionated defaults to bake (cutoff and limit are RapidFuzz-conventional; scorer/algo is a per-call choice). The pattern is still locked for the option type itself (`ExtractOption func(*extractConfig) error`).
- **errors.Join for collected validation errors** — D-14 follows Phase 9's three-path consistency (empty Item.Name in scan → empty Choice.Name in Extract).
- **SPEC OVERRIDE pattern with lockstep amendment** — Phase 8 §1 / Phase 9 §1 D-01 / D-02 set the precedent. D-17 / D-18 apply it to Phase 10.
- **api-ergonomics-reviewer sign-off recorded in PR description** — Phase 7 plan 07-02 (Double Metaphone) / Phase 8 plan 08-03 (ScoreAll override) / Phase 9 plan 09-01 (Kind + Scores override). Phase 10 plan 10-01 follows the same recording discipline.
- **No-map-iteration-on-output rule** — Extract's sort step iterates a slice, not a map. Hit.Scores map's iteration order is non-deterministic per Go semantics; consumers requiring stable order sort keys themselves (same documented contract as `Scorer.ScoreAll` and `scan.Warning.Scores`).
- **Per-plan agent engagement (D-19)** — locked discipline from user-memory; planner records reviewer list in each plan's frontmatter.

### Integration Points

- **Root package layout** — Extract lives in `fuzzymatch/` (root), NOT a sub-package like `scan/`. Rationale: Extract is the consumer-facing search surface; making it import-once-with-root keeps the import story minimal for the common case. Mirrors `Validate`, `NewScorer`, `DefaultScorer` placement.
- **No new sub-package** — `github.com/axonops/fuzzymatch/search` was considered (per `docs/requirements.md` §4 line 115's "future fuzzymatch/search sub-package"); explicitly rejected for v1 to keep Extract at the root.
- **Golden file** — `testdata/golden/extract-default.json` joins the existing golden inventory. Cross-platform CI matrix gate is identical to the four existing files.
- **BDD module** — `tests/bdd/go.mod` already imports godog + goleak + testify. Phase 10 adds `tests/bdd/steps/extract_steps.go` + `tests/bdd/features/extract.feature`; goleak verifies pure-function guarantee.
- **Makefile** — `make check` covers Extract via `go test ./...`; `make test-bdd` covers `extract.feature`; `make bench` includes Extract benchmarks; `make verify-determinism` covers the new golden; `make verify-llms-sync` (Phase 8.5 Q13) catches drift in `llms.txt` / `llms-full.txt`.
- **CHANGELOG.md** — Phase 10 entries under `[Unreleased]`: Added (Extract, ExtractOne, Choice, Hit, ExtractOption, WithScorer, WithAlgo, WithCutoff, WithLimit, WithBreakdown, 5 new sentinels), plus a one-line spec-amendment entry for §4 + new §13 (D-18 lockstep amendments).
- **llms.txt + llms-full.txt** — every new public symbol synced per the Phase 5+ per-plan llms-sync discipline. The placeholder text at `llms.txt:15` and `llms-full.txt:19` ("Extract one-to-many search API lands at v1.0.0") becomes actual symbol entries.

</code_context>

<specifics>
## Specific Ideas

- **Hit.Choice carries the original Choice as-passed (D-03):** the consumer's struct literal `{Name: "user_id", Tag: column1}` round-trips intact. No copying, no transformation. Tests assert pointer-or-value identity on Tag.
- **The DoS warning paragraph (ROADMAP success criterion 4) must be prominent — not buried.** Place it in `Extract`'s godoc as the SECOND paragraph (after the one-line summary), in `docs/extract.md` as a top-level "Security considerations" section, and as a note in the `examples/extract-demo/main.go` comment block. Wording the planner should consider: "Extract evaluates every choice; its worst-case time is O(|choices| · per-pair scoring cost). Consumers exposing Extract to untrusted input (e.g. as a search endpoint backend) MUST cap |choices| and the Scorer's algorithm cardinality, AND should apply a wall-clock budget to the call." `security-reviewer` signs off on the final wording.
- **`WithAlgo(AlgoID)` name (D-04)** is deliberately abbreviated to dodge `WithAlgorithm(AlgoID, float64)`. The api-ergonomics-reviewer may push back; if so, fall back to `WithAlgorithmID(AlgoID)` as the next-best alternative (recorded in Claude's Discretion above).
- **WithBreakdown() with no argument (D-07)** — the option's *presence* in the variadic enables the breakdown. Idiomatic Go: `Extract(q, choices, WithScorer(s), WithBreakdown())`. Compared to `WithBreakdown(true)`, this is one fewer token and aligns with `Scorer.WithoutNormalisation()`'s argumentless idiom.
- **Quickstart code snippet for `docs/extract.md`:** the FIRST code block on the page MUST compile + run + match a runnable Example function. Suggested form (planner adjusts per api-ergonomics-reviewer):
  ```go
  s := fuzzymatch.DefaultScorer()
  choices := []fuzzymatch.Choice{
      {Name: "user_id"},
      {Name: "userId"},
      {Name: "unrelated"},
  }
  hits, err := fuzzymatch.Extract("user_id_v2", choices,
      fuzzymatch.WithScorer(s),
      fuzzymatch.WithLimit(2),
  )
  ```
- **ExtractOne quickstart:**
  ```go
  hit, ok, err := fuzzymatch.ExtractOne("user_id_v2", choices, fuzzymatch.WithScorer(s))
  if err != nil { /* handle config error */ }
  if !ok { /* no match */ }
  // use hit.Choice.Name, hit.Score, hit.Index
  ```
- **Agent invocation in plan execution (D-19) is non-negotiable.** Per the user's explicit reminder during this discussion (2026-05-21), the planner records the reviewer list in PLAN.md frontmatter for each plan AND the executor agent runs them at the natural gates (after code lands, before commit). Past phases regressed when this was deferred to end-of-phase tidy-up.

</specifics>

<deferred>
## Deferred Ideas

- **`fuzzymatch/search` sub-package with indexing (BK-trees, prefix tries) for sub-O(N) search** — explicitly out of v1.0 scope per `docs/requirements.md` §4. Track for v1.x or v2 if downstream consumers (`axonops/audit`) report scaling concerns at the per-call O(N) worst case.
- **Streaming `iter.Seq[Hit]` Extract variant** — V2-API-03 per `.planning/REQUIREMENTS.md`. Not in v1.0.
- **Parallel goroutine-fanned Extract** — V2-API-04. Re-opens the determinism story; not in v1.0.
- **Generic `Extract[T any](query string, choices []T, key func(T) string, ...)` form** — rejected for v1.0 (D-01 chose `[]Choice`). If downstream consumers in `axonops/audit` find `[]Choice` ergonomics awkward, generics can be added in v1.x as a non-breaking addition (the existing `Extract([]Choice, ...)` stays).
- **`Choice.SilenceLint` (parity with scan.Item)** — D-12 explicitly rejected. Consumers filter their corpus pre-Extract for the rare case. Re-open in v1.x only if a concrete consumer use case surfaces.
- **`ExtractWithBreakdown` as a separate function** (vs `WithBreakdown()` option) — considered then rejected because the breakdown choice doesn't change the function's contract, only its cost. Option-form is consistent with `WithCutoff` / `WithLimit`.
- **`fuzzymatch.Match` as a single-pair predicate function (root-level)** — name conflict with `Scorer.Match` method; would require explicit disambiguation. Not relevant to Phase 10; flagged as v1.x deferred if a free-function predicate surface ever emerges.
- **`Extract` returning `iter.Seq2[int, Hit]` for index-aware iteration in Go 1.23+** — V2 surface; pure-iterator return semantics are an ergonomic upgrade but v2 work.
- **Heap-of-K crossover threshold as `Config.HeapThreshold` public field** — same YAGNI logic as Phase 9 D-08 `bucketThreshold`. Private constant for v1.0; promote to public field only if real workloads demand it.

</deferred>

---

*Phase: 10-extract-api*
*Context gathered: 2026-05-21*
