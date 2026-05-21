# Phase 10 — Extract API: Plan Index

**Planned:** 2026-05-21
**Total plans:** 6 (10-01 through 10-06)
**Execution mode:** Serial per `feedback_phase_execution_serial`; wave 1 across all plans (single-stream development, but each plan depends on the previous per the depends_on chain)

---

## Plans

| Plan | Title | Depends on | Requirements addressed | Key reviewers (D-19) |
|---|---|---|---|---|
| **10-01** | Foundation — errors + types + spec amendment | — | EXTRACT-01, EXTRACT-02 | api-ergonomics-reviewer (THE gating reviewer), algorithm-licensing-reviewer, code-reviewer, docs-writer, user-guide-reviewer, go-quality, commit-message-reviewer |
| **10-02** | Options + validation pipeline | 10-01 | EXTRACT-03 | api-ergonomics-reviewer, algorithm-correctness-reviewer, determinism-reviewer, security-reviewer, code-reviewer, test-writer, go-quality, commit-message-reviewer |
| **10-03** | Extract core implementation (validation + scoring + sort + cutoff + limit + completeness assertion) | 10-02 | EXTRACT-01, EXTRACT-03, EXTRACT-04, EXTRACT-05 | api-ergonomics-reviewer (final signature lock), algorithm-correctness-reviewer, algorithm-performance-reviewer, determinism-reviewer, security-reviewer (DoS warning), code-reviewer, go-quality, commit-message-reviewer |
| **10-04** | ExtractOne + property tests + fuzz + benchmarks | 10-03 | EXTRACT-02, EXTRACT-04, EXTRACT-05, PERF | test-writer, algorithm-correctness-reviewer, algorithm-performance-reviewer (Q1 + Q4 sign-off), determinism-reviewer, security-reviewer, code-reviewer, go-quality, commit-message-reviewer |
| **10-05** | Golden corpus + BDD scenarios | 10-04 | EXTRACT-04, DET-05, TEST-05 | bdd-scenario-reviewer, determinism-reviewer (cross-platform golden), test-writer, code-reviewer, devops, go-quality, commit-message-reviewer |
| **10-06** | docs/extract.md + examples/extract-demo/ + cross-references + llms-sync + CHANGELOG + REQUIREMENTS flip | 10-05 | EXTRACT-05, DX-02, DX-04 | docs-writer, user-guide-reviewer, security-reviewer (DoS three-placement), test-writer, bdd-scenario-reviewer, code-reviewer, algorithm-performance-reviewer (bench.txt confirmation), devops, go-quality, commit-message-reviewer |

---

## Plan boundaries (load-bearing decisions)

### Why 6 plans (split from D-17's recommended 5)

D-17 recommended a 5-plan starting shape; 10-RESEARCH.md (lines 261-266) explicitly permitted splitting 10-05 into 10-05 + 10-06 when the finalisation surface grows unwieldy. This phase exercises the split because:

1. **10-05 (golden + BDD)** focuses on testing finalisation — cross-platform determinism gate (DET-05) + BDD coverage (TEST-05). The reviewer cluster is determinism-reviewer + bdd-scenario-reviewer + devops. ~500 lines.

2. **10-06 (docs + example + cross-references + llms + CHANGELOG + REQUIREMENTS flip)** focuses on documentation finalisation — docs/extract.md authored from scratch (CONTEXT §1 line 26 claimed populated; A1 verified non-existent) + examples/extract-demo/ + the multi-file finalisation sweep. The reviewer cluster is docs-writer + user-guide-reviewer + security-reviewer (DoS three-placement) + test-writer (meta-test). ~700 lines.

Folding into a single 10-05 would have produced a 1000+ line plan with two distinct reviewer clusters running back-to-back; the split improves reviewer focus.

### Spec amendment in plan 10-01 (D-18 lockstep)

Per D-18, the spec amendment to `docs/requirements.md` lands in the same commit cluster as the foundation types. Plan 10-01 owns:
- §4 line 115 — REMOVE the Fuzzy-search-style out-of-scope bullet; REPLACE with indexed-acceleration-only bullet
- INSERT new §13 Layer 2.5 — One-to-many search surface (Extract / ExtractOne), 8 sub-sections mirroring §12 Scan's depth
- RENUMBER existing §13..§19 to §14..§20; UPDATE every cross-reference in lockstep (verified via grep sweep)
- SPEC OVERRIDE annotations on Extract / ExtractOne / Choice / Hit godocs

### DoS warning three-placement (Pitfall 7 — LOAD-BEARING per EXTRACT-05)

The DoS warning paragraph appears VERBATIM in three places, finalised across two plans:
- **Plan 10-03**: Extract godoc as the SECOND paragraph (security-reviewer signs off the final wording)
- **Plan 10-06**: docs/extract.md Security considerations section + examples/extract-demo/main.go top-of-file comment block

security-reviewer's plan 10-06 review verifies the three placements are VERBATIM identical.

### Heap-of-K decision (Q1 — algorithm-performance-reviewer's call in plan 10-04)

Default recommendation: DEFER to full-sort for v1.0 per `feedback_yagni_for_tuning_knobs`. If `BenchmarkExtract_SortCost_Choices1000` evidence in plan 10-04 justifies, a private `extractHeapCrossover = N` constant lands in extract.go in plan 10-04's commit. Public `Config.HeapThreshold` field is REJECTED per Phase 9 D-08 YAGNI precedent (Deferred Idea in CONTEXT.md).

### WithBreakdown branching (Q4 — branch at option-parsing stage, locked in plan 10-03)

The non-breakdown path calls `Scorer.Score` (no map allocation per choice); the breakdown path calls `Scorer.ScoreAndAll` (one map allocation per emitted Hit). Plan 10-04's `BenchmarkExtract_WithoutBreakdown_Choices100` vs `BenchmarkExtract_WithBreakdown_Choices100` delta is the load-bearing measurement.

---

## Per-plan agent engagement (D-19 — non-negotiable)

Each plan's `reviewers:` frontmatter field lists the project agents that engage DURING execution at the natural commit boundaries — NOT as a post-hoc end-of-phase sweep. This restates user-memory `feedback_review_during_execution` and the user's 2026-05-21 reminder.

`issue-writer` and `issue-closer` are SKIPPED across all 6 plans per `project_no_github_issues` user-memory directive. `commit-message-reviewer` SKIPS findings about issue references for the same reason.

`api-ergonomics-reviewer` is THE gating reviewer for Phase 10 — surfaces in plans 10-01 (foundation), 10-02 (options), 10-03 (final signature lock). The PR-description sign-off recording happens in plan 10-01 per Phase 7 / 8 / 9 precedent.

---

## Plan dependency graph (visualisation)

```
10-01 (foundation + spec amendment)
   │
   └─ 10-02 (options + validation pipeline)
         │
         └─ 10-03 (Extract core implementation + in-line completeness assertion)
               │
               └─ 10-04 (ExtractOne + property + fuzz + benchmarks)
                     │
                     └─ 10-05 (golden + BDD)
                           │
                           └─ 10-06 (docs + example + cross-references + llms + CHANGELOG + REQUIREMENTS flip)
                                 │
                                 └─ [Phase 10 verification gate workflow]
```

---

## Mandatory test inventory (rolling forward across plans)

| Test Type | Lands In Plan | Inventory |
|---|---|---|
| Stub error contract | 10-01 | TestExtract_StubReturnsError + TestExtractOne_StubReturnsError |
| Sentinel discrimination | 10-01 | TestExtractSentinels_Distinct + TestExtractSentinels_JoinDiscrimination |
| Per-option validation | 10-02 | TestWithCutoff_* (5) + TestWithLimit_* (3) + TestWithAlgo_* (2) + TestWithScorer_* (2) + TestWithBreakdown_* (2) + TestExtractConfig_* (2) |
| Extract unit | 10-03 | 20+ TestExtract_* covering CONTEXT §6 behavioural shapes + D-10..D-16 invariants |
| Internal assertion | 10-03 | TestAssertExtractSortKeyComplete_* (2) |
| ExtractOne unit | 10-04 | TestExtractOne_* (7: happy + no-match + config-invalid + tie-break + tag passthrough + breakdown + limit=1 consistency) |
| Property tests | 10-04 | TestPropExtract_DeterministicAcrossRuns + TestPropExtract_TieBreakingStable (LOAD-BEARING) + TestPropExtract_CutoffInclusive + TestPropExtract_LimitMonotone |
| Fuzz | 10-04 | FuzzExtract (single fuzzer; seed corpus with 5+ scenarios; panic-freedom invariant) |
| Benchmarks | 10-04 | 6 BenchmarkExtract_* (per-choice cost × 2 sizes + breakdown delta + sort cost + ExtractOne wrapper overhead) |
| Golden | 10-05 | TestGolden_ExtractDefault (12+ canonical rows; cross-platform byte-identical) |
| BDD | 10-05 | extract.feature 19+ scenarios (CONTEXT §7 minimum) + ExtractContext + InitExtractSteps |
| Meta-test | 10-06 | TestMainOutput in examples/extract-demo/main_test.go |
| Runnable examples | 10-06 | ExampleExtract + ExampleExtractOne in extract_test.go (DX-02 requirement) |

---

## Source artifact coverage audit

| Source | Item | Covered by |
|---|---|---|
| GOAL (ROADMAP Phase 10) | Working Extract / ExtractOne with deterministic tie-break + DoS warning prominent | 10-01..10-06 |
| REQ (REQUIREMENTS.md) | EXTRACT-01 | 10-01 (types + stubs), 10-03 (Extract body), 10-05 (golden), 10-06 (REQUIREMENTS flip) |
| REQ | EXTRACT-02 | 10-01 (ExtractOne stub), 10-04 (ExtractOne body) |
| REQ | EXTRACT-03 | 10-02 (option pipeline), 10-03 (Extract body consumes options) |
| REQ | EXTRACT-04 | 10-03 (sort + assertion), 10-04 (property tests), 10-05 (golden) |
| REQ | EXTRACT-05 | 10-03 (godoc DoS warning), 10-06 (docs + example DoS warning placements) |
| REQ | DET-05 (golden inventory) | 10-05 (extract-default.json joins inventory) |
| REQ | TEST-05 (BDD scope) | 10-05 (extract.feature) |
| REQ | DX-02 (godoc Example per public function) | 10-06 (ExampleExtract + ExampleExtractOne) |
| REQ | DX-04 (docs/extract.md populated) | 10-06 (docs/extract.md authored) |
| RESEARCH | RapidFuzz process.extract behavioural equivalence | 10-03 + 10-04 (verified against RapidFuzz reference) |
| RESEARCH | Plan slicing (D-17 starting shape) | 10-01..10-05 + 10-06 split |
| RESEARCH | DoS warning three-placement (Pitfall 7) | 10-03 (godoc) + 10-06 (docs + example) |
| RESEARCH | Spec-amendment payload | 10-01 |
| CONTEXT | D-01 (Choice shape) | 10-01 |
| CONTEXT | D-02 (Hit name) | 10-01 |
| CONTEXT | D-03 (Hit fields + Index + Scores) | 10-01 (types) + 10-03 (population) |
| CONTEXT | D-04 (WithScorer XOR WithAlgo + WithAlgo name) | 10-02 (options) + 10-03 (Extract XOR check) |
| CONTEXT | D-05 (ExtractOne (Hit, bool, error)) | 10-01 (stub signature) + 10-04 (body) |
| CONTEXT | D-06 (Hit.Scores breakdown branching) | 10-02 (WithBreakdown flag) + 10-03 (4-branch scoring loop) |
| CONTEXT | D-07 (WithBreakdown argumentless idiom) | 10-02 |
| CONTEXT | D-08 (non-nil empty slice on no-matches) | 10-03 + 10-05 (golden) |
| CONTEXT | D-09 (Choice no-constructor) | 10-01 |
| CONTEXT | D-10 (Cutoff overrides Scorer.Threshold) | 10-03 (Extract scoring loop) + 10-05 (BDD) |
| CONTEXT | D-11 (Contextual cutoff default) | 10-03 (resolution switch) + 10-05 (golden + BDD) |
| CONTEXT | D-12 (Cutoff parameter-strict + inclusive `>=`) | 10-02 (WithCutoff guard) + 10-03 (cutoff filter) |
| CONTEXT | D-13 (Limit default 0 + parameter-strict negative) | 10-02 (WithLimit guard) + 10-03 (limit truncation) |
| CONTEXT | D-14 (Empty Choice.Name strict collect-all; query lenient) | 10-03 (validation gate 4) |
| CONTEXT | D-15 (Duplicate Choice silently accepted) | 10-03 (no dedup logic) + 10-04 (property test) |
| CONTEXT | D-16 (Tie-break Score desc Index asc — LOCKED by ROADMAP) | 10-03 (sort step + assertion) + 10-04 (PropExtract_TieBreakingStable LOAD-BEARING) |
| CONTEXT | D-17 (Plan slicing recommendation) | 10-01..10-06 (split per RESEARCH permission) |
| CONTEXT | D-18 (Spec amendment in plan 10-01 lockstep) | 10-01 |
| CONTEXT | D-19 (Per-plan reviewer engagement) | Every plan's reviewers: frontmatter |

**No gaps.** Every locked decision and every source-artifact requirement has a corresponding plan + task + verification gate.

---

*Phase: 10 — Extract API*
*Plan index: 2026-05-21*
