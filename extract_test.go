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

// extract_test.go pins the Phase 10 plan 10-03 Extract behavioural
// contract: every CONTEXT §6 golden behavioural shape (12 mandatory
// rows) plus the D-10..D-16 invariants plus 10-RESEARCH.md pitfall
// regressions plus the plan 10-02 reviewer-cluster carry-forwards
// (Choice.Tag never leaks into error chains; XOR gate fires before
// Cutoff/Limit/Choice.Name).
//
// Plan 10-01's stub-test TestExtract_StubReturnsError was deleted in
// the same commit that lands this file (binding carry-forward from
// the plan 10-01 reviewer cluster — once Extract's body lands, the
// stub-contract test is replaced wholesale by behavioural coverage).
// TestExtractOne_StubReturnsError stays — ExtractOne is still a stub
// until plan 10-04 lands its thin-wrapper body around Extract.
//
// Stdlib testing only — no testify in root per CLAUDE.md.

package fuzzymatch_test

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/axonops/fuzzymatch"
)

// defaultExtractScorer returns the opinionated DefaultScorer for the
// happy-path tests. Centralised so every test uses the same baseline
// Scorer (threshold 0.85; six-algorithm composition).
func defaultExtractScorer(t *testing.T) *fuzzymatch.Scorer {
	t.Helper()
	return fuzzymatch.DefaultScorer()
}

// thresholdScorer returns a custom Scorer with the supplied
// WithThreshold value — used by the D-11 contextual-cutoff +
// D-10 cutoff-overrides-threshold tests.
func thresholdScorer(t *testing.T, threshold float64) *fuzzymatch.Scorer {
	t.Helper()
	s, err := fuzzymatch.NewScorer(
		fuzzymatch.WithAlgorithm(fuzzymatch.AlgoLevenshtein, 1.0),
		fuzzymatch.WithThreshold(threshold),
	)
	if err != nil {
		t.Fatalf("NewScorer(threshold=%v): %v", threshold, err)
	}
	return s
}

// TestExtract_HappyPath exercises the canonical search shape: a
// composite Scorer (DefaultScorer) over a small three-choice corpus
// containing one near-match, one unrelated string, and one casing
// variant. The result must be sorted score-descending and contain
// every choice scoring at or above the Scorer's threshold (D-08 +
// D-11 contextual default).
func TestExtract_HappyPath(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{
		{Name: "userId"},
		{Name: "unrelated"},
		{Name: "USER_ID"},
	}
	hits, err := fuzzymatch.Extract("user_id", choices,
		fuzzymatch.WithScorer(defaultExtractScorer(t)),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) < 1 {
		t.Fatalf("Extract: got %d hits; want >= 1", len(hits))
	}
	// Score-descending ordering is the load-bearing invariant.
	for i := 1; i < len(hits); i++ {
		if hits[i-1].Score < hits[i].Score {
			t.Errorf("hits not score-desc at index %d: %v before %v",
				i, hits[i-1].Score, hits[i].Score)
		}
	}
}

// TestExtract_WithCutoff_InclusiveBoundary exercises D-12: a score
// exactly equal to the cutoff is INCLUDED. We compute a known-good
// Levenshtein score (1.0 — exact match) and set Cutoff to 1.0; the
// Hit must appear.
func TestExtract_WithCutoff_InclusiveBoundary(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{{Name: "hello"}}
	hits, err := fuzzymatch.Extract("hello", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		fuzzymatch.WithCutoff(1.0),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("Extract(cutoff=1.0, identity-pair): got %d hits; want 1 (D-12 inclusive boundary)", len(hits))
	}
	if hits[0].Score != 1.0 {
		t.Errorf("hits[0].Score = %v; want 1.0 (Levenshtein identity)", hits[0].Score)
	}
}

// TestExtract_WithCutoff_BelowThreshold exercises D-08: when no
// choice passes the cutoff, Extract returns []Hit{} (non-nil empty
// slice, never nil). Uses raw single-algorithm mode (no normalisation)
// so the dissimilar pair scores well below 1.0 and the strict 0.99
// cutoff genuinely rejects every choice.
func TestExtract_WithCutoff_BelowThreshold(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{
		{Name: "userId"},
		{Name: "completely-unrelated-xyz"},
	}
	hits, err := fuzzymatch.Extract("zzzzzzzzz", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		fuzzymatch.WithCutoff(0.99),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if hits == nil {
		t.Fatal("hits is nil; want non-nil empty slice per D-08")
	}
	if len(hits) != 0 {
		t.Errorf("hits = %v; want empty slice (cutoff too high)", hits)
	}
}

// TestExtract_WithLimit_Zero_Unlimited exercises D-13: WithLimit(0)
// is semantically identical to omitting WithLimit — return every
// passing match.
func TestExtract_WithLimit_Zero_Unlimited(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{
		{Name: "x"}, {Name: "y"}, {Name: "z"}, {Name: "aa"}, {Name: "bb"},
	}
	hits, err := fuzzymatch.Extract("x", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		fuzzymatch.WithLimit(0), // unlimited
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 5 {
		t.Errorf("Extract(limit=0): got %d hits; want 5 (D-13 unlimited)", len(hits))
	}
}

// TestExtract_WithLimit_Truncation exercises D-13 + Pitfall 5:
// WithLimit truncates AFTER sort — top-N is the N highest scorers,
// not the first N in input order.
func TestExtract_WithLimit_Truncation(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{
		{Name: "completely-different-aaa"}, // low score
		{Name: "hello"},                    // exact match — score 1.0
		{Name: "completely-different-bbb"}, // low score
		{Name: "hell"},                     // close — high score
		{Name: "hellp"},                    // close — high score
	}
	hits, err := fuzzymatch.Extract("hello", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		fuzzymatch.WithLimit(2),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 2 {
		t.Fatalf("Extract(limit=2): got %d hits; want exactly 2 (D-13 truncation)", len(hits))
	}
	// Top hit must be the exact match — verifies post-sort truncation.
	if hits[0].Choice.Name != "hello" {
		t.Errorf("hits[0].Choice.Name = %q; want %q (top hit after sort, NOT first in input)", hits[0].Choice.Name, "hello")
	}
}

// TestExtract_WithLimit_LargerThanMatches exercises D-13's
// over-specified limit: WithLimit(N) where N exceeds the
// cutoff-passing match count returns all matches without error and
// without padding.
func TestExtract_WithLimit_LargerThanMatches(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{
		{Name: "x"}, {Name: "y"}, {Name: "z"},
	}
	hits, err := fuzzymatch.Extract("x", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		fuzzymatch.WithLimit(100),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 3 {
		t.Errorf("Extract(limit=100, 3-choice corpus): got %d hits; want 3 (no padding)", len(hits))
	}
}

// TestExtract_TieBreak_IndexAsc exercises D-16: when two Hits score
// identically, the lower-Index Hit precedes the higher-Index Hit.
// We use AlgoLevenshtein over a corpus where two entries are equally
// dissimilar to the query.
func TestExtract_TieBreak_IndexAsc(t *testing.T) {
	t.Parallel()
	// "x" vs "y" and "x" vs "z" both yield Levenshtein distance 1 over
	// max-len 1 — score 0.0 for both. Same goes for "y" and "z" against
	// "x". The Index-ascending tie-break is verifiable directly.
	choices := []fuzzymatch.Choice{
		{Name: "y"}, // Index 0
		{Name: "z"}, // Index 1
	}
	hits, err := fuzzymatch.Extract("x", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		fuzzymatch.WithCutoff(0.0),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 2 {
		t.Fatalf("Extract: got %d hits; want 2", len(hits))
	}
	if hits[0].Score != hits[1].Score {
		t.Fatalf("test crafted for tie; got %v and %v", hits[0].Score, hits[1].Score)
	}
	if hits[0].Index >= hits[1].Index {
		t.Errorf("tie-break: hits[0].Index = %d, hits[1].Index = %d; want asc per D-16", hits[0].Index, hits[1].Index)
	}
}

// TestExtract_WithBreakdown_PopulatesScores exercises D-06: when
// WithBreakdown is in the option set, Hit.Scores is non-nil and
// carries one entry per algorithm in the Scorer's composition.
func TestExtract_WithBreakdown_PopulatesScores(t *testing.T) {
	t.Parallel()
	s := defaultExtractScorer(t)
	choices := []fuzzymatch.Choice{{Name: "hello"}}
	hits, err := fuzzymatch.Extract("hello", choices,
		fuzzymatch.WithScorer(s),
		fuzzymatch.WithBreakdown(),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("Extract: got %d hits; want 1", len(hits))
	}
	if hits[0].Scores == nil {
		t.Fatal("hits[0].Scores = nil; want non-nil (D-06 breakdown populated)")
	}
	want := len(s.Algorithms())
	if got := len(hits[0].Scores); got != want {
		t.Errorf("len(hits[0].Scores) = %d; want %d (per Scorer.Algorithms())", got, want)
	}
}

// TestExtract_WithoutBreakdown_NilScores exercises D-06 default:
// without WithBreakdown, Hit.Scores is nil.
func TestExtract_WithoutBreakdown_NilScores(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{{Name: "hello"}}
	hits, err := fuzzymatch.Extract("hello", choices,
		fuzzymatch.WithScorer(defaultExtractScorer(t)),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("Extract: got %d hits; want 1", len(hits))
	}
	if hits[0].Scores != nil {
		t.Errorf("hits[0].Scores = %v; want nil (D-06 default)", hits[0].Scores)
	}
}

// TestExtract_WithAlgo_WithBreakdown_SingleEntryMap exercises D-06's
// single-algo + breakdown branch: Hit.Scores is a single-entry map
// keyed by the chosen AlgoID.
func TestExtract_WithAlgo_WithBreakdown_SingleEntryMap(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{{Name: "hello"}}
	hits, err := fuzzymatch.Extract("hello", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		fuzzymatch.WithBreakdown(),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("Extract: got %d hits; want 1", len(hits))
	}
	if hits[0].Scores == nil {
		t.Fatal("hits[0].Scores = nil; want single-entry map")
	}
	if got := len(hits[0].Scores); got != 1 {
		t.Errorf("len(hits[0].Scores) = %d; want 1 (single-algo branch)", got)
	}
	if _, ok := hits[0].Scores[fuzzymatch.AlgoLevenshtein]; !ok {
		t.Errorf("hits[0].Scores missing key AlgoLevenshtein; got %v", hits[0].Scores)
	}
}

// TestExtract_ContextualCutoff_Scorer exercises D-11 Scorer fallback:
// when WithCutoff is absent and WithScorer is set, the effective
// cutoff is s.Threshold(). We construct a Scorer with threshold 1.0
// (only exact matches pass) and verify only the identity-pair Hit
// is emitted.
func TestExtract_ContextualCutoff_Scorer(t *testing.T) {
	t.Parallel()
	s := thresholdScorer(t, 1.0) // only score == 1.0 passes
	choices := []fuzzymatch.Choice{
		{Name: "hello"}, // identity → score 1.0 → passes
		{Name: "world"}, // dissimilar → score < 1.0 → filtered
	}
	hits, err := fuzzymatch.Extract("hello", choices,
		fuzzymatch.WithScorer(s),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("Extract(threshold=1.0): got %d hits; want 1 (only identity passes)", len(hits))
	}
	if hits[0].Choice.Name != "hello" {
		t.Errorf("hits[0].Choice.Name = %q; want %q", hits[0].Choice.Name, "hello")
	}
}

// TestExtract_ContextualCutoff_Algo exercises D-11 single-algo
// fallback: when WithCutoff is absent and WithAlgorithmID is set,
// the effective cutoff is 0.0 — every choice is returned, sorted.
func TestExtract_ContextualCutoff_Algo(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{
		{Name: "hello"},
		{Name: "world"},
		{Name: "completely-unrelated"},
	}
	hits, err := fuzzymatch.Extract("hello", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 3 {
		t.Errorf("Extract(no cutoff, algo mode): got %d hits; want 3 (D-11 default cutoff=0.0 returns all)", len(hits))
	}
}

// TestExtract_CutoffOverridesThreshold exercises D-10: WithCutoff
// overrides Scorer.Threshold inside Extract. We use a high-threshold
// Scorer (1.0 — would reject everything but identity) plus a low
// WithCutoff (0.0 — accepts everything) and verify all matches
// appear.
func TestExtract_CutoffOverridesThreshold(t *testing.T) {
	t.Parallel()
	s := thresholdScorer(t, 1.0)
	choices := []fuzzymatch.Choice{
		{Name: "hello"},
		{Name: "world"},
	}
	hits, err := fuzzymatch.Extract("hello", choices,
		fuzzymatch.WithScorer(s),
		fuzzymatch.WithCutoff(0.0), // overrides Threshold(1.0)
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 2 {
		t.Errorf("Extract(threshold=1.0, cutoff=0.0): got %d hits; want 2 (D-10 cutoff overrides threshold)", len(hits))
	}
}

// TestExtract_EmptyChoiceName_ErrInvalidChoice_CollectAll exercises
// D-14 + Phase 9 D-03: every offending Choice.Name == "" index
// appears in the joined error chain.
func TestExtract_EmptyChoiceName_ErrInvalidChoice_CollectAll(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{
		{Name: "a"},
		{Name: ""}, // offending index 1
		{Name: "b"},
		{Name: ""}, // offending index 3
	}
	_, err := fuzzymatch.Extract("q", choices,
		fuzzymatch.WithScorer(defaultExtractScorer(t)),
	)
	if err == nil {
		t.Fatal("expected ErrInvalidChoice; got nil")
	}
	if !errors.Is(err, fuzzymatch.ErrInvalidChoice) {
		t.Errorf("errors.Is(err, ErrInvalidChoice) = false; err = %v", err)
	}
	msg := err.Error()
	if !strings.Contains(msg, "index 1") {
		t.Errorf("err.Error() missing %q: %s", "index 1", msg)
	}
	if !strings.Contains(msg, "index 3") {
		t.Errorf("err.Error() missing %q: %s", "index 3", msg)
	}
}

// TestExtract_EmptyChoices_ReturnsEmpty exercises Q2 + D-08: an
// empty choices slice returns ([]Hit{}, nil) — non-nil empty.
func TestExtract_EmptyChoices_ReturnsEmpty(t *testing.T) {
	t.Parallel()
	hits, err := fuzzymatch.Extract("q", []fuzzymatch.Choice{},
		fuzzymatch.WithScorer(defaultExtractScorer(t)),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if hits == nil {
		t.Fatal("hits = nil; want non-nil empty slice per D-08 + Q2")
	}
	if len(hits) != 0 {
		t.Errorf("len(hits) = %d; want 0", len(hits))
	}
}

// TestExtract_EmptyQuery_LenientScoring exercises Pitfall 4: an
// empty query is lenient — Extract returns hits with the algorithm's
// empty-string score, NOT an error.
func TestExtract_EmptyQuery_LenientScoring(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{{Name: "hello"}}
	hits, err := fuzzymatch.Extract("", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
	)
	if err != nil {
		t.Fatalf("Extract(empty query): %v; want lenient scoring per Pitfall 4", err)
	}
	// Single hit is returned (effective cutoff defaults to 0.0 in algo
	// mode per D-11 — every choice passes).
	if len(hits) != 1 {
		t.Errorf("Extract(empty query): got %d hits; want 1", len(hits))
	}
}

// TestExtract_DuplicateChoiceNames_BothEmitted exercises D-15:
// duplicate Choice entries (same Name, different Tag) both appear in
// the Hit slice, preserving their input-order Indices.
func TestExtract_DuplicateChoiceNames_BothEmitted(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{
		{Name: "x", Tag: 1},
		{Name: "x", Tag: 2},
	}
	hits, err := fuzzymatch.Extract("x", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 2 {
		t.Fatalf("Extract: got %d hits; want 2 (D-15 duplicates accepted)", len(hits))
	}
	// Both Hits identity-score 1.0 — tie-break gives Index-asc order
	// (D-16 + D-15).
	if hits[0].Index != 0 {
		t.Errorf("hits[0].Index = %d; want 0", hits[0].Index)
	}
	if hits[1].Index != 1 {
		t.Errorf("hits[1].Index = %d; want 1", hits[1].Index)
	}
	// Tag identity round-trips.
	if got, ok := hits[0].Choice.Tag.(int); !ok || got != 1 {
		t.Errorf("hits[0].Choice.Tag = %v; want int(1)", hits[0].Choice.Tag)
	}
	if got, ok := hits[1].Choice.Tag.(int); !ok || got != 2 {
		t.Errorf("hits[1].Choice.Tag = %v; want int(2)", hits[1].Choice.Tag)
	}
}

// TestExtract_TagPassthrough exercises D-09: Choice.Tag round-trips
// intact into Hit.Choice.Tag.
func TestExtract_TagPassthrough(t *testing.T) {
	t.Parallel()
	type customTag struct {
		ColumnName string
		Source     string
	}
	tag := customTag{ColumnName: "user_id", Source: "schema_a"}
	choices := []fuzzymatch.Choice{{Name: "x", Tag: tag}}
	hits, err := fuzzymatch.Extract("x", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("Extract: got %d hits; want 1", len(hits))
	}
	got, ok := hits[0].Choice.Tag.(customTag)
	if !ok {
		t.Fatalf("Hit.Choice.Tag = %v (%T); want customTag", hits[0].Choice.Tag, hits[0].Choice.Tag)
	}
	if !reflect.DeepEqual(got, tag) {
		t.Errorf("Hit.Choice.Tag = %+v; want %+v", got, tag)
	}
}

// TestExtract_BothScorerAndAlgo_ErrConflictingScorer exercises D-04
// XOR (binding carry-forward C1): when both WithScorer AND
// WithAlgorithmID are passed, the error is ErrConflictingScorer.
func TestExtract_BothScorerAndAlgo_ErrConflictingScorer(t *testing.T) {
	t.Parallel()
	_, err := fuzzymatch.Extract("q", []fuzzymatch.Choice{{Name: "x"}},
		fuzzymatch.WithScorer(defaultExtractScorer(t)),
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
	)
	if err == nil {
		t.Fatal("expected ErrConflictingScorer; got nil")
	}
	if !errors.Is(err, fuzzymatch.ErrConflictingScorer) {
		t.Errorf("errors.Is(err, ErrConflictingScorer) = false; err = %v", err)
	}
}

// TestExtract_NoScorerNoAlgo_ErrMissingScorer exercises D-04 XOR
// (binding carry-forward C1): when neither scoring option is passed,
// the error is ErrMissingScorer.
func TestExtract_NoScorerNoAlgo_ErrMissingScorer(t *testing.T) {
	t.Parallel()
	_, err := fuzzymatch.Extract("q", []fuzzymatch.Choice{{Name: "x"}})
	if err == nil {
		t.Fatal("expected ErrMissingScorer; got nil")
	}
	if !errors.Is(err, fuzzymatch.ErrMissingScorer) {
		t.Errorf("errors.Is(err, ErrMissingScorer) = false; err = %v", err)
	}
}

// TestExtract_WithAlgo_SingleAlgorithmPath verifies the single-algo
// branch uses dispatch[AlgoLevenshtein] by comparing Extract's score
// against a direct LevenshteinScore call.
func TestExtract_WithAlgo_SingleAlgorithmPath(t *testing.T) {
	t.Parallel()
	q := "hello"
	candidate := "hellp"
	choices := []fuzzymatch.Choice{{Name: candidate}}
	hits, err := fuzzymatch.Extract(q, choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
	)
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("Extract: got %d hits; want 1", len(hits))
	}
	want := fuzzymatch.LevenshteinScore(q, candidate)
	if hits[0].Score != want {
		t.Errorf("hits[0].Score = %v; want %v (direct LevenshteinScore — dispatch parity)", hits[0].Score, want)
	}
}

// TestExtract_TagNotStringifiedInErrorChain exercises the
// security-reviewer carry-forward #6 from plan 10-02: Choice.Tag
// values MUST NOT appear in error strings. Even when triggering
// ErrInvalidChoice via an empty Choice.Name in the same slice as a
// Choice carrying a secret-marker Tag, the joined error chain
// references int indices only.
func TestExtract_TagNotStringifiedInErrorChain(t *testing.T) {
	t.Parallel()
	const secretTag = "SECRET_API_KEY_DO_NOT_LEAK"
	_, err := fuzzymatch.Extract("q", []fuzzymatch.Choice{
		{Name: "valid", Tag: secretTag},
		{Name: "", Tag: secretTag}, // triggers ErrInvalidChoice
	}, fuzzymatch.WithScorer(defaultExtractScorer(t)))
	if err == nil {
		t.Fatal("expected ErrInvalidChoice; got nil")
	}
	if !errors.Is(err, fuzzymatch.ErrInvalidChoice) {
		t.Errorf("errors.Is(err, ErrInvalidChoice) = false; err = %v", err)
	}
	if strings.Contains(err.Error(), secretTag) {
		t.Errorf("Choice.Tag value leaked into error string: %q (security-reviewer carry-forward #6)", err.Error())
	}
}

// TestExtract_StableSortAcrossRuns exercises D-16 + Q5: repeated
// Extract calls on the same input produce byte-identical output —
// the sort is stable, the assertion never fires, and no map
// iteration on output paths reorders Hits.
func TestExtract_StableSortAcrossRuns(t *testing.T) {
	t.Parallel()
	choices := []fuzzymatch.Choice{
		{Name: "alpha"},
		{Name: "beta"},
		{Name: "gamma"},
		{Name: "delta"},
		{Name: "epsilon"},
	}
	first, err := fuzzymatch.Extract("alpha", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
	)
	if err != nil {
		t.Fatalf("Extract (first): %v", err)
	}
	for run := 0; run < 5; run++ {
		got, err := fuzzymatch.Extract("alpha", choices,
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		)
		if err != nil {
			t.Fatalf("Extract (run %d): %v", run, err)
		}
		if !reflect.DeepEqual(first, got) {
			t.Errorf("Extract run %d differs from first run: first=%+v got=%+v", run, first, got)
		}
	}
}

// TestExtract_OptionValidationErrorPropagation exercises the
// stage-1 of the validation pipeline: per-option self-validation
// (extract_options.go's With* constructors) — the first non-nil
// error short-circuits the pipeline before any other gate runs.
func TestExtract_OptionValidationErrorPropagation(t *testing.T) {
	t.Parallel()
	// Negative limit is rejected at option-time by WithLimit.
	_, err := fuzzymatch.Extract("q", []fuzzymatch.Choice{{Name: "x"}},
		fuzzymatch.WithScorer(defaultExtractScorer(t)),
		fuzzymatch.WithLimit(-1),
	)
	if err == nil {
		t.Fatal("expected ErrInvalidLimit; got nil")
	}
	if !errors.Is(err, fuzzymatch.ErrInvalidLimit) {
		t.Errorf("errors.Is(err, ErrInvalidLimit) = false; err = %v", err)
	}
}

// TestExtract_WithCutoff_NaN_ReturnsErrInvalidCutoff exercises the
// black-box option-rejection path for a NaN cutoff value through a
// real Extract call. The NaN guard fires inside WithCutoff's
// option-time validation; applyOpts short-circuits before the
// scoring loop runs.
func TestExtract_WithCutoff_NaN_ReturnsErrInvalidCutoff(t *testing.T) {
	t.Parallel()
	_, err := fuzzymatch.Extract("q", []fuzzymatch.Choice{{Name: "x"}},
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		fuzzymatch.WithCutoff(math.NaN()),
	)
	if err == nil {
		t.Fatal("expected ErrInvalidCutoff; got nil")
	}
	if !errors.Is(err, fuzzymatch.ErrInvalidCutoff) {
		t.Errorf("errors.Is(err, ErrInvalidCutoff) = false; err = %v", err)
	}
}

// TestExtract_WithAlgorithmID_OutOfRange_ReturnsErrInvalidAlgoID
// exercises the black-box option-rejection path for an out-of-range
// AlgoID through a real Extract call. The bounds check at
// WithAlgorithmID rejects negative AlgoIDs; applyOpts short-circuits
// before the scoring loop runs.
func TestExtract_WithAlgorithmID_OutOfRange_ReturnsErrInvalidAlgoID(t *testing.T) {
	t.Parallel()
	_, err := fuzzymatch.Extract("q", []fuzzymatch.Choice{{Name: "x"}},
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoID(-1)),
	)
	if err == nil {
		t.Fatal("expected ErrInvalidAlgoID; got nil")
	}
	if !errors.Is(err, fuzzymatch.ErrInvalidAlgoID) {
		t.Errorf("errors.Is(err, ErrInvalidAlgoID) = false; err = %v", err)
	}
}

// TestExtract_WithScorer_Nil_ReturnsErrEmptyScorer exercises the
// black-box option-rejection path for a nil Scorer through a real
// Extract call. WithScorer rejects nil at option-time with the
// existing root sentinel ErrEmptyScorer (minimal-sentinel discipline
// — no new ErrNilScorer was introduced).
func TestExtract_WithScorer_Nil_ReturnsErrEmptyScorer(t *testing.T) {
	t.Parallel()
	_, err := fuzzymatch.Extract("q", []fuzzymatch.Choice{{Name: "x"}},
		fuzzymatch.WithScorer(nil),
	)
	if err == nil {
		t.Fatal("expected ErrEmptyScorer; got nil")
	}
	if !errors.Is(err, fuzzymatch.ErrEmptyScorer) {
		t.Errorf("errors.Is(err, ErrEmptyScorer) = false; err = %v", err)
	}
}

// TestExtractOne_StubReturnsError keeps the plan 10-01 stub-contract
// gate alive for ExtractOne: plan 10-04 lands ExtractOne's body and
// replaces this test with behavioural coverage. Once ExtractOne is
// fully implemented, this test will be deleted in lockstep with the
// stub-body replacement.
func TestExtractOne_StubReturnsError(t *testing.T) {
	t.Parallel()
	hit, ok, err := fuzzymatch.ExtractOne("q", []fuzzymatch.Choice{{Name: "x"}})
	if !reflect.DeepEqual(hit, fuzzymatch.Hit{}) {
		t.Errorf("ExtractOne stub: hit = %+v; want zero-value Hit", hit)
	}
	if ok {
		t.Error("ExtractOne stub: ok = true; want false")
	}
	if err == nil {
		t.Fatal("ExtractOne stub: err = nil; want non-nil placeholder error")
	}
	if !strings.Contains(err.Error(), "EXPERIMENTAL") {
		t.Errorf("ExtractOne stub: err = %q; must contain %q to mark it as the foundation-skeleton placeholder", err.Error(), "EXPERIMENTAL")
	}
	const prefix = "fuzzymatch: "
	if !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("ExtractOne stub: err = %q; must begin with %q", err.Error(), prefix)
	}
}

// TestHit_ScoresType pins the SPEC OVERRIDE typed-enum-key chain via
// reflect: Hit.Scores must be exactly map[fuzzymatch.AlgoID]float64.
// This extends the Phase 8 ScoreAll override (§8.3 + §8.6) and the
// Phase 9 Warning.Scores override (§12.1) per 10-CONTEXT.md §1 D-03.
//
// The check is reflect-based so a future drift to map[string]float64
// or map[int]float64 fails loudly at the test layer rather than
// silently breaking consumers via a compile-time-passing-but-
// semantically-wrong type change.
func TestHit_ScoresType(t *testing.T) {
	t.Parallel()
	got := reflect.TypeOf(fuzzymatch.Hit{}.Scores).String()
	const want = "map[fuzzymatch.AlgoID]float64"
	if got != want {
		t.Errorf("Hit.Scores type = %q; want %q (D-03 SPEC OVERRIDE — typed AlgoID keys, NOT map[string]float64)", got, want)
	}
}

// TestChoice_NameTagFields asserts Choice has exactly the two
// documented fields (Name string, Tag any) — NO Group, NO SilenceLint
// per 10-CONTEXT.md §1 D-01 + §1 D-12 (rejected scope creep).
//
// Reflect-based check so accidental field additions (or accidental
// reuse of scan.Item's full shape) fail loudly. NumField() is exact
// because Choice is a closed struct with no embedded fields.
func TestChoice_NameTagFields(t *testing.T) {
	t.Parallel()
	c := fuzzymatch.Choice{Name: "userId", Tag: 42}
	if c.Name != "userId" {
		t.Errorf("Choice.Name = %q; want %q", c.Name, "userId")
	}
	if got, ok := c.Tag.(int); !ok || got != 42 {
		t.Errorf("Choice.Tag round-trip: got = %v (%T); want int(42)", c.Tag, c.Tag)
	}
	rt := reflect.TypeOf(fuzzymatch.Choice{})
	if rt.NumField() != 2 {
		t.Fatalf("Choice has %d fields; want exactly 2 (Name, Tag — NO Group, NO SilenceLint per D-01 + D-12)", rt.NumField())
	}
	nameField, ok := rt.FieldByName("Name")
	if !ok {
		t.Fatal("Choice.Name field missing")
	}
	if nameField.Type.Kind() != reflect.String {
		t.Errorf("Choice.Name kind = %v; want String", nameField.Type.Kind())
	}
	tagField, ok := rt.FieldByName("Tag")
	if !ok {
		t.Fatal("Choice.Tag field missing")
	}
	if tagField.Type.Kind() != reflect.Interface {
		t.Errorf("Choice.Tag kind = %v; want Interface (any)", tagField.Type.Kind())
	}
	// Guards against scope creep — these fields belong to scan.Item,
	// NOT Choice. D-12 explicitly rejects SilenceLint; D-01 explicitly
	// rejects Group.
	if _, present := rt.FieldByName("Group"); present {
		t.Error("Choice.Group present; must NOT exist per D-01 (scope creep — use the scan sub-package for group semantics)")
	}
	if _, present := rt.FieldByName("SilenceLint"); present {
		t.Error("Choice.SilenceLint present; must NOT exist per D-12 (explicit rejection — consumers filter their corpus pre-Extract)")
	}
}

// TestHit_FieldShape asserts Hit has exactly four documented fields
// (Score, Choice, Index, Scores) in the documented types per
// 10-CONTEXT.md §1 D-03.
func TestHit_FieldShape(t *testing.T) {
	t.Parallel()
	// Compile-time literal assertion: the zero-value plus a populated
	// literal must compile with these exact field names and types.
	_ = fuzzymatch.Hit{Score: 0.85, Choice: fuzzymatch.Choice{Name: "x"}, Index: 0, Scores: nil}
	rt := reflect.TypeOf(fuzzymatch.Hit{})
	if rt.NumField() != 4 {
		t.Fatalf("Hit has %d fields; want exactly 4 (Score, Choice, Index, Scores per D-03)", rt.NumField())
	}
	cases := []struct {
		name string
		kind reflect.Kind
	}{
		{"Score", reflect.Float64},
		{"Choice", reflect.Struct},
		{"Index", reflect.Int},
		{"Scores", reflect.Map},
	}
	for _, c := range cases {
		field, ok := rt.FieldByName(c.name)
		if !ok {
			t.Errorf("Hit.%s field missing", c.name)
			continue
		}
		if field.Type.Kind() != c.kind {
			t.Errorf("Hit.%s kind = %v; want %v", c.name, field.Type.Kind(), c.kind)
		}
	}
}

// TestExtractOption_Type asserts ExtractOption is a function type
// taking a single argument and returning an error — the canonical
// functional-options shape mirroring ScorerOption (Phase 8).
//
// Additionally exercises the type as a value (via an empty option
// slice passed to ExtractOne) so the Floor-3 exported-symbol
// coverage gate sees ExtractOption referenced.
func TestExtractOption_Type(t *testing.T) {
	t.Parallel()
	rt := reflect.TypeOf((*fuzzymatch.ExtractOption)(nil)).Elem()
	if rt.Kind() != reflect.Func {
		t.Fatalf("ExtractOption kind = %v; want Func (functional-options pattern mirroring ScorerOption)", rt.Kind())
	}
	if rt.NumIn() != 1 {
		t.Errorf("ExtractOption.NumIn() = %d; want 1 (the *extractConfig accumulator pointer)", rt.NumIn())
	}
	if rt.NumOut() != 1 {
		t.Errorf("ExtractOption.NumOut() = %d; want 1 (the validation error)", rt.NumOut())
	}
	errType := reflect.TypeOf((*error)(nil)).Elem()
	if got := rt.Out(0); got != errType {
		t.Errorf("ExtractOption out(0) = %v; want %v", got, errType)
	}
	// Variadic call-site smoke check: empty []ExtractOption is valid
	// syntactically and reaches the stub.
	var opts []fuzzymatch.ExtractOption
	_, _, _ = fuzzymatch.ExtractOne("q", []fuzzymatch.Choice{{Name: "x"}}, opts...)
}

// TestExtractOne_ReturnArity is a compile-time assertion that
// ExtractOne returns three values in the order (Hit, bool, error) per
// D-05. The arity is fixed by the function signature; this test
// exists to catch a future refactor that accidentally collapses the
// error channel into an in-band Hit field or drops the comma-ok pair.
//
// The discriminated-state matrix per D-05:
//   - (zero-Hit, false, nil)     — no match
//   - (populated-Hit, true, nil) — match
//   - (zero-Hit, false, non-nil) — config invalid
//
// In plan 10-01 the stub always returns (Hit{}, false, non-nil); the
// other two states light up when plan 10-04 lands the wrapper body.
func TestExtractOne_ReturnArity(t *testing.T) {
	t.Parallel()
	// Variable assignment with three named LHS values is itself the
	// load-bearing assertion — the call would not compile if the
	// return arity drifted.
	var (
		hit fuzzymatch.Hit
		ok  bool
		err error
	)
	hit, ok, err = fuzzymatch.ExtractOne("q", []fuzzymatch.Choice{{Name: "x"}})
	// Sanity check on the runtime values too, so a future change that
	// alters the placeholder shape is caught at this gate.
	_ = hit
	if ok {
		t.Error("ExtractOne stub: ok = true; want false (config-invalid state per D-05)")
	}
	if err == nil {
		t.Error("ExtractOne stub: err = nil; want non-nil placeholder error per D-05 config-invalid state")
	}
}
