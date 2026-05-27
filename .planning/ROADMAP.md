# Roadmap: fuzzymatch

## Overview

`fuzzymatch` is a correctness-first pure-Go string-similarity library. The roadmap derives from a strict-downward architectural dependency — foundation primitives → algorithms (character → q-gram → token → phonetic) → composite Scorer → collection Scan → one-to-many Extract → integration shakedown → v1.0.0 stable. Phase 1 lands the entire safety scaffolding (cross-platform CI matrix, golden-file infrastructure, property-test harness, benchstat regression detection, coverage enforcement, cosign+SBOM+OIDC release pipeline, AlgoID dispatch, Normalise, Tokenise, sentinel errors) before a single algorithm is implemented, because 9 of the 20 inventoried correctness pitfalls are infrastructure-gated and every subsequent algorithm phase inherits this scaffolding. Algorithm phases follow the spec's tiering with two deliberate refinements: Smith-Waterman-Gotoh is isolated into its own phase due to the documented Gotoh 1982 erratum and the EMBOSS/biopython cross-validation overhead it requires, and phonetic algorithms are isolated into their own phase due to their unique licence-discipline and primary-source-sourcing characteristics. The Scorer lands after all 23 algorithms exist as standalone public functions (the spec's default choice — bringing it forward would force the default-Scorer composition to churn with every algorithm addition), Scan layers atop the Scorer, and Extract — added to v1.0 scope on 2026-05-13 — layers atop both single algorithms and the Scorer. The final phase consumes fuzzymatch from `axonops/audit` for real-world API ergonomic shakedown before the v1.0.0 freeze.

## Phases

**Phase Numbering:**
- Integer phases (1-11): Planned milestone work
- Decimal phases (e.g. 2.1): Urgent insertions added later

- [ ] **Phase 1: Foundation & Infrastructure** - Module, CI matrix, determinism plumbing, release pipeline, AlgoID dispatch, Normalise, Tokenise, errors
- [ ] **Phase 2: Core Character Algorithms (six)** - Levenshtein, Damerau-Levenshtein OSA + Full, Hamming, Jaro, Jaro-Winkler
- [x] **Phase 3: Smith-Waterman-Gotoh** - Isolated for Gotoh 1982 erratum cross-validation against EMBOSS/biopython (completed 2026-05-14)
- [ ] **Phase 4: Remaining Character & Gestalt** - Strcmp95, LCSStr, Ratcliff-Obershelp
- [x] **Phase 5: Q-gram Algorithms** - Shared q-gram infrastructure + Jaccard, Sørensen-Dice, Cosine, Tversky (completed 2026-05-15)
- [ ] **Phase 6: Token-based Algorithms** - Monge-Elkan, Token Sort Ratio, Token Set Ratio, Partial Ratio, Token Jaccard
- [ ] **Phase 7: Phonetic Algorithms** - Soundex, Double Metaphone, NYSIIS, MRA
- [x] **Phase 8: Composite Scorer** - Functional-options weighted Scorer, ScoreAll, Match, normalisation control (completed 2026-05-17)
- [ ] **Phase 8.5: Review Remediation Gate** - Resolve all 465 findings (74 Critical + 195 Important + 196 Improvement) from the Phase 8 comprehensive review; apply 14 locked discuss-phase decisions across spec, code, tests, docs, and CI
- [x] **Phase 9: Collection Scan Sub-package** - Within-group + cross-group passes, token-bucket optimisation, suppression composition (completed 2026-05-21)
- [x] **Phase 10: Extract API** - One-to-many `Extract` / `ExtractOne` search, RapidFuzz `process.extract`-equivalent (completed 2026-05-27)
- [ ] **Phase 11: Integration Shakedown & v1.0.0** - `axonops/audit` consumption, API freeze, v1.0.0 signed release

## Phase Details

### Phase 1: Foundation & Infrastructure
**Goal**: Land the entire safety scaffolding before a single algorithm is implemented — module bootstrap, cross-platform CI determinism matrix, golden-file infrastructure, property-test harness conventions, benchstat regression detection, coverage enforcement, the full release pipeline (GoReleaser v2 + cosign keyless + SBOM + OIDC attestations), and the foundation primitives (AlgoID dispatch table, Normalise with Unicode NFC/NFD + diacritic stripping, Tokenise, sentinel errors) that every subsequent phase composes against.
**Depends on**: Nothing (first phase)
**Requirements**: FOUND-01, FOUND-02, FOUND-03, FOUND-04, FOUND-05, DET-01, DET-03, DET-05, DET-06, PERF-04, PERF-06, TEST-03, TEST-06, TEST-07, TEST-08, CI-01, CI-02, CI-03, CI-04, CI-05, CI-06, CI-07, CI-08, CI-09, CI-10, CI-11, REL-01, REL-02, REL-03, REL-04, REL-05, REL-06, REL-07, DX-01, DX-03, DX-04, DX-06, DX-07
**Success Criteria** (what must be TRUE):
  1. `go build ./...` and `go test ./...` succeed on a fresh clone with zero non-stdlib `require` lines in root `go.mod` (only `golang.org/x/text`), verified by `make verify-deps-allowlist` in CI
  2. CI determinism matrix (linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64) runs a placeholder golden-file test that diffs byte-identically across all five platforms
  3. `make check` runs the full quality gate green (golangci-lint v2, vet, race, vulncheck, gosec, markdownlint, tidy-check, coverage-check enforcing ≥95%/≥90%/100%)
  4. `Normalise(s)` correctly handles ASCII fast path and Unicode NFC/NFD + diacritic stripping (`café` ↔ `cafe`, `Müller` ↔ `Mueller`); `Tokenise(s)` correctly splits camelCase / snake_case / PascalCase / kebab-case with stable ordering; both have property-test-verified determinism and are pinned in `normalisation.json` golden file
  5. A simulated tag-push to a fork produces a signed `checksums.txt`, Syft SBOM, OIDC artifact attestation, and GitHub Release via CI — and no local `git tag` path can produce a release
**Plans**: TBD

### Phase 2: Core Character Algorithms (six)
**Goal**: Ship the canonical six character-based similarity algorithms — Levenshtein, Damerau-Levenshtein OSA, Damerau-Levenshtein Full, Hamming, Jaro, Jaro-Winkler — each fresh-implemented from its primary academic source with literature reference vectors, mathematical-invariant property tests, fuzz tests, allocation-budgeted benchmarks, BDD scenarios, and entries in the cross-platform `algorithms.json` golden file. This phase proves the entire correctness-and-determinism pipeline end-to-end on the simplest non-trivial algorithm (Levenshtein) and locks in the two-row DP + ASCII fast-path + stack-allocated-buffer pattern that every subsequent DP-based algorithm reuses.
**Depends on**: Phase 1
**Requirements**: CHAR-01, CHAR-02, CHAR-03, CHAR-04, CHAR-05, CHAR-06, PERF-01, PERF-02, PERF-03, TEST-01, TEST-02, TEST-04, TEST-05, DET-02, DET-04, DX-02, DX-05
**Success Criteria** (what must be TRUE):
  1. A user can write a 5-line Go program that imports `github.com/axonops/fuzzymatch`, calls `Levenshtein("kitten", "sitting")` (or the agent-determined name), and gets a deterministic similarity score in `[0.0, 1.0]`
  2. Damerau-Levenshtein OSA and Damerau-Levenshtein Full ship as **distinct** AlgoIDs with the discriminating reference vector `"ca"` / `"abc"` proving the divergence (OSA distance = 3, Full distance = 2)
  3. Jaro-Winkler reference vectors `MARTHA`/`MARHTA` → 0.9611 and `DIXON`/`DICKSONX` → 0.8133 pass; Jaro constants (boost threshold `0.7`, prefix cap `4`, scale `0.1`) verified against Winkler 1990, not Wikipedia
  4. Allocation budgets enforced per algorithm via benchmark assertions; ASCII fast paths verified by escape-analysis check; two-row DP confirmed by code review (no full DP table allocation)
  5. Cross-platform golden file `algorithms.json` contains pinned scores for all six algorithms and diffs byte-identically across the CI matrix; first `bench.txt` committed with benchstat baseline; example program in `examples/identifier-similarity/` runs and is meta-tested
**Plans**: 7 plans
  - [x] 02-01-levenshtein-PLAN.md — Implement Levenshtein and lock the canonical Phase 2 pattern (algorithm + dispatch + tests + golden + BDD + example)
  - [x] 02-02-hamming-PLAN.md — Implement Hamming with the LOCKED silent-zero unequal-length policy
  - [x] 02-03-jaro-PLAN.md — Implement Jaro (match-flag arrays; not a metric) with Winkler-1990-traceable reference vectors
  - [x] 02-04-jaro-winkler-PLAN.md — Implement Jaro-Winkler as Jaro + prefix boost; pin three Winkler-1990 constants
  - [x] 02-05-damerau-levenshtein-osa-PLAN.md — Implement Damerau-Levenshtein OSA (three-row DP) with discriminating vector ca/abc → 3
  - [x] 02-06-damerau-levenshtein-full-PLAN.md — Implement Damerau-Levenshtein Full (Lowrance-Wagner) with discriminating vector ca/abc → 2
  - [x] 02-07-finalisation-PLAN.md — Merge per-algorithm staging files into algorithms.json; identifier-similarity example + meta-test; cross-algorithm consistency tests; first bench.txt baseline

### Phase 3: Smith-Waterman-Gotoh
**Goal**: Implement Smith-Waterman-Gotoh local alignment with configurable affine gap penalty, **isolated into its own phase** because the published Gotoh 1982 affine-gap recurrence contains a known erratum (initialisation step and an indexing flip — a biorxiv survey found 8 of 31 lecture-slide reproductions inherit the bug) and primary-source citation alone is insufficient. The implementation must cross-validate against EMBOSS or biopython reference vectors, the erratum must be called out explicitly in the file's block comment, and `algorithm-correctness-reviewer` review is gated on the cross-validation evidence appearing in the PR description.
**Depends on**: Phase 2
**Requirements**: CHAR-08
**Success Criteria** (what must be TRUE):
  1. `SmithWatermanGotoh` (agent-determined name) produces scores byte-identical to EMBOSS `water` and biopython `pairwise2.align.localxs` on a documented reference-vector set including one long-gap case that specifically exercises the Gotoh 1982 initialisation step
  2. The implementation file's block comment cites Gotoh 1982 AND explicitly names the corrected formulation source (Flouri et al. biorxiv survey or equivalent), with the erratum and its correction documented inline
  3. Configurable affine gap penalty (gap-open + gap-extend) exposed via per-algorithm option; default values documented with rationale; property tests verify identity, range, and non-negativity invariants
  4. Allocation budget enforced via benchmark; two-row DP variant; cross-platform golden file entry added; BDD scenario covers the canonical long-gap reference case
**Plans**: 3 plans
  - [x] 03-01-swg-implementation-PLAN.md — Implement swg.go + dispatch + tests + property + fuzz + bench + BDD + staging golden (the core SWG surface)
  - [x] 03-02-swg-cross-validation-PLAN.md — biopython corpus generator + committed vectors.json + TestSWG_CrossValidation + Makefile regen target (Gotoh-erratum gate)
  - [x] 03-03-swg-finalisation-PLAN.md — Merge swg.json into algorithms.json + SWG-vs-Levenshtein divergence test + identifier-similarity SWG column + bench.txt + llms.txt + docs/requirements.md §7.1.8 update (Raw* surface)


### Phase 4: Remaining Character & Gestalt
**Goal**: Complete the character-based and gestalt catalogues with Strcmp95 (Winkler 1994 similar-character table), LCSStr (longest common substring similarity), and Ratcliff-Obershelp (Dr. Dobb's Journal 1988 — explicitly the difflib-equivalent for consumers who want that semantic, distinguishing it from the Indel-based token ratios coming in Phase 6).
**Depends on**: Phase 3
**Requirements**: CHAR-07, CHAR-09, GESTALT-01
**Success Criteria** (what must be TRUE):
  1. `Strcmp95` produces scores matching the Winkler 1994 reference implementation on canonical pairs; similar-character table declared as package-level `var` (NOT in `init()`) and verified by a static analysis check
  2. `LCSStr` returns the correct longest common substring length normalised to `[0.0, 1.0]` on Wagner-Fischer 1974 reference vectors; uses two-row DP
  3. `RatcliffObershelp` matches Python `difflib.SequenceMatcher.ratio()` outputs on the canonical Dr. Dobb's Journal 1988 reference pairs (proving fuzzymatch ships a true difflib-equivalent); its godoc explicitly contrasts it with the Indel-based token ratios coming in Phase 6
  4. All three algorithms have unit + property + fuzz + benchmark + BDD coverage; `algorithms.json` golden file extended with their entries and diffs byte-identically on the CI matrix
**Plans**: 5 plans
  - [x] 04-01-strcmp95-PLAN.md — Strcmp95 (Winkler 1994): algorithm + similar-character table (`var`, no init()) + dispatch + Census Bureau reference vectors + property/fuzz/bench/BDD + staging golden
  - [x] 04-02-lcsstr-PLAN.md — LCSStr (Wagner-Fischer 1974): 4 public functions (LongestCommonSubstring + Runes + LCSStrScore + Runes) + two-row DP with leftmost-tie-break + property/fuzz/bench/BDD + staging golden
  - [x] 04-03-ratcliff-obershelp-PLAN.md — Ratcliff-Obershelp (Dr. Dobb's 1988): 2 public functions + recursive LCSubstr decomposition + difflib-equivalence godoc directive + OQ-1-resolved asymmetric-by-design + property (no Symmetric)/fuzz/bench/BDD + staging golden
  - [x] 04-04-ratcliff-obershelp-cross-validation-PLAN.md — Python stdlib difflib(autojunk=False) generator + committed 15-18-entry corpus + TestRatcliffObershelp_CrossValidation + Makefile regen target + CONTRIBUTING doc (algorithm-correctness-reviewer gate)
  - [x] 04-05-finalisation-PLAN.md — Merge staging goldens into algorithms.json + 4 cross-algorithm consistency tests (incl. OQ-1 asymmetry pin) + identifier-similarity 7-to-10 columns + llms.txt sync + bench.txt baseline

### Phase 5: Q-gram Algorithms
**Goal**: Ship the shared q-gram extraction infrastructure (`q_gram.go`) and the four q-gram-based algorithms that consume it — Q-Gram Jaccard, Sørensen-Dice, Cosine, Tversky. Cosine is the highest float-determinism risk in the catalogue (compiler-detected `x*y+z` patterns emit FMA on arm64 but typically not on amd64), so its implementation must use explicit `(x*y) + z` parenthesisation, `math.Sqrt` only (NO `math.Pow` for square roots), and left-to-right reduction; cross-platform byte-identical output is the load-bearing acceptance test.
**Depends on**: Phase 4
**Requirements**: QGRAM-01, QGRAM-02, QGRAM-03, QGRAM-04, QGRAM-05
**Success Criteria** (what must be TRUE):
  1. Shared q-gram extraction infrastructure (`q_gram.go`) is the single source of q-gram generation; the four downstream algorithms consume it via internal API; q-gram bag uses `map[string]int` internally but output paths never iterate the map (verified by lint rule)
  2. Cosine produces byte-identical scores across linux/amd64, linux/arm64, darwin/arm64, windows/amd64 on the cross-platform CI matrix; implementation uses explicit `(x*y) + z` parenthesisation and `math.Sqrt` only; `math.Pow` does not appear anywhere in the file
  3. Q-Gram Jaccard and Sørensen-Dice produce reference-vector matches against Ukkonen 1992 and Dice 1945 source examples; Tversky reference vectors with non-symmetric `alpha`/`beta` parameters verified against Tversky 1977
  4. All five files (`q_gram.go` plus the four algorithms) ship with unit + property + fuzz + benchmark + BDD; symmetry property test verifies Cosine/Jaccard/Sørensen-Dice symmetry, asymmetry property test verifies Tversky asymmetric behaviour

### Phase 6: Token-based Algorithms
**Goal**: Ship Monge-Elkan (with pluggable inner AlgoID dispatching against the already-established AlgoID table from Phase 1), Token Sort Ratio, Token Set Ratio, Partial Ratio, and Token Jaccard. The token ratios (Sort/Set/Partial) MUST cross-validate against RapidFuzz (Indel formula: `2·LCS/(|a|+|b|)`), NOT against fuzzywuzzy — fuzzywuzzy's pure-Python and C-extension paths produce different scores for the same library call, and the Indel formula is the unambiguous canonical choice. Documentation must explicitly state the Indel formula and contrast it with `RatcliffObershelp` (shipped in Phase 4) for consumers wanting the difflib semantic.
**Depends on**: Phase 5
**Requirements**: TOKEN-01, TOKEN-02, TOKEN-03, TOKEN-04, TOKEN-05
**Success Criteria** (what must be TRUE):
  1. `MongeElkan` (agent-determined signature) accepts an inner AlgoID parameter dispatching against the AlgoID table established in Phase 1; permitted inner algorithms cover the character + q-gram tiers; reference vectors match Monge-Elkan 1996
  2. Token Sort Ratio, Token Set Ratio, and Partial Ratio match RapidFuzz outputs byte-identically on a documented reference-vector set; each algorithm's godoc cites the Indel formula `2·LCS/(|a|+|b|)` explicitly and references RapidFuzz as the cross-validation source
  3. Token Jaccard produces correct set-Jaccard scores over `Tokenise(s)` output; uses `Tokenise` from Phase 1; map iteration discipline verified
  4. All five algorithms ship with unit + property + fuzz + benchmark + BDD; `algorithms.json` golden file extended; worst-case complexity for Monge-Elkan / Partial Ratio / Token Set Ratio (DoS vectors) documented explicitly in their godoc

**Plans**: 6 plans
  - [x] 06-01-PLAN.md — Foundation kernel (token_indel.go: lcsLen + indelRatio + rune variants) + TokenSortRatio (simplest Indel consumer) + RapidFuzz cross-validation infra (script + pinned vectors.json + Makefile target + Go loader + docs/cross-validation.md). Closes TOKEN-02.
  - [x] 06-02-PLAN.md — TokenSetRatio (three-way Indel max + bug-for-bug RapidFuzz empty-set deviation per issue #110 + DoS godoc + Pathological_AsymmetricSetCardinalities bench fixture). Closes TOKEN-03.
  - [x] 06-03-PLAN.md — PartialRatio (byte AND rune surfaces) with three-region iteration (left tail / middle / right tail) + char-set early-skip + DoS godoc + Pathological_LongShortMismatch bench fixture (both surfaces). Closes TOKEN-04.
  - [x] 06-04-PLAN.md — TokenJaccard (set-Jaccard over Tokenise output, distinct from Q-Gram Jaccard multiset semantics) + 4-6 hand-derived RV-TJ1..RV-TJ6. Closes TOKEN-05.
  - [x] 06-05-PLAN.md — Monge-Elkan (asymmetric + symmetric variants + 14-entry permittedMongeElkanInner allow-list per OQ-4 RESOLUTION + exhaustive panic test for 9 rejected AlgoIDs + dispatch wrapper binding Symmetric+JaroWinkler defaults per CONTEXT §4 + DoS godoc + Pathological_1000Tokens bench fixture). Closes TOKEN-01.
  - [x] 06-06-PLAN.md — Finalisation: merge 5 staging goldens into algorithms.json + identifier-similarity 14-to-19 column extension + bench.txt full-replace including 3 pathological fixtures + ≥2 cross-algorithm consistency tests (set-vs-multiset divergence; empty-set deviation pin).

### Phase 7: Phonetic Algorithms
**Goal**: Ship the four phonetic algorithms — Soundex (Knuth/Census variant per Knuth TAOCP Vol. 3 §6.4), Double Metaphone (Philips 2000, with primary + alternate codes), NYSIIS (Taft 1970, 6-char truncation), MRA (NBS Tech Note 943). Phonetic algorithms have degenerate score normalisation (typically 0.0/1.0 binary or small discrete sets), so they exercise less of the float-determinism machinery, but they carry the highest licence-discipline risk (Double Metaphone has the largest rule table with ~200 conditional branches across Germanic, Slavic, Romance, Greek branches — the public-domain C reference is the cross-validation source, NOT any GPL/LGPL Go port) and the hardest primary-source-sourcing (NYSIIS Taft 1970 is a NY State Special Report that's difficult to obtain — may require citing Knuth or a secondary review article). Once phonetic algorithms exist, Monge-Elkan's permitted-inner-algorithm set is expanded to include them.
**Depends on**: Phase 6
**Requirements**: PHON-01, PHON-02, PHON-03, PHON-04
**Success Criteria** (what must be TRUE):
  1. `Soundex` produces `"Tymczak" → "T522"` (the discriminating Knuth/Census variant reference vector — NOT the `"T520"` SQL variant) and `"Ashcraft" → "A261"` matching Knuth TAOCP Vol. 3 §6.4; the variant name and source appear in the file's block comment
  2. `DoubleMetaphone` returns primary + alternate codes; reference vectors per language-origin branch (Germanic: `"Schmidt" → ("XMT", "SMT")`; Slavic / Romance: `"Pacheco"` contains `PXK`; Greek: `"Catherine"` and `"Katherine"` match) pass; cross-validation source is the public-domain Philips 2000 C reference, no GPL/LGPL Go port referenced, verified by `algorithm-licensing-reviewer` sign-off recorded in the PR
  3. `NYSIIS` truncates at 6 characters per Taft 1970; reference vectors match either Knuth or a documented secondary-source citation (source choice recorded in block comment)
  4. `MRA` Match Rating Approach matches NBS Tech Note 943 reference cases; rule tables declared as package-level `var` (NOT in `init()`); Monge-Elkan's permitted-inner-list is updated to include the four phonetic AlgoIDs; all four algorithms have full unit + property + fuzz + benchmark + BDD coverage and `algorithms.json` entries

**Plans**: 5 plans
  - [x] 07-01-PLAN.md — Soundex (Knuth/Census variant, Tymczak→T522 gate, Ashcraft/Ashcroft→A261 H/W pair) + cross-validation foundation (dual-pin jellyfish==1.2.1 + Metaphone==0.6 generator + vectors.json + phonetic-codes.json + Go loaders + Makefile + docs) + permittedMongeElkanInner 14→15 in lockstep. Closes PHON-01.
  - [x] 07-02-PLAN.md — Double Metaphone (Philips 2000, ~400 LOC, 5 language-origin branches, Schmidt→XMT/SMT + Catherine=Katherine→K0RN/KTRN + Pacheco→PXK gates) with rule-table provenance line (SWI-Prolog C reference) + 5 MIT-Go-port negative-attribution + algorithm-licensing-reviewer sign-off + --depth=deep code review per CONTEXT.md §3 LOCKED. Closes PHON-02.
  - [x] 07-03-PLAN.md — NYSIIS (Taft 1970, 6-char truncation, Brown/Browne→BRAN + Robert→RABAD) with Knuth TAOCP §6.4 as canonical algorithm description + variant_divergence handling for ~40-60% of jellyfish corpus (untruncated modified-NYSIIS variant) + PropNYSIIS_CodeLength truncation invariant. Closes PHON-03.
  - [x] 07-04-PLAN.md — MRA (NBS Tech Note 943) with three public surfaces: MRACode (string) + MRACompare (bool, int — catalogue's only non-float64 return) + MRAScore (float64) + var mraThresholdTable at package level (NOT init()) with explicit sum>12→2 clamp comment (Pitfall 7.C) + PropMRA_ThresholdMonotonic + length-diff>=3 auto-mismatch gate. Closes PHON-04.
  - [x] 07-05-PLAN.md — Finalisation: merge 4 staging goldens into algorithms.json + identifier-similarity 19-to-23 column extension + new examples/phonetic-keys educational program + bench.txt full-replace including 4 new phonetic benchmarks + monge_elkan_phonetic_inner.feature BDD coverage + ai_friendly_test.go meta-test confirming 9 Phase 7 exported symbols synced to llms.txt + llms-full.txt.

### Phase 8: Composite Scorer
**Goal**: Ship the composite weighted Scorer (Layer 2 of the three-layer architecture) — `NewScorer(opts ...ScorerOption)` functional-options constructor, immutable after construction, concurrent-safe, dispatch against the AlgoID table established in Phase 1 and used by Monge-Elkan since Phase 6. `DefaultScorer()` provides the opinionated default; `DefaultScorerOptions()` returns the underlying option slice for "default minus algorithm X" customisation. `Score`, `ScoreAll`, `Match`, `Threshold`, `Algorithms` methods. Weights auto-normalise to sum-to-1. Cross-platform `scorer-default.json` golden file pinned. BDD module sees its first heavy use (godog + goleak + testify in `tests/bdd/`).
**Depends on**: Phase 7
**Requirements**: SCORER-01, SCORER-02, SCORER-03, SCORER-04, SCORER-05, SCORER-06, SCORER-07, SCORER-08
**Success Criteria** (what must be TRUE):
  1. A user can write `s := fuzzymatch.NewScorer(fuzzymatch.WithAlgorithm(...))`, then call `s.Score(a, b)` from multiple goroutines concurrently without data races (`go test -race` clean) and get deterministic results
  2. `DefaultScorer()` produces a documented opinionated default; `DefaultScorerOptions()` returns the option slice so consumers can do `NewScorer(append(DefaultScorerOptions(), WithoutAlgorithm(...))...)` without rebuild-from-scratch; weight auto-normalisation invariant (sum-to-1) verified by property test
  3. `Score(a, b) float64` returns `[0.0, 1.0]`; `ScoreAll(a, b) map[AlgoID]float64` returns per-algorithm breakdown with deterministic key set; `Match(a, b) bool` honours `Threshold()`; `Algorithms()` returns the configured set; `WithoutNormalisation()` / `WithCustomNormalisation()` work as documented
  4. `scorer-default.json` golden file diffs byte-identically across the CI matrix; the Scorer composite explicit-parenthesisation + left-to-right reduction is verified by code review and documented; BDD scenarios in `tests/bdd/features/scorer.feature` exercise composition patterns; goleak confirms zero goroutine leaks

**Plans**: 4 plans
  - [x] 08-01-PLAN.md — Sentinel errors + ScorerOption type + scorerConfig + 12 option functions (foundation; no Scorer methods yet)
  - [x] 08-02-PLAN.md — Scorer struct + NewScorer validation pipeline (missing-threshold first) + weight auto-normalisation + last-write-wins + Score + Match
  - [x] 08-03-PLAN.md — ScoreAll (SPEC OVERRIDE: map[AlgoID]float64) + Threshold + Algorithms + ScorerAlgorithm + DefaultScorer + DefaultScorerOptions + property + concurrent tests
  - [x] 08-04-PLAN.md — Finalisation: scorer-default.json golden + scorer.feature BDD + scorer_bench_test + examples (scorer-composition + identifier-similarity extension) + docs/scorer.md + docs/tuning.md + spec amendments

### Phase 8.5: Review Remediation Gate
**Goal**: Resolve all 465 findings from the Phase 8 comprehensive review (74 Critical + 195 Important + 196 Improvement) before Phase 9 begins. Apply the locked discuss-phase decisions from 2026-05-17 across spec, code, tests, docs, and CI. Phase 8.5 is a remediation phase, not a feature phase — it exists because the Phase 8 review surfaced systemic gaps (data-vs-parameter validation, allocation budget mismatch with implementation reality, missing cross-validation corpora on the character and q-gram tiers, undocumented sentinel godoc, README staleness, BDD coverage gaps for documented sentinels, etc.) that must be closed before scan work begins.
**Depends on**: Phase 8
**Requirements**: VALIDATE-01 through VALIDATE-06 (new — added to `.planning/REQUIREMENTS.md` 2026-05-17 for the `fuzzymatch.Validate` / `Warning` / `WarnKind` public surface introduced by Q4); plus resolutions of existing requirements per the 9 scope clusters below
**Discuss-phase decisions (LOCKED 2026-05-17):** Q1 Hamming silent-max policy; Q2 data-vs-parameter framework + `WithThreshold` NaN guard + `WithTverskyAlgorithm` α+β>0 guard; Q3 MongeElkan symmetric-by-default rename + inert opts removal; Q4 Validate function + 3 unused sentinels removed + 4-section godoc template; Q5 ASCII-only algorithms have no Runes variants + `PartialRatioScoreRunes` removed; Q6a Ratcliff-Obershelp asymmetric-by-design + Q6b CamelCase AlgoID.String / WarnKind.String; Q7 DoubleMetaphone `[4]byte` optimisation + 5 performance-budget amendments + Long-input heap-fallback scope notes + Q-gram capacity hint; Q8 DL-Full Short ≤ 1 alloc + Tokenise ASCII fast path + Scorer §14.2 budget revision + Ratcliff-Obershelp Short ≤ 4 allocs; Q9 DoubleMetaphone `dupBranchBody` redundancy removal (gated by Q11c paper-anchored test — see Plan dependency below); Q10 cross-validation corpora expansion (character, q-gram, Monge-Elkan); Q11 test correctness + determinism cluster (bench.txt.new cleanup, FMA double-cast, paper-anchored DM test, variable rename, DL-Full ZeroAllocs un-skip); Q12 Coverage Floor 3 tightening + property-test distribution + panic-surface doc; Q13 devops cluster (release gate, nightly.yml, action SHA pinning, llms-sync target, bench baseline check, anchor casing, coverage-floors AST, HashiCorp licence audit, 9 missing TestGolden Staging); Q14 cross-algorithm alloc-budget cache deferred to v1.x (GitHub issue #2) + 196 Improvement-tier fixes in Path A. **Gap 4 (resolution):** rename `ErrInvalidAlgorithm` → `ErrInvalidAlgoID` to match the spec §6 canonical name (breaking, pre-v1.0). **Gap 5 (resolution):** add new `ErrInternalInvariantViolated` sentinel as the typed panic value for library-internal bugs; replaces the bare panic at `scorer.go:586`.

**Plan dependency (Q11c → Q9, Gap 6 resolution):** `TestDoubleMetaphone_PaperWorkedExamples` (Q11c — the paper-anchored Philips 2000 worked-examples test covering all 8–12 worked examples from the original paper) MUST execute BEFORE Q9's `dupBranchBody` redundancy fix in the plan ordering. If Q11c reveals any of the 8–12 Philips 2000 worked examples diverge from the current `double_metaphone.go:744` behaviour (i.e. the locked Q9 "redundancy removal" assumption is wrong and the else branch SHOULD produce `("S", "S")`), Q9 re-opens via a mini-discuss-phase before the fix lands. The planner must encode this dependency explicitly in the plan task DAG.
**Success Criteria** (what must be TRUE):
  1. Spec source-of-truth (`docs/requirements.md`, `ROADMAP.md`, `CHANGELOG.md`) reflects all 14 Q-decisions — done in this alignment session
  2. All 4 breaking-change items land cleanly with passing tests: MongeElkan rename + inert opts removal, `PartialRatioScoreRunes` removal, 3 unused sentinels removed, Hamming placeholder sentinel removed
  3. `fuzzymatch.Validate` ships with `Warning` / `WarnKind` types and all six required documentation surfaces (README Quick Start / Common Patterns, `docs/algorithms.md` (or `docs/best-practices.md`), per-algorithm godoc cross-references, `llms.txt` + `llms-full.txt`, user-guide section, runnable `examples/` program) per `.claude/skills/documentation-standards/SKILL.md` § Consumer-facing validation and diagnostics features
  4. Every remaining exported error sentinel carries the four-section godoc block (What / Common causes / Resolution / Example) per `.claude/skills/documentation-standards/SKILL.md` § Error sentinel documentation
  5. Cross-validation corpora exist for character tier (`jellyfish`), q-gram tier (`py_stringmatching`), and Monge-Elkan (`py_stringmatching`) with new generators, committed `vectors.json`, Go loader tests, and Makefile regen targets
  6. `bench.txt` includes all `BenchmarkDefaultScorer_*` baselines plus the post-Q7a DoubleMetaphone-optimised numbers across the catalogue; benchstat regression CI gate is unblocked
  7. Cosine and Scorer reductions carry the FMA-defeating double-cast at `cosine.go:343` and `scorer.go:380` with the inline rationale comment
  8. CI workflow split per CLAUDE.md (build / test / coverage / fuzz-short), `release.yml` has `needs: [ci]`, `nightly.yml` implemented per spec, all GitHub Actions pinned to commit SHA, `make verify-llms-sync` plus CI check, bench-diff CI check on algorithm changes
  9. The 9 missing `TestGolden_*_Staging` functions for Phase 6 and 7 algorithms exist and pass
  10. **Verification gate**: re-running the Phase 8 review prompt at end of Phase 8.5 returns zero Critical and zero Important findings. Improvement-tier residue is acceptable but must be acknowledged in the verification report
**Scope clusters:**
  1. **Spec amendments** — executed in this doc-alignment task (Q1–Q14 → `docs/requirements.md`, `ROADMAP.md`, `CHANGELOG.md`)
  2. **API surface changes (breaking, pre-v1.0)** — Q1 Hamming placeholder sentinel removed; Q3 MongeElkan rename + inert opts removed; Q4 three unused sentinels removed + remaining sentinels richly documented + new `Validate` + `Warning` + `WarnKind`; Q5 `PartialRatioScoreRunes` removed; Q2 `WithThreshold` NaN guard + `WithTverskyAlgorithm` α+β>0 guard; **Gap 4 rename `ErrInvalidAlgorithm` → `ErrInvalidAlgoID`** (matches spec §6 canonical name); **Gap 5 add new `ErrInternalInvariantViolated` sentinel** (typed panic value for library-internal bugs; replaces bare panic at `scorer.go:586`)
  3. **Algorithm correctness fixes** — Q9 DoubleMetaphone `dupBranchBody` redundancy removal with comment; Q11c paper-anchored Philips 2000 worked-examples test
  4. **Determinism hardening** — Q11b FMA-defeating double-cast at `cosine.go:343` and `scorer.go:380`
  5. **Performance optimisations** — Q7a DoubleMetaphone `strings.Builder` → `[4]byte`; Q7d Q-gram `extractQGrams` capacity hint; Q8b Tokenise ASCII fast path (dedicated plan with own BDD + benchmarks)
  6. **Test infrastructure** — Q10 cross-validation corpora (character / q-gram / Monge-Elkan); Q11a `bench.txt.new` cleanup + property-test generator fix; Q11d partial_ratio variable rename; Q11e DL-Full ZeroAllocs un-skip; Q12a Coverage Floor 3 tightening; Q12b property-test generator distribution; Q13's 9 missing `TestGolden_*_Staging` tests
  7. **Devops / CI / build hygiene** — Q13 `needs: [ci]` on `release.yml`, `nightly.yml` implementation, `ci.yml` job split, action SHA pinning, `make verify-llms-sync` target plus CI check, bench-diff CI check, `docs/algorithms.md` H2 hyphenated anchor standardisation + README link fix, `verify-coverage-floors.sh` AST-based detection, HashiCorp utility-library licence audit
  8. **Documentation surface** — Q12c panic-surface section in `docs/algorithms.md` plus README cross-ref; Q14a 5 MB/call expected-behaviour note in `docs/algorithms.md#performance-characteristics`; all consumer-facing doc updates from `REVIEW-FINDINGS.md` (README, `docs/algorithms.md`, `docs/scorer.md`, `llms.txt`, `llms-full.txt`); `Validate` documented across all six required surfaces per the documentation-standards SKILL
  9. **Improvement sweep (Path A)** — all 196 Improvement-tier findings; auto-fix items including `WriteGoldenFile` exported-but-test-only rename to lowercase; `var _ = func() bool {...}()` dispatch-init pattern refactor; 30+ Code-fix-tagged items from cross-cutting themes
**Phase split decision**: Planner judged single-phase, 18 plans across 7 waves (sequencing driven by file ownership — Plan 01 sentinel rename touches 5 files that downstream plans modify, so it lands solo in Wave 1; subsequent waves spread to honour zero-file-overlap discipline). Task count is at the upper end of the single-phase threshold but the verification gate is a single binary decision and the 9 clusters are tightly coupled across the API surface. See RESEARCH.md §5 for rationale.
**Verification gate**: Re-run the Phase 8 comprehensive review prompt at end of Phase 8.5. Zero Critical and zero Important findings required before Phase 9 begins. Improvement-tier residue is acknowledged in the verification report but does not block Phase 9.
**Deferred to v1.x**: Cross-algorithm allocation budget / tokenisation cache (Q14a, GitHub issue [#2](https://github.com/axonops/fuzzymatch/issues/2)).
**Plans**: 20 plans (post-revision 2026-05-17: Plans 15 and 17 split into 15a/15b and 17a/17b per checker MAJOR findings)
  - [x] 08.5-01-PLAN.md (Wave 1) — Sentinel hygiene foundation: Gap 4 atomic rename `ErrInvalidAlgorithm` → `ErrInvalidAlgoID` (15 call sites in 5 files) + Q4 sentinel additions (`ErrInvalidInnerAlgo`, `ErrInternalInvariantViolated`) + Q4 removals (3 unused) + 4-section godoc rewrites + Gap 5 typed panic at scorer.go:586 + Monge-Elkan direct-call typed panic + Q1 placeholder note removal (Wave 1; hard predecessor of Plans 13, 15)
  - [x] 08.5-02-PLAN.md (Wave 2) — Q3 MongeElkan symmetric-by-default rename + inert opts removal (atomic across 7+ files, ~22 call sites; breaking pre-v1.0) (Wave 1)
  - [x] 08.5-03-PLAN.md (Wave 3) — Q5 PartialRatioScoreRunes removal (atomic across 8 files; breaking pre-v1.0) (Wave 1)
  - [x] 08.5-04-PLAN.md (Wave 2) — Q2 functional-option NaN/Inf/α+β guards on WithThreshold/WithAlgorithm/WithTverskyAlgorithm + direct-call TverskyScore typed-panic discipline (Wave 1)
  - [x] 08.5-05-PLAN.md (Wave 1) — Q11c paper-anchored Philips 2000 worked-examples test (~10 cases with citations; Gap 6 gate for Plan 14) (Wave 1)
  - [x] 08.5-06-PLAN.md (Wave 2) — Q11b FMA-defeating double-cast at cosine.go:343 + scorer.go:380; cross-platform CI matrix verification (Wave 1)
  - [x] 08.5-07-PLAN.md (Wave 1) — Performance optimisations: Q7a DoubleMetaphone `[dmMaxLen]byte` + Q7d Q-gram capacity hint + Q11e DL-Full ZeroAllocs un-skip + Q7c long-input scope notes + Q7b/Q8a/Q8c/Q8d benchmark assertion updates (Wave 1)
  - [x] 08.5-08-PLAN.md (Wave 3) — Q8b Tokenise ASCII fast path (dedicated plan with property test + benchmarks + BDD) (Wave 1)
  - [x] 08.5-09-PLAN.md (Wave 1) — 9 missing TestGolden_*_Staging functions for DoubleMetaphone/MongeElkan/MRA/NYSIIS/PartialRatio/Soundex/TokenJaccard/TokenSetRatio/TokenSortRatio (Wave 1)
  - [x] 08.5-10-PLAN.md (Wave 1) — Q10 cross-validation corpora: character (jellyfish), q-gram + Monge-Elkan (py_stringmatching) — 3 generators + 3 vectors.json + 3 Go loader tests + Makefile + CONTRIBUTING (Wave 1)
  - [x] 08.5-11-PLAN.md (Wave 4) — Test infra cleanups: Q11a bench.txt.new deletion + Q11d partial_ratio.go:148 rename + Q12b mixed-shape property-test generators + uint16 overflow fix + Q12a AST-based Coverage Floor 3 helper (Wave 1)
  - [x] 08.5-12-PLAN.md (Wave 4) — Test surface expansion: 3 missing meta-tests + FuzzScorer_* harnesses + 9 rune-variant fuzz + 4 distance-variant fuzz + 1 phonetic-code fuzz + cross-algorithm convergence + Scorer property tests (Wave 1)
  - [x] 08.5-13-PLAN.md (Wave 5) — Q4 Validate public surface: validate.go + warn_kind.go + tests + bench + fuzz + BDD validate.feature (Wave 2; depends on 01)
  - [x] 08.5-14-PLAN.md (Wave 5) — Q9 DoubleMetaphone dupBranchBody removal (Wave 2; depends on 05 — Gap 6 gate)
  - [x] 08.5-15a-PLAN.md (Wave 5) — Improvement sweep, mechanical half: Q14b WriteGoldenFile unexport + 23 dispatch init() refactor + Gap 1 filename rename (Wave 5; depends on 01, 02, 03)
  - [x] 08.5-15b-PLAN.md (Wave 5) — Improvement sweep, non-mechanical half: Gap 2 BDD scenarios for 3 sentinels + Gap 5 companion property test + Gap 7 outcomes (SWGParams.Validate + 3 godoc clarifications) + Q14b lint sweep 63→0 issues + British English clean across .go files (Wave 5; depends on 01, 02, 03)
  - [x] 08.5-16-PLAN.md (Wave 6) — Q13 devops: release.yml needs:[ci] + nightly.yml + SHA-pin all action references + make verify-llms-sync + HashiCorp licence audit + bench.txt regeneration + docs/algorithms.md anchor casing (Wave 3; depends on 06, 07, 08)
  - [x] 08.5-17a-PLAN.md (Wave 6) — Documentation cluster, codebase-heavy half: docs/algorithms.md full fill-in + Q12c panic-surface + Q14a 5 MB ceiling + 22-23 per-algorithm godoc cross-refs to fuzzymatch.Validate + Q6a SKILL update (Wave 6; depends on 01, 02, 03, 13)
  - [x] 08.5-17b-PLAN.md (Wave 6) — Documentation cluster, docs-heavy half: Validate's remaining 4 doc surfaces (README Quick Start + llms.txt + llms-full.txt + user-guide section + runnable example) + README Quick Start refresh + doc.go + CONTRIBUTING + docs/scorer.md/tuning.md/faq.md/extending.md/best-practices.md staleness + Gap 3 normalisation.feature + determinism.feature + British English sweep across docs (Wave 6; depends on 01, 02, 03, 13, 17a)
  - [x] 08.5-18-PLAN.md (Wave 7) — Verification gate: re-run Phase 8 comprehensive review with 14 specialist agents; assert zero Critical + zero Important; write 08.5-VERIFICATION.md; user sign-off checkpoint (Wave 7; depends on all 19 prior plans: 01–14, 15a, 15b, 16, 17a, 17b)

### Phase 9: Collection Scan Sub-package
**Goal**: Ship the `scan/` sub-package (Layer 3 of the three-layer architecture) — turnkey collection-scan layer over the Scorer with within-group + cross-group passes (separate thresholds), token-bucket optimisation property-test-verified equivalent to naive O(N²), suppression composition (per-item `SilenceLint` flag + global `SuppressedPairs` list + cross-group identical-name default), deterministic output sort by `(Kind, NameA, NameB, GroupA, GroupB)` with in-line completeness assertion that no duplicate sort keys remain. Performance budget < 2s for 10,000 items committed to `bench.txt`. Sentinel error hierarchy for scan-specific failures. Cross-platform `scan-default.json` golden file pinned.
**Depends on**: Phase 8
**Requirements**: SCAN-01, SCAN-02, SCAN-03, SCAN-04, SCAN-05, SCAN-06, PERF-05
**Success Criteria** (what must be TRUE):
  1. `scan.Check(items, cfg) []Warning` runs within-group + cross-group passes with separate thresholds; on a 10,000-item input, performance budget < 2s holds and is benchmark-asserted
  2. Property test `PropCheck_BucketEquivalentToNaive` proves the token-bucket optimisation produces a warning set identical (under sort) to the naive O(N²) implementation for randomly-generated input
  3. Suppression composition works: per-item `SilenceLint=true` suppresses; global `SuppressedPairs` list suppresses additively; cross-group identical-name default suppresses unless disabled; suppression interactions are BDD-tested in `tests/bdd/features/suppression.feature`
  4. Output is deterministically sorted by `(Kind, NameA, NameB, GroupA, GroupB)` with an in-line assertion that the sort key is complete (no equal sort-key pairs survive); `scan-default.json` golden file diffs byte-identically across the CI matrix; sentinel error hierarchy composes with `errors.Is`/`errors.As`

### Phase 10: Extract API
**Goal**: Ship the one-to-many `Extract` / `ExtractOne` search API (added to v1.0 scope on 2026-05-13 in response to RapidFuzz `process.extract` being the most-requested feature in comparable libraries). Pluggable scorer (any `*Scorer` or single `AlgoID`); cutoff threshold; result limit option; deterministic tie-breaking (score-descending, then choice-index-ascending) property-test-verified. Worst-case complexity and adversarial-input DoS warning documented prominently.
**Depends on**: Phase 9 (uses Scorer from Phase 8 and follows scan's API-shape conventions)
**Requirements**: EXTRACT-01, EXTRACT-02, EXTRACT-03, EXTRACT-04, EXTRACT-05
**Success Criteria** (what must be TRUE):
  1. A user can write `matches := fuzzymatch.Extract(query, choices, fuzzymatch.WithScorer(s), fuzzymatch.WithCutoff(0.7), fuzzymatch.WithLimit(5))` (agent-determined exact shape) and get the top-5 matches above the cutoff, sorted score-descending
  2. `ExtractOne(query, choices, opts) Match` returns the single best match; tie-breaking is deterministic (score-descending, then choice-index-ascending) and verified by property test
  3. Pluggable scorer works for both `*Scorer` and single `AlgoID`; cutoff threshold and result limit options compose as documented; `extract-default.json` golden file diffs byte-identically across the CI matrix
  4. Worst-case complexity documented in godoc; adversarial-input DoS warning appears prominently (since Extract is the most exposed one-to-many surface); fuzz tests pass; `examples/extract-demo/` mini-program runs and is meta-tested

### Phase 11: Integration Shakedown & v1.0.0
**Goal**: Final phase — re-scope `axonops/audit` (issue #853) to consume `github.com/axonops/fuzzymatch` and `github.com/axonops/fuzzymatch/scan` (and `Extract`) end-to-end. Surface any API ergonomic issues from real consumer code; apply patch fixes; finalise documentation; freeze the API. Ship v1.0.0 via signed CI release: cosign keyless `checksums.txt`, Syft SBOM, OIDC artifact attestation, GitHub Release. `axonops/audit` updated to depend on `fuzzymatch v1.0.0`. Announcement post. No new requirements introduced; this phase exists to validate that everything works in a real consumer and to formally lock the API surface.
**Depends on**: Phase 10
**Requirements**: (none unique — this phase validates and ships the work of Phases 1-10; all v1 requirements are mapped above)
**Success Criteria** (what must be TRUE):
  1. `axonops/audit` (issue #853) imports `github.com/axonops/fuzzymatch` and `github.com/axonops/fuzzymatch/scan`, replaces its previous fuzzy-matching code, and its full test suite passes with the new dependency
  2. Any API ergonomic issues surfaced during integration are either resolved before v1.0.0 (via `api-ergonomics-reviewer` review and a patch release) or explicitly deferred to v1.x / v2 with a tracking issue
  3. `v1.0.0` tag is pushed via the CI release workflow (no local `git tag`, no local `goreleaser release`); the GitHub Release contains a cosign-signed `checksums.txt`, a Syft SBOM, and an OIDC artifact attestation, all verifiable by a downstream consumer
  4. All 93 v1 requirements are marked complete in REQUIREMENTS.md traceability; all five cross-platform golden files (`algorithms.json`, `scorer-default.json`, `scan-default.json`, `extract-default.json`, `normalisation.json`) are byte-identical across the CI matrix and pinned for v1.x stability; release announcement post links the GitHub Release, the docs site, and the `axonops/audit` consumer

## Progress

**Execution Order:**
Phases execute in numeric order: 1 → 2 → 3 → 4 → 5 → 6 → 7 → 8 → **8.5** → 9 → 10 → 11. Phase 8.5 is a gating remediation phase inserted between 8 and 9; the Phase 8.5 verification gate (zero Critical, zero Important findings) must pass before Phase 9 begins.

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Foundation & Infrastructure | 0/TBD | Not started | - |
| 2. Core Character Algorithms (six) | 0/7 | Not started | - |
| 3. Smith-Waterman-Gotoh | 3/3 | Complete    | 2026-05-14 |
| 4. Remaining Character & Gestalt | 0/5 | Not started | - |
| 5. Q-gram Algorithms | 5/5 | Complete    | 2026-05-15 |
| 6. Token-based Algorithms | 0/6 | Not started | - |
| 7. Phonetic Algorithms | 0/5 | Not started | - |
| 8. Composite Scorer | 4/4 | Complete   | 2026-05-17 |
| 8.5. Review Remediation Gate | 7/20 | In Progress | - |
| 9. Collection Scan Sub-package | 8/8 | Complete    | 2026-05-21 |
| 10. Extract API | 6/6 | Complete   | 2026-05-27 |
| 11. Integration Shakedown & v1.0.0 | 0/TBD | Not started | - |
