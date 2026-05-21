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

// extract_options_internal_test.go provides the white-box (package
// fuzzymatch) test fixture for Phase 10 plan 10-02's option-validation
// pipeline. The unexported extractConfig accumulator is inspected
// directly by these tests so each With* option's parameter-strict
// guard, accumulator mutation, and idempotence is exercised in
// isolation — without going through Extract / ExtractOne, whose
// bodies land in plans 10-03 + 10-04.
//
// Stdlib testing only — no testify in root per CLAUDE.md.

package fuzzymatch

import (
	"errors"
	"math"
	"testing"
)

// TestWithCutoff_RejectsNaN asserts the Phase 8.5 Q2 NaN-first guard:
// the NaN guard MUST precede the range check, because IEEE-754 NaN
// compares false to every range comparison (t < 0.0, t > 1.0). If the
// guard order were reversed, NaN would silently slip past and the
// cutoff filter would be disabled at runtime.
func TestWithCutoff_RejectsNaN(t *testing.T) {
	t.Parallel()
	cfg := extractConfig{}
	err := WithCutoff(math.NaN())(&cfg)
	if !errors.Is(err, ErrInvalidCutoff) {
		t.Errorf("WithCutoff(NaN): err = %v; want ErrInvalidCutoff per Phase 8.5 Q2", err)
	}
	if cfg.cutoffSet {
		t.Error("WithCutoff(NaN): cfg.cutoffSet = true; want false (option failed; no mutation)")
	}
}

// TestWithCutoff_RejectsInfPositive asserts +Inf is rejected explicitly
// per the Phase 8.5 Q2 defence-in-depth ±Inf guard. +Inf happens to be
// caught by t > 1.0 but the explicit IsInf check is clearer for the
// diagnostic.
func TestWithCutoff_RejectsInfPositive(t *testing.T) {
	t.Parallel()
	cfg := extractConfig{}
	err := WithCutoff(math.Inf(1))(&cfg)
	if !errors.Is(err, ErrInvalidCutoff) {
		t.Errorf("WithCutoff(+Inf): err = %v; want ErrInvalidCutoff", err)
	}
	if cfg.cutoffSet {
		t.Error("WithCutoff(+Inf): cfg.cutoffSet = true; want false")
	}
}

// TestWithCutoff_RejectsInfNegative asserts -Inf is rejected explicitly.
// -Inf happens to be caught by t < 0.0 but the explicit IsInf check is
// clearer and symmetric with the +Inf case.
func TestWithCutoff_RejectsInfNegative(t *testing.T) {
	t.Parallel()
	cfg := extractConfig{}
	err := WithCutoff(math.Inf(-1))(&cfg)
	if !errors.Is(err, ErrInvalidCutoff) {
		t.Errorf("WithCutoff(-Inf): err = %v; want ErrInvalidCutoff", err)
	}
	if cfg.cutoffSet {
		t.Error("WithCutoff(-Inf): cfg.cutoffSet = true; want false")
	}
}

// TestWithCutoff_RejectsBelowZero sweeps multiple below-zero values to
// guard against future range-check relaxations that might let a
// specific magic value (e.g. -0.0 — already accepted because -0.0 ==
// 0.0 in IEEE-754) sneak through. -0.01 is the boundary-adjacent value;
// -1.0 and -100.0 are the bulk-magnitude values.
func TestWithCutoff_RejectsBelowZero(t *testing.T) {
	t.Parallel()
	cases := []float64{-0.01, -1.0, -100.0}
	for _, v := range cases {
		v := v
		cfg := extractConfig{}
		err := WithCutoff(v)(&cfg)
		if !errors.Is(err, ErrInvalidCutoff) {
			t.Errorf("WithCutoff(%g): err = %v; want ErrInvalidCutoff", v, err)
		}
		if cfg.cutoffSet {
			t.Errorf("WithCutoff(%g): cfg.cutoffSet = true; want false", v)
		}
	}
}

// TestWithCutoff_RejectsAboveOne sweeps multiple above-one values to
// guard against future range-check relaxations.
func TestWithCutoff_RejectsAboveOne(t *testing.T) {
	t.Parallel()
	cases := []float64{1.01, 2.0, 1000.0}
	for _, v := range cases {
		v := v
		cfg := extractConfig{}
		err := WithCutoff(v)(&cfg)
		if !errors.Is(err, ErrInvalidCutoff) {
			t.Errorf("WithCutoff(%g): err = %v; want ErrInvalidCutoff", v, err)
		}
		if cfg.cutoffSet {
			t.Errorf("WithCutoff(%g): cfg.cutoffSet = true; want false", v)
		}
	}
}

// TestWithCutoff_InclusiveBoundary asserts the [0.0, 1.0] boundary is
// inclusive on both ends per D-12. The cutoff filter in plan 10-03
// uses `composite >= effectiveCutoff` (inclusive); the option-time
// guard must accept the boundary values.
func TestWithCutoff_InclusiveBoundary(t *testing.T) {
	t.Parallel()
	cases := []float64{0.0, 1.0}
	for _, v := range cases {
		v := v
		cfg := extractConfig{}
		err := WithCutoff(v)(&cfg)
		if err != nil {
			t.Errorf("WithCutoff(%g): err = %v; want nil (inclusive boundary per D-12)", v, err)
		}
		if cfg.cutoff != v {
			t.Errorf("WithCutoff(%g): cfg.cutoff = %g; want %g", v, cfg.cutoff, v)
		}
		if !cfg.cutoffSet {
			t.Errorf("WithCutoff(%g): cfg.cutoffSet = false; want true (load-bearing flag for D-11)", v)
		}
	}
}

// TestWithCutoff_AcceptsMidRange asserts mid-range values are accepted
// and the accumulator state matches the input.
func TestWithCutoff_AcceptsMidRange(t *testing.T) {
	t.Parallel()
	cases := []float64{0.5, 0.7, 0.99}
	for _, v := range cases {
		v := v
		cfg := extractConfig{}
		err := WithCutoff(v)(&cfg)
		if err != nil {
			t.Errorf("WithCutoff(%g): err = %v; want nil", v, err)
		}
		if cfg.cutoff != v {
			t.Errorf("WithCutoff(%g): cfg.cutoff = %g; want %g", v, cfg.cutoff, v)
		}
		if !cfg.cutoffSet {
			t.Errorf("WithCutoff(%g): cfg.cutoffSet = false; want true", v)
		}
	}
}

// TestWithLimit_RejectsNegative asserts negative values are rejected
// per D-13 parameter-strict. A negative limit has no meaningful
// interpretation; consumers wanting "all results" should pass 0 or
// omit the option.
func TestWithLimit_RejectsNegative(t *testing.T) {
	t.Parallel()
	cases := []int{-1, -100}
	for _, v := range cases {
		v := v
		cfg := extractConfig{}
		err := WithLimit(v)(&cfg)
		if !errors.Is(err, ErrInvalidLimit) {
			t.Errorf("WithLimit(%d): err = %v; want ErrInvalidLimit", v, err)
		}
		if cfg.limit != 0 {
			t.Errorf("WithLimit(%d): cfg.limit = %d; want 0 (option failed; no mutation)", v, cfg.limit)
		}
	}
}

// TestWithLimit_ZeroIsUnlimited asserts n=0 is the unlimited sentinel
// per D-13: WithLimit(0) is semantically identical to omitting
// WithLimit (zero value of int is 0). The Extract body's truncation
// step is `if cfg.limit > 0 && len(hits) > cfg.limit { ... }` — n=0
// never truncates.
func TestWithLimit_ZeroIsUnlimited(t *testing.T) {
	t.Parallel()
	cfg := extractConfig{}
	err := WithLimit(0)(&cfg)
	if err != nil {
		t.Errorf("WithLimit(0): err = %v; want nil (n=0 is the unlimited sentinel per D-13)", err)
	}
	if cfg.limit != 0 {
		t.Errorf("WithLimit(0): cfg.limit = %d; want 0", cfg.limit)
	}
}

// TestWithLimit_PositiveAccepted sweeps positive limit values across
// magnitudes to guard against future int-range or overflow surprises.
func TestWithLimit_PositiveAccepted(t *testing.T) {
	t.Parallel()
	cases := []int{1, 5, 100, 1_000_000}
	for _, v := range cases {
		v := v
		cfg := extractConfig{}
		err := WithLimit(v)(&cfg)
		if err != nil {
			t.Errorf("WithLimit(%d): err = %v; want nil", v, err)
		}
		if cfg.limit != v {
			t.Errorf("WithLimit(%d): cfg.limit = %d; want %d", v, cfg.limit, v)
		}
	}
}

// TestWithAlgorithmID_RejectsOutOfRange asserts negative, beyond-
// numAlgorithms, and otherwise-invalid AlgoIDs are rejected with the
// reused ErrInvalidAlgoID root sentinel. Pattern mirrors scorer_options
// .go's WithAlgorithm guard verbatim per the plan's A5 condition.
func TestWithAlgorithmID_RejectsOutOfRange(t *testing.T) {
	t.Parallel()
	cases := []AlgoID{AlgoID(-1), AlgoID(numAlgorithms), AlgoID(999)}
	for _, v := range cases {
		v := v
		cfg := extractConfig{}
		err := WithAlgorithmID(v)(&cfg)
		if !errors.Is(err, ErrInvalidAlgoID) {
			t.Errorf("WithAlgorithmID(%d): err = %v; want ErrInvalidAlgoID", int(v), err)
		}
		if cfg.algoSet {
			t.Errorf("WithAlgorithmID(%d): cfg.algoSet = true; want false (option failed; no mutation)", int(v))
		}
	}
}

// TestWithAlgorithmID_AcceptsValidAlgoID exercises a representative
// sample of the 23-algorithm catalogue. The plan's behaviour-test
// inventory anchors on AlgoLevenshtein; this test extends to cover
// every algorithmic tier (character / phonetic / token-tier
// representative) to ensure dispatch table population gates the
// option-time bounds check consistently.
func TestWithAlgorithmID_AcceptsValidAlgoID(t *testing.T) {
	t.Parallel()
	cases := []AlgoID{AlgoLevenshtein, AlgoJaroWinkler, AlgoSoundex}
	for _, v := range cases {
		v := v
		cfg := extractConfig{}
		err := WithAlgorithmID(v)(&cfg)
		if err != nil {
			t.Errorf("WithAlgorithmID(%s): err = %v; want nil", v, err)
		}
		if cfg.algo != v {
			t.Errorf("WithAlgorithmID(%s): cfg.algo = %s; want %s", v, cfg.algo, v)
		}
		if !cfg.algoSet {
			t.Errorf("WithAlgorithmID(%s): cfg.algoSet = false; want true", v)
		}
	}
}

// TestWithScorer_RejectsNil asserts a nil receiver is rejected at
// option-time with the existing ErrEmptyScorer root sentinel (A5 —
// minimal-sentinel discipline; no new ErrNilScorer is declared). The
// XOR check between WithScorer and WithAlgorithmID lives at Extract
// entry in plan 10-03 (per Q3 in 10-RESEARCH.md); this test exercises
// the option-time nil-pointer guard in isolation.
func TestWithScorer_RejectsNil(t *testing.T) {
	t.Parallel()
	cfg := extractConfig{}
	err := WithScorer(nil)(&cfg)
	if !errors.Is(err, ErrEmptyScorer) {
		t.Errorf("WithScorer(nil): err = %v; want ErrEmptyScorer (existing root sentinel reused per A5)", err)
	}
	if cfg.scorer != nil {
		t.Error("WithScorer(nil): cfg.scorer != nil; want nil (option failed; no mutation)")
	}
}

// TestWithScorer_AcceptsDefaultScorer exercises the happy path with
// the opinionated default Scorer. The Scorer value is round-tripped
// into the accumulator and the option's closure does not panic on a
// valid receiver.
func TestWithScorer_AcceptsDefaultScorer(t *testing.T) {
	t.Parallel()
	s := DefaultScorer()
	if s == nil {
		t.Fatal("DefaultScorer() = nil; cannot exercise WithScorer happy path")
	}
	cfg := extractConfig{}
	err := WithScorer(s)(&cfg)
	if err != nil {
		t.Errorf("WithScorer(DefaultScorer()): err = %v; want nil", err)
	}
	if cfg.scorer != s {
		t.Errorf("WithScorer(DefaultScorer()): cfg.scorer = %p; want %p", cfg.scorer, s)
	}
}

// TestWithBreakdown_FlipsFlag asserts applying WithBreakdown() sets
// cfg.breakdown to true. The baseline (no WithBreakdown applied) is
// false (Go zero value); the option is presence-enabling per D-07.
func TestWithBreakdown_FlipsFlag(t *testing.T) {
	t.Parallel()
	cfg := extractConfig{}
	if cfg.breakdown {
		t.Fatal("baseline extractConfig{}.breakdown = true; want false (zero value)")
	}
	err := WithBreakdown()(&cfg)
	if err != nil {
		t.Errorf("WithBreakdown(): err = %v; want nil", err)
	}
	if !cfg.breakdown {
		t.Error("WithBreakdown(): cfg.breakdown = false; want true (D-07 presence-enables)")
	}
}

// TestWithBreakdown_Idempotent asserts applying WithBreakdown() twice
// leaves cfg.breakdown == true. The flag is set-only; no false-flip
// path exists in the option closure body. Idempotence is a documented
// part of the v1.x stability contract per the plan's behaviour
// inventory.
func TestWithBreakdown_Idempotent(t *testing.T) {
	t.Parallel()
	cfg := extractConfig{}
	if err := WithBreakdown()(&cfg); err != nil {
		t.Fatalf("WithBreakdown() first call: err = %v; want nil", err)
	}
	if err := WithBreakdown()(&cfg); err != nil {
		t.Fatalf("WithBreakdown() second call: err = %v; want nil", err)
	}
	if !cfg.breakdown {
		t.Error("WithBreakdown() applied twice: cfg.breakdown = false; want true (idempotent — set-only)")
	}
}

// TestExtractConfig_DefaultZero asserts the zero-value extractConfig{}
// has every field at its zero value. This pins the accumulator
// invariant that plan 10-03's Extract body relies on: "if no With*
// option was applied, the accumulator is byte-identical to the
// zero-value struct" — important for the cutoffSet / algoSet
// disambiguation logic.
func TestExtractConfig_DefaultZero(t *testing.T) {
	t.Parallel()
	cfg := extractConfig{}
	if cfg.scorer != nil {
		t.Errorf("extractConfig{}.scorer = %v; want nil", cfg.scorer)
	}
	if cfg.algoSet {
		t.Error("extractConfig{}.algoSet = true; want false")
	}
	if cfg.cutoffSet {
		t.Error("extractConfig{}.cutoffSet = true; want false")
	}
	if cfg.limit != 0 {
		t.Errorf("extractConfig{}.limit = %d; want 0", cfg.limit)
	}
	if cfg.breakdown {
		t.Error("extractConfig{}.breakdown = true; want false")
	}
	if cfg.cutoff != 0.0 {
		t.Errorf("extractConfig{}.cutoff = %g; want 0.0", cfg.cutoff)
	}
}

// TestExtractConfig_AccumulatesOptions asserts multiple With* options
// applied to the same accumulator each take effect. This pins the
// option-application semantics that plan 10-03's Extract entry-point
// relies on for compound configurations like WithScorer(s) +
// WithCutoff(t) + WithLimit(n) + WithBreakdown().
func TestExtractConfig_AccumulatesOptions(t *testing.T) {
	t.Parallel()
	cfg, err := applyOpts(
		WithCutoff(0.5),
		WithLimit(3),
		WithBreakdown(),
	)
	if err != nil {
		t.Fatalf("applyOpts: err = %v; want nil", err)
	}
	if cfg.cutoff != 0.5 {
		t.Errorf("cfg.cutoff = %g; want 0.5", cfg.cutoff)
	}
	if !cfg.cutoffSet {
		t.Error("cfg.cutoffSet = false; want true")
	}
	if cfg.limit != 3 {
		t.Errorf("cfg.limit = %d; want 3", cfg.limit)
	}
	if !cfg.breakdown {
		t.Error("cfg.breakdown = false; want true")
	}
	if cfg.scorer != nil {
		t.Errorf("cfg.scorer = %v; want nil (no WithScorer applied)", cfg.scorer)
	}
	if cfg.algoSet {
		t.Error("cfg.algoSet = true; want false (no WithAlgorithmID applied)")
	}
}

// TestApplyOpts_ShortCircuitsOnError asserts applyOpts stops applying
// options on the first non-nil error and returns the zero-value
// accumulator alongside the error. Documents the first-error-wins
// short-circuit contract — consumers see the first malformed option,
// not a cascading list.
func TestApplyOpts_ShortCircuitsOnError(t *testing.T) {
	t.Parallel()
	cfg, err := applyOpts(
		WithCutoff(0.5), // OK
		WithLimit(-1),   // FAIL
		WithBreakdown(), // never reached
	)
	if !errors.Is(err, ErrInvalidLimit) {
		t.Errorf("applyOpts: err = %v; want ErrInvalidLimit (short-circuit on first failure)", err)
	}
	// Per the applyOpts contract: on failure the returned cfg is the
	// zero value, NOT the partially-mutated accumulator.
	if cfg.cutoffSet {
		t.Error("applyOpts on failure: cfg.cutoffSet = true; want false (returned cfg is zero value on error)")
	}
	if cfg.breakdown {
		t.Error("applyOpts on failure: cfg.breakdown = true; want false (later options skipped)")
	}
}

// TestApplyOpts_Empty asserts applyOpts() with no options returns the
// zero-value accumulator and no error. The Extract entry-point relies
// on this for the "no options at all" case — the XOR validation fires
// in plan 10-03's body, not in applyOpts itself.
func TestApplyOpts_Empty(t *testing.T) {
	t.Parallel()
	cfg, err := applyOpts()
	if err != nil {
		t.Errorf("applyOpts(): err = %v; want nil", err)
	}
	want := extractConfig{}
	if cfg != want {
		t.Errorf("applyOpts(): cfg = %+v; want %+v", cfg, want)
	}
}
