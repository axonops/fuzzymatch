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

// extract_options.go declares the Phase 10 plan 10-02 option-validation
// pipeline for the Extract / ExtractOne one-to-many search surface: the
// ExtractOption functional-options type (canonical owner — plan 10-01's
// forward declaration in extract.go is replaced in lockstep), the
// unexported extractConfig accumulator that ExtractOption closures
// mutate during variadic-option application, and the 5 public With*
// constructors that the Extract entry-point consumes in plan 10-03.
//
// Design notes (per 10-CONTEXT.md + 10-RESEARCH.md + 10-PATTERNS.md):
//
//   - ExtractOption is `func(*extractConfig) error`, mirroring Phase
//     8's ScorerOption pattern verbatim. Each option self-validates
//     its inputs at option-application time and returns one of the
//     documented sentinel errors on failure (per Phase 8.5 Q2's
//     parameter-strict framework). The Extract / ExtractOne caller
//     short-circuits on the first non-nil error so consumers see the
//     first malformed option, not a cascading list.
//
//   - extractConfig is the unexported accumulator. Its field order
//     and the cutoffSet / algoSet flag discipline are load-bearing —
//     plan 10-03's Extract body inspects (cfg.scorer != nil),
//     cfg.algoSet, cfg.cutoffSet, and cfg.breakdown to (a) emit the
//     XOR sentinels per D-04, (b) resolve the contextual cutoff per
//     D-11, and (c) branch on whether to call Scorer.Score (no
//     breakdown) or Scorer.ScoreAndAll (breakdown) per D-06.
//
//   - WithCutoff applies the Phase 8.5 Q2 NaN-first parameter-strict
//     guard verbatim from scorer_options.go:305-320 (WithThreshold).
//     The NaN guard MUST precede the range check because IEEE-754
//     NaN compares false to every comparison including `t < 0.0` and
//     `t > 1.0`, so the range check alone admits NaN silently. ±Inf
//     is rejected explicitly even though the range check happens to
//     catch both — explicit > implicit for parameter validation.
//
//   - WithAlgorithmID applies the same bounds + dispatch nil-check
//     pattern from scorer_options.go:162-184 (WithAlgorithm). The
//     name was renamed from WithAlgo per api-ergonomics-reviewer's
//     binding condition from plan 10-01 (carried forward into 10-02):
//     the With*Algorithm* family naming convention (WithAlgorithm,
//     WithoutAlgorithm, WithQGramJaccardAlgorithm, etc.) is the
//     established discoverability surface; WithAlgorithmID extends
//     that pattern with the AlgoID suffix to dodge the WithAlgorithm
//     (AlgoID, float64) arity collision without losing the family
//     prefix. ErrInvalidAlgoID (errors.go:133) is REUSED — no new
//     sentinel is declared.
//
//   - WithScorer rejects a nil receiver at option-time with
//     ErrEmptyScorer (errors.go:179 — existing root sentinel REUSED
//     per A5 + minimal-sentinel discipline). The "exactly one of
//     WithScorer / WithAlgorithmID" XOR check fires at Extract entry
//     in plan 10-03 (NOT here) because an option closure cannot see
//     the other option's effect on the accumulator until variadic
//     application has finished (per Q3 in 10-RESEARCH.md).
//
//   - WithLimit accepts n=0 as the unlimited-result sentinel per
//     D-13; negative n returns ErrInvalidLimit. Documenting n=0 as
//     the unlimited sentinel rather than e.g. -1 follows RapidFuzz's
//     convention and makes "WithLimit omitted" semantically
//     identical to "WithLimit(0) explicitly" (the zero value of int
//     is 0).
//
//   - WithBreakdown is argumentless per D-07, symmetric with
//     scorer_options.go:267-272 (WithoutNormalisation). The option's
//     presence in the variadic enables Hit.Scores population; absence
//     leaves cfg.breakdown == false (zero value). Multiple invocations
//     are idempotent — the flag is set-only.
//
//   - No init(), no goroutines, no third-party imports. The file uses
//     only package-internal references (extractConfig, Scorer,
//     AlgoID, ErrInvalidCutoff, ErrInvalidLimit, ErrInvalidAlgoID,
//     ErrEmptyScorer, the dispatch[] array, numAlgorithms).

package fuzzymatch

import "math"

// ExtractOption is the functional-options type for Extract and
// ExtractOne. The five With* constructors — WithScorer,
// WithAlgorithmID, WithCutoff, WithLimit, WithBreakdown — declared
// below mirror Phase 8's ScorerOption pattern (scorer_options.go:50-67):
// each option is a closure that mutates the unexported extractConfig
// accumulator and may return an error if the constructed option's
// parameter value fails parameter-strict validation (per Phase 8.5
// Q2 framework).
//
// Every option function returned by the With* constructors validates
// its inputs at option-application time and returns one of the
// documented sentinel errors on failure (see errors.go +
// 10-CONTEXT.md §1 D-04 + D-12 + D-13). The Extract / ExtractOne
// caller (plan 10-03 / plan 10-04) short-circuits on the first
// non-nil error so consumers see the first malformed option, not a
// cascading list.
//
// An ExtractOption is a plain function value and may be passed,
// appended into option slices, or composed via
// `append(commonOpts, fuzzymatch.WithLimit(5))` patterns. Options
// are NOT reusable across NewScorer-style construction calls in the
// sense that an option may close over consumer-supplied parameters
// (cutoff t, limit n, scorer pointer); reusing the same option value
// across multiple Extract calls is safe because the captured
// parameters are stored by value (and the *Scorer captured by
// WithScorer is itself immutable post-construction).
type ExtractOption func(*extractConfig) error

// extractConfig is the unexported accumulator that ExtractOption
// closures mutate during variadic-option application. The field order
// matches the placeholder-godoc anchor in extract.go (plan 10-01,
// line 220-221) and is load-bearing for plan 10-03's Extract body:
//
//   - scorer: populated by WithScorer; nil unless WithScorer was
//     applied successfully. The XOR check at Extract entry (plan
//     10-03) inspects `(cfg.scorer != nil)` to detect composite-mode.
//
//   - algo: populated by WithAlgorithmID; meaningful only when
//     algoSet == true. Zero-value AlgoID(0) is AlgoLevenshtein, which
//     is a legitimate AlgoID — the algoSet flag is the load-bearing
//     "user explicitly set this" disambiguator.
//
//   - algoSet: true after WithAlgorithmID was applied successfully.
//     The XOR check at Extract entry uses (cfg.scorer != nil) vs
//     (cfg.algoSet) to emit ErrMissingScorer / ErrConflictingScorer
//     per D-04.
//
//   - cutoff: the value supplied to WithCutoff. Zero by default (Go
//     zero value); cutoffSet flag distinguishes "never set" (D-11
//     contextual default resolves to s.Threshold() or 0.0 per the
//     scoring mode) from "explicitly set to 0.0" (cutoff is exactly
//     0.0 — inclusive boundary low per D-12).
//
//   - cutoffSet: true after WithCutoff was applied successfully. The
//     Extract body's D-11 resolution branch reads cfg.cutoff when
//     cutoffSet is true, otherwise it falls back to
//     cfg.scorer.Threshold() in WithScorer mode or 0.0 in
//     WithAlgorithmID mode.
//
//   - limit: the value supplied to WithLimit. Zero by default per
//     D-13 (unlimited semantics). WithLimit(0) is equivalent to
//     omitting the option entirely.
//
//   - breakdown: true after WithBreakdown was applied. Plan 10-03's
//     scoring loop branches on this flag to call Scorer.Score (false)
//     or Scorer.ScoreAndAll (true) per D-06.
//
// The struct is value-passed through pointer to each ExtractOption
// closure; the closures mutate the accumulator in place. Concurrent
// use is forbidden by the Extract entry-point contract (Extract is
// called from one goroutine; the variadic application is sequential).
type extractConfig struct {
	scorer    *Scorer
	algo      AlgoID
	algoSet   bool
	cutoff    float64
	cutoffSet bool
	limit     int
	breakdown bool
}

// WithScorer returns an ExtractOption that selects composite-scoring
// mode for Extract / ExtractOne. The supplied *Scorer is consulted on
// every (query, Choice.Name) pair; its composite score determines
// each Hit's Score and the cutoff-filter inclusion decision. The
// Scorer's threshold is used as the contextual default cutoff when
// WithCutoff is absent (D-11).
//
// s must be non-nil — a nil receiver is rejected at option-time with
// ErrEmptyScorer (the existing root sentinel re-used per Phase 10
// plan 10-02 minimal-sentinel discipline; no new ErrNilScorer is
// declared). The "exactly one of WithScorer / WithAlgorithmID" XOR
// check (D-04) fires at Extract entry in plan 10-03, NOT inside this
// option closure — an option cannot see the other option's effect on
// the accumulator until variadic application has finished.
//
// Pass the opinionated default via fuzzymatch.WithScorer
// (fuzzymatch.DefaultScorer()), or construct a custom Scorer via
// fuzzymatch.NewScorer and pass that.
//
// Example:
//
//	hits, err := fuzzymatch.Extract(query, choices,
//	    fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
//	    fuzzymatch.WithCutoff(0.7),
//	)
//
// Concurrency: the returned option is a stateless closure; safe to
// reuse across goroutines and across Extract calls.
func WithScorer(s *Scorer) ExtractOption {
	return func(cfg *extractConfig) error {
		if s == nil {
			return ErrEmptyScorer
		}
		cfg.scorer = s
		return nil
	}
}

// WithAlgorithmID returns an ExtractOption that selects single-
// algorithm mode for Extract / ExtractOne. The chosen algorithm's
// dispatch function is consulted on every (query, Choice.Name) pair;
// the resulting [0.0, 1.0] score determines each Hit's Score and the
// cutoff-filter inclusion decision. The effective default cutoff is
// 0.0 (return every choice sorted) when WithCutoff is absent in this
// mode (D-11).
//
// id must be a valid AlgoID with a populated dispatch entry. Out-of-
// range AlgoIDs (negative or beyond numAlgorithms) and catalogue
// AlgoIDs whose dispatch entry has not yet been populated return
// ErrInvalidAlgoID at option-time. The bounds + dispatch nil-check
// pattern matches scorer_options.go's WithAlgorithm verbatim; the
// existing root sentinel (errors.go:133) is REUSED — no new sentinel
// is declared.
//
// The name WithAlgorithmID was chosen by api-ergonomics-reviewer in
// the plan 10-01 reviewer cluster (binding carry-forward to plan
// 10-02) to align with the package's existing With*Algorithm* family
// (WithAlgorithm, WithoutAlgorithm, WithQGramJaccardAlgorithm,
// WithSorensenDiceAlgorithm, WithCosineAlgorithm,
// WithTverskyAlgorithm, WithMongeElkanAlgorithm,
// WithSmithWatermanGotohAlgorithm). The earlier abbreviated WithAlgo
// candidate was renamed for discoverability per A10 in 10-RESEARCH.md.
//
// The Go function-name-overloading constraint (Go does not allow two
// exported functions named WithAlgorithm with different arities) is
// preserved — the existing WithAlgorithm(AlgoID, float64) ScorerOption
// remains in scorer_options.go; WithAlgorithmID(AlgoID) ExtractOption
// is the structurally-adjacent Extract option.
//
// The "exactly one of WithScorer / WithAlgorithmID" XOR check (D-04)
// fires at Extract entry in plan 10-03, NOT inside this option
// closure.
//
// Example:
//
//	hits, err := fuzzymatch.Extract(query, choices,
//	    fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
//	    fuzzymatch.WithLimit(5),
//	)
//
// Concurrency: the returned option is a stateless closure; safe to
// reuse across goroutines and across Extract calls.
func WithAlgorithmID(id AlgoID) ExtractOption {
	return func(cfg *extractConfig) error {
		if int(id) < 0 || int(id) >= numAlgorithms || dispatch[id] == nil {
			return ErrInvalidAlgoID
		}
		cfg.algo = id
		cfg.algoSet = true
		return nil
	}
}

// WithCutoff returns an ExtractOption that sets Extract's emission-
// filter cutoff to t. Hits whose Score is less than t are omitted
// from the returned slice; the boundary is inclusive (a Hit at
// exactly t is INCLUDED — `composite >= effectiveCutoff` per D-12).
// The cutoff is used in both WithScorer and WithAlgorithmID modes;
// it overrides the contextual default (D-11) when present.
//
// t must be a finite, non-NaN value in the closed interval
// [0.0, 1.0]. The validation order is Phase 8.5 Q2 verbatim
// (NaN-first parameter-strict framework — see scorer_options.go's
// WithThreshold at lines 305-320 for the canonical template):
//
//   - math.IsNaN(t) — rejected with ErrInvalidCutoff. NaN MUST be
//     tested first because IEEE-754 NaN compares false to every
//     range comparison (including `t < 0.0` and `t > 1.0`); the
//     range check alone would admit NaN, silently disabling the
//     cutoff filter.
//   - math.IsInf(t, 0) — both +Inf and -Inf are rejected explicitly.
//     +Inf happens to be caught by `t > 1.0` and -Inf by `t < 0.0`,
//     but the explicit IsInf check is clearer for the consumer
//     diagnostic and defends against any future relaxation of the
//     range check.
//   - t < 0.0 or t > 1.0 — rejected. The cutoff is compared against
//     composite scores which the Scorer guarantees fall in
//     [0.0, 1.0] under default weight normalisation, and dispatch
//     functions which the algorithm-correctness-reviewer gate
//     guarantees produce in-range output.
//
// On success, cfg.cutoff = t and cfg.cutoffSet = true. The
// cutoffSet flag is load-bearing for plan 10-03's D-11 contextual-
// default resolution — it disambiguates "user never set a cutoff"
// (fall back to s.Threshold() in Scorer mode, 0.0 in single-algo
// mode) from "user explicitly set cutoff to 0.0" (use 0.0 as the
// emission filter, return every choice scored).
//
// Example:
//
//	hits, err := fuzzymatch.Extract(query, choices,
//	    fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
//	    fuzzymatch.WithCutoff(0.85),
//	)
//
// Discriminate validation errors via errors.Is(err,
// fuzzymatch.ErrInvalidCutoff); never match the error message
// string.
func WithCutoff(t float64) ExtractOption {
	return func(cfg *extractConfig) error {
		// Phase 8.5 Q2 — NaN guard MUST come first; NaN compares
		// false to both `t < 0.0` and `t > 1.0` so the range check
		// alone admits NaN. ±Inf is rejected explicitly even though
		// the range check happens to catch both — explicit > implicit
		// for parameter validation.
		if math.IsNaN(t) || math.IsInf(t, 0) || t < 0.0 || t > 1.0 {
			return ErrInvalidCutoff
		}
		cfg.cutoff = t
		cfg.cutoffSet = true
		return nil
	}
}

// WithLimit returns an ExtractOption that caps Extract's result
// count at n. After cutoff filtering and (Score desc, Index asc)
// sorting, the returned slice is truncated to at most n entries. If
// the number of choices passing the cutoff is less than n, all
// passing choices are returned (no padding, no error).
//
// n=0 is the unlimited sentinel per D-13: WithLimit(0) is
// semantically identical to omitting WithLimit entirely (the zero
// value of int is 0, and the Extract body's truncation step is
// `if cfg.limit > 0 && len(hits) > cfg.limit { hits = hits[:cfg.limit] }`).
// This matches RapidFuzz's convention and lets consumers
// conditionally cap output via a single int variable without
// special-casing absence.
//
// Negative n is rejected at option-time with ErrInvalidLimit. A
// negative limit has no meaningful interpretation; consumers
// requesting "all results" should pass 0 or omit the option.
//
// Example:
//
//	hits, err := fuzzymatch.Extract(query, choices,
//	    fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
//	    fuzzymatch.WithLimit(5),
//	)
//	// hits has at most 5 entries
//
// Discriminate validation errors via errors.Is(err,
// fuzzymatch.ErrInvalidLimit); never match the error message
// string.
func WithLimit(n int) ExtractOption {
	return func(cfg *extractConfig) error {
		if n < 0 {
			return ErrInvalidLimit
		}
		cfg.limit = n
		return nil
	}
}

// WithBreakdown returns an ExtractOption that instructs Extract /
// ExtractOne to populate Hit.Scores on every emitted Hit. Without
// this option, Hit.Scores is nil — Extract calls Scorer.Score (or
// the single-algorithm dispatch function) once per choice for the
// composite-only fast path. With this option, Extract calls
// Scorer.ScoreAndAll (the Phase 9-added combined surface) and
// allocates a per-Hit map[AlgoID]float64 carrying the per-algorithm
// score breakdown. The cost difference is documented in
// benchmark `BenchmarkExtract_WithBreakdown_Choices100` vs
// `BenchmarkExtract_WithoutBreakdown_Choices100` (plan 10-04).
//
// The option is argumentless per D-07 — its presence in the variadic
// enables the breakdown; absence leaves cfg.breakdown == false (the
// zero value). The argumentless idiom is symmetric with
// scorer_options.go's WithoutNormalisation (no boolean clutter at
// the call site). Calling WithBreakdown multiple times is idempotent
// (the flag is set-only; no false-flip path exists).
//
// In WithAlgorithmID mode, Hit.Scores carries exactly one entry —
// `map[AlgoID]float64{id: score}` for the chosen AlgoID — for
// symmetry with the WithScorer + WithBreakdown path's multi-entry
// map.
//
// Example:
//
//	hits, err := fuzzymatch.Extract(query, choices,
//	    fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
//	    fuzzymatch.WithBreakdown(),
//	)
//	for _, h := range hits {
//	    for algo, score := range h.Scores {
//	        // per-algorithm contribution available; iteration order
//	        // is non-deterministic per Go map semantics
//	    }
//	}
//
// Concurrency: the returned option is a stateless closure; safe to
// reuse across goroutines and across Extract calls.
func WithBreakdown() ExtractOption {
	return func(cfg *extractConfig) error {
		cfg.breakdown = true
		return nil
	}
}

// applyOpts is the package-internal helper that walks a slice of
// ExtractOption closures, applying each to a fresh extractConfig
// accumulator and short-circuiting on the first non-nil validation
// error. It is the canonical option-application driver for
// Extract / ExtractOne (plan 10-03 / plan 10-04) and the unit-test
// fixture (extract_options_internal_test.go) used to exercise each
// With* option's parameter-strict guard in isolation.
//
// The returned extractConfig is the fully-applied accumulator on
// success; the zero-value extractConfig{} plus the first error on
// failure. Subsequent options after a failure are NOT applied — the
// short-circuit lets consumers see the first malformed option, not
// a cascading list (matching NewScorer's option-pipeline behaviour).
//
// applyOpts is unexported; the only legal consumers are package-
// internal Extract / ExtractOne callers and package-private tests.
func applyOpts(opts ...ExtractOption) (extractConfig, error) {
	var cfg extractConfig
	for _, opt := range opts {
		if err := opt(&cfg); err != nil {
			return extractConfig{}, err
		}
	}
	return cfg, nil
}
