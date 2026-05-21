# Phase 10: Extract API - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-05-21
**Phase:** 10-extract-api
**Areas discussed:** Public surface shape, Cutoff vs Scorer.Threshold semantics, Defaults & edge-case behaviour, Plan decomposition + spec amendment

---

## Public surface shape

### Q1 — Choices type

| Option | Description | Selected |
|--------|-------------|----------|
| `[]string` only | RapidFuzz-style. Consumers map back via index. Smallest surface. | |
| `[]Choice{Name, Tag any}` | Mirrors scan.Item Tag passthrough. | ✓ |
| Both: `Extract([]string)` + `ExtractTagged([]Choice)` | Two entry points side-by-side. | |
| Generic `Extract[T]` with key func | Most flexible; teaching surface heavy. | |

**Notes:** Locks tag-passthrough consistency with Phase 9 scan.Item. Generic form deferred to v1.x.

### Q2 — Result struct name

| Option | Description | Selected |
|--------|-------------|----------|
| `Match` (struct) | ROADMAP draft. Collides semantically with `Scorer.Match()` method. | |
| `Result` | Generic; terse. | |
| `Hit` | Search-API convention; unambiguous. | ✓ |
| `ExtractResult` | Explicit but verbose. | |

### Q3 — Hit fields layout

| Option | Description | Selected |
|--------|-------------|----------|
| Flat: Score, Name, Tag, Index | Single layer; everything reachable directly. | |
| Nested: Score, Choice, Index | Reuses Choice as sub-field; visually groups source-vs-derived. | ✓ |
| Nested minimal: Score, Choice | Drops Index; smallest surface. | |

### Q4 — Pluggable scorer surface

| Option | Description | Selected |
|--------|-------------|----------|
| Two options on Extract: `WithScorer` + `WithAlgo` | Single function; exactly one of the two required. | ✓ |
| Two functions: `Extract` + `ExtractByAlgorithm` | Self-documenting signatures; doubles entry-points. | |
| Scorer-only; throwaway Scorer for single-algo | Smallest surface; conflicts with ROADMAP "pluggable AlgoID". | |

### Q5 — Per-algorithm breakdown in Hit

| Option | Description | Selected |
|--------|-------------|----------|
| No breakdown | Cheapest hot path; consumers call `s.ScoreAll` post-hoc if needed. | |
| Optional opt-in via `WithBreakdown(true)` | Pay-for-what-you-use; symmetric with scan.Warning. | ✓ |
| Always populate | Most symmetry with scan; biggest cost. | |

### Q6 — ExtractOne no-match return

| Option | Description | Selected |
|--------|-------------|----------|
| `(Hit, bool)` — comma-ok idiom | Idiomatic Go. | ✓ |
| Single `Hit` zero-value | Smallest API; consumers may forget to check. | |
| `*Hit` nil on no-match | Pointer indirection adds alloc. | |
| `(Hit, error)` with ErrNoMatch sentinel | Mixes error-as-control-flow with comma-ok idiom. | |

**Notes:** Final shape adds an `error` channel (`(Hit, bool, error)`) for parity with `Extract`'s error return — the user's comma-ok choice is preserved; the error addition handles config-validation failures distinctly from no-match.

### Q7 — Single-algo option name

| Option | Description | Selected |
|--------|-------------|----------|
| `WithAlgo(id AlgoID)` | Short; clearly distinct from `WithAlgorithm`. | ✓ |
| `WithAlgorithmID(id AlgoID)` | Full-name + ID suffix; descriptive. | |
| `WithAlgorithmOnly(id AlgoID)` | Stresses no-Scorer semantic; verbose. | |

### Q8 — Extract no-match return shape

| Option | Description | Selected |
|--------|-------------|----------|
| Empty slice `[]Hit{}` | Matches Phase 9 `scan.Check`. | ✓ |
| `nil` slice | Saves an allocation; mildly inconsistent. | |
| Claude's discretion | Defer to project convention. | |

### Q9 — Breakdown opt-in name

| Option | Description | Selected |
|--------|-------------|----------|
| `WithBreakdown()` | No argument; presence enables. Symmetric with `WithoutNormalisation`. | ✓ |
| `WithScoreBreakdown()` | Slightly longer; reads naturally. | |
| `WithAlgorithmScores()` | Most explicit; longest. | |

### Q10 — Choice flags (SilenceLint parity)

| Option | Description | Selected |
|--------|-------------|----------|
| Plain `Choice{Name, Tag}` — no flags | Consumers filter pre-Extract for the rare case. | ✓ |
| Add `SilenceLint` for scan.Item parity | Symmetric with scan; no demand. | |
| Add `Excluded` for Extract-specific naming | Same semantics as SilenceLint, renamed. | |

---

## Cutoff vs Scorer.Threshold semantics

### Q11 — WithCutoff vs Scorer.Threshold relationship

| Option | Description | Selected |
|--------|-------------|----------|
| WithCutoff overrides Scorer.Threshold for Extract filtering | Cleanest mental model: cutoff is Extract's filter; threshold is Scorer's `Match()` boundary. | ✓ |
| WithCutoff defaults to Scorer.Threshold; explicit overrides | Familiar fallback; doc burden. | |
| Cutoff and Threshold AND'd | Most conservative; surprising behaviour. | |
| WithCutoff required when WithScorer used | Most predictable; heaviest ceremony. | |

### Q12 — Default when WithCutoff absent

| Option | Description | Selected |
|--------|-------------|----------|
| Default to 0.0 (RapidFuzz-style) | Consumer-friendly; limit alone shapes the result. | |
| WithCutoff mandatory | Mirrors Phase 8 WithThreshold-mandatory philosophy. | |
| Default to Scorer.Threshold when Scorer, 0.0 when single AlgoID | Contextual default; reconciles override rule. | ✓ |

### Q13 — Boundary semantics + validation

| Option | Description | Selected |
|--------|-------------|----------|
| Inclusive (>=), strict param validation | Matches Scorer.Match; Phase 8.5 Q2 strict-on-parameters. | ✓ |
| Exclusive (>), strict | Diverges from Scorer.Match; disruptive. | |
| Inclusive (>=), lenient validation | Deviates from Phase 8.5 Q2 framework. | |

---

## Defaults & edge-case behaviour

### Q14 — WithLimit default

| Option | Description | Selected |
|--------|-------------|----------|
| Default 0 = unlimited | Cutoff governs admission; limit truncates. DoS warning is the safety net. | ✓ |
| Default 5 (RapidFuzz parity) | Caps work upfront; surprising for scan-style consumers. | |
| WithLimit mandatory | Heaviest ceremony. | |

### Q15 — Empty Choice.Name + empty query

| Option | Description | Selected |
|--------|-------------|----------|
| Lenient — score empty Names through Scorer | Pushes responsibility downstream. | |
| Strict on Choice.Name, lenient on query (asymmetric) | Choices is curated corpus; query is per-call. | ✓ |
| Strict on both | Mirrors Phase 9 exactly; heaviest. | |

### Q16 — Duplicate Choice entries

| Option | Description | Selected |
|--------|-------------|----------|
| Accept duplicates silently | Index is unique by construction; preserves same-Name-different-Tag case. | ✓ |
| Strict on (Name, Tag) tuple duplicates | Catches consumer bugs; hairy Tag equality. | |
| Strict on Name duplicates (Phase 9 D-06 mirror) | Maximally consistent; loses multi-schema case. | |

### Q17 — WithLimit validation

| Option | Description | Selected |
|--------|-------------|----------|
| Negative → ErrInvalidLimit; Limit > len silently returns all | Strict on input bug; lenient on natural edge. | ✓ |
| Negative silently coerced to 0 | Most permissive; deviates from Phase 8.5 Q2. | |
| Strict on both | Blocks "top-100 from 50" use case. | |

---

## Plan decomposition + spec amendment

### Q18 — Plan count

| Option | Description | Selected |
|--------|-------------|----------|
| 4 linear plans (Phase 8 shape) | Familiar; each plan clear deliverable. | |
| 3 plans (compact) | Less ceremony; higher mid-plan load. | |
| 5+ plans (Phase 9 fine-grain) | Smallest per-plan reviewer load; longest commit chain. | ✓ |

### Q19 — Spec amendment plan

| Option | Description | Selected |
|--------|-------------|----------|
| Foundation plan (10-01) commits spec amendment | Phase 8/9 precedent; SPEC OVERRIDE notes have valid back-refs. | ✓ |
| Finalisation plan commits spec amendment | Inconsistent with Phase 8/9. | |
| Dedicated spec-amendment plan | Adds ceremony; Phase 9 did not do this. | |

### Q20 — Plan slicing detail

| Option | Description | Selected |
|--------|-------------|----------|
| 5 plans: errors+types / options / Extract core / ExtractOne+tests / finalise | Recommended; tests bundled with ExtractOne. | |
| 6 plans: split tests off | Smallest per-plan load. | |
| Claude/planner discretion | Defer exact slicing; lock 5+ shape and foundation-plan rule. | ✓ |

---

## Claude's Discretion

The planner / executor have discretion on:

- Internal sort strategy (heap-of-K vs full-sort; crossover threshold as private constant per Phase 9 D-08 YAGNI).
- Whether the `WithBreakdown()` path branches at option-parsing or always calls `ScoreAndAll` and discards.
- Internal Extract implementation (closure-captured scorerFn vs method-dispatch on extractConfig).
- Empty `choices` slice handling — `[]Hit{}` vs `ErrEmptyChoices` (CONTEXT.md leans toward `[]Hit{}` for D-08 consistency).
- Validation-pipeline gate order (cheapest-first / most-informative).
- `Hit.Scores` map size hint.
- All godoc wording beyond the SPEC OVERRIDE notice + DoS warning paragraph.
- `extract-default.json` entry count beyond the §6 mandatory coverage list.
- `extract.feature` scenario count beyond the §7 minimum list.
- Plan slicing precise boundaries between 10-01..10-05.

---

## Deferred Ideas

- `fuzzymatch/search` sub-package with BK-trees / prefix tries — v1.x or v2.
- Streaming `iter.Seq[Hit]` Extract variant — V2-API-03.
- Parallel goroutine-fanned Extract — V2-API-04.
- Generic `Extract[T any]` with key func — possible v1.x non-breaking addition.
- `Choice.SilenceLint` parity with `scan.Item` — D-12 explicitly rejected; revisit only with concrete consumer demand.
- `ExtractWithBreakdown` as separate function — rejected; option-form keeps signature contract stable.
- `fuzzymatch.Match` as root-level single-pair predicate — name conflict; v1.x deferred if ever needed.
- `Extract` returning `iter.Seq2[int, Hit]` — V2 surface.
- Heap-of-K crossover threshold as `Config.HeapThreshold` public field — same YAGNI logic as Phase 9 D-08; v1.x only if workloads demand.

---

## Meta-decision (load-bearing for the planner)

**Per-plan agent collaboration (D-19 in CONTEXT.md)** — the user explicitly reminded during this discussion (2026-05-21) that project agents in `.claude/agents/` must be invoked DURING execution of each plan, not as a post-hoc tidy-up sweep. The planner must record the reviewer list in PLAN.md frontmatter for each plan, AND the executor must engage them at the natural gates (after code lands, before commit). Restates user-memory `feedback_review_during_execution`.
