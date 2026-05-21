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

// Package main demonstrates the Phase 10 Extract / ExtractOne
// one-to-many search surface across four sections, each exercising a
// different combination of options:
//
//   - Section 1 — WithScorer + WithCutoff + WithLimit happy path
//     (composite Scorer mode; the most common shape).
//
//   - Section 2 — WithAlgorithmID single-algorithm mode (skip the
//     Scorer composition; cheaper per-pair cost; useful when a single
//     algorithm gives sufficient signal for the workload).
//
//   - Section 3 — WithBreakdown showing the per-algorithm Hit.Scores
//     map. Iteration order of the map is non-deterministic per Go
//     semantics, so this demo sorts the keys via fuzzymatch.AlgoIDs()
//     for deterministic stdout.
//
//   - Section 4 — ExtractOne happy path + no-match path. The
//     three-return arity (Hit, bool, error) is the load-bearing
//     ergonomic so consumers can distinguish "no match" from "config
//     invalid".
//
// The output is deterministic and byte-stable across runs and
// platforms: hits are sorted by (Score desc, Index asc) inside
// Extract, and the rendering below uses fixed-width columns + %.4f
// score formatting.
//
// # Security note — LOAD-BEARING DoS warning (verbatim from extract.go and docs/extract.md)
//
// Extract evaluates every choice; its worst-case time is O(|choices| · per-pair scoring cost). Consumers exposing Extract to untrusted input (e.g. as a search endpoint backend) MUST cap |choices| and the Scorer's algorithm cardinality before calling Extract, AND should apply a wall-clock deadline via context cancellation or an explicit timeout wrapper. See docs/extract.md "Security considerations" for concrete cap recommendations.
//
// # Tag opaqueness — security note (verbatim from extract.go)
//
// Choice.Tag is never stringified inside error messages or panic
// values. Only the int index of an offending Choice appears in
// validation errors. Consumers may safely store sensitive data in Tag
// without risking leakage through the error surface.
//
// Run with:
//
//	go run ./examples/extract-demo/
package main

import (
	"fmt"
	"os"

	"github.com/axonops/fuzzymatch"
)

// defaultS is the opinionated six-algorithm Phase 8 default Scorer.
// Constructed once at package init time; immutable; safe for
// concurrent use. Shared by Sections 1, 3, and 4 so the composite
// scoring numbers are comparable.
var defaultS = fuzzymatch.DefaultScorer()

// printHit renders one Hit as a single deterministic line. The column
// widths are chosen so realistic identifier names fit without
// truncation; %.4f score formatting keeps float rendering platform-
// stable.
//
// Format columns:
//
//	Index (3 chars)  — input-slice position; tie-break secondary key
//	Name  (24 chars) — raw Choice.Name
//	Score (6 chars)  — %.4f composite or single-algorithm score
func printHit(h fuzzymatch.Hit) {
	fmt.Printf("  [%3d]  %-24s  %.4f\n", h.Index, h.Choice.Name, h.Score)
}

// printHitHeader prints the column-header line + separator above the
// hits table for one section. Same column widths as printHit.
func printHitHeader() {
	fmt.Printf("  %-5s  %-24s  %s\n", "Index", "Name", "Score")
	fmt.Println("  -----  ------------------------  ------")
}

// printBreakdown prints the per-algorithm breakdown map for a Hit
// emitted with WithBreakdown(). Iteration order of Hit.Scores is
// non-deterministic per Go map semantics, so this helper sorts the
// AlgoID keys via fuzzymatch.AlgoIDs() (canonical iota order) and
// emits only the keys actually present.
func printBreakdown(h fuzzymatch.Hit) {
	for _, id := range fuzzymatch.AlgoIDs() {
		if score, ok := h.Scores[id]; ok {
			fmt.Printf("      %-24s  %.4f\n", id, score)
		}
	}
}

// runWithScorerCutoffLimit demonstrates the canonical Extract shape:
// composite Scorer mode (WithScorer) with an explicit cutoff filter
// and a top-N cap.
func runWithScorerCutoffLimit() {
	fmt.Println("Section 1: WithScorer + WithCutoff + WithLimit (top-3 matches)")
	fmt.Println()

	choices := []fuzzymatch.Choice{
		{Name: "user_id"},
		{Name: "userId"},
		{Name: "USER_ID"},
		{Name: "user_id_v2"},
		{Name: "completely_unrelated"},
	}
	hits, err := fuzzymatch.Extract("user_id", choices,
		fuzzymatch.WithScorer(defaultS),
		fuzzymatch.WithCutoff(0.5),
		fuzzymatch.WithLimit(3),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "extract-demo Section 1: %v\n", err)
		os.Exit(1)
	}

	printHitHeader()
	for _, h := range hits {
		printHit(h)
	}
	fmt.Printf("  (%d hit(s))\n", len(hits))
}

// runWithAlgorithmID demonstrates single-algorithm mode (no Scorer
// composition; one AlgoID does the scoring). The effective default
// cutoff in this mode is 0.0 (per D-11), so every choice is scored;
// WithLimit caps the output.
func runWithAlgorithmID() {
	fmt.Println("Section 2: WithAlgorithmID (single-algorithm Levenshtein, top-3)")
	fmt.Println()

	choices := []fuzzymatch.Choice{
		{Name: "user_id"},
		{Name: "userId"},
		{Name: "USER_ID"},
		{Name: "user_id_v2"},
		{Name: "completely_unrelated"},
	}
	hits, err := fuzzymatch.Extract("user_id", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		fuzzymatch.WithLimit(3),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "extract-demo Section 2: %v\n", err)
		os.Exit(1)
	}

	printHitHeader()
	for _, h := range hits {
		printHit(h)
	}
	fmt.Printf("  (%d hit(s))\n", len(hits))
}

// runWithBreakdown demonstrates the WithBreakdown option in composite
// Scorer mode: Hit.Scores is populated with one entry per algorithm in
// the Scorer's composition. The breakdown is rendered in canonical
// AlgoIDs() order for deterministic stdout.
func runWithBreakdown() {
	fmt.Println("Section 3: WithBreakdown (per-algorithm breakdown map)")
	fmt.Println()

	choices := []fuzzymatch.Choice{
		{Name: "user_id"},
		{Name: "userId"},
	}
	hits, err := fuzzymatch.Extract("user_id", choices,
		fuzzymatch.WithScorer(defaultS),
		fuzzymatch.WithBreakdown(),
		fuzzymatch.WithLimit(1),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "extract-demo Section 3: %v\n", err)
		os.Exit(1)
	}

	printHitHeader()
	for _, h := range hits {
		printHit(h)
		printBreakdown(h)
	}
	fmt.Printf("  (%d hit(s))\n", len(hits))
}

// runExtractOne demonstrates the ExtractOne wrapper: the three-return
// arity (Hit, bool, error) lets consumers distinguish:
//
//   - happy path:    (populated-Hit, true, nil)
//   - no-match path: (zero-Hit, false, nil)
//   - config error:  (zero-Hit, false, non-nil)
//
// This section exercises the happy + no-match paths. The config-error
// path is exhaustively covered by the unit tests.
func runExtractOne() {
	fmt.Println("Section 4: ExtractOne (single best + no-match path)")
	fmt.Println()

	choices := []fuzzymatch.Choice{
		{Name: "user_id"},
		{Name: "userId"},
		{Name: "completely_unrelated"},
	}

	hit, ok, err := fuzzymatch.ExtractOne("user_id", choices,
		fuzzymatch.WithScorer(defaultS),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "extract-demo Section 4 happy: %v\n", err)
		os.Exit(1)
	}
	if ok {
		fmt.Print("  happy:")
		printHit(hit)
	} else {
		fmt.Println("  happy: (unexpected no-match)")
	}

	// No-match path — set cutoff above every possible score.
	_, ok, err = fuzzymatch.ExtractOne("zzzz", choices,
		fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoLevenshtein),
		fuzzymatch.WithCutoff(0.99),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "extract-demo Section 4 no-match: %v\n", err)
		os.Exit(1)
	}
	if !ok {
		fmt.Println("  no-match: (zero-Hit, false, nil)")
	} else {
		fmt.Println("  no-match: (unexpected match)")
	}
}

func main() {
	runWithScorerCutoffLimit()
	fmt.Println()
	runWithAlgorithmID()
	fmt.Println()
	runWithBreakdown()
	fmt.Println()
	runExtractOne()
}
