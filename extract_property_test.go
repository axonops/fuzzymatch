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

// extract_property_test.go declares the four property tests that gate
// Extract's mathematical invariants under testing/quick (stdlib —
// CLAUDE.md "Property tests via testing/quick (stdlib)"). The
// LOAD-BEARING property per ROADMAP success criterion 2 is
// TestPropExtract_TieBreakingStable — it pins the D-16 (Score desc,
// Index asc) ordering on randomly-generated equal-score Hits.
//
// The four properties:
//
//   - TestPropExtract_DeterministicAcrossRuns (DET-01 + DET-03):
//     two consecutive Extract calls on the same input produce
//     byte-identical output. Stronger than the fixed-corpus
//     TestExtract_StableSortAcrossRuns — covers the full random
//     input distribution under quick.Check.
//
//   - TestPropExtract_TieBreakingStable (D-16 — LOAD-BEARING):
//     equal-score Hits are emitted in ascending-Index order. The
//     generator forces equal-Name collisions to GUARANTEE the
//     equal-score case fires (passive quick.Check would observe it
//     too rarely to be load-bearing). Per the binding carry-forward,
//     the property MUST hit equal-Score Hits at least once across
//     the run.
//
//   - TestPropExtract_CutoffInclusive (D-12): for every emitted Hit
//     in the result, hit.Score >= effectiveCutoff. The `>=` boundary
//     is the inclusive contract; any drift to `>` would silently
//     reject borderline matches.
//
//   - TestPropExtract_LimitMonotone (D-13): len(Extract(WithLimit(N1)))
//     <= len(Extract(WithLimit(N2))) for N1 <= N2. WithLimit(0) is
//     unlimited; the property only asserts on positive (N1, N2) pairs.
//
// Stdlib testing + testing/quick only — no testify in root tests per
// CLAUDE.md.

package fuzzymatch_test

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"

	"github.com/axonops/fuzzymatch"
)

// propMaxCount is the quick.Check MaxCount for every property test in
// this file. Set higher than the scorer_test.go default (100) so the
// LOAD-BEARING TestPropExtract_TieBreakingStable observes equal-score
// collisions with high probability across the run.
const propMaxCount = 200

// extractChoicesGen is the testing/quick generator that produces a
// []fuzzymatch.Choice with Name strings drawn from a small alphabet
// (so the generator emits duplicate Names frequently, forcing the
// equal-score paths inside Extract's sort step). The generator's
// output deliberately avoids the empty-Name validation gate by
// substituting "_" whenever the raw byte stream would yield "".
type extractChoicesGen []fuzzymatch.Choice

// Generate satisfies quick.Generator. We use a small alphabet (5
// letters) so duplicate Names appear frequently — equal-score
// collisions are the LOAD-BEARING precondition for the
// TestPropExtract_TieBreakingStable property.
func (extractChoicesGen) Generate(rng *rand.Rand, _ int) reflect.Value {
	// 1–15 choices per generated slice — enough to exercise the sort
	// step without overshooting the test runtime budget.
	n := 1 + rng.Intn(15)
	choices := make([]fuzzymatch.Choice, n)
	// Small alphabet → high duplication rate.
	alphabet := []rune{'a', 'b', 'c', 'd', 'e'}
	for i := 0; i < n; i++ {
		// Each Name is 1–4 runes drawn from the alphabet — keeps the
		// per-pair Levenshtein cost trivial AND maximises duplicate
		// Name collisions across the slice.
		nameLen := 1 + rng.Intn(4)
		runes := make([]rune, nameLen)
		for j := 0; j < nameLen; j++ {
			runes[j] = alphabet[rng.Intn(len(alphabet))]
		}
		choices[i] = fuzzymatch.Choice{Name: string(runes)}
	}
	return reflect.ValueOf(extractChoicesGen(choices))
}

// extractQueryGen generates short query strings drawn from the same
// alphabet as extractChoicesGen so the query frequently matches one of
// the Choice Names exactly (forcing the equal-score path in the
// TieBreakingStable property).
type extractQueryGen string

// Generate satisfies quick.Generator for extractQueryGen.
func (extractQueryGen) Generate(rng *rand.Rand, _ int) reflect.Value {
	alphabet := []rune{'a', 'b', 'c', 'd', 'e'}
	queryLen := 1 + rng.Intn(4)
	runes := make([]rune, queryLen)
	for j := 0; j < queryLen; j++ {
		runes[j] = alphabet[rng.Intn(len(alphabet))]
	}
	return reflect.ValueOf(extractQueryGen(string(runes)))
}

// serialiseHits returns a deterministic string representation of a
// []Hit slice for byte-identical comparison. We DO NOT serialise the
// Scores map (its iteration order is non-deterministic per Go map
// semantics — DET-04 covered by sorted-key consumer pattern, not by
// us); the property tests in this file do not exercise WithBreakdown
// so Scores is always nil and need not appear.
func serialiseHits(hits []fuzzymatch.Hit) string {
	out := make([]string, 0, len(hits))
	for _, h := range hits {
		out = append(out, fmt.Sprintf("Hit{Score=%.17g Index=%d Name=%q}",
			h.Score, h.Index, h.Choice.Name))
	}
	return fmt.Sprintf("%v", out)
}

// TestPropExtract_DeterministicAcrossRuns proves DET-01 + DET-03 under
// testing/quick: two consecutive Extract calls on the same generated
// input produce byte-identical output. Closes the gap that
// TestExtract_StableSortAcrossRuns leaves: the fixed-corpus test
// covers a single (query, choices) pair; this property covers the
// full random input distribution.
func TestPropExtract_DeterministicAcrossRuns(t *testing.T) {
	t.Parallel()

	prop := func(query extractQueryGen, gen extractChoicesGen) bool {
		choices := []fuzzymatch.Choice(gen)
		opts := []fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(0.0),
		}
		h1, err := fuzzymatch.Extract(string(query), choices, opts...)
		if err != nil {
			t.Logf("Extract (run 1) error: %v", err)
			return false
		}
		h2, err := fuzzymatch.Extract(string(query), choices, opts...)
		if err != nil {
			t.Logf("Extract (run 2) error: %v", err)
			return false
		}
		s1 := serialiseHits(h1)
		s2 := serialiseHits(h2)
		if s1 != s2 {
			t.Logf("non-deterministic Extract output:\n  run1: %s\n  run2: %s", s1, s2)
			return false
		}
		return true
	}

	if err := quick.Check(prop, &quick.Config{MaxCount: propMaxCount}); err != nil {
		t.Errorf("PropExtract_DeterministicAcrossRuns: %v", err)
	}
}

// TestPropExtract_TieBreakingStable is the LOAD-BEARING acceptance
// test per ROADMAP success criterion 2 and 10-CONTEXT.md D-16. For
// every randomly-generated (query, choices) pair, every adjacent Hit
// pair in the result must satisfy either:
//
//	hits[i].Score > hits[i+1].Score
//	OR
//	hits[i].Score == hits[i+1].Score AND hits[i].Index < hits[i+1].Index
//
// The generator's small alphabet GUARANTEES equal-score collisions on
// most generated inputs — the run must hit the equal-Score path many
// times so a regression in the sort predicate surfaces immediately.
//
// We also count the number of trials that observed at least one
// equal-Score adjacent pair; if zero observations happen across the
// whole quick.Check run, that would mean the generator distribution
// failed to exercise the load-bearing precondition — a meta-test
// gate fails the test in that case.
func TestPropExtract_TieBreakingStable(t *testing.T) {
	t.Parallel()

	var equalScoreObservations int

	prop := func(query extractQueryGen, gen extractChoicesGen) bool {
		choices := []fuzzymatch.Choice(gen)
		hits, err := fuzzymatch.Extract(string(query), choices,
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(0.0),
		)
		if err != nil {
			t.Logf("Extract error: %v", err)
			return false
		}
		for i := 1; i < len(hits); i++ {
			prev := hits[i-1]
			cur := hits[i]
			switch {
			case prev.Score > cur.Score:
				// Strict score-desc ordering — fine.
			case prev.Score == cur.Score:
				equalScoreObservations++
				if prev.Index >= cur.Index {
					t.Logf("tie-break violation at sorted position %d: prev=Hit{Score=%g Index=%d} cur=Hit{Score=%g Index=%d}",
						i, prev.Score, prev.Index, cur.Score, cur.Index)
					return false
				}
			default:
				t.Logf("score-desc violation at sorted position %d: prev=Hit{Score=%g Index=%d} cur=Hit{Score=%g Index=%d}",
					i, prev.Score, prev.Index, cur.Score, cur.Index)
				return false
			}
		}
		return true
	}

	if err := quick.Check(prop, &quick.Config{MaxCount: propMaxCount}); err != nil {
		t.Errorf("PropExtract_TieBreakingStable: %v", err)
	}

	// Meta-gate: if the generator distribution never observed an
	// equal-Score adjacent pair, the test is vacuously passing. The
	// binding carry-forward (TieBreakingStable is LOAD-BEARING) requires
	// at least one observation across the run.
	if equalScoreObservations == 0 {
		t.Errorf("PropExtract_TieBreakingStable: generator distribution observed %d equal-Score adjacent pairs across %d trials; expected >= 1 (the load-bearing precondition was never exercised — fix the generator)",
			equalScoreObservations, propMaxCount)
	}
	t.Logf("PropExtract_TieBreakingStable: observed %d equal-Score adjacent pairs across %d trials",
		equalScoreObservations, propMaxCount)
}

// TestPropExtract_CutoffInclusive proves D-12: every emitted Hit has
// Score >= effectiveCutoff. We pick the cutoff per trial from the
// scores observed in a baseline Extract(WithCutoff(0.0)) run — that
// way the second call's cutoff matches at least one Hit exactly,
// exercising the `>=` inclusive boundary.
func TestPropExtract_CutoffInclusive(t *testing.T) {
	t.Parallel()

	prop := func(query extractQueryGen, gen extractChoicesGen) bool {
		choices := []fuzzymatch.Choice(gen)
		base, err := fuzzymatch.Extract(string(query), choices,
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(0.0),
		)
		if err != nil {
			t.Logf("baseline Extract error: %v", err)
			return false
		}
		if len(base) == 0 {
			// No baseline Hits → no cutoff to test; skip this trial.
			return true
		}
		// Pick the median Hit's Score as the cutoff so we exercise the
		// inclusive boundary on a Score that exists in the result.
		median := base[len(base)/2].Score
		filtered, err := fuzzymatch.Extract(string(query), choices,
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(median),
		)
		if err != nil {
			t.Logf("filtered Extract error: %v", err)
			return false
		}
		for i, h := range filtered {
			if h.Score < median {
				t.Logf("cutoff-inclusive violation at filtered index %d: Score=%g < cutoff=%g (expected >=)",
					i, h.Score, median)
				return false
			}
		}
		// Inclusive boundary: at least one filtered Hit must equal the
		// median when median is itself one of the baseline scores.
		anyAtBoundary := false
		for _, h := range filtered {
			if h.Score == median {
				anyAtBoundary = true
				break
			}
		}
		if !anyAtBoundary {
			t.Logf("cutoff-inclusive violation: no filtered Hit has Score == cutoff=%g (the boundary value was in the baseline result, so >= must include it)",
				median)
			return false
		}
		return true
	}

	if err := quick.Check(prop, &quick.Config{MaxCount: propMaxCount}); err != nil {
		t.Errorf("PropExtract_CutoffInclusive: %v", err)
	}
}

// TestPropExtract_LimitMonotone proves D-13: increasing the limit
// never decreases the result count. For two random N1 <= N2 (both
// positive — N1=0 is the unlimited sentinel, excluded), the property
// asserts len(Extract(WithLimit(N1))) <= len(Extract(WithLimit(N2))).
func TestPropExtract_LimitMonotone(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(0xBEEF_BABE))

	prop := func(query extractQueryGen, gen extractChoicesGen) bool {
		choices := []fuzzymatch.Choice(gen)
		// Establish the baseline (unlimited) hit count.
		base, err := fuzzymatch.Extract(string(query), choices,
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(0.0),
		)
		if err != nil {
			t.Logf("baseline Extract error: %v", err)
			return false
		}
		baselineLen := len(base)
		if baselineLen == 0 {
			return true
		}
		// Sample two positive limits with N1 <= N2.
		n1 := 1 + rng.Intn(baselineLen)
		n2 := n1 + rng.Intn(baselineLen+1) // n2 >= n1
		r1, err := fuzzymatch.Extract(string(query), choices,
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(0.0),
			fuzzymatch.WithLimit(n1),
		)
		if err != nil {
			t.Logf("Extract(limit=%d) error: %v", n1, err)
			return false
		}
		r2, err := fuzzymatch.Extract(string(query), choices,
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(0.0),
			fuzzymatch.WithLimit(n2),
		)
		if err != nil {
			t.Logf("Extract(limit=%d) error: %v", n2, err)
			return false
		}
		if len(r1) > len(r2) {
			t.Logf("monotone violation: len(Extract(limit=%d))=%d > len(Extract(limit=%d))=%d",
				n1, len(r1), n2, len(r2))
			return false
		}
		// Tighter pin: len(r1) MUST equal min(n1, baselineLen).
		expected1 := n1
		if baselineLen < expected1 {
			expected1 = baselineLen
		}
		if len(r1) != expected1 {
			t.Logf("limit-truncation violation: len(Extract(limit=%d))=%d; want min(%d, %d)=%d",
				n1, len(r1), n1, baselineLen, expected1)
			return false
		}
		expected2 := n2
		if baselineLen < expected2 {
			expected2 = baselineLen
		}
		if len(r2) != expected2 {
			t.Logf("limit-truncation violation: len(Extract(limit=%d))=%d; want min(%d, %d)=%d",
				n2, len(r2), n2, baselineLen, expected2)
			return false
		}
		return true
	}

	if err := quick.Check(prop, &quick.Config{MaxCount: propMaxCount}); err != nil {
		t.Errorf("PropExtract_LimitMonotone: %v", err)
	}
}
