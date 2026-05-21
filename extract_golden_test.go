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

// extract_golden_test.go pins the byte-form output of the Phase 10
// one-to-many search surface (fuzzymatch.Extract) across the five-
// platform CI matrix (linux/amd64, linux/arm64, darwin/amd64,
// darwin/arm64, windows/amd64). It is the load-bearing cross-platform
// float-determinism gate for Phase 10 per 10-CONTEXT.md §6 and
// completes the EXTRACT-04 / DET-05 requirements.
//
// The golden file joins the existing inventory (algorithms.json,
// scorer-default.json, scan-default.json, normalisation.json,
// phonetic-codes.json) bringing the cross-platform golden corpus to
// six files. The schema follows the LOCKED canonical-form contract
// from golden_canonical.go (json.MarshalIndent with two-space indent,
// single trailing LF, no BOM, UTF-8).
//
// `scores` map keys in the JSON are AlgoID.String() values (e.g.
// "Levenshtein", "JaroWinkler", NOT integer enum values) per the same
// convention used by testdata/golden/scorer-default.json and
// testdata/golden/scan-default.json. The public-API Hit.Scores returns
// map[AlgoID]float64; the conversion to map[string]float64 happens at
// golden-construction time so the on-disk JSON stays grep-able.
//
// `_metadata.generated_at` is INTENTIONALLY OMITTED — mirroring the
// scorer / scan / algorithms golden policy. A wall-clock timestamp
// would make every -update regen produce a different file even when
// the underlying scores are unchanged, breaking the byte-identical
// CI matrix gate.
//
// Run with -update to regenerate the golden file:
//
//	go test -run TestGolden_ExtractDefault -update ./...
//
// Re-running without -update MUST exit 0 on every CI platform. Any
// byte-level divergence (Scorer float drift, Extract sort regression,
// canonicalisation flip) fails CI on that platform per the
// determinism-reviewer gate.
//
// The TestGolden_ prefix is picked up automatically by
// `make verify-determinism` which runs `go test -run TestGolden_ ./...`.
// No Makefile edit is required (verified at 10-PATTERNS.md line 40 and
// Makefile:203-204).

package fuzzymatch_test

import (
	"path/filepath"
	"testing"

	"github.com/axonops/fuzzymatch"
)

// extractGoldenMetadata is the fixed-shape preamble of the
// extract-default.json envelope. NO generated_at field — see file
// header for rationale (cross-golden parity + byte-identical CI gate).
type extractGoldenMetadata struct {
	Phase     int    `json:"phase"`
	Signature string `json:"signature"`
}

// extractGoldenChoice mirrors fuzzymatch.Choice for JSON projection.
// Tag is `any` and serialises as the natural JSON type — string, number,
// bool, or null. omitempty drops the field when Tag is nil so the
// happy-path bare-Name corpus stays uncluttered.
type extractGoldenChoice struct {
	Name string `json:"name"`
	Tag  any    `json:"tag,omitempty"`
}

// extractGoldenHit mirrors fuzzymatch.Hit for JSON projection. Scores
// uses map[string]float64 keyed by AlgoID.String() so the on-disk form
// is grep-able; encoding/json sorts map keys alphabetically on marshal
// so the bytes are stable across runs. Score, Choice, Index appear
// in every hit; Scores is omitted entirely when nil (the default
// without WithBreakdown).
type extractGoldenHit struct {
	Score  float64             `json:"score"`
	Index  int                 `json:"index"`
	Choice extractGoldenChoice `json:"choice"`
	Scores map[string]float64  `json:"scores,omitempty"`
}

// extractGoldenConfig captures the human-readable configuration for an
// entry: which Scorer or AlgoID was selected, whether a Cutoff was
// explicitly set (and to what value), the Limit, and whether breakdown
// was requested. All fields use omitempty so the JSON shows only the
// configuration the entry actually applied.
//
// Cutoff is *float64 (pointer) so the JSON distinguishes "WithCutoff
// not invoked" (omitted entirely) from "WithCutoff(0.0) explicitly"
// (rendered as 0). This is the D-11 contextual-default vs explicit-zero
// disambiguator on the wire.
type extractGoldenConfig struct {
	ScorerName string   `json:"scorer_name,omitempty"`
	Algo       string   `json:"algo,omitempty"`
	Cutoff     *float64 `json:"cutoff,omitempty"`
	Limit      int      `json:"limit,omitempty"`
	Breakdown  bool     `json:"breakdown,omitempty"`
}

// extractGoldenEntry is one (description, config, query, choices, hits)
// tuple in testdata/golden/extract-default.json. Field names are part
// of the LOCKED JSON contract — renaming any field is a major-version-
// bump event per docs/requirements.md §11.2.
//
// Description is a short consumer-language summary of what behavioural
// shape the entry pins. It is intentionally NOT prefixed with decision
// tags (D-XX) or plan IDs — those are internal documentation and have
// no place in a consumer-facing fixture.
type extractGoldenEntry struct {
	Description string                `json:"description"`
	Config      extractGoldenConfig   `json:"config"`
	Query       string                `json:"query"`
	Choices     []extractGoldenChoice `json:"choices"`
	Hits        []extractGoldenHit    `json:"hits"`
}

// extractGoldenFile is the top-level JSON envelope: metadata then the
// deterministically-ordered slice of entries.
type extractGoldenFile struct {
	Metadata extractGoldenMetadata `json:"_metadata"`
	Entries  []extractGoldenEntry  `json:"entries"`
}

// scoresAsStringKeys converts a map[fuzzymatch.AlgoID]float64 (the
// public-API Hit.Scores shape) into a map[string]float64 keyed by
// AlgoID.String() so the on-disk JSON is grep-able. Returns nil when
// the input is nil so omitempty drops the field from the envelope on
// non-breakdown entries.
func scoresAsStringKeys(m map[fuzzymatch.AlgoID]float64) map[string]float64 {
	if m == nil {
		return nil
	}
	out := make(map[string]float64, len(m))
	for id, score := range m {
		out[id.String()] = score
	}
	return out
}

// projectChoice converts a fuzzymatch.Choice into its JSON-friendly
// projection. Tag is round-tripped as-is; the consumer's JSON marshaller
// handles the natural-type rendering (string → string, int → number,
// etc.). nil Tag is omitted via omitempty so happy-path entries stay
// compact.
func projectChoice(c fuzzymatch.Choice) extractGoldenChoice {
	return extractGoldenChoice{
		Name: c.Name,
		Tag:  c.Tag,
	}
}

// projectHit converts a fuzzymatch.Hit into its JSON-friendly
// projection. The Scores map is keyed by AlgoID.String(); the typed-
// enum API surface is preserved at the consumer boundary.
func projectHit(h fuzzymatch.Hit) extractGoldenHit {
	return extractGoldenHit{
		Score:  h.Score,
		Index:  h.Index,
		Choice: projectChoice(h.Choice),
		Scores: scoresAsStringKeys(h.Scores),
	}
}

// projectChoices applies projectChoice across a slice. Always returns a
// non-nil slice (matching the no-nil-empty-slice convention used for
// JSON arrays in this corpus).
func projectChoices(choices []fuzzymatch.Choice) []extractGoldenChoice {
	out := make([]extractGoldenChoice, len(choices))
	for i, c := range choices {
		out[i] = projectChoice(c)
	}
	return out
}

// projectHits applies projectHit across a slice. Always returns a
// non-nil slice (matching the no-nil-empty-slice convention used for
// JSON arrays in this corpus).
func projectHits(hits []fuzzymatch.Hit) []extractGoldenHit {
	out := make([]extractGoldenHit, len(hits))
	for i, h := range hits {
		out[i] = projectHit(h)
	}
	return out
}

// ptrFloat64 returns a pointer to the supplied float64. Used to set
// the optional Cutoff field on extractGoldenConfig so the JSON
// distinguishes "WithCutoff not invoked" (nil → omitempty drops it)
// from "WithCutoff(t) explicitly" (non-nil → rendered).
func ptrFloat64(v float64) *float64 {
	return &v
}

// runExtractEntry executes fuzzymatch.Extract on (query, choices, opts)
// and assembles a fully-populated extractGoldenEntry tagged with the
// supplied description + config label. The opts slice is the
// authoritative source for what behaviour the entry exercises; the
// config struct is the human-readable summary, NOT a re-declaration of
// the option values (so a future option-rename does not require a
// silent fixture rewrite).
func runExtractEntry(
	t *testing.T,
	description string,
	cfg extractGoldenConfig,
	query string,
	choices []fuzzymatch.Choice,
	opts []fuzzymatch.ExtractOption,
) extractGoldenEntry {
	t.Helper()
	hits, err := fuzzymatch.Extract(query, choices, opts...)
	if err != nil {
		t.Fatalf("runExtractEntry(%q): %v", description, err)
	}
	return extractGoldenEntry{
		Description: description,
		Config:      cfg,
		Query:       query,
		Choices:     projectChoices(choices),
		Hits:        projectHits(hits),
	}
}

// buildExtractGolden assembles the canonical extract corpus pinned by
// TestGolden_ExtractDefault and TestGolden_ExtractDefault_Staging. The
// 12 entries cover 10-CONTEXT.md §6's mandatory behavioural shapes:
//
//  1. Identity                              — query==choice, score 1.0
//  2. One-of-many                           — top-N from a 3-choice corpus
//  3. Below-cutoff                          — empty non-nil result on no-match
//  4. Limit applied                         — truncation post-sort (top-N)
//  5. Tie-break                             — equal-Score sorted by Index asc
//  6. WithBreakdown — Scorer mode           — Hit.Scores populated (every algo)
//  7. WithBreakdown — Algo mode             — Hit.Scores has exactly one entry
//  8. Tag passthrough                       — Choice.Tag round-trips unchanged
//  9. Empty query                           — lenient scoring, no validation err
//
// 10. Cutoff inclusive boundary             — D-12 `>=` inclusive
// 11. Contextual cutoff — Scorer fallback   — uses Scorer.Threshold()
// 12. Contextual cutoff — Algo fallback     — uses 0.0 (return all)
//
// Additional discretionary entries pin edge behaviours that surfaced
// during golden generation:
//
// 13. Cutoff overrides Threshold            — D-10 explicit override
// 14. Duplicate Choice names                — D-15 both emitted with distinct Indices
//
// All entries use Scorers / inputs derived from established library
// helpers (DefaultScorer + AlgoLevenshtein) — no bespoke algorithm
// constants. The Scorer is constructed once at the top of the function;
// every entry reuses it where applicable.
func buildExtractGolden(t *testing.T) extractGoldenFile {
	t.Helper()
	defaultS := fuzzymatch.DefaultScorer()

	entries := make([]extractGoldenEntry, 0, 14)

	// Entry 1: Identity match. Pure identity-pair under AlgoLevenshtein —
	// score 1.0; the most basic shape every consumer expects to round-trip
	// cleanly.
	entries = append(entries, runExtractEntry(
		t,
		"Identity match",
		extractGoldenConfig{Algo: "Levenshtein"},
		"hello",
		[]fuzzymatch.Choice{{Name: "hello"}},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		},
	))

	// Entry 2: Top-N from a 3-choice corpus. DefaultScorer over a
	// mixed-similarity corpus; result sorted score-desc. The exact
	// hit ordering is pinned by the golden file at -update time.
	entries = append(entries, runExtractEntry(
		t,
		"Top-N from one query against many choices",
		extractGoldenConfig{ScorerName: "DefaultScorer"},
		"user_id",
		[]fuzzymatch.Choice{
			{Name: "userId"},
			{Name: "unrelated"},
			{Name: "USER_ID"},
		},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithScorer(defaultS),
		},
	))

	// Entry 3: All choices below the cutoff. Returns []Hit{} (non-nil
	// empty slice) per the documented contract. WithAlgorithmID +
	// dissimilar query/choice pairs + a near-1.0 cutoff guarantees
	// nothing passes.
	entries = append(entries, runExtractEntry(
		t,
		"Cutoff above all scores returns empty non-nil slice",
		extractGoldenConfig{Algo: "Levenshtein", Cutoff: ptrFloat64(0.99)},
		"zzzzzzzzz",
		[]fuzzymatch.Choice{
			{Name: "userId"},
			{Name: "completely-unrelated-xyz"},
		},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(0.99),
		},
	))

	// Entry 4: Limit applied post-sort. The corpus has multiple high-
	// scoring entries; WithLimit(2) caps the result at the top two.
	// Pins that the top hit is the exact match (NOT the first input
	// entry).
	entries = append(entries, runExtractEntry(
		t,
		"Limit truncates to top-N after sort",
		extractGoldenConfig{Algo: "Levenshtein", Limit: 2},
		"hello",
		[]fuzzymatch.Choice{
			{Name: "completely-different-aaa"},
			{Name: "hello"},
			{Name: "completely-different-bbb"},
			{Name: "hell"},
			{Name: "hellp"},
		},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithLimit(2),
		},
	))

	// Entry 5: Tie-break ordering — equal-Score hits sorted by ascending
	// Index. Two single-char choices both score 0.0 against the query;
	// the Index-ascending ordering puts "y" (Index 0) before "z"
	// (Index 1).
	entries = append(entries, runExtractEntry(
		t,
		"Equal scores ordered by ascending Index",
		extractGoldenConfig{Algo: "Levenshtein", Cutoff: ptrFloat64(0.0)},
		"x",
		[]fuzzymatch.Choice{
			{Name: "y"},
			{Name: "z"},
		},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(0.0),
		},
	))

	// Entry 6: WithBreakdown in Scorer mode. Hit.Scores carries one
	// entry per algorithm in DefaultScorer's composition (six entries).
	// The map keys are AlgoID.String() values.
	entries = append(entries, runExtractEntry(
		t,
		"WithBreakdown in Scorer mode populates Scores with all algorithms",
		extractGoldenConfig{ScorerName: "DefaultScorer", Breakdown: true},
		"hello",
		[]fuzzymatch.Choice{{Name: "hello"}},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithScorer(defaultS),
			fuzzymatch.WithBreakdown(),
		},
	))

	// Entry 7: WithBreakdown in Algo mode. Hit.Scores has exactly one
	// entry (the chosen AlgoID → its score).
	entries = append(entries, runExtractEntry(
		t,
		"WithBreakdown in Algo mode populates Scores with one entry",
		extractGoldenConfig{Algo: "Levenshtein", Breakdown: true},
		"hello",
		[]fuzzymatch.Choice{{Name: "hello"}},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithBreakdown(),
		},
	))

	// Entry 8: Tag passthrough. The Choice.Tag is opaque consumer
	// data that round-trips unchanged through Extract. Pin a numeric
	// Tag (the JSON-natural number rendering) so the on-disk form
	// confirms the no-stringification guarantee.
	entries = append(entries, runExtractEntry(
		t,
		"Tag values round-trip unchanged from Choice to Hit",
		extractGoldenConfig{Algo: "Levenshtein"},
		"x",
		[]fuzzymatch.Choice{{Name: "x", Tag: 42}},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		},
	))

	// Entry 9: Empty query — lenient scoring. Extract does not reject
	// an empty query; the algorithm's per-input empty-string rule
	// applies. AlgoLevenshtein returns 0.0 for one-empty.
	entries = append(entries, runExtractEntry(
		t,
		"Empty query is lenient — algorithm rule applies",
		extractGoldenConfig{Algo: "Levenshtein", Cutoff: ptrFloat64(0.0)},
		"",
		[]fuzzymatch.Choice{{Name: "hello"}},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(0.0),
		},
	))

	// Entry 10: Cutoff inclusive boundary. A pair whose score equals
	// the cutoff is INCLUDED (the comparison is `>=`). Identity-pair
	// + WithCutoff(1.0) pins this.
	entries = append(entries, runExtractEntry(
		t,
		"Hit exactly at the cutoff is included",
		extractGoldenConfig{Algo: "Levenshtein", Cutoff: ptrFloat64(1.0)},
		"hello",
		[]fuzzymatch.Choice{{Name: "hello"}},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(1.0),
		},
	))

	// Entry 11: Contextual cutoff — Scorer mode. WithCutoff is absent;
	// the effective cutoff falls back to Scorer.Threshold() (DefaultScorer
	// uses 0.85). Pins the resulting hit set.
	entries = append(entries, runExtractEntry(
		t,
		"Missing cutoff in Scorer mode falls back to Scorer threshold",
		extractGoldenConfig{ScorerName: "DefaultScorer"},
		"user_id",
		[]fuzzymatch.Choice{
			{Name: "user_id"},
			{Name: "userId"},
			{Name: "completely-unrelated"},
		},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithScorer(defaultS),
		},
	))

	// Entry 12: Contextual cutoff — Algo mode. WithCutoff is absent;
	// the effective cutoff falls back to 0.0 (return everything sorted).
	entries = append(entries, runExtractEntry(
		t,
		"Missing cutoff in Algo mode falls back to zero",
		extractGoldenConfig{Algo: "Levenshtein"},
		"hello",
		[]fuzzymatch.Choice{
			{Name: "hello"},
			{Name: "world"},
			{Name: "completely-unrelated"},
		},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		},
	))

	// Entry 13: Explicit cutoff overrides Scorer.Threshold. A high-
	// threshold Scorer (1.0) combined with a low explicit cutoff (0.0)
	// returns every choice — the explicit cutoff wins.
	entries = append(entries, runExtractEntry(
		t,
		"Explicit cutoff overrides the Scorer threshold",
		extractGoldenConfig{ScorerName: "DefaultScorer", Cutoff: ptrFloat64(0.0)},
		"hello",
		[]fuzzymatch.Choice{
			{Name: "hello"},
			{Name: "world"},
		},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithScorer(defaultS),
			fuzzymatch.WithCutoff(0.0),
		},
	))

	// Entry 14: Duplicate Choice names with distinct Tags. Both emit
	// as separate Hits with distinct Indices; the same-Name-different-
	// Tag use case (e.g. column "id" in two tables) is preserved.
	entries = append(entries, runExtractEntry(
		t,
		"Duplicate Choice names with distinct Tags both appear",
		extractGoldenConfig{Algo: "Levenshtein", Cutoff: ptrFloat64(0.0)},
		"id",
		[]fuzzymatch.Choice{
			{Name: "id", Tag: "users-table"},
			{Name: "id", Tag: "orders-table"},
		},
		[]fuzzymatch.ExtractOption{
			fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
			fuzzymatch.WithCutoff(0.0),
		},
	))

	return extractGoldenFile{
		Metadata: extractGoldenMetadata{
			Phase:     10,
			Signature: "ExtractDefault-2026-05-22",
		},
		Entries: entries,
	}
}

// TestGolden_ExtractDefault is the cross-platform float-determinism
// gate for the Phase 10 Extract surface. It constructs the canonical
// 14-entry corpus via buildExtractGolden, runs fuzzymatch.Extract on
// each configuration, and asserts the canonical-form JSON bytes match
// testdata/golden/extract-default.json exactly.
//
// Run with -update to regenerate the golden file:
//
//	go test -run TestGolden_ExtractDefault -update ./...
//
// Re-running without -update MUST exit 0 on every platform in the CI
// matrix. Any byte-level divergence (Scorer float drift, Extract sort
// regression, etc.) fails CI on that platform.
//
// The TestGolden_ prefix is picked up automatically by
// `make verify-determinism` (which runs `go test -run TestGolden_ ./...`).
// No Makefile edit is required.
func TestGolden_ExtractDefault(t *testing.T) {
	file := buildExtractGolden(t)
	assertGolden(t, "extract-default.json", file)
}

// TestGolden_ExtractDefault_Staging exercises the staging-file
// convention alongside the final fixture. The staging file lives under
// testdata/golden/_staging/extract.json and is the pre-merge form per
// the existing per-algorithm staging pattern (algorithms_golden_test.go
// Wave 2). For Plan 10-05 the staging file is byte-identical to the
// final fixture — the convention is preserved for forward compatibility
// with any future merge step that might split the corpus across
// multiple staging files.
func TestGolden_ExtractDefault_Staging(t *testing.T) {
	file := buildExtractGolden(t)
	path := filepath.Join("_staging", "extract.json")
	assertGolden(t, path, file)
}
