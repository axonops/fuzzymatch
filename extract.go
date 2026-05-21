// Copyright 2026 AxonOps Limited
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// extract.go declares the Phase 10 Layer-2.5 one-to-many search surface
// of the fuzzymatch architecture: Choice, Hit, ExtractOption, Extract,
// and ExtractOne. It is the RapidFuzz `process.extract`-equivalent for
// "find the top-N best matches in a candidate list" workflows. The
// surface layers atop the Phase 8 *Scorer (composite mode) AND direct
// AlgoID dispatch (single-algorithm mode); the scoring loop, validation
// runner, deterministic sort, and DoS-aware godoc land in plans 10-02
// through 10-05.
//
// SPEC OVERRIDE (Phase 10):
//
//   - Choice (D-01) mirrors scan.Item's Name+Tag pattern minus Group
//     and SilenceLint — neither is needed at the one-to-many search
//     boundary. Consumers needing those layers stay on the scan
//     sub-package. See 10-CONTEXT.md §1 D-01 and §1 D-12.
//   - Hit (D-02) — the result struct is named Hit, NOT Match, to avoid
//     documentation grep collision with Scorer.Match (the predicate
//     method). Hit is the established search-API convention
//     (Elasticsearch, Algolia). See 10-CONTEXT.md §1 D-02.
//   - Hit.Scores (D-03) is map[fuzzymatch.AlgoID]float64 (typed enum
//     keys). This extends the Phase 8 ScoreAll override at §8.3 + §8.6
//     and the Phase 9 Warning.Scores override at §12.1 for the same
//     typed-enum-keys rationale — the rest of the library exposes
//     AlgoID and gives consumers compile-time key safety. The map is
//     nil unless the Extract call included WithBreakdown(). See
//     10-CONTEXT.md §1 D-03 + D-06.
//   - ExtractOne (D-05) returns (Hit, bool, error) — the error
//     precedes the comma-ok pair so consumers can distinguish "no
//     match" from "config invalid". See 10-CONTEXT.md §1 D-05.
//   - Extract (D-08) returns []Hit{} (non-nil empty slice) on
//     no-matches, matching Phase 9 scan.Check's convention. See
//     10-CONTEXT.md §1 D-08.
//   - Tie-break (D-16) is (Score desc, Index asc) — LOCKED by ROADMAP
//     success criterion 2. The sort key is complete by construction
//     because Index uniqueness is guaranteed (D-15). See 10-CONTEXT.md
//     §3 D-15 + D-16.
//   - WithAlgorithmID (D-04 + plan 10-02 rename) is the single-
//     algorithm option name. It aligns with the package's existing
//     With*Algorithm* family (WithAlgorithm, WithoutAlgorithm,
//     WithQGramJaccardAlgorithm, etc.) while dodging the existing
//     WithAlgorithm(AlgoID, float64) ScorerOption arity collision —
//     Go does not allow function-name overloading regardless of
//     return type. The earlier abbreviated WithAlgo candidate was
//     renamed by api-ergonomics-reviewer in the plan 10-01 reviewer-
//     cluster carry-forward to plan 10-02 (Risk A10 resolution).
//   - The previously-out-of-scope status of one-to-many search in
//     docs/requirements.md §4 was removed in the same commit; the new
//     §13 Extract section was added in lockstep.
//
// api-ergonomics-reviewer signed off on D-01..D-09 in plan 10-01's PR,
// mirroring the Phase 7 Plan 07-02, Phase 8 Plan 08-03, and Phase 9
// Plan 09-01 precedent of recording the reviewer verdict in the PR
// description and the docs(spec) commit trailer.
//
// Design notes (per 10-CONTEXT.md + 10-RESEARCH.md + 10-PATTERNS.md):
//
//   - The foundation skeleton (Choice + Hit type declarations,
//     ExtractOption + extractConfig forward declarations, Extract +
//     ExtractOne stubs, and the spec amendment with §4 line removal +
//     new §13 + downstream renumber) and the 5 new root-package
//     sentinel errors (errors.go) shipped together as the Phase 10
//     foundation cluster.
//
//   - The 5 With* functional options (WithScorer, WithAlgorithmID,
//     WithCutoff, WithLimit, WithBreakdown), the extractConfig
//     accumulator fields, and the option-validation pipeline (NaN/Inf
//     guards per Phase 8.5 Q2; negative-limit rejection) shipped as
//     extract_options.go. The XOR scorer-presence check is deferred
//     to Extract entry because option closures cannot observe each
//     other's accumulator effect at apply time.
//
//   - The Extract body — pre-flight validation gate (P1 scorer-
//     presence XOR → P2 Cutoff range defence → P3 Limit range defence
//     → P4 Choice.Name collect-all via errors.Join → P5 empty-choices
//     short-circuit), contextual cutoff resolution per D-11, scoring
//     loop branching on cfg.breakdown, post-loop deterministic
//     sort.SliceStable on (Score desc, Index asc), limit truncation,
//     in-line completeness assertion panicking with
//     ErrInternalInvariantViolated (defence-in-depth — unreachable on
//     D-15-validated input) — is the canonical scoring scaffold; see
//     the Validation pipeline / Scoring loop / Sort godoc blocks on
//     Extract for the load-bearing semantics.
//
//   - ExtractOne is currently a thin-wrapper stub; its full body
//     (effective WithLimit(1) over Extract) plus the property +
//     fuzz + benchmark gates ship in a follow-up Phase 10 plan.
//
//   - The BDD feature + golden file + examples/extract-demo +
//     docs/extract.md + README quickstart + llms.txt / llms-full.txt
//     sync ship in the Phase 10 finalisation plan; security-reviewer
//     signs off on the final DoS-warning wording in lockstep with
//     the docs/extract.md "Security considerations" section.
//
//   - No goroutines, no channels, no mutexes. Pure-function library.
//     The Scorer (when supplied via WithScorer) is itself
//     concurrent-safe under the Phase 8 immutability guarantee.

package fuzzymatch

import (
	"errors"
	"fmt"
	"sort"
)

// Choice is one candidate string in an Extract or ExtractOne call.
// Consumers build via struct literal:
//
//	choices := []fuzzymatch.Choice{
//	    {Name: "user_id", Tag: column1},
//	    {Name: "userId",  Tag: column2},
//	}
//
// Tag is optional. When consumers do not need per-Choice metadata, the
// bare-Name form is canonical:
//
//	choices := []fuzzymatch.Choice{{Name: "user_id"}, {Name: "userId"}}
//
// Concurrency: Choice is a plain data struct with no methods and no
// internal synchronisation. Consumers are responsible for not mutating
// a Choice that Extract is currently reading.
//
// SPEC OVERRIDE (Phase 10): Choice mirrors scan.Item's Name+Tag
// pattern minus Group and SilenceLint per 10-CONTEXT.md §1 D-01 + D-12.
// Consumers needing per-Item suppression or group scoping stay on the
// scan sub-package. The api-ergonomics-reviewer sign-off on D-01 (no
// Group, no SilenceLint, plain struct, no constructor per D-09) is
// recorded in plan 10-01's PR description.
type Choice struct {
	// Name is the candidate string being compared against the query.
	// Required, non-empty — Extract returns ErrInvalidChoice (wrapped
	// with the offending index, joined via errors.Join across the whole
	// choices slice) when Name is the empty string. Phase 10 D-14
	// strict-validation rule.
	Name string

	// Tag is opaque consumer data. The library does not interpret it;
	// it appears unchanged in Hit.Choice.Tag. Use it to carry the
	// consumer's domain object reference, source-file line numbers,
	// schema paths, or any other context useful in downstream code.
	//
	// Security note: Tag is never stringified inside error messages or
	// panic values. Only the int index of an offending Choice appears
	// in validation errors. Consumers may safely store sensitive data
	// in Tag without risking leakage through the error surface.
	Tag any
}

// Hit is one matched candidate returned by Extract or ExtractOne. The
// deterministic output sort by (Score desc, Index asc) — locked by
// ROADMAP success criterion 2 and verified by PropExtract_
// TieBreakingStable — is applied by Extract's sort step. The sort
// key is a strict total order by construction because Index is unique
// per Hit (D-15: every Choice gets its own Hit with its own Index,
// even when Names duplicate).
//
// SPEC OVERRIDE (Phase 10): Scores is map[fuzzymatch.AlgoID]float64
// (typed enum keys), extending the Phase 8 ScoreAll override
// (§8.3 + §8.6) and the Phase 9 Warning.Scores override (§12.1) for
// the same typed-enum-keys rationale — the rest of the library
// exposes AlgoID and gives consumers compile-time key safety. The
// map is nil unless the Extract call included WithBreakdown(); see
// 10-CONTEXT.md §1 D-03 + D-06 and the api-ergonomics-reviewer
// sign-off recorded in plan 10-01's PR.
//
// Concurrency: Hit is a plain data struct. The map in Scores is
// freshly allocated by Extract for each emitted Hit (when
// WithBreakdown is set); consumers may mutate it freely without
// affecting other Hit values.
type Hit struct {
	// Score is the composite (WithScorer mode) or single-algorithm
	// (WithAlgorithmID mode) similarity score in [0.0, 1.0] under the default
	// Scorer construction (WithNormaliseWeights(true)). When the
	// Scorer was constructed with WithNormaliseWeights(false), the
	// [0, 1] range guarantee is waived per Phase 8.
	Score float64

	// Choice is the original Choice as passed in the choices slice,
	// round-tripped intact. Tag identity (pointer or value) is
	// preserved. Useful for consumers that want the matched candidate
	// in full (Name plus opaque Tag payload) without doing a separate
	// lookup via Index.
	Choice Choice

	// Index is the position of this Choice in the input choices slice.
	// Used as the tie-break secondary key (Score desc, Index asc) per
	// 10-CONTEXT.md D-16. Index uniqueness (D-15) makes the sort key
	// complete by construction; the in-line completeness assertion in
	// Extract's body is defence-in-depth. Index is the INPUT position
	// — set once at scoring time and never modified by the sort step,
	// even if the sort reorders Hits.
	Index int

	// Scores carries the per-algorithm breakdown from
	// Scorer.ScoreAndAll(query, Choice.Name) — populated only when
	// the Extract call included WithBreakdown(). nil otherwise.
	//
	// SPEC OVERRIDE (Phase 10): map[fuzzymatch.AlgoID]float64 (typed
	// enum keys) per 10-CONTEXT.md §1 D-03. Iteration order is
	// non-deterministic per Go map semantics; consumers requiring
	// stable order sort the AlgoID keys present in this map (e.g.
	// via slices.SortedFunc on the consumer's known algorithm-set
	// order). In WithAlgorithmID + WithBreakdown mode the map carries
	// exactly one entry (the chosen AlgoID); in WithScorer +
	// WithBreakdown mode the map carries one entry per algorithm in
	// the Scorer's composition.
	Scores map[AlgoID]float64
}

// Extract returns the top candidates in choices most similar to query,
// scored either by a composite *Scorer (via WithScorer) or by a single
// algorithm (via WithAlgorithmID). The returned []Hit is sorted by (Score
// desc, Index asc) per 10-CONTEXT.md D-16; a non-nil empty slice is
// returned when no choices pass the effective cutoff (D-08).
//
// DoS warning: Extract evaluates every choice; its worst-case time is
// O(|choices| · per-pair scoring cost). Consumers exposing Extract to
// untrusted input (e.g. as a search endpoint backend) MUST cap
// |choices| and the Scorer's algorithm cardinality before calling
// Extract, AND should apply a wall-clock deadline via context
// cancellation or an explicit timeout wrapper. See docs/extract.md
// "Security considerations" for concrete cap recommendations.
//
// Exactly one of WithScorer and WithAlgorithmID must be passed (D-04) —
// ErrMissingScorer if neither, ErrConflictingScorer if both. Cutoff
// (WithCutoff) is Extract's emission filter (`>=` inclusive per D-12);
// when omitted, the effective cutoff defaults to s.Threshold() in
// WithScorer mode and 0.0 in WithAlgorithmID mode (D-11 contextual default).
// Empty Choice.Name is strict (collect-all via errors.Join per D-14);
// empty query is lenient (the underlying algorithm's per-input
// empty-string rule applies per D-14 + 10-RESEARCH.md Pitfall 4).
//
// Canonical call site:
//
//	hits, err := fuzzymatch.Extract(query, choices,
//	    fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
//	    fuzzymatch.WithCutoff(0.7),
//	    fuzzymatch.WithLimit(5),
//	)
//	if err != nil {
//	    // config invalid
//	}
//	for _, h := range hits {
//	    // h.Score, h.Choice, h.Index in score-desc order
//	}
//
// SPEC OVERRIDE (Phase 10): the API surface defined in this
// declaration is the LOCKED form per
// .planning/phases/10-extract-api/10-CONTEXT.md (D-01..D-19,
// 2026-05-21). The previously-out-of-scope status in
// docs/requirements.md §4 was removed in the same commit; the new §13
// Extract section was added in lockstep. The api-ergonomics-reviewer
// sign-off is recorded in plan 10-01's PR description.
//
// Concurrency: Extract is safe for concurrent invocation on disjoint
// inputs (different query / choices slices). It is a pure function: no
// goroutines, no channels, no mutexes. The Scorer (when supplied via
// WithScorer) is itself concurrent-safe (Phase 8 guarantee). The
// choices slice must not be mutated during a concurrent invocation;
// the underlying strings are read but not copied.
//
// Validation pipeline (Phase 10 plan 10-03 — Q3 LOCKED order):
//
//  1. Per-option self-validation (applyOpts walks opts...; the first
//     non-nil error short-circuits with the wrapped sentinel from
//     extract_options.go's With* constructors — ErrInvalidCutoff,
//     ErrInvalidLimit, ErrInvalidAlgoID, ErrEmptyScorer).
//  2. Scorer XOR (D-04) — exactly one of WithScorer and
//     WithAlgorithmID must be set. ErrMissingScorer when both absent;
//     ErrConflictingScorer when both present.
//  3. Choice.Name collect-all (D-14) — every empty Choice.Name is
//     reported via errors.Join wrapping ErrInvalidChoice; the joined
//     error preserves errors.Is discrimination across the chain. Only
//     the int index of each offending Choice appears in the message —
//     Choice.Tag is never stringified (security guarantee per
//     Choice.Tag godoc).
//  4. Empty choices slice → ([]Hit{}, nil) — non-nil per D-08.
//
// Contextual cutoff resolution (D-11): when WithCutoff is absent, the
// effective cutoff defaults to s.Threshold() in WithScorer mode and
// 0.0 in WithAlgorithmID mode.
//
// Scoring loop (D-06 + Q4): four distinct branches on
// (cfg.scorer != nil) × cfg.breakdown — the breakdown decision is
// taken at the option-parsing stage so the non-breakdown path skips
// the per-Hit map allocation entirely.
//
// Cutoff filter is inclusive `>=` per D-12. Sort is sort.SliceStable
// on (Score desc, Index asc) per D-16; Index uniqueness (D-15) makes
// the 2-tuple key complete by construction. Limit truncation runs
// AFTER the sort (Pitfall 5 — top-N is the N highest scorers, not
// the first N in input order). The in-line completeness assertion
// (assertExtractSortKeyComplete) is defence-in-depth — unreachable
// under correct usage, panics with a value wrapping
// ErrInternalInvariantViolated on contrived sort-key duplicates.
func Extract(query string, choices []Choice, opts ...ExtractOption) ([]Hit, error) { //nolint:gocyclo // LOCKED pipeline (Q3 + Q4 from 10-RESEARCH.md): per-option self-validation → scorer-XOR (D-04) → Choice.Name collect-all (D-14) → empty-choices short-circuit (D-08) → contextual cutoff resolution (D-11) → 4-branch scoring loop (Q4 — cfg.scorer != nil × cfg.breakdown) → sort.SliceStable (D-16) → limit truncation (D-13) → in-line completeness assertion (Q5). Folding any branch into a sub-helper would split the Q3/Q4 contract across files and obscure the load-bearing gate ordering. Matches scan.Check's nolint directive (scan/scan.go:455).
	// Stage 1: per-option self-validation (extract_options.go).
	cfg, err := applyOpts(opts...)
	if err != nil {
		return nil, err
	}

	// Stage 2: scorer-XOR gate (D-04 / binding carry-forward C1 —
	// fires before Cutoff/Limit/Choice.Name/empty-choices). The XOR
	// check cannot live inside an option closure because an option
	// cannot observe the other option's effect on the accumulator
	// until variadic application has finished (10-RESEARCH.md Q3).
	hasScorer := cfg.scorer != nil
	hasAlgo := cfg.algoSet
	switch {
	case !hasScorer && !hasAlgo:
		return nil, ErrMissingScorer
	case hasScorer && hasAlgo:
		return nil, ErrConflictingScorer
	}

	// Stage 3: empty Choice.Name collect-all (D-14 + Phase 9 D-03
	// errors.Join template). Every offending index is reported in a
	// single joined error so consumers can locate every bad entry in
	// one Extract call rather than running the loop multiple times.
	// Only the int index appears in the message string — Choice.Tag
	// is never stringified (security guarantee per Choice.Tag godoc).
	var nameErrs []error
	for i, c := range choices {
		if c.Name == "" {
			nameErrs = append(nameErrs, fmt.Errorf(
				"fuzzymatch: invalid choice at index %d: empty name: %w",
				i, ErrInvalidChoice,
			))
		}
	}
	if len(nameErrs) > 0 {
		return nil, errors.Join(nameErrs...)
	}

	// Stage 4: empty choices slice short-circuit (D-08 + Q2). The
	// returned slice is non-nil so consumers iterating via `range` do
	// not have to branch on nil.
	if len(choices) == 0 {
		return []Hit{}, nil
	}

	// Contextual cutoff resolution (D-11 + binding carry-forward C2).
	// cfg.cutoffSet disambiguates "user explicitly set 0.0" from
	// "user omitted the option entirely".
	var effectiveCutoff float64
	switch {
	case cfg.cutoffSet:
		effectiveCutoff = cfg.cutoff
	case cfg.scorer != nil:
		effectiveCutoff = cfg.scorer.Threshold()
	default: // cfg.algoSet — single-algorithm mode falls back to 0.0
		effectiveCutoff = 0.0
	}

	// Pre-allocate the hits slice. Capacity hint = len(choices) so
	// no append-grow occurs even when every choice passes the cutoff.
	// The non-nil empty slice on no-matches (D-08) is preserved because
	// make([]Hit, 0, N) is never nil.
	hits := make([]Hit, 0, len(choices))

	// Scoring loop — four distinct branches per Q4 LOCKED. Branching
	// at the option-parsing stage (not inside the loop) eliminates the
	// per-choice nil-map discard on the non-breakdown path.
	switch {
	case cfg.scorer != nil && cfg.breakdown:
		// Composite Scorer + per-algorithm breakdown.
		for i, c := range choices {
			composite, all := cfg.scorer.ScoreAndAll(query, c.Name)
			if composite >= effectiveCutoff {
				hits = append(hits, Hit{
					Score:  composite,
					Choice: c,
					Index:  i,
					Scores: all,
				})
			}
		}
	case cfg.scorer != nil:
		// Composite Scorer, no breakdown — no per-Hit map allocation.
		for i, c := range choices {
			score := cfg.scorer.Score(query, c.Name)
			if score >= effectiveCutoff {
				hits = append(hits, Hit{
					Score:  score,
					Choice: c,
					Index:  i,
				})
			}
		}
	case cfg.breakdown:
		// Single-algorithm + breakdown — single-entry map per Hit.
		scoreFn := dispatch[cfg.algo]
		for i, c := range choices {
			score := scoreFn(query, c.Name)
			if score >= effectiveCutoff {
				hits = append(hits, Hit{
					Score:  score,
					Choice: c,
					Index:  i,
					Scores: map[AlgoID]float64{cfg.algo: score},
				})
			}
		}
	default:
		// Single-algorithm, no breakdown.
		scoreFn := dispatch[cfg.algo]
		for i, c := range choices {
			score := scoreFn(query, c.Name)
			if score >= effectiveCutoff {
				hits = append(hits, Hit{
					Score:  score,
					Choice: c,
					Index:  i,
				})
			}
		}
	}

	// Sort by (Score desc, Index asc) per D-16 LOCKED. sort.SliceStable
	// preserves relative input order on ties — but Index uniqueness
	// (D-15) makes the 2-tuple key complete by construction, so
	// stability is a belt-and-braces choice. The completeness
	// assertion below verifies the strict-total-order property.
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].Score != hits[j].Score {
			return hits[i].Score > hits[j].Score
		}
		return hits[i].Index < hits[j].Index
	})

	// Limit truncation (D-13). cfg.limit == 0 means unlimited. The
	// `len(hits) > cfg.limit` guard is load-bearing — without it the
	// slice expression panics on bounds when the limit exceeds the
	// hit count (security-reviewer carry-forward #4 from plan 10-02).
	if cfg.limit > 0 && len(hits) > cfg.limit {
		hits = hits[:cfg.limit]
	}

	// In-line sort-stability assertion (Q5 + Pattern 6 from
	// 10-PATTERNS.md). Defence-in-depth — unreachable under correct
	// usage because D-15 guarantees Index uniqueness across the input
	// choices slice. Reuses ErrInternalInvariantViolated (errors.go:240
	// — existing root sentinel) per A6 minimal-sentinel discipline;
	// no new sentinel is declared.
	assertExtractSortKeyComplete(hits)

	return hits, nil
}

// assertExtractSortKeyComplete is the defence-in-depth gate for the
// EXTRACT-04 sort-key uniqueness invariant. Extract calls it after
// sorting the hits slice; any two adjacent hits sharing the same
// Index trigger a panic wrapping ErrInternalInvariantViolated (Phase
// 8.5 Gap 5 typed-panic convention).
//
// Under correct usage the panic is unreachable: D-15 guarantees that
// every Choice gets its own Hit with its own Index — Index is the
// INPUT position of the Choice in the choices slice, set once at
// scoring time and never mutated. The assertion exists to catch any
// future library bug (a refactor of the scoring loop, a regression
// in the Hit construction, etc.) that could violate the invariant —
// at which point the panic surfaces immediately rather than silently
// emitting a non-deterministic slice.
//
// Panic message format (locked — only int Index and float Score are
// interpolated; Choice.Name, Choice.Tag, and query are NEVER included
// per the security-reviewer's sign-off on T-10-03-04 mitigation):
//
//	extract: duplicate Index at sorted position <i> (Index=<idx>
//	Score=<score>) — Choice validation should have prevented this:
//	fuzzymatch: internal invariant violated (...)
//
// Consumers discriminate via errors.Is on the recovered panic value:
//
//	defer func() {
//	    if r := recover(); r != nil {
//	        if err, ok := r.(error); ok && errors.Is(err, fuzzymatch.ErrInternalInvariantViolated) {
//	            // library bug — collect stack + file issue
//	        }
//	    }
//	}()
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

// ExtractOne returns the single best Hit in choices most similar to
// query, or the zero-Hit with ok=false when no choice passes the
// effective cutoff. The return arity is (Hit, bool, error): the error
// precedes the comma-ok pair so consumers can distinguish "no match"
// (Hit{}, false, nil) from "config invalid" (Hit{}, false, non-nil)
// per 10-CONTEXT.md D-05.
//
// ExtractOne is a thin wrapper around Extract with an effective
// WithLimit(1). All semantics — Choice.Name validation (D-14), Cutoff
// inclusive `>=` boundary (D-12), contextual default cutoff (D-11),
// XOR scorer selection (D-04), DoS-warning provenance — are inherited
// from Extract verbatim. See Extract's godoc for the DoS warning.
//
// Canonical call site:
//
//	hit, ok, err := fuzzymatch.ExtractOne(query, choices,
//	    fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
//	)
//	if err != nil {
//	    // config invalid
//	}
//	if !ok {
//	    // no match passed the effective cutoff
//	}
//	// use hit.Score, hit.Choice, hit.Index
//
// SPEC OVERRIDE (Phase 10): the (Hit, bool, error) arity is LOCKED
// per 10-CONTEXT.md §1 D-05 — discussion-time framing settled on
// (Hit, bool) "comma-ok idiom"; the error channel is the natural
// addition for parity with Extract's `(... , error)` return so
// consumers can surface config validation failures consistently. The
// api-ergonomics-reviewer sign-off on the three-return arity is
// recorded in plan 10-01's PR description.
//
// Concurrency: same guarantees as Extract.
//
// EXPERIMENTAL: this API is being built out incrementally. The surface
// is stable but the body is not yet implemented in v0.x — calling
// ExtractOne returns a placeholder error. Full implementation ships in
// a subsequent v0.x release.
func ExtractOne(query string, choices []Choice, opts ...ExtractOption) (Hit, bool, error) {
	_ = query
	_ = choices
	_ = opts
	return Hit{}, false, errors.New("fuzzymatch: ExtractOne is not yet implemented in v0.x (EXPERIMENTAL — surface is stable; body forthcoming)")
}
