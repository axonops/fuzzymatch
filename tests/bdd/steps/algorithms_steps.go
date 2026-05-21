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

// Package steps contains the godog step definitions for Phase 2's six
// character-based algorithms. The AlgorithmContext struct holds state between
// steps within a scenario. Step functions return error rather than calling
// t.Errorf, as required by the godog API.
//
// Wave 2 plans (02-02 through 02-06) extend this file by:
//   - Adding their algorithm-specific step functions to AlgorithmContext.
//   - Registering those step regexes in InitializeScenario.
//   - Adding any additional state fields to AlgorithmContext.
//
// testify is available in tests/bdd/ (isolated sub-module) but is not required
// for this initial harness; step functions return error directly.

package steps

import (
	"fmt"
	"math"
	"strings"

	"github.com/cucumber/godog"

	"github.com/axonops/fuzzymatch"
)

// AlgorithmContext holds state between BDD steps within a scenario. Each
// scenario instantiates a fresh AlgorithmContext to ensure isolation.
//
// Wave 2 plans may add additional state fields if their step patterns require
// more than two scores. The two-score design covers the symmetry scenario
// ("compute A and compute B, then assert both equal").
type AlgorithmContext struct {
	lastScore    float64 // populated by "I compute the Xxx score between" steps
	lastScore2   float64 // populated by "I compute the second Xxx score between" steps
	lastDistance int     // populated by "I compute the Xxx distance between" steps (plan 02-02+)
	lastPanicMsg string  // populated by "I attempt to compute …" steps that recover() from a panic (plan 06-05+)

	// Phase 7 phonetic state fields (plan 07-01+).
	lastCode        string // populated by Soundex / NYSIIS / MRA code steps
	lastDMPrimary   string // populated by DoubleMetaphone primary key step (plan 07-02)
	lastDMSecondary string // populated by DoubleMetaphone secondary key step (plan 07-02)
	lastMRAMatched  bool   // populated by MRACompare step (plan 07-04)
	lastMRASim      int    // populated by MRACompare step (plan 07-04) — raw 0-6 NBS counter
}

// iComputeTheLevenshteinScoreBetween computes LevenshteinScore(a, b) and
// stores the result in lastScore.
func (ctx *AlgorithmContext) iComputeTheLevenshteinScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.LevenshteinScore(a, b)
	return nil
}

// iComputeTheSecondLevenshteinScoreBetween computes LevenshteinScore(a, b) and
// stores the result in lastScore2. Used by the symmetry scenario to capture
// a second score for comparison.
func (ctx *AlgorithmContext) iComputeTheSecondLevenshteinScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.LevenshteinScore(a, b)
	return nil
}

// theScoreShouldBeApproximately asserts that lastScore is within tolerance of
// expected. Uses absolute difference (math.Abs) to avoid sign-sensitive
// comparisons.
func (ctx *AlgorithmContext) theScoreShouldBeApproximately(expected, tolerance float64) error {
	if math.Abs(ctx.lastScore-expected) > tolerance {
		return fmt.Errorf("expected score %f ± %f, got %f", expected, tolerance, ctx.lastScore)
	}
	return nil
}

// theScoreShouldBeExactly asserts that lastScore equals expected exactly.
// Used for edge cases (both-empty = 1.0, one-empty = 0.0) where the result
// must be the exact IEEE-754 value without floating-point rounding.
func (ctx *AlgorithmContext) theScoreShouldBeExactly(expected float64) error {
	if ctx.lastScore != expected {
		return fmt.Errorf("expected score exactly %f, got %f", expected, ctx.lastScore)
	}
	return nil
}

// bothLevenshteinScoresShouldBeEqual asserts that lastScore == lastScore2. Used
// by the symmetry scenario after computing Score(a,b) and Score(b,a).
func (ctx *AlgorithmContext) bothLevenshteinScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Hamming step definitions (plan 02-02)
// ---------------------------------------------------------------------------

// iComputeTheHammingScoreBetween computes HammingScore(a, b) and stores the
// result in lastScore. Demonstrates the locked unequal-length silent-zero
// policy: Score("abc", "ab") == 0.0 silently.
func (ctx *AlgorithmContext) iComputeTheHammingScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.HammingScore(a, b)
	return nil
}

// iComputeTheSecondHammingScoreBetween computes HammingScore(a, b) and stores
// the result in lastScore2. Used by the symmetry scenario.
func (ctx *AlgorithmContext) iComputeTheSecondHammingScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.HammingScore(a, b)
	return nil
}

// iComputeTheHammingDistanceBetween computes HammingDistance(a, b) and stores
// the result in lastDistance. Used by the distance-equals-max-length scenario.
func (ctx *AlgorithmContext) iComputeTheHammingDistanceBetween(a, b string) error {
	ctx.lastDistance = fuzzymatch.HammingDistance(a, b)
	return nil
}

// bothHammingScoresShouldBeEqual asserts lastScore == lastScore2.
func (ctx *AlgorithmContext) bothHammingScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("hamming scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// theDistanceShouldBe asserts lastDistance == expected.
//
// This step is INTENTIONALLY algorithm-agnostic: it matches the value
// written by whichever *Distance* step ran most recently in the current
// scenario (HammingDistance, DamerauLevenshteinOSADistance, or
// DamerauLevenshteinFullDistance). Per-scenario AlgorithmContext isolation
// means cross-scenario bleed is impossible, but if a single scenario chains
// two distance computations the assertion applies to the LAST one. If a
// scenario ever needs to assert on a specific algorithm's distance after a
// later distance step has run, introduce an algorithm-suffixed step
// (e.g. theHammingDistanceShouldBe). Closes IN-06 from 02-REVIEW.md.
func (ctx *AlgorithmContext) theDistanceShouldBe(expected int) error {
	if ctx.lastDistance != expected {
		return fmt.Errorf("expected distance %d, got %d", expected, ctx.lastDistance)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Jaro step definitions (plan 02-03)
// ---------------------------------------------------------------------------

// iComputeTheJaroScoreBetween computes JaroScore(a, b) and stores the result
// in lastScore. The Jaro formula is symmetric and operates on bytes for ASCII
// inputs (zero allocation on inputs <= 256 bytes).
func (ctx *AlgorithmContext) iComputeTheJaroScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.JaroScore(a, b)
	return nil
}

// iComputeTheSecondJaroScoreBetween computes JaroScore(a, b) and stores the
// result in lastScore2. Used by the symmetry scenario to capture a second score
// for comparison.
func (ctx *AlgorithmContext) iComputeTheSecondJaroScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.JaroScore(a, b)
	return nil
}

// bothJaroScoresShouldBeEqual asserts lastScore == lastScore2.
func (ctx *AlgorithmContext) bothJaroScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("jaro scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Jaro-Winkler step definitions (plan 02-04)
// ---------------------------------------------------------------------------

// iComputeTheJaroWinklerScoreBetween computes JaroWinklerScore(a, b) and
// stores the result in lastScore. JaroWinklerScore delegates to JaroScore
// and applies the Winkler 1990 prefix boost when Jaro >= 0.7.
func (ctx *AlgorithmContext) iComputeTheJaroWinklerScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.JaroWinklerScore(a, b)
	return nil
}

// iComputeTheSecondJaroWinklerScoreBetween computes JaroWinklerScore(a, b) and
// stores the result in lastScore2. Used by the symmetry scenario to capture
// a second score for comparison.
func (ctx *AlgorithmContext) iComputeTheSecondJaroWinklerScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.JaroWinklerScore(a, b)
	return nil
}

// bothJaroWinklerScoresShouldBeEqual asserts lastScore == lastScore2.
func (ctx *AlgorithmContext) bothJaroWinklerScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("jaro-winkler scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// bothJaroWinklerAndJaroScoresShouldBeEqual asserts that lastScore (the
// JaroWinklerScore computed in the current scenario) equals lastScore2 (the
// JaroScore computed in the same scenario). Used by the boost-gate scenario
// to verify JW == J for below-threshold pairs.
func (ctx *AlgorithmContext) bothJaroWinklerAndJaroScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("JaroWinklerScore (%f) != JaroScore (%f) for below-threshold pair; boost should not be applied",
			ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Damerau-Levenshtein OSA step definitions (plan 02-05)
// ---------------------------------------------------------------------------

// iComputeTheDamerauLevenshteinOSAScoreBetween computes
// DamerauLevenshteinOSAScore(a, b) and stores the result in lastScore.
// The ASCII fast path uses a stack-allocated three-row DP buffer for zero
// heap allocations on inputs ≤ 64 bytes.
func (ctx *AlgorithmContext) iComputeTheDamerauLevenshteinOSAScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.DamerauLevenshteinOSAScore(a, b)
	return nil
}

// iComputeTheSecondDamerauLevenshteinOSAScoreBetween computes
// DamerauLevenshteinOSAScore(a, b) and stores the result in lastScore2.
// Used by the symmetry scenario to capture a second score for comparison.
func (ctx *AlgorithmContext) iComputeTheSecondDamerauLevenshteinOSAScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.DamerauLevenshteinOSAScore(a, b)
	return nil
}

// iComputeTheDamerauLevenshteinOSADistanceBetween computes
// DamerauLevenshteinOSADistance(a, b) and stores the result in lastDistance.
// Used by the discriminating-vector scenario to gate the distance == 3 contract.
func (ctx *AlgorithmContext) iComputeTheDamerauLevenshteinOSADistanceBetween(a, b string) error {
	ctx.lastDistance = fuzzymatch.DamerauLevenshteinOSADistance(a, b)
	return nil
}

// bothDamerauLevenshteinOSAScoresShouldBeEqual asserts lastScore == lastScore2.
func (ctx *AlgorithmContext) bothDamerauLevenshteinOSAScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("damerau OSA scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Damerau-Levenshtein Full step definitions (plan 02-06)
// ---------------------------------------------------------------------------

// iComputeTheDamerauLevenshteinFullScoreBetween computes
// DamerauLevenshteinFullScore(a, b) and stores the result in lastScore.
// The full DP table is heap-allocated for all inputs (v1.0 implementation;
// see damerau_full.go for the v1.x two-row optimisation plan).
func (ctx *AlgorithmContext) iComputeTheDamerauLevenshteinFullScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.DamerauLevenshteinFullScore(a, b)
	return nil
}

// iComputeTheSecondDamerauLevenshteinFullScoreBetween computes
// DamerauLevenshteinFullScore(a, b) and stores the result in lastScore2.
// Used by the symmetry scenario to capture a second score for comparison.
func (ctx *AlgorithmContext) iComputeTheSecondDamerauLevenshteinFullScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.DamerauLevenshteinFullScore(a, b)
	return nil
}

// iComputeTheDamerauLevenshteinFullDistanceBetween computes
// DamerauLevenshteinFullDistance(a, b) and stores the result in lastDistance.
// Used by the discriminating-vector scenario to gate the distance == 2 contract.
func (ctx *AlgorithmContext) iComputeTheDamerauLevenshteinFullDistanceBetween(a, b string) error {
	ctx.lastDistance = fuzzymatch.DamerauLevenshteinFullDistance(a, b)
	return nil
}

// bothDamerauLevenshteinFullScoresShouldBeEqual asserts lastScore == lastScore2.
func (ctx *AlgorithmContext) bothDamerauLevenshteinFullScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("damerau Full scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Smith-Waterman-Gotoh step definitions (plan 03-01)
// ---------------------------------------------------------------------------

// iComputeTheSmithWatermanGotohScoreBetween computes
// SmithWatermanGotohScore(a, b) and stores the result in lastScore.
// SWG returns the local-alignment similarity in [0, 1] using the documented
// default params (Match=1.0, Mismatch=-1.0, GapOpen=-1.5, GapExtend=-0.5).
func (ctx *AlgorithmContext) iComputeTheSmithWatermanGotohScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.SmithWatermanGotohScore(a, b)
	return nil
}

// iComputeTheSecondSmithWatermanGotohScoreBetween computes
// SmithWatermanGotohScore(a, b) and stores the result in lastScore2. Used by
// symmetry / gap-split-canary scenarios to capture a second score.
func (ctx *AlgorithmContext) iComputeTheSecondSmithWatermanGotohScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.SmithWatermanGotohScore(a, b)
	return nil
}

// bothSmithWatermanGotohScoresShouldBeEqual asserts lastScore == lastScore2.
func (ctx *AlgorithmContext) bothSmithWatermanGotohScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("swg scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Strcmp95 step definitions (plan 04-01)
// ---------------------------------------------------------------------------

// iComputeTheStrcmp95ScoreBetween computes Strcmp95Score(a, b) and stores the
// result in lastScore. Strcmp95 layers four Winkler 1994 adjustments atop
// Jaro: similar-character credit, prefix boost, long-string adjustment.
// ASCII-only; no Runes variant per CONTEXT.md §2.
func (ctx *AlgorithmContext) iComputeTheStrcmp95ScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.Strcmp95Score(a, b)
	return nil
}

// iComputeTheSecondStrcmp95ScoreBetween computes Strcmp95Score(a, b) and
// stores the result in lastScore2. Used by symmetry scenarios to capture a
// second score for comparison.
func (ctx *AlgorithmContext) iComputeTheSecondStrcmp95ScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.Strcmp95Score(a, b)
	return nil
}

// bothStrcmp95ScoresShouldBeEqual asserts lastScore == lastScore2.
func (ctx *AlgorithmContext) bothStrcmp95ScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("strcmp95 scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Ratcliff-Obershelp step definitions (plan 04-03)
//
// Only the single Score step is needed — the symmetry scenario is OMITTED
// per OQ-1 resolution (LOCKED 2026-05-14), so no "second" / "equal" steps
// exist. The asymmetric-by-design semantics are verified by unit tests
// (TestRatcliffObershelp_AsymmetryPin) and cross-algorithm consistency
// tests in plan 04-05.
// ---------------------------------------------------------------------------

// roAutojunkA and roAutojunkB are the 205-char constructed inputs used by
// the autojunk-sensitive BDD scenario. Constructed as:
//
//	roAutojunkA = "a"*100 + "x"*5 + "a"*100   (205 chars)
//	roAutojunkB = "a"*50  + "y"*5 + "a"*150   (205 chars)
//
// These trigger Python difflib's autojunk heuristic when len(b) >= 200 and
// a character appears in >= 1% of positions — both true here. Pinning the
// expected score (~0.7317 from difflib(autojunk=False).ratio()) proves the
// Go implementation does NOT have an autojunk-like heuristic enabled
// (RESEARCH.md Pitfall 2 closure).
//
// Computed via strings.Repeat at package-init time so the character counts
// are arithmetic — no hand-counting required. (The values are package-
// scoped var bindings, not const, because strings.Repeat is a function call
// and therefore not a constant expression in Go.)
var (
	roAutojunkA = strings.Repeat("a", 100) + strings.Repeat("x", 5) + strings.Repeat("a", 100) // 205 chars
	roAutojunkB = strings.Repeat("a", 50) + strings.Repeat("y", 5) + strings.Repeat("a", 150)  // 205 chars
)

// iComputeTheRatcliffObershelpScoreBetween computes RatcliffObershelpScore
// (a, b) and stores the result in lastScore. Ratcliff-Obershelp is the
// difflib-equivalent (matches Python difflib.SequenceMatcher(autojunk=False).
// ratio() within 1e-9). Only the dispatched byte-path score function is
// exercised via BDD; the rune-path variant RatcliffObershelpScoreRunes is
// covered by unit tests.
func (ctx *AlgorithmContext) iComputeTheRatcliffObershelpScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.RatcliffObershelpScore(a, b)
	return nil
}

// iComputeTheRatcliffObershelpScoreForTheAutojunkSensitivePair computes
// RatcliffObershelpScore on the 205-char autojunk-sensitive constructed
// inputs (roAutojunkA / roAutojunkB) and stores the result in lastScore.
// Used by the 200+-char autojunk-sensitive scenario in the BDD feature
// file. The constructed pair lives as a Go constant rather than in the
// Gherkin file because 205-character literals in Examples tables are
// hard to read.
func (ctx *AlgorithmContext) iComputeTheRatcliffObershelpScoreForTheAutojunkSensitivePair() error {
	ctx.lastScore = fuzzymatch.RatcliffObershelpScore(roAutojunkA, roAutojunkB)
	return nil
}

// ---------------------------------------------------------------------------
// LCSStr step definitions (plan 04-02)
// ---------------------------------------------------------------------------

// iComputeTheLCSStrScoreBetween computes LCSStrScore(a, b) and stores the
// result in lastScore. LCSStr is the Sørensen-Dice-normalised longest common
// substring similarity; only the dispatched byte-path score function is
// exercised via BDD (the substring-returning surface
// LongestCommonSubstring and the rune variants are covered by unit tests).
func (ctx *AlgorithmContext) iComputeTheLCSStrScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.LCSStrScore(a, b)
	return nil
}

// iComputeTheSecondLCSStrScoreBetween computes LCSStrScore(a, b) and stores
// the result in lastScore2. Used by symmetry scenarios to capture a second
// score for comparison.
func (ctx *AlgorithmContext) iComputeTheSecondLCSStrScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.LCSStrScore(a, b)
	return nil
}

// bothLCSStrScoresShouldBeEqual asserts lastScore == lastScore2.
func (ctx *AlgorithmContext) bothLCSStrScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("lcsstr scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Q-Gram Jaccard step definitions (plan 05-01)
//
// Q-Gram Jaccard takes an additional `n int` parameter that the existing
// Phase 2/3/4 score-step grammar does not accommodate. New step regexes
// are registered with a `with n (\d+)` suffix to capture the q-gram size.
// Both surfaces (byte + rune) ship together; the symmetry scenario uses
// the standard "second score" / "both equal" pattern from earlier phases.
// ---------------------------------------------------------------------------

// iComputeTheQGramJaccardScoreBetweenWithN computes
// QGramJaccardScore(a, b, n) and stores the result in lastScore. The
// dispatched byte-path surface; multi-byte UTF-8 splits q-grams at
// byte boundaries.
func (ctx *AlgorithmContext) iComputeTheQGramJaccardScoreBetweenWithN(a, b string, n int) error {
	ctx.lastScore = fuzzymatch.QGramJaccardScore(a, b, n)
	return nil
}

// iComputeTheSecondQGramJaccardScoreBetweenWithN computes
// QGramJaccardScore(a, b, n) and stores the result in lastScore2. Used by
// the symmetry scenario to capture a second score for J(A, B) == J(B, A).
func (ctx *AlgorithmContext) iComputeTheSecondQGramJaccardScoreBetweenWithN(a, b string, n int) error {
	ctx.lastScore2 = fuzzymatch.QGramJaccardScore(a, b, n)
	return nil
}

// iComputeTheQGramJaccardRunesScoreBetweenWithN computes
// QGramJaccardScoreRunes(a, b, n) and stores the result in lastScore.
// The rune path; multi-byte UTF-8 windows are compared atomically.
func (ctx *AlgorithmContext) iComputeTheQGramJaccardRunesScoreBetweenWithN(a, b string, n int) error {
	ctx.lastScore = fuzzymatch.QGramJaccardScoreRunes(a, b, n)
	return nil
}

// bothQGramJaccardScoresShouldBeEqual asserts lastScore == lastScore2.
// Used by the symmetry scenario after computing J(A, B) and J(B, A).
func (ctx *AlgorithmContext) bothQGramJaccardScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("qgram jaccard scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Sørensen-Dice step methods (plan 05-02)
//
// Same `with n <n>` shape introduced by plan 05-01 — the q-gram-tier
// algorithms all carry the n parameter. Both byte and rune surfaces ship;
// the symmetry scenario uses the standard "second score" / "both equal"
// pattern from earlier phases.
// ---------------------------------------------------------------------------

// iComputeTheSorensenDiceScoreBetweenWithN computes
// SorensenDiceScore(a, b, n) and stores the result in lastScore. The
// dispatched byte-path surface; multi-byte UTF-8 splits q-grams at byte
// boundaries.
func (ctx *AlgorithmContext) iComputeTheSorensenDiceScoreBetweenWithN(a, b string, n int) error {
	ctx.lastScore = fuzzymatch.SorensenDiceScore(a, b, n)
	return nil
}

// iComputeTheSecondSorensenDiceScoreBetweenWithN computes
// SorensenDiceScore(a, b, n) and stores the result in lastScore2. Used
// by the symmetry scenario to capture a second score for
// DSC(A, B) == DSC(B, A).
func (ctx *AlgorithmContext) iComputeTheSecondSorensenDiceScoreBetweenWithN(a, b string, n int) error {
	ctx.lastScore2 = fuzzymatch.SorensenDiceScore(a, b, n)
	return nil
}

// iComputeTheSorensenDiceRunesScoreBetweenWithN computes
// SorensenDiceScoreRunes(a, b, n) and stores the result in lastScore.
// The rune path; multi-byte UTF-8 windows are compared atomically.
func (ctx *AlgorithmContext) iComputeTheSorensenDiceRunesScoreBetweenWithN(a, b string, n int) error {
	ctx.lastScore = fuzzymatch.SorensenDiceScoreRunes(a, b, n)
	return nil
}

// bothSorensenDiceScoresShouldBeEqual asserts lastScore == lastScore2.
// Used by the symmetry scenario after computing DSC(A, B) and DSC(B, A).
func (ctx *AlgorithmContext) bothSorensenDiceScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("sorensen dice scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Cosine step methods (plan 05-03)
//
// Same `with n <n>` shape introduced by plan 05-01 — the q-gram-tier
// algorithms all carry the n parameter. Both byte and rune surfaces ship;
// the symmetry scenario uses the standard "second score" / "both equal"
// pattern from earlier phases. The high-precision Examples in
// cosine.feature pin actual IEEE-754 factorised-form output (1 ULP from
// the rational limit per RESEARCH.md "Pitfall 2").
// ---------------------------------------------------------------------------

// iComputeTheCosineScoreBetweenWithN computes CosineScore(a, b, n) and
// stores the result in lastScore. The dispatched byte-path surface;
// multi-byte UTF-8 splits q-grams at byte boundaries.
func (ctx *AlgorithmContext) iComputeTheCosineScoreBetweenWithN(a, b string, n int) error {
	ctx.lastScore = fuzzymatch.CosineScore(a, b, n)
	return nil
}

// iComputeTheSecondCosineScoreBetweenWithN computes
// CosineScore(a, b, n) and stores the result in lastScore2. Used by
// the symmetry scenario to capture a second score for cos(A, B) ==
// cos(B, A).
func (ctx *AlgorithmContext) iComputeTheSecondCosineScoreBetweenWithN(a, b string, n int) error {
	ctx.lastScore2 = fuzzymatch.CosineScore(a, b, n)
	return nil
}

// iComputeTheCosineRunesScoreBetweenWithN computes
// CosineScoreRunes(a, b, n) and stores the result in lastScore. The
// rune path; multi-byte UTF-8 windows are compared atomically.
func (ctx *AlgorithmContext) iComputeTheCosineRunesScoreBetweenWithN(a, b string, n int) error {
	ctx.lastScore = fuzzymatch.CosineScoreRunes(a, b, n)
	return nil
}

// bothCosineScoresShouldBeEqual asserts lastScore == lastScore2. Used
// by the symmetry scenario after computing cos(A, B) and cos(B, A).
func (ctx *AlgorithmContext) bothCosineScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("cosine scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Tversky step methods (plan 05-04)
//
// Carries the `with n <n> alpha <alpha> beta <beta>` shape — Tversky
// is the only q-gram-tier algorithm that ships an asymmetric (α/β)
// surface, so the BDD step grammar adds two float captures. The
// asymmetry direction-sensitivity scenario uses a dedicated
// "two scores should differ by more than X" step that asserts a
// MINIMUM separation between lastScore and lastScore2 — the
// LOAD-BEARING regression detector for parameter-order correctness
// (RV-T1 vs RV-T2 input swap). The parameter-swap symmetry scenario
// reuses the standard "both equal" pattern from earlier phases.
// ---------------------------------------------------------------------------

// iComputeTheTverskyScoreBetweenWithNAlphaBeta computes
// TverskyScore(a, b, n, alpha, beta) and stores the result in
// lastScore. The dispatched byte-path surface; multi-byte UTF-8
// splits q-grams at byte boundaries.
func (ctx *AlgorithmContext) iComputeTheTverskyScoreBetweenWithNAlphaBeta(a, b string, n int, alpha, beta float64) error {
	ctx.lastScore = fuzzymatch.TverskyScore(a, b, n, alpha, beta)
	return nil
}

// iComputeTheSecondTverskyScoreBetweenWithNAlphaBeta computes
// TverskyScore(a, b, n, alpha, beta) and stores the result in
// lastScore2. Used by the asymmetry direction-sensitivity scenario
// (RV-T1 vs RV-T2 input swap with same α/β) AND by the parameter-
// swap symmetry scenario (input swap WITH α/β swap).
func (ctx *AlgorithmContext) iComputeTheSecondTverskyScoreBetweenWithNAlphaBeta(a, b string, n int, alpha, beta float64) error {
	ctx.lastScore2 = fuzzymatch.TverskyScore(a, b, n, alpha, beta)
	return nil
}

// iComputeTheTverskyRunesScoreBetweenWithNAlphaBeta computes
// TverskyScoreRunes(a, b, n, alpha, beta) and stores the result in
// lastScore. The rune path; multi-byte UTF-8 windows are compared
// atomically.
func (ctx *AlgorithmContext) iComputeTheTverskyRunesScoreBetweenWithNAlphaBeta(a, b string, n int, alpha, beta float64) error {
	ctx.lastScore = fuzzymatch.TverskyScoreRunes(a, b, n, alpha, beta)
	return nil
}

// theTwoTverskyScoresShouldDifferByMoreThan asserts |lastScore −
// lastScore2| > threshold. The LOAD-BEARING asymmetry direction-
// sensitivity step: with the canonical RV-T1 vs RV-T2 input-swap pair
// at α=0.8/β=0.2, the actual difference is ≈ 0.2302; threshold 0.1
// gates against silent α/β swap regressions while leaving headroom
// for any future tightening of the IEEE-754 rounding behaviour.
func (ctx *AlgorithmContext) theTwoTverskyScoresShouldDifferByMoreThan(threshold float64) error {
	delta := math.Abs(ctx.lastScore - ctx.lastScore2)
	if delta <= threshold {
		return fmt.Errorf("tversky asymmetry gate FAILED: lastScore=%g, lastScore2=%g, |Δ|=%g; want > %g (the input swap with fixed α/β should produce direction-sensitive scores)",
			ctx.lastScore, ctx.lastScore2, delta, threshold)
	}
	return nil
}

// ---------------------------------------------------------------------------
// TokenSortRatio step methods (plan 06-01)
//
// Token Sort Ratio is parameter-free (no n, no α/β): the step grammar
// reverts to the Phase 2/3/4 score-step shape (no `with n …` suffix).
// Both the second-score and both-equal helpers mirror the
// Levenshtein / Jaro pattern from earlier phases.
// ---------------------------------------------------------------------------

// iComputeTheTokenSortRatioScoreBetween computes
// TokenSortRatioScore(a, b) and stores the result in lastScore.
func (ctx *AlgorithmContext) iComputeTheTokenSortRatioScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.TokenSortRatioScore(a, b)
	return nil
}

// iComputeTheSecondTokenSortRatioScoreBetween computes
// TokenSortRatioScore(a, b) and stores the result in lastScore2. Used
// by the symmetry scenario to capture a second score for
// T(A, B) == T(B, A).
func (ctx *AlgorithmContext) iComputeTheSecondTokenSortRatioScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.TokenSortRatioScore(a, b)
	return nil
}

// bothTokenSortRatioScoresShouldBeEqual asserts lastScore == lastScore2.
// Used by the symmetry scenario after computing T(A, B) and T(B, A).
func (ctx *AlgorithmContext) bothTokenSortRatioScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("token sort ratio scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// TokenSetRatio step methods (plan 06-02)
//
// Token Set Ratio is parameter-free (no n, no α/β): the step grammar
// reverts to the Phase 2/3/4 score-step shape (no `with n …` suffix),
// mirroring TokenSortRatio from plan 06-01.
// ---------------------------------------------------------------------------

// iComputeTheTokenSetRatioScoreBetween computes
// TokenSetRatioScore(a, b) and stores the result in lastScore.
func (ctx *AlgorithmContext) iComputeTheTokenSetRatioScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.TokenSetRatioScore(a, b)
	return nil
}

// iComputeTheSecondTokenSetRatioScoreBetween computes
// TokenSetRatioScore(a, b) and stores the result in lastScore2. Used
// by the symmetry scenario to capture a second score for
// T(A, B) == T(B, A).
func (ctx *AlgorithmContext) iComputeTheSecondTokenSetRatioScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.TokenSetRatioScore(a, b)
	return nil
}

// bothTokenSetRatioScoresShouldBeEqual asserts lastScore == lastScore2.
// Used by the symmetry scenario after computing T(A, B) and T(B, A).
func (ctx *AlgorithmContext) bothTokenSetRatioScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("token set ratio scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// bothTverskyScoresShouldBeEqual asserts lastScore == lastScore2.
// Used by the parameter-swap symmetry scenario after computing
// T(a, b, α, β) and T(b, a, β, α) — the algebraic identity from
// Tversky 1977 §2 that holds bit-for-bit.
func (ctx *AlgorithmContext) bothTverskyScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("tversky scores not equal: %f != %f (parameter-swap symmetry violated — T(a,b,α,β) should equal T(b,a,β,α))",
			ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// PartialRatio step methods (plan 06-03; revised in plan 08.5-03)
//
// Partial Ratio is parameter-free (no n, no α/β). Per Phase 8.5 Q5
// LOCKED (plan 08.5-03), PartialRatio ships a single byte-path surface
// (PartialRatioScore — dispatched); the former rune-path step methods
// were removed in lockstep with the deletion of the rune-variant.
// ---------------------------------------------------------------------------

// iComputeThePartialRatioScoreBetween computes PartialRatioScore(a, b)
// (byte path) and stores the result in lastScore.
func (ctx *AlgorithmContext) iComputeThePartialRatioScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.PartialRatioScore(a, b)
	return nil
}

// iComputeTheSecondPartialRatioScoreBetween computes
// PartialRatioScore(a, b) and stores the result in lastScore2. Used
// by the symmetry scenario to capture a second score for
// PR(A, B) == PR(B, A).
func (ctx *AlgorithmContext) iComputeTheSecondPartialRatioScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.PartialRatioScore(a, b)
	return nil
}

// bothPartialRatioScoresShouldBeEqual asserts lastScore == lastScore2.
// Used by the symmetry scenario after computing PR(A, B) and PR(B, A).
func (ctx *AlgorithmContext) bothPartialRatioScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("partial ratio scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// TokenJaccard step methods (plan 06-04)
//
// TokenJaccard is parameter-free (no n, no α/β): the step grammar
// reverts to the Phase 2/3/4 score-step shape (no `with n …` suffix),
// mirroring TokenSortRatio from plan 06-01 / TokenSetRatio from plan
// 06-02 / PartialRatio from plan 06-03. Only one surface ships (no
// rune-path variant — Tokenise is UTF-8-aware so the rune semantic is
// preserved at the tokenisation layer; same convention as TokenSortRatio
// and TokenSetRatio).
// ---------------------------------------------------------------------------

// iComputeTheTokenJaccardScoreBetween computes
// TokenJaccardScore(a, b) and stores the result in lastScore.
func (ctx *AlgorithmContext) iComputeTheTokenJaccardScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.TokenJaccardScore(a, b)
	return nil
}

// iComputeTheSecondTokenJaccardScoreBetween computes
// TokenJaccardScore(a, b) and stores the result in lastScore2. Used by
// the symmetry scenario to capture a second score for
// T(A, B) == T(B, A).
func (ctx *AlgorithmContext) iComputeTheSecondTokenJaccardScoreBetween(a, b string) error {
	ctx.lastScore2 = fuzzymatch.TokenJaccardScore(a, b)
	return nil
}

// bothTokenJaccardScoresShouldBeEqual asserts lastScore == lastScore2.
// Used by the symmetry scenario after computing T(A, B) and T(B, A).
func (ctx *AlgorithmContext) bothTokenJaccardScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("token jaccard scores not equal: %f != %f", ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Monge-Elkan step methods (plan 06-05; Phase 8.5 Q3 rename applied)
//
// Monge-Elkan is the only Phase 6 algorithm that takes a pluggable
// INNER metric (specified as an AlgoID string). The step grammar adds
// a `with inner Algo<Name>` suffix; the step body resolves the inner
// AlgoID by switching on the matched name. Two surfaces ship (post
// Phase 8.5 Q3 rename — symmetric-by-default):
//   - MongeElkanScore            — symmetric default (mean of two directions)
//   - MongeElkanScoreAsymmetric  — directional (v0.x MongeElkanScore)
//
// The Gherkin step language is preserved:
//   - "MongeElkan score"           → MongeElkanScoreAsymmetric (directional)
//   - "MongeElkanSymmetric score"  → MongeElkanScore (symmetric default)
//
// The asymmetry direction-sensitivity scenario uses a dedicated "two
// scores should differ by more than X" step (mirrors Tversky's
// asymmetry gate). The panic-on-non-permitted-inner scenarios use a
// dedicated panic-capture step.
// ---------------------------------------------------------------------------

// algoIDByName resolves an inner-metric AlgoID name (without the
// "Algo" prefix) to the corresponding fuzzymatch.AlgoID constant.
// Returns -1 (out-of-range) for unknown names so the caller's panic
// path fires.
//
// The high cyclomatic complexity of the switch is intentional: one
// case per AlgoID, mirroring algoid.go's String() method. Adding an
// AlgoID requires adding a case here AND in algoid.go's String()
// AND in permittedMongeElkanInner (if it's a permitted inner) — the
// algorithm-correctness reviewer enforces this triad. This is the
// canonical Go idiom for a stringly-typed enum reverse-lookup and
// gocyclo's threshold does not apply to the pattern.
func algoIDByName(name string) fuzzymatch.AlgoID { //nolint:gocyclo // one switch case per AlgoID is intentional — see godoc above

	switch name {
	case "Levenshtein":
		return fuzzymatch.AlgoLevenshtein
	case "DamerauLevenshteinOSA":
		return fuzzymatch.AlgoDamerauLevenshteinOSA
	case "DamerauLevenshteinFull":
		return fuzzymatch.AlgoDamerauLevenshteinFull
	case "Hamming":
		return fuzzymatch.AlgoHamming
	case "Jaro":
		return fuzzymatch.AlgoJaro
	case "JaroWinkler":
		return fuzzymatch.AlgoJaroWinkler
	case "Strcmp95":
		return fuzzymatch.AlgoStrcmp95
	case "SmithWatermanGotoh":
		return fuzzymatch.AlgoSmithWatermanGotoh
	case "LCSStr":
		return fuzzymatch.AlgoLCSStr
	case "QGramJaccard":
		return fuzzymatch.AlgoQGramJaccard
	case "SorensenDice":
		return fuzzymatch.AlgoSorensenDice
	case "Cosine":
		return fuzzymatch.AlgoCosine
	case "Tversky":
		return fuzzymatch.AlgoTversky
	case "MongeElkan":
		return fuzzymatch.AlgoMongeElkan
	case "TokenSortRatio":
		return fuzzymatch.AlgoTokenSortRatio
	case "TokenSetRatio":
		return fuzzymatch.AlgoTokenSetRatio
	case "PartialRatio":
		return fuzzymatch.AlgoPartialRatio
	case "TokenJaccard":
		return fuzzymatch.AlgoTokenJaccard
	case "Soundex":
		return fuzzymatch.AlgoSoundex
	case "DoubleMetaphone":
		return fuzzymatch.AlgoDoubleMetaphone
	case "NYSIIS":
		return fuzzymatch.AlgoNYSIIS
	case "MRA":
		return fuzzymatch.AlgoMRA
	case "RatcliffObershelp":
		return fuzzymatch.AlgoRatcliffObershelp
	default:
		return fuzzymatch.AlgoID(-1) // out-of-range; caller's panic path will fire
	}
}

// iComputeTheMongeElkanScoreBetweenWithInner computes
// MongeElkanScoreAsymmetric(a, b, inner) (directional surface) and
// stores the result in lastScore. Phase 8.5 Q3: the Gherkin step name
// "MongeElkan score" maps to the directional surface.
func (ctx *AlgorithmContext) iComputeTheMongeElkanScoreBetweenWithInner(a, b, innerName string) error {
	inner := algoIDByName(innerName)
	ctx.lastScore = fuzzymatch.MongeElkanScoreAsymmetric(a, b, inner)
	return nil
}

// iComputeTheSecondMongeElkanScoreBetweenWithInner computes
// MongeElkanScoreAsymmetric(a, b, inner) and stores the result in
// lastScore2. Used by the asymmetry direction-sensitivity scenario
// (RV-ME4 vs RV-ME6 input swap with same inner) AND by the symmetric-
// default order-independence scenario.
func (ctx *AlgorithmContext) iComputeTheSecondMongeElkanScoreBetweenWithInner(a, b, innerName string) error {
	inner := algoIDByName(innerName)
	ctx.lastScore2 = fuzzymatch.MongeElkanScoreAsymmetric(a, b, inner)
	return nil
}

// iComputeTheMongeElkanSymmetricScoreBetweenWithInner computes
// MongeElkanScore(a, b, inner) (the symmetric default) and stores the
// result in lastScore. The arithmetic-mean variant; order-independent.
// Phase 8.5 Q3: the Gherkin step name "MongeElkanSymmetric score" maps
// to the symmetric default (the unsuffixed canonical surface).
func (ctx *AlgorithmContext) iComputeTheMongeElkanSymmetricScoreBetweenWithInner(a, b, innerName string) error {
	inner := algoIDByName(innerName)
	ctx.lastScore = fuzzymatch.MongeElkanScore(a, b, inner)
	return nil
}

// iComputeTheSecondMongeElkanSymmetricScoreBetweenWithInner computes
// MongeElkanScore(a, b, inner) (the symmetric default) and stores the
// result in lastScore2. Used by the symmetric-default order-
// independence scenario.
func (ctx *AlgorithmContext) iComputeTheSecondMongeElkanSymmetricScoreBetweenWithInner(a, b, innerName string) error {
	inner := algoIDByName(innerName)
	ctx.lastScore2 = fuzzymatch.MongeElkanScore(a, b, inner)
	return nil
}

// theTwoMongeElkanScoresShouldDifferByMoreThan asserts
// |lastScore − lastScore2| > threshold. The LOAD-BEARING asymmetry
// direction-sensitivity step: with the RV-ME4 vs RV-ME6 input-swap
// pair at AlgoLevenshtein inner, the actual difference is ≈ 0.5333;
// threshold 0.1 gates against silent direction-swap regressions while
// leaving IEEE-754 rounding headroom.
func (ctx *AlgorithmContext) theTwoMongeElkanScoresShouldDifferByMoreThan(threshold float64) error {
	delta := math.Abs(ctx.lastScore - ctx.lastScore2)
	if delta <= threshold {
		return fmt.Errorf("monge-elkan asymmetry gate FAILED: lastScore=%g, lastScore2=%g, |Δ|=%g; want > %g (the input swap with fixed inner should produce direction-sensitive scores per RV-ME6 KEYSTONE)",
			ctx.lastScore, ctx.lastScore2, delta, threshold)
	}
	return nil
}

// bothMongeElkanScoresShouldBeEqual asserts lastScore == lastScore2.
// Used by the symmetric-variant order-independence scenario after
// computing ME_sym(a, b, inner) and ME_sym(b, a, inner).
func (ctx *AlgorithmContext) bothMongeElkanScoresShouldBeEqual() error {
	if ctx.lastScore != ctx.lastScore2 {
		return fmt.Errorf("monge-elkan symmetric scores not equal: %g != %g (the symmetric variant must be order-independent by construction — sum of two terms swapped is the same sum)",
			ctx.lastScore, ctx.lastScore2)
	}
	return nil
}

// iAttemptToComputeTheMongeElkanScoreBetweenWithInner attempts to
// compute MongeElkanScoreAsymmetric(a, b, inner) and captures any panic
// into ctx.lastPanicMsg for assertion by theCallShouldPanicWith.
// Returns nil if the panic was captured; the panic-with-phrase
// assertion fires after the When step. Phase 8.5 Q3: the Gherkin
// "MongeElkan score" step maps to the directional surface.
func (ctx *AlgorithmContext) iAttemptToComputeTheMongeElkanScoreBetweenWithInner(a, b, innerName string) error {
	inner := algoIDByName(innerName)
	ctx.lastPanicMsg = ""
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); ok {
				ctx.lastPanicMsg = msg
			} else {
				ctx.lastPanicMsg = fmt.Sprintf("%v", r)
			}
		}
	}()
	_ = fuzzymatch.MongeElkanScoreAsymmetric(a, b, inner)
	return nil
}

// iComputeTheSoundexCodeOf computes SoundexCode(s) and stores the result
// in ctx.lastCode. Used by plan 07-01 Soundex BDD scenarios.
func (ctx *AlgorithmContext) iComputeTheSoundexCodeOf(s string) error {
	ctx.lastCode = fuzzymatch.SoundexCode(s)
	return nil
}

// iComputeTheSoundexScoreBetween computes SoundexScore(a, b) and stores
// the result in ctx.lastScore. Used by plan 07-01 Soundex BDD scenarios.
func (ctx *AlgorithmContext) iComputeTheSoundexScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.SoundexScore(a, b)
	return nil
}

// theCodeShouldBe asserts that ctx.lastCode equals the expected value.
// Shared step for Soundex, NYSIIS, and MRA code scenarios.
func (ctx *AlgorithmContext) theCodeShouldBe(want string) error {
	if ctx.lastCode != want {
		return fmt.Errorf("expected code %q, got %q", want, ctx.lastCode)
	}
	return nil
}

// iComputeTheDoubleMetaphoneKeysOf computes DoubleMetaphoneKeys(s) and stores
// the results in ctx.lastDMPrimary and ctx.lastDMSecondary. Used by plan
// 07-02 Double Metaphone BDD scenarios.
func (ctx *AlgorithmContext) iComputeTheDoubleMetaphoneKeysOf(s string) error {
	ctx.lastDMPrimary, ctx.lastDMSecondary = fuzzymatch.DoubleMetaphoneKeys(s)
	return nil
}

// iComputeTheDoubleMetaphoneScoreBetween computes DoubleMetaphoneScore(a, b)
// and stores the result in ctx.lastScore. Used by plan 07-02 BDD scenarios.
func (ctx *AlgorithmContext) iComputeTheDoubleMetaphoneScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.DoubleMetaphoneScore(a, b)
	return nil
}

// theKeysShouldBe asserts that ctx.lastDMPrimary and ctx.lastDMSecondary equal
// wantPrimary and wantSecondary respectively. Shared step for Double Metaphone
// key equality scenarios.
func (ctx *AlgorithmContext) theKeysShouldBe(wantPrimary, wantSecondary string) error {
	if ctx.lastDMPrimary != wantPrimary {
		return fmt.Errorf("primary key: expected %q, got %q", wantPrimary, ctx.lastDMPrimary)
	}
	if ctx.lastDMSecondary != wantSecondary {
		return fmt.Errorf("secondary key: expected %q, got %q", wantSecondary, ctx.lastDMSecondary)
	}
	return nil
}

// thePrimaryKeyShouldContain asserts that ctx.lastDMPrimary contains the given
// substring. Used for Romance/Spanish gate scenarios where we assert PXK is
// present in the primary key.
func (ctx *AlgorithmContext) thePrimaryKeyShouldContain(sub string) error {
	if !strings.Contains(ctx.lastDMPrimary, sub) {
		return fmt.Errorf("primary key %q does not contain %q", ctx.lastDMPrimary, sub)
	}
	return nil
}

// bothKeysShouldBeNonEmpty asserts that neither lastDMPrimary nor lastDMSecondary
// is empty. Used for Slavic and Chinese-origin gate scenarios.
func (ctx *AlgorithmContext) bothKeysShouldBeNonEmpty() error {
	if ctx.lastDMPrimary == "" {
		return fmt.Errorf("primary key is empty; expected non-empty")
	}
	if ctx.lastDMSecondary == "" {
		return fmt.Errorf("secondary key is empty; expected non-empty")
	}
	return nil
}

// iComputeTheNYSIISCodeOf computes NYSIISCode(s) and stores the result
// in ctx.lastCode. Used by plan 07-03 NYSIIS BDD scenarios. The shared
// `^the code should be "..."$` step (from plan 07-01) covers assertion.
func (ctx *AlgorithmContext) iComputeTheNYSIISCodeOf(s string) error {
	ctx.lastCode = fuzzymatch.NYSIISCode(s)
	return nil
}

// iComputeTheNYSIISScoreBetween computes NYSIISScore(a, b) and stores the
// result in ctx.lastScore. Used by plan 07-03 NYSIIS BDD scenarios.
func (ctx *AlgorithmContext) iComputeTheNYSIISScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.NYSIISScore(a, b)
	return nil
}

// iComputeTheMRACodeOf computes MRACode(s) and stores the result in
// ctx.lastCode. Used by plan 07-04 MRA BDD scenarios. The shared
// `^the code should be "..."$` step (from plan 07-01) covers assertion.
func (ctx *AlgorithmContext) iComputeTheMRACodeOf(s string) error {
	ctx.lastCode = fuzzymatch.MRACode(s)
	return nil
}

// iComputeTheMRAScoreBetween computes MRAScore(a, b) and stores the
// result in ctx.lastScore. Used by plan 07-04 MRA BDD scenarios. The
// standard `^the score should be exactly (...)$` step covers assertion.
func (ctx *AlgorithmContext) iComputeTheMRAScoreBetween(a, b string) error {
	ctx.lastScore = fuzzymatch.MRAScore(a, b)
	return nil
}

// iCompareWithMRA computes MRACompare(a, b) and stores the result in
// ctx.lastMRAMatched and ctx.lastMRASim. Both fields were declared in
// plan 07-01 for this exact purpose. The `^the MRA similarity should be (\d+)$`
// and `^the MRA match should be (true|false)$` steps cover assertion.
func (ctx *AlgorithmContext) iCompareWithMRA(a, b string) error {
	ctx.lastMRAMatched, ctx.lastMRASim = fuzzymatch.MRACompare(a, b)
	return nil
}

// theMRASimilarityShouldBe asserts that ctx.lastMRASim equals the expected
// raw 0-6 NBS similarity counter. Used by MRA BDD scenarios asserting the
// integer counter directly (e.g. Smith/Smyth → sim=5).
func (ctx *AlgorithmContext) theMRASimilarityShouldBe(want int) error {
	if ctx.lastMRASim != want {
		return fmt.Errorf("MRA similarity: got %d; want %d", ctx.lastMRASim, want)
	}
	return nil
}

// theMRAMatchShouldBe asserts that ctx.lastMRAMatched equals the expected
// boolean decision. Used by MRA BDD scenarios asserting the match decision.
func (ctx *AlgorithmContext) theMRAMatchShouldBe(wantStr string) error {
	want := wantStr == "true"
	if ctx.lastMRAMatched != want {
		return fmt.Errorf("MRA match: got %v; want %v", ctx.lastMRAMatched, want)
	}
	return nil
}

// theCallShouldPanicWith asserts that the previous attempt step
// captured a panic whose message CONTAINS the given phrase. Used by
// the panic-on-non-permitted-inner scenarios.
func (ctx *AlgorithmContext) theCallShouldPanicWith(phrase string) error {
	if ctx.lastPanicMsg == "" {
		return fmt.Errorf("expected a panic but none was captured")
	}
	if !strings.Contains(ctx.lastPanicMsg, phrase) {
		return fmt.Errorf("panic message %q does not contain phrase %q", ctx.lastPanicMsg, phrase)
	}
	return nil
}

// InitializeScenario wires step definitions into the godog suite. Each call
// creates a fresh AlgorithmContext bound to the scenario, ensuring per-scenario
// isolation. Wave 2 plans append their algorithm's step regexes here.
//
// Step regexes use the godog-standard pattern: literal text with capture
// groups for variable parts. String captures use `([^"]*)` to exclude the
// surrounding quotes; numeric captures use `(\d+\.?\d*)` which accepts both
// integer-form (`0`, `1`) and decimal-form (`0.0`, `0.9444`) scores. The
// fractional part is optional so feature authors can write
// `the score should be exactly 0` as well as `... 0.0` (IN-03 closure).
func InitializeScenario(ctx *godog.ScenarioContext) {
	a := &AlgorithmContext{}

	// Levenshtein step definitions.
	ctx.Step(
		`^I compute the Levenshtein score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheLevenshteinScoreBetween,
	)
	ctx.Step(
		`^I compute the second Levenshtein score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondLevenshteinScoreBetween,
	)
	ctx.Step(
		`^the score should be approximately (\d+\.?\d*) within (\d+\.?\d*)$`,
		a.theScoreShouldBeApproximately,
	)
	ctx.Step(
		`^the score should be exactly (\d+\.?\d*)$`,
		a.theScoreShouldBeExactly,
	)
	ctx.Step(
		`^both Levenshtein scores should be equal$`,
		a.bothLevenshteinScoresShouldBeEqual,
	)

	// Hamming step definitions (plan 02-02).
	ctx.Step(
		`^I compute the Hamming score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheHammingScoreBetween,
	)
	ctx.Step(
		`^I compute the second Hamming score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondHammingScoreBetween,
	)
	ctx.Step(
		`^I compute the Hamming distance between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheHammingDistanceBetween,
	)
	ctx.Step(
		`^both Hamming scores should be equal$`,
		a.bothHammingScoresShouldBeEqual,
	)
	ctx.Step(
		`^the distance should be (\d+)$`,
		a.theDistanceShouldBe,
	)

	// Jaro step definitions (plan 02-03).
	ctx.Step(
		`^I compute the Jaro score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheJaroScoreBetween,
	)
	ctx.Step(
		`^I compute the second Jaro score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondJaroScoreBetween,
	)
	ctx.Step(
		`^both Jaro scores should be equal$`,
		a.bothJaroScoresShouldBeEqual,
	)

	// Jaro-Winkler step definitions (plan 02-04).
	ctx.Step(
		`^I compute the JaroWinkler score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheJaroWinklerScoreBetween,
	)
	ctx.Step(
		`^I compute the second JaroWinkler score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondJaroWinklerScoreBetween,
	)
	ctx.Step(
		`^both JaroWinkler scores should be equal$`,
		a.bothJaroWinklerScoresShouldBeEqual,
	)
	ctx.Step(
		`^both JaroWinkler and Jaro scores should be equal$`,
		a.bothJaroWinklerAndJaroScoresShouldBeEqual,
	)

	// Damerau-Levenshtein OSA step definitions (plan 02-05).
	ctx.Step(
		`^I compute the DamerauLevenshteinOSA score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheDamerauLevenshteinOSAScoreBetween,
	)
	ctx.Step(
		`^I compute the second DamerauLevenshteinOSA score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondDamerauLevenshteinOSAScoreBetween,
	)
	ctx.Step(
		`^I compute the DamerauLevenshteinOSA distance between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheDamerauLevenshteinOSADistanceBetween,
	)
	ctx.Step(
		`^both DamerauLevenshteinOSA scores should be equal$`,
		a.bothDamerauLevenshteinOSAScoresShouldBeEqual,
	)

	// Damerau-Levenshtein Full step definitions (plan 02-06).
	ctx.Step(
		`^I compute the DamerauLevenshteinFull score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheDamerauLevenshteinFullScoreBetween,
	)
	ctx.Step(
		`^I compute the second DamerauLevenshteinFull score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondDamerauLevenshteinFullScoreBetween,
	)
	ctx.Step(
		`^I compute the DamerauLevenshteinFull distance between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheDamerauLevenshteinFullDistanceBetween,
	)
	ctx.Step(
		`^both DamerauLevenshteinFull scores should be equal$`,
		a.bothDamerauLevenshteinFullScoresShouldBeEqual,
	)

	// Smith-Waterman-Gotoh step definitions (plan 03-01).
	ctx.Step(
		`^I compute the SmithWatermanGotoh score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSmithWatermanGotohScoreBetween,
	)
	ctx.Step(
		`^I compute the second SmithWatermanGotoh score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondSmithWatermanGotohScoreBetween,
	)
	ctx.Step(
		`^both SmithWatermanGotoh scores should be equal$`,
		a.bothSmithWatermanGotohScoresShouldBeEqual,
	)

	// Strcmp95 step definitions (plan 04-01).
	ctx.Step(
		`^I compute the Strcmp95 score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheStrcmp95ScoreBetween,
	)
	ctx.Step(
		`^I compute the second Strcmp95 score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondStrcmp95ScoreBetween,
	)
	ctx.Step(
		`^both Strcmp95 scores should be equal$`,
		a.bothStrcmp95ScoresShouldBeEqual,
	)

	// LCSStr step definitions (plan 04-02).
	ctx.Step(
		`^I compute the LCSStr score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheLCSStrScoreBetween,
	)
	ctx.Step(
		`^I compute the second LCSStr score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondLCSStrScoreBetween,
	)
	ctx.Step(
		`^both LCSStr scores should be equal$`,
		a.bothLCSStrScoresShouldBeEqual,
	)

	// Ratcliff-Obershelp step definitions (plan 04-03). NO "second" / "equal"
	// steps — the symmetry scenario is OMITTED per OQ-1 (RO is asymmetric
	// by design). The autojunk-sensitive scenario uses a dedicated step that
	// references 205-char Go constants rather than embedding the long inputs
	// in the Gherkin Examples table.
	ctx.Step(
		`^I compute the Ratcliff-Obershelp score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheRatcliffObershelpScoreBetween,
	)
	ctx.Step(
		`^I compute the Ratcliff-Obershelp score for the autojunk-sensitive pair$`,
		a.iComputeTheRatcliffObershelpScoreForTheAutojunkSensitivePair,
	)

	// Q-Gram Jaccard step definitions (plan 05-01). Adds the `with n <n>`
	// suffix to capture the q-gram size that the Phase 2/3/4 grammar does
	// not carry. Both byte and rune surfaces ship; the symmetry scenario
	// uses the second-score / both-equal pattern from earlier phases.
	ctx.Step(
		`^I compute the QGramJaccard score between "([^"]*)" and "([^"]*)" with n (\d+)$`,
		a.iComputeTheQGramJaccardScoreBetweenWithN,
	)
	ctx.Step(
		`^I compute the second QGramJaccard score between "([^"]*)" and "([^"]*)" with n (\d+)$`,
		a.iComputeTheSecondQGramJaccardScoreBetweenWithN,
	)
	ctx.Step(
		`^I compute the QGramJaccardRunes score between "([^"]*)" and "([^"]*)" with n (\d+)$`,
		a.iComputeTheQGramJaccardRunesScoreBetweenWithN,
	)
	ctx.Step(
		`^both QGramJaccard scores should be equal$`,
		a.bothQGramJaccardScoresShouldBeEqual,
	)

	// Sørensen-Dice step definitions (plan 05-02). Same `with n <n>`
	// shape as plan 05-01's QGramJaccard. Both byte and rune surfaces
	// ship; the symmetry scenario uses the second-score / both-equal
	// pattern from earlier phases.
	ctx.Step(
		`^I compute the SorensenDice score between "([^"]*)" and "([^"]*)" with n (\d+)$`,
		a.iComputeTheSorensenDiceScoreBetweenWithN,
	)
	ctx.Step(
		`^I compute the second SorensenDice score between "([^"]*)" and "([^"]*)" with n (\d+)$`,
		a.iComputeTheSecondSorensenDiceScoreBetweenWithN,
	)
	ctx.Step(
		`^I compute the SorensenDiceRunes score between "([^"]*)" and "([^"]*)" with n (\d+)$`,
		a.iComputeTheSorensenDiceRunesScoreBetweenWithN,
	)
	ctx.Step(
		`^both SorensenDice scores should be equal$`,
		a.bothSorensenDiceScoresShouldBeEqual,
	)

	// Cosine step definitions (plan 05-03). Same `with n <n>` shape
	// as plan 05-01's QGramJaccard / plan 05-02's SorensenDice. Both
	// byte and rune surfaces ship; the symmetry scenario uses the
	// second-score / both-equal pattern from earlier phases. The
	// existing approximately-step regex `(\d+\.?\d*)` accepts the
	// 17-digit IEEE-754 form used by the high-precision examples in
	// cosine.feature (IN-03 closure carried forward).
	ctx.Step(
		`^I compute the Cosine score between "([^"]*)" and "([^"]*)" with n (\d+)$`,
		a.iComputeTheCosineScoreBetweenWithN,
	)
	ctx.Step(
		`^I compute the second Cosine score between "([^"]*)" and "([^"]*)" with n (\d+)$`,
		a.iComputeTheSecondCosineScoreBetweenWithN,
	)
	ctx.Step(
		`^I compute the CosineRunes score between "([^"]*)" and "([^"]*)" with n (\d+)$`,
		a.iComputeTheCosineRunesScoreBetweenWithN,
	)
	ctx.Step(
		`^both Cosine scores should be equal$`,
		a.bothCosineScoresShouldBeEqual,
	)

	// Tversky step definitions (plan 05-04). Adds the `alpha <alpha>
	// beta <beta>` suffix to the q-gram-tier `with n <n>` shape —
	// Tversky is the only q-gram algorithm that ships an asymmetric
	// (α/β) surface. The `differ by more than` step is the LOAD-BEARING
	// asymmetry direction-sensitivity gate at the BDD layer; the
	// `both equal` step is reused by the parameter-swap symmetry
	// scenario. The float captures use `(\d+\.?\d*)` (same shape as
	// the existing approximately-step regex) — Tversky requires α >= 0
	// and β >= 0, so unsigned floats suffice for the BDD grammar
	// (the panic-on-negative-α/β contract is unit-tested separately).
	ctx.Step(
		`^I compute the Tversky score between "([^"]*)" and "([^"]*)" with n (\d+) alpha (\d+\.?\d*) beta (\d+\.?\d*)$`,
		a.iComputeTheTverskyScoreBetweenWithNAlphaBeta,
	)
	ctx.Step(
		`^I compute the second Tversky score between "([^"]*)" and "([^"]*)" with n (\d+) alpha (\d+\.?\d*) beta (\d+\.?\d*)$`,
		a.iComputeTheSecondTverskyScoreBetweenWithNAlphaBeta,
	)
	ctx.Step(
		`^I compute the TverskyRunes score between "([^"]*)" and "([^"]*)" with n (\d+) alpha (\d+\.?\d*) beta (\d+\.?\d*)$`,
		a.iComputeTheTverskyRunesScoreBetweenWithNAlphaBeta,
	)
	ctx.Step(
		`^the two Tversky scores should differ by more than (\d+\.?\d*)$`,
		a.theTwoTverskyScoresShouldDifferByMoreThan,
	)
	ctx.Step(
		`^both Tversky scores should be equal$`,
		a.bothTverskyScoresShouldBeEqual,
	)

	// TokenSortRatio step definitions (plan 06-01). Parameter-free shape
	// (no `with n …` suffix) — Token Sort Ratio takes only (a, b string)
	// per CONTEXT.md §6 LOCKED. Both the score, second-score, and
	// both-equal helpers mirror the Levenshtein/Jaro Phase 2/3/4 pattern.
	ctx.Step(
		`^I compute the TokenSortRatio score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheTokenSortRatioScoreBetween,
	)
	ctx.Step(
		`^I compute the second TokenSortRatio score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondTokenSortRatioScoreBetween,
	)
	ctx.Step(
		`^both TokenSortRatio scores should be equal$`,
		a.bothTokenSortRatioScoresShouldBeEqual,
	)

	// TokenSetRatio step definitions (plan 06-02). Parameter-free shape
	// (no `with n …` suffix) — Token Set Ratio takes only (a, b string)
	// per CONTEXT.md §6 LOCKED. Both the score, second-score, and
	// both-equal helpers mirror the TokenSortRatio pattern from plan
	// 06-01.
	ctx.Step(
		`^I compute the TokenSetRatio score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheTokenSetRatioScoreBetween,
	)
	ctx.Step(
		`^I compute the second TokenSetRatio score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondTokenSetRatioScoreBetween,
	)
	ctx.Step(
		`^both TokenSetRatio scores should be equal$`,
		a.bothTokenSetRatioScoresShouldBeEqual,
	)

	// PartialRatio step definitions (plan 06-03; revised in plan
	// 08.5-03). Parameter-free shape (no `with n …` suffix). Per
	// Phase 8.5 Q5 LOCKED, PartialRatio ships a single byte-path
	// surface; the former PartialRatioRunes step verbs were removed
	// in lockstep with the deletion of the rune-variant.
	ctx.Step(
		`^I compute the PartialRatio score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeThePartialRatioScoreBetween,
	)
	ctx.Step(
		`^I compute the second PartialRatio score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondPartialRatioScoreBetween,
	)
	ctx.Step(
		`^both PartialRatio scores should be equal$`,
		a.bothPartialRatioScoresShouldBeEqual,
	)

	// TokenJaccard step definitions (plan 06-04). Parameter-free shape
	// (no `with n …` suffix) — TokenJaccard takes only (a, b string)
	// per CONTEXT.md §6 LOCKED. Both the score, second-score, and
	// both-equal helpers mirror the TokenSortRatio / TokenSetRatio
	// pattern from plans 06-01 / 06-02. No rune-path variant — Tokenise
	// is UTF-8-aware so the rune semantic is preserved at the
	// tokenisation layer.
	ctx.Step(
		`^I compute the TokenJaccard score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheTokenJaccardScoreBetween,
	)
	ctx.Step(
		`^I compute the second TokenJaccard score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSecondTokenJaccardScoreBetween,
	)
	ctx.Step(
		`^both TokenJaccard scores should be equal$`,
		a.bothTokenJaccardScoresShouldBeEqual,
	)

	// Monge-Elkan step definitions (plan 06-05; Phase 8.5 Q3 rename).
	// Parameter-rich pattern with `with inner Algo<Name>` suffix
	// capturing the inner-metric AlgoID name (mirrors Tversky's
	// `with n <n> alpha <α> beta <β>` parameter-rich grammar). Two
	// surfaces ship (post Phase 8.5 Q3 — symmetric-by-default):
	//   - MongeElkan           → directional (MongeElkanScoreAsymmetric)
	//   - MongeElkanSymmetric  → symmetric default (MongeElkanScore)
	// The asymmetry direction-sensitivity scenario uses the dedicated
	// "differ by more than X" step; the symmetric-default order-
	// independence scenario uses "both equal". The panic-on-non-
	// permitted-inner scenarios use the "attempt to compute" + "should
	// panic with" pair.
	ctx.Step(
		`^I compute the MongeElkan score between "([^"]*)" and "([^"]*)" with inner Algo([A-Za-z0-9]+)$`,
		a.iComputeTheMongeElkanScoreBetweenWithInner,
	)
	ctx.Step(
		`^I compute the second MongeElkan score between "([^"]*)" and "([^"]*)" with inner Algo([A-Za-z0-9]+)$`,
		a.iComputeTheSecondMongeElkanScoreBetweenWithInner,
	)
	ctx.Step(
		`^I compute the MongeElkanSymmetric score between "([^"]*)" and "([^"]*)" with inner Algo([A-Za-z0-9]+)$`,
		a.iComputeTheMongeElkanSymmetricScoreBetweenWithInner,
	)
	ctx.Step(
		`^I compute the second MongeElkanSymmetric score between "([^"]*)" and "([^"]*)" with inner Algo([A-Za-z0-9]+)$`,
		a.iComputeTheSecondMongeElkanSymmetricScoreBetweenWithInner,
	)
	ctx.Step(
		`^the two MongeElkan scores should differ by more than (\d+\.?\d*)$`,
		a.theTwoMongeElkanScoresShouldDifferByMoreThan,
	)
	ctx.Step(
		`^both MongeElkan scores should be equal$`,
		a.bothMongeElkanScoresShouldBeEqual,
	)
	ctx.Step(
		`^I attempt to compute the MongeElkan score between "([^"]*)" and "([^"]*)" with inner Algo([A-Za-z0-9]+)$`,
		a.iAttemptToComputeTheMongeElkanScoreBetweenWithInner,
	)
	ctx.Step(
		`^the call should panic with "([^"]*)"$`,
		a.theCallShouldPanicWith,
	)

	// Soundex step definitions (plan 07-01). Parameter-free shape (no `with
	// n ...` suffix). The code step writes to ctx.lastCode and shares the
	// `^the code should be "..."$` assertion step with NYSIIS and MRA
	// (plans 07-03 and 07-04). The score step uses the standard lastScore
	// field and theScoreShouldBeExactly assertion.
	ctx.Step(
		`^I compute the Soundex code of "([^"]*)"$`,
		a.iComputeTheSoundexCodeOf,
	)
	ctx.Step(
		`^I compute the Soundex score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheSoundexScoreBetween,
	)
	ctx.Step(
		`^the code should be "([^"]*)"$`,
		a.theCodeShouldBe,
	)

	// Double Metaphone step definitions (plan 07-02). Keys step writes to
	// ctx.lastDMPrimary + ctx.lastDMSecondary; score step uses ctx.lastScore.
	// The new shared `^the keys should be "..." and "..."$` step asserts both
	// keys in one step.
	ctx.Step(
		`^I compute the Double Metaphone keys of "([^"]*)"$`,
		a.iComputeTheDoubleMetaphoneKeysOf,
	)
	ctx.Step(
		`^I compute the Double Metaphone score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheDoubleMetaphoneScoreBetween,
	)
	ctx.Step(
		`^the keys should be "([^"]*)" and "([^"]*)"$`,
		a.theKeysShouldBe,
	)
	ctx.Step(
		`^the primary key should contain "([^"]*)"$`,
		a.thePrimaryKeyShouldContain,
	)
	ctx.Step(
		`^both keys should be non-empty$`,
		a.bothKeysShouldBeNonEmpty,
	)

	// NYSIIS step definitions (plan 07-03). Code step writes to ctx.lastCode;
	// the shared `^the code should be "..."$` assertion step from plan 07-01
	// covers assertion. Score step uses standard lastScore + theScoreShouldBeExactly.
	ctx.Step(
		`^I compute the NYSIIS code of "([^"]*)"$`,
		a.iComputeTheNYSIISCodeOf,
	)
	ctx.Step(
		`^I compute the NYSIIS score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheNYSIISScoreBetween,
	)

	// MRA step definitions (plan 07-04). Three surfaces: MRACode step writes
	// to ctx.lastCode; MRAScore step uses ctx.lastScore; MRACompare step
	// writes to ctx.lastMRAMatched + ctx.lastMRASim.
	// The shared `^the code should be "..."$` assertion from plan 07-01 covers
	// MRACode assertion. The shared `^the score should be exactly (...)$`
	// assertion from plan 02-01 covers MRAScore assertion.
	ctx.Step(
		`^I compute the MRA code of "([^"]*)"$`,
		a.iComputeTheMRACodeOf,
	)
	ctx.Step(
		`^I compute the MRA score between "([^"]*)" and "([^"]*)"$`,
		a.iComputeTheMRAScoreBetween,
	)
	ctx.Step(
		`^I compare with MRA "([^"]*)" and "([^"]*)"$`,
		a.iCompareWithMRA,
	)
	ctx.Step(
		`^the MRA similarity should be (\d+)$`,
		a.theMRASimilarityShouldBe,
	)
	ctx.Step(
		`^the MRA match should be (true|false)$`,
		a.theMRAMatchShouldBe,
	)

	// Phase 8 — composite Scorer steps (plan 08-04). Registered via a
	// dedicated InitScorerSteps function in scorer_steps.go so the
	// ScorerContext lives in its own type (separate from the
	// algorithm-focused AlgorithmContext). All Scorer scenarios live
	// under the @scorer Gherkin tag in features/scorer.feature.
	InitScorerSteps(ctx)

	// Phase 8.5 Plan 13 — Validate steps. Registered via a dedicated
	// InitValidateSteps function in validate_steps.go so the
	// ValidateContext lives in its own type (separate from
	// AlgorithmContext and ScorerContext). All Validate scenarios
	// live under the @validate Gherkin tag in features/validate.feature.
	InitValidateSteps(ctx)

	// Phase 8.5 Plan 17b — Gap 3 Normalisation steps. Registered via a
	// dedicated InitNormalisationSteps function in
	// normalisation_steps.go so the NormalisationContext lives in its
	// own type. All Normalise scenarios live under the @normalisation
	// Gherkin tag in features/normalisation.feature.
	InitNormalisationSteps(ctx)

	// Phase 8.5 Plan 17b — Gap 3 Determinism steps. Registered via a
	// dedicated InitDeterminismSteps function in determinism_steps.go
	// so the DeterminismContext lives in its own type. All
	// determinism scenarios live under the @determinism Gherkin tag
	// in features/determinism.feature.
	InitDeterminismSteps(ctx)

	// Phase 9 — collection-scan + suppression steps (plans 09-01..09-07).
	// Registered via a dedicated InitScanSteps function in
	// scan_steps.go so the ScanContext lives in its own type (separate
	// from AlgorithmContext, ScorerContext, ValidateContext,
	// NormalisationContext, and DeterminismContext). All scan
	// scenarios live under the @scan tag in features/scan.feature;
	// all suppression scenarios live under the @suppression tag in
	// features/suppression.feature.
	InitScanSteps(ctx)

	// Phase 10 — one-to-many Extract / ExtractOne search-surface steps
	// (plan 10-05). Registered via a dedicated InitExtractSteps
	// function in extract_steps.go so the ExtractContext lives in its
	// own type. All Extract scenarios live under the @extract tag in
	// features/extract.feature. goleak.VerifyTestMain in
	// tests/bdd/bdd_test.go gates the pure-function invariant — any
	// regression that introduces goroutines fails the BDD suite.
	InitExtractSteps(ctx)
}
