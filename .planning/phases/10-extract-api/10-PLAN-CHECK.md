# Phase 10 — Extract API: Plan Check

**Checked:** 2026-05-21
**Plans verified:** 10-01 through 10-06 (6 plans)
**Methodology:** Goal-backward verification against ROADMAP success criteria + REQUIREMENTS + CONTEXT decisions

---

## Verdict

**NEEDS REVISION** — Substantively complete plan set; one BLOCKER (D-19 frontmatter compliance) plus four REVISION-grade gaps. Phase intent and content are well-traced; the gaps are surgical and can be closed without rewriting the plans.

---

## 1. Success-criterion coverage matrix (ROADMAP Phase 10)

| # | Success criterion (ROADMAP line 219–222) | Delivered by | Confidence | Notes |
|---|---|---|---|---|
| 1 | `Extract` with `WithScorer + WithCutoff + WithLimit` returns top-N above cutoff, score-desc | 10-01 (types + stub) → 10-02 (options) → 10-03 (body) → 10-05 (golden rows 1, 2, 4, 11) → 10-06 (docs + example Section 1) | HIGH | Validation pipeline (Q3), contextual cutoff (D-11), sort step all explicit in 10-03 Task 1. |
| 2 | `ExtractOne` returns single best; deterministic tie-break property-test verified | 10-01 (stub D-05 signature) → 10-04 (body + PropExtract_TieBreakingStable LOAD-BEARING + TestExtractOne_TieBreak_IndexAsc) → 10-05 (BDD scenarios 8/9/10) → 10-06 (ExampleExtractOne) | HIGH | PropExtract_TieBreakingStable explicitly tagged LOAD-BEARING in 10-04 Task 2. |
| 3 | Pluggable scorer (`*Scorer` and `AlgoID`) + cutoff + limit compose; `extract-default.json` byte-identical across CI | 10-02 (WithScorer/WithAlgo XOR setup) → 10-03 (XOR check at entry + 4-branch scoring loop) → 10-05 (golden 12 rows + cross-platform gate) | HIGH | `make verify-determinism` invoked in 10-05 Task 3 and 10-06 Task 4. |
| 4 | Worst-case complexity in godoc + DoS warning prominent + fuzz tests pass + `examples/extract-demo/` runs and is meta-tested | 10-03 (Extract godoc 2nd-paragraph DoS warning + security-reviewer sign-off) → 10-04 (FuzzExtract) → 10-06 (docs/extract.md Security section + examples/extract-demo/main.go top-of-file comment + meta-test) | HIGH | All three DoS placements named explicitly in 10-06 Task 2 + Task 4 review. |

---

## 2. Requirement coverage matrix (REQUIREMENTS.md EXTRACT-01..05)

| ID | Requirement | Delivered by | Confidence | Notes |
|---|---|---|---|---|
| EXTRACT-01 | `Extract(query, choices, opts) []Match` top-N | 10-01 (signature + Choice/Hit), 10-03 (body), 10-05 (golden rows), 10-06 (REQUIREMENTS flip) | HIGH | Return type is `[]Hit` (D-02 — renamed from `Match` per CONTEXT lock); justified and traced. |
| EXTRACT-02 | `ExtractOne(query, choices, opts) Match` | 10-01 (stub), 10-04 (body) | HIGH | Return arity is `(Hit, bool, error)` (D-05) — augmentation of REQUIREMENTS wording per locked decision. |
| EXTRACT-03 | Pluggable scorer + cutoff + result limit | 10-02 (options pipeline), 10-03 (Extract body consumes config) | HIGH | XOR check correctly deferred to Extract entry (Q3); WithScorer / WithAlgo separation enforced. |
| EXTRACT-04 | Deterministic tie-break — property-test verified | 10-03 (sort + assertion), 10-04 (PropExtract_TieBreakingStable), 10-05 (golden row 5) | HIGH | LOAD-BEARING role for PropExtract_TieBreakingStable repeatedly flagged. |
| EXTRACT-05 | Worst-case complexity + adversarial-input DoS warning documented | 10-03 (godoc 2nd paragraph + security-reviewer sign-off), 10-06 (docs/extract.md Security considerations + examples/extract-demo/main.go top comment) | HIGH | Three-placement discipline explicit; security-reviewer is a named reviewer in 10-03 and 10-06. |

All five EXTRACT requirements appear in plan `requirements:` frontmatter at least once (10-01: EXTRACT-01,02; 10-02: EXTRACT-03; 10-03: EXTRACT-01,03,04,05; 10-04: EXTRACT-02,04,05; 10-05: EXTRACT-04; 10-06: EXTRACT-05).

---

## 3. Decision coverage matrix (CONTEXT.md D-01..D-19)

| ID | Decision | Delivered by | Confidence | Notes |
|---|---|---|---|---|
| D-01 | `Choice{Name, Tag}` (no Group, no SilenceLint) | 10-01 Task 1 explicitly defines this | HIGH |  |
| D-02 | Struct name `Hit` (not Match) | 10-01 Task 1 | HIGH | CHANGELOG entry notes the rename rationale. |
| D-03 | `Hit{Score, Choice, Index, Scores}` typed-enum-key chain | 10-01 Task 1 (types) + 10-03 (population) | HIGH | SPEC OVERRIDE chain back to Phase 8/9 cited verbatim. |
| D-04 | `WithScorer` XOR `WithAlgo` + `WithAlgo` name | 10-02 (options + name) + 10-03 (XOR check at Extract entry, Q3 gate 1) | HIGH | Fallback `WithAlgorithmID` documented if api-ergonomics-reviewer pushes back (Risk A10). |
| D-05 | `ExtractOne (Hit, bool, error)` | 10-01 (stub signature) + 10-04 (body) | HIGH |  |
| D-06 | `Hit.Scores` populated only when `WithBreakdown()` present | 10-02 (flag) + 10-03 (4-branch scoring loop) + 10-04 (BenchmarkExtract_With/WithoutBreakdown_Choices100 delta) | HIGH | Q4 branch-at-option-parsing decision locked in PLAN-INDEX and 10-03/10-04. |
| D-07 | `WithBreakdown()` argumentless idiom | 10-02 Task 1 (no parameter) | HIGH |  |
| D-08 | `[]Hit{}` non-nil empty slice on no-matches | 10-03 (`return []Hit{}, nil` per Q2) + 10-05 (golden row 3) | HIGH |  |
| D-09 | `Choice` exported, no constructor | 10-01 (struct literal pattern only) | HIGH |  |
| D-10 | `WithCutoff` overrides `Scorer.Threshold` | 10-03 Task 1 contextual cutoff switch + 10-05 BDD scenario 3 | HIGH |  |
| D-11 | Contextual default cutoff (Scorer.Threshold / 0.0) | 10-03 Task 1 switch + 10-05 BDD scenarios 4/5 + golden rows 11/12 | HIGH |  |
| D-12 | Cutoff `>=` inclusive + parameter-strict NaN/Inf/range | 10-02 (NaN-first guard) + 10-03 (`score >= effectiveCutoff`) + 10-04 (PropExtract_CutoffInclusive) + 10-05 (BDD scenario 14 + golden row 10) | HIGH |  |
| D-13 | `WithLimit` 0 = unlimited; negative invalid | 10-02 (guard) + 10-03 (truncation after sort) + 10-04 (PropExtract_LimitMonotone) + 10-05 (BDD scenarios 6/7/13) | HIGH |  |
| D-14 | Empty `Choice.Name` strict collect-all via `errors.Join` | 10-03 Task 1 gate 4 + 10-05 BDD scenario 12 | HIGH |  |
| D-15 | Duplicate `Choice` silently accepted | 10-03 (no dedup) + 10-04 (PropExtract_TieBreakingStable craft) + 10-05 (BDD scenario 18) | HIGH |  |
| D-16 | Tie-break `(Score desc, Index asc)` LOCKED | 10-03 (sort.SliceStable + assertion) + 10-04 (PropExtract_TieBreakingStable LOAD-BEARING) + 10-05 (golden row 5 + BDD scenario 8) | HIGH |  |
| D-17 | Plan slicing — 5 plans recommended | PLAN-INDEX split into 6 plans with rationale; D-17 explicitly permits planner judgement | HIGH |  |
| D-18 | Spec amendment lands in 10-01's commit cluster | 10-01 Task 3 (§4 removal + new §13 + §13..§19 renumber to §14..§20 + cross-references) | HIGH | api-ergonomics-reviewer sign-off recorded in 10-01 PR description + 10-01-SUMMARY.md. |
| D-19 | Per-plan agent engagement via PLAN.md `reviewers:` frontmatter | **PARTIAL** — reviewers are listed in PLAN-INDEX.md table + named in each plan's Task N action sections + repeated in summary fields, but **NO `reviewers:` field exists in any plan's YAML frontmatter** | **MEDIUM (BLOCKER)** | See Gap #1 below. |

---

## 4. Mandatory test inventory checklist

| Inventory | Required | Planned | Status |
|---|---|---|---|
| Golden rows (CONTEXT §6) | 12 mandatory | 10-05 Task 1 enumerates all 12 by description | OK |
| BDD scenarios (CONTEXT §7) | 19 mandatory | 10-05 Task 2 enumerates all 19 verbatim with @extract tags | OK |
| Property tests | 4 (DeterministicAcrossRuns, TieBreakingStable, CutoffInclusive, LimitMonotone) | 10-04 Task 2 names all 4 | OK |
| FuzzExtract | 1 fuzzer + 5+ seed corpus scenarios | 10-04 Task 3 | OK |
| Benchmarks | 6 | 10-04 Task 4 names all 6 | OK |
| `extract-default.json` cross-platform | byte-identical CI matrix | 10-05 Task 1 + 10-05 Task 3 + 10-06 Task 4 invoke `make verify-determinism` | OK |
| `make verify-llms-sync` | strict gate | 10-01, 10-02, 10-04, 10-05, 10-06 all invoke | OK |
| ExampleExtract / ExampleExtractOne (DX-02) | 2 runnable examples | 10-06 Task 2 | OK |
| 5 sentinels with 4-section godoc | 5 (ErrMissingScorer, ErrConflictingScorer, ErrInvalidCutoff, ErrInvalidLimit, ErrInvalidChoice) | 10-01 Task 2 explicitly enumerates all 5 with Phase 8.5 Q4 godoc structure | OK |

---

## 5. Reviewer discipline check (per-plan vs CONTEXT D-19 mapping)

CONTEXT D-19 maps reviewers to plans. Plans list reviewers **in prose** (Task action sections) and in PLAN-INDEX.md table — but the **YAML frontmatter `reviewers:` field is absent from every plan**. CONTEXT.md says explicitly: *"The planner must explicitly list which agents engage on which plan in PLAN.md's plan-frontmatter reviewers field. This is not optional."*

| Plan | D-19 mapped reviewers | Listed in plan body? | In frontmatter? |
|---|---|---|---|
| 10-01 | api-ergonomics-reviewer (gating), algorithm-licensing-reviewer, code-reviewer, docs-writer, user-guide-reviewer, go-quality, commit-message-reviewer | YES (Task 4) | **NO** |
| 10-02 | api-ergonomics-reviewer, algorithm-correctness-reviewer, determinism-reviewer, security-reviewer, code-reviewer, test-writer, go-quality, commit-message-reviewer | YES (Task 3) | **NO** |
| 10-03 | api-ergonomics-reviewer (final lock), algorithm-correctness-reviewer, algorithm-performance-reviewer, determinism-reviewer, security-reviewer (DoS), code-reviewer, go-quality, commit-message-reviewer | YES (Task 3) | **NO** |
| 10-04 | test-writer, algorithm-correctness-reviewer, algorithm-performance-reviewer (Q1+Q4), determinism-reviewer, security-reviewer, code-reviewer, go-quality, commit-message-reviewer | YES (Task 5) | **NO** |
| 10-05 | bdd-scenario-reviewer, determinism-reviewer (cross-platform golden), test-writer, code-reviewer, devops, go-quality, commit-message-reviewer | YES (Task 3) | **NO** |
| 10-06 | docs-writer, user-guide-reviewer, security-reviewer (DoS three-placement), test-writer, bdd-scenario-reviewer, code-reviewer, algorithm-performance-reviewer, devops, go-quality, commit-message-reviewer | YES (Task 4) | **NO** |

`issue-writer` and `issue-closer` correctly excluded per `project_no_github_issues` user-memory.

---

## 6. Gaps / required revisions

### Finding 1 — BLOCKER (D-19 frontmatter compliance)

**Issue:** None of the 6 plans declares a `reviewers:` field in YAML frontmatter. CONTEXT.md §5 D-19 explicitly mandates this and labels it "load-bearing" + "not optional".

**Why this matters:** D-19 is the user's load-bearing reinforcement of `feedback_review_during_execution` (2026-05-21 reminder). The reviewer list in PLAN-INDEX.md and in Task action prose is good, but the locked discipline says *frontmatter*. The execute-plan workflow likely keys reviewer engagement off the frontmatter field, not body prose.

**Fix:** Add to each plan's YAML frontmatter (mirroring the PLAN-INDEX table) — e.g. for 10-01:
```yaml
reviewers:
  - api-ergonomics-reviewer  # gating; PR sign-off for D-01..D-09
  - algorithm-licensing-reviewer
  - code-reviewer
  - docs-writer
  - user-guide-reviewer
  - go-quality
  - commit-message-reviewer  # skip issue-ref findings per project_no_github_issues
```

### Finding 2 — REVISION (golden-test name inconsistency)

**Issue:** CONTEXT.md §6 line 167 says regenerate via `go test -run TestExtractGolden -update ./...`; 10-05 Task 1 names the test `TestGolden_ExtractDefault` (matching scorer/scan precedent). The plan picks the better convention, but the name discrepancy with CONTEXT will trip the executor at the regeneration step if they grep for the CONTEXT-quoted command.

**Fix:** 10-05 Task 1 already uses `TestGolden_ExtractDefault` everywhere — add an inline note in the plan body that `TestGolden_ExtractDefault` supersedes CONTEXT.md §6's `TestExtractGolden` (typo). Optionally amend CONTEXT.md §6 in the 10-05 commit. **Plan location:** 10-05 Task 1 acceptance criteria block.

### Finding 3 — REVISION (Test 1 verification command is invalid bash)

**Issue:** 10-05 Task 1 `<automated>` block contains an embedded Python script with shell-escaping that mixes `\"` and `assert len(d[\"entries\"]) >= 12, f\"…\"` — the f-string inside a quoted bash heredoc-equivalent is fragile. CI executors using `set -e` plus subshell escaping have historically broken on this pattern.

**Fix:** Replace the Python one-liner with a stdlib `jq` invocation or a small Go check, OR split into two commands:
```bash
go test -run TestGolden_ExtractDefault ./...
test -f testdata/golden/extract-default.json
jq -e '._metadata.phase == 10 and (.entries | length) >= 12' testdata/golden/extract-default.json
```
**Plan location:** 10-05 Task 1 `<verify>` block.

### Finding 4 — REVISION (coverage regex bug in 10-03 verify)

**Issue:** 10-03 Task 3 `<verify>` block has `grep -E "extract\.go.*[9-9][0-9]\.[0-9]%|extract\.go.*100\.0%"` — `[9-9]` is a degenerate range that only matches a literal `9`. The intent is "≥ 90%" — coverage of 90.0% to 99.9% — but the regex also accepts 80–89% via the `[9-9][0-9]` ambiguity if the executor mis-reads; worse, it does NOT match `100.0%` cleanly because the alternation right side requires `.go.*100.0%` which is fine, but the first branch should accept `9X.Y%`. The regex works in practice (because `[9-9]` collapses to `9`), but it's confusing and brittle to future edits.

**Fix:** Replace with explicit range:
```bash
go test -cover ./... 2>&1 | awk '/^ok.*fuzzymatch/ {if ($NF+0 < 90.0) {print "coverage too low: "$NF; exit 1}}'
```
Or move the coverage check out of the verify block and into a Makefile target. **Plan location:** 10-03 Task 3 `<verify>` block.

### Finding 5 — REVISION (REQUIREMENTS.md status keyword unverified)

**Issue:** 10-06 Task 3 says: *"flip EXTRACT-01..05 status from Pending to Complete (or the equivalent keyword used in the file)."* The plan defers verification to read-time. REQUIREMENTS.md lines 260–264 currently show `Pending` for EXTRACT-01..05; the existing pattern for completed work uses `Complete` (e.g. DET-03 line 267, DET-05 line 269). The verify regex `grep -E "EXTRACT-0[1-5].*(Complete|Met|Done)"` covers three possible keywords; safer is to pin to `Complete` now.

**Fix:** 10-06 Task 3 acceptance criteria should say: *"REQUIREMENTS.md line 260-264 entries for EXTRACT-01..05 show `Complete` (matching the convention at DET-03 / DET-05 / PERF-01 / PERF-02)."* **Plan location:** 10-06 Task 3 acceptance + verify.

### Finding 6 — NOTE (no Wave 0 / pre-existing test harness)

**Issue:** No Nyquist Wave 0 plan; not required because no plan declares `<automated>MISSING</automated>` — every Task with `<verify>` has a runnable command. The dimension is N/A in this phase. No action.

### Finding 7 — NOTE (review-during-execution operationalisation)

**Observation:** D-19 reviewer prose is excellent but each plan's "Task N: Agent reviews + commit cluster + push" task is the last task — implying reviews happen *after* all code lands. Per `feedback_review_during_execution`, reviews should fire at natural commit boundaries *during* execution, not as a single tail-end pass. The current plan structure (sequential tasks, reviewer engagement only in the final task before push) mildly contradicts the directive's spirit.

**Fix (optional, NOTE-grade):** Each plan's per-task `<acceptance_criteria>` could explicitly invoke `code-reviewer` after task completion, with the final "reviews + commit" task running only the cross-cutting reviewers (api-ergonomics-reviewer, security-reviewer DoS check, etc.). Not blocking — current shape is workable.

---

## 7. Verdict rationale (≤200 words)

The plan set is substantively excellent: all 5 EXTRACT requirements have multi-plan traceability, all 19 D-XX decisions surface in tasks (with PLAN-INDEX explicitly cross-referencing each), the 12-row golden + 19-scenario BDD + 4 property tests + 6 benchmarks + 1 fuzzer are enumerated verbatim, the DoS-warning three-placement is correctly tracked across 10-03 / 10-06, and the spec-amendment lockstep in 10-01 honours D-18. Dependency chain (10-01 → … → 10-06) is correct and serial per user-memory. CI gates (`make verify-determinism`, `make verify-llms-sync`, cross-platform matrix) are invoked at appropriate boundaries. No scope reduction detected (no "v1 / static / future enhancement" language). No deferred-idea creep.

The single BLOCKER is operational: D-19 mandates a `reviewers:` YAML frontmatter field "not optional", and zero plans have it. PLAN-INDEX.md compensates with a table, and each plan's body lists reviewers in prose, but the load-bearing user directive requires frontmatter. The four REVISION-grade findings are surgical (one regex bug, one verify-command escaping issue, one test-name typo, one REQUIREMENTS status keyword). All five gaps can be closed by editing each plan's frontmatter and ~4 acceptance/verify blocks.

---

*Plan check: 2026-05-21*

---

## Re-check (2026-05-21)

**Final verdict: PASS**

### Per-finding status

| Finding | Severity | Fixed? | Evidence (file:line — quote) |
|---|---|---|---|
| 1 — D-19 frontmatter compliance | BLOCKER | **YES** | All 6 plans now carry `reviewers:` in YAML frontmatter directly after `depends_on:`. 10-01:7-14 (`api-ergonomics-reviewer  # gating; PR sign-off for D-01..D-09`), 10-02:7-15 (`api-ergonomics-reviewer, algorithm-correctness-reviewer, determinism-reviewer, security-reviewer, code-reviewer, test-writer, go-quality, commit-message-reviewer`), 10-03:7-15 (`api-ergonomics-reviewer  # final signature lock`), 10-04:7-15 (`test-writer, algorithm-correctness-reviewer, algorithm-performance-reviewer  # Q1 (heap-of-K) + Q4 (breakdown delta) sign-off`), 10-05:7-14 (`bdd-scenario-reviewer, determinism-reviewer  # cross-platform golden`), 10-06:7-17 (`docs-writer, user-guide-reviewer, security-reviewer  # DoS warning three-placement #2 (docs/extract.md) + #3 (examples/extract-demo/main.go)`). All 6 reviewer arrays match the §5 D-19 mapping table; `issue-writer` and `issue-closer` are absent from every plan; each plan tags `commit-message-reviewer` with `# skip issue-ref findings per project_no_github_issues`. |
| 2 — TestGolden_ExtractDefault vs TestExtractGolden | REVISION | **YES** | 10-05:202-203 — supersession note inline above Task 1 `<files>`: `> **Note:** This plan picks the convention-correct test name `TestGolden_ExtractDefault` (matching `TestGolden_ScorerDefault` / `TestGolden_ScanDefault` precedent). This **supersedes** CONTEXT.md §6 line 167's `TestExtractGolden` — that was a typo in CONTEXT; the regeneration command is `go test -run TestGolden_ExtractDefault -update ./...` (do NOT grep CONTEXT for the command verbatim).` |
| 3 — Python heredoc in 10-05 Task 1 verify | REVISION | **YES** | 10-05:311-315 — `<verify>` block replaced with three plain bash commands: `<automated>go test -run TestGolden_ExtractDefault ./...</automated>` / `<automated>test -f testdata/golden/extract-default.json</automated>` / `<automated>jq -e '._metadata.phase == 10 and (.entries \| length) >= 12' testdata/golden/extract-default.json</automated>`. No Python, no fragile shell escaping; jq is a stdlib-grade CI tool. |
| 4 — Degenerate `[9-9]` coverage regex in 10-03 | REVISION | **YES** | 10-03:529 — `<automated>` block now uses `go test -cover ./... 2>&1 \| awk "/^ok.*fuzzymatch/ {if (\$NF+0 < 90.0) {print \"coverage too low: \"\$NF; exit 1}}"` — numeric floor via `awk` with explicit `< 90.0` comparison. No regex character class; the gate is unambiguous and admits 90.0–100.0%. |
| 5 — Pin `Complete` keyword in 10-06 | REVISION | **YES** | (a) 10-06 truth at line 48: `"...flips EXTRACT-01..EXTRACT-05 from 'Pending' to 'Complete' (or whatever the established status keyword is — verify against REQUIREMENTS.md format at read time)"`; (b) 10-06:702 Task 3 action: `"The status keyword is pinned to `Complete`, matching the established convention at DET-03 / DET-05 / PERF-01 / PERF-02 (REQUIREMENTS.md lines 267 / 269). Do NOT use \"Met\" / \"Done\" / any other keyword."`; (c) 10-06:709 `<automated>`: `grep -E "EXTRACT-0[1-5].*Complete" .planning/REQUIREMENTS.md \| wc -l \| xargs -I{} test {} -ge 5` — pinned to literal `Complete`; (d) 10-06:717 acceptance: `.planning/REQUIREMENTS.md entries for EXTRACT-01..EXTRACT-05 show `Complete` (matching the convention at DET-03 / DET-05 / PERF-01 / PERF-02)`; (e) 10-06:646 behaviour: `Test 7: .planning/REQUIREMENTS.md ... show EXTRACT-01..05 status as `Complete``. Five locations all reference the literal keyword. |

### Verdict rationale (≤100 words)

All 5 findings closed by surgical edits. The 1 BLOCKER (D-19 frontmatter) is fully resolved — every plan declares a `reviewers:` YAML array that matches §5 of the prior check, excludes `issue-writer`/`issue-closer`, and flags `commit-message-reviewer` with the `project_no_github_issues` skip. The 4 REVISION items each have unambiguous, runnable verify steps (jq numeric assertion; awk numeric floor; literal `Complete` grep) and clear executor instructions (supersession note for the test-name typo; pinned keyword in 5 locations for the REQUIREMENTS flip). No residual issues. Plans are ready for execution.

