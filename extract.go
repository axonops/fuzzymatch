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
//   - WithAlgo (D-04) is the deliberately-abbreviated single-algorithm
//     option name; the full WithAlgorithm(AlgoID, float64) ScorerOption
//     already exists at package scope with different arity and Go does
//     not allow function-name overloading. The api-ergonomics-reviewer
//     fallback is WithAlgorithmID(AlgoID) per 10-CONTEXT.md "Specifics"
//     line 304.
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
//   - Plan 10-01 lands the foundation skeleton: Choice + Hit type
//     declarations, the ExtractOption + extractConfig forward
//     declarations, the Extract + ExtractOne stubs, and the spec
//     amendment (§4 line removal + new §13 + downstream renumber). The
//     stub bodies return non-nil placeholder errors documented as
//     "lands in plan 10-03 / 10-04". Five new sentinel errors land in
//     errors.go in the same commit cluster.
//
//   - Plan 10-02 lands extract_options.go with the 5 With* functional
//     options (WithScorer, WithAlgo, WithCutoff, WithLimit,
//     WithBreakdown), the extractConfig accumulator fields, and the
//     option-validation pipeline (NaN/Inf guards per Phase 8.5 Q2;
//     negative-limit rejection; XOR scorer-presence check).
//
//   - Plan 10-03 lands the Extract body: pre-flight validation gate
//     (P1 scorer-presence XOR → P2 Cutoff range defence → P3 Limit
//     range defence → P4 Choice.Name collect-all via errors.Join →
//     P5 empty-choices short-circuit), contextual cutoff resolution
//     per D-11, scoring loop branching on cfg.breakdown, post-loop
//     deterministic sort.SliceStable on (Score desc, Index asc),
//     limit truncation, in-line completeness assertion panicking with
//     ErrInternalInvariantViolated (defence-in-depth — unreachable on
//     D-15-validated input).
//
//   - Plan 10-04 lands ExtractOne's thin-wrapper body around Extract
//     plus the four property tests (DeterministicAcrossRuns,
//     TieBreakingStable, CutoffInclusive, LimitMonotone), one fuzz
//     harness (FuzzExtract), and six benchmarks (Choices100 /
//     Choices1000 / WithBreakdown delta / SortCost / ExtractOne
//     overhead).
//
//   - Plan 10-05 lands the BDD feature + golden file +
//     examples/extract-demo + docs/extract.md + README quickstart +
//     llms.txt / llms-full.txt sync. security-reviewer signs off on
//     the final DoS-warning wording in plan 10-05 — the second
//     paragraph of Extract's godoc below is the initial draft and will
//     be finalised then.
//
//   - No goroutines, no channels, no mutexes. Pure-function library.
//     The Scorer (when supplied via WithScorer) is itself
//     concurrent-safe under the Phase 8 immutability guarantee.

package fuzzymatch

import "errors"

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
// TieBreakingStable — is applied by plan 10-03's sort step. The sort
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
	// (WithAlgo mode) similarity score in [0.0, 1.0] under the default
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
	// plan 10-03 is defence-in-depth. Index is the INPUT position —
	// set once at scoring time and never modified by the sort step,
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
	// order). In WithAlgo + WithBreakdown mode the map carries
	// exactly one entry (the chosen AlgoID); in WithScorer +
	// WithBreakdown mode the map carries one entry per algorithm in
	// the Scorer's composition.
	Scores map[AlgoID]float64
}

// extractConfig is the unexported accumulator that ExtractOption
// closures mutate during variadic-option application. Plan 10-02
// populates the field set (scorer, algoSet, algo, cutoff, cutoffSet,
// limit, breakdown) and the constructor-time validation pipeline.
// Plan 10-01 declares the type as an empty placeholder so the
// ExtractOption type below is syntactically valid; the field set is
// intentionally empty at this plan boundary.
type extractConfig struct{}

// ExtractOption is the functional-options type for Extract and
// ExtractOne. The five With* constructors — WithScorer, WithAlgo,
// WithCutoff, WithLimit, WithBreakdown — land in plan 10-02
// (extract_options.go). The signature mirrors Phase 8's
// ScorerOption pattern: each option is a closure that mutates the
// unexported extractConfig accumulator and may return an error if
// the constructed option's parameter value fails parameter-strict
// validation (per Phase 8.5 Q2 framework).
type ExtractOption func(*extractConfig) error

// Extract returns the top candidates in choices most similar to query,
// scored either by a composite *Scorer (via WithScorer) or by a single
// algorithm (via WithAlgo). The returned []Hit is sorted by (Score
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
// Exactly one of WithScorer and WithAlgo must be passed (D-04) —
// ErrMissingScorer if neither, ErrConflictingScorer if both. Cutoff
// (WithCutoff) is Extract's emission filter (`>=` inclusive per D-12);
// when omitted, the effective cutoff defaults to s.Threshold() in
// WithScorer mode and 0.0 in WithAlgo mode (D-11 contextual default).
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
// EXPERIMENTAL: this API is being built out incrementally. The surface
// is stable but the body is not yet implemented in v0.x — calling
// Extract returns a placeholder error. Full implementation ships in
// a subsequent v0.x release.
func Extract(query string, choices []Choice, opts ...ExtractOption) ([]Hit, error) {
	_ = query
	_ = choices
	_ = opts
	return nil, errors.New("fuzzymatch: Extract is not yet implemented in v0.x (EXPERIMENTAL — surface is stable; body forthcoming)")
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
