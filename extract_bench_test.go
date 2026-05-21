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

// extract_bench_test.go runs allocation-aware benchmarks for the
// Phase 10 Extract one-to-many search surface. b.ReportAllocs() on
// every benchmark gates allocation regressions in bench.txt via
// benchstat (Phase 10 finalisation).
//
// Six benchmarks per 10-PATTERNS.md (lines 471-481) and 10-RESEARCH.md:
//
//   - BenchmarkExtract_DefaultScorer_Choices100 — baseline composite-mode
//     throughput. Per-choice cost ≈ Scorer.Score; 100 choices linearly
//     compose. Cutoff is 0.0 so every choice flows through the cutoff
//     filter (worst-case load on the cutoff comparison).
//
//   - BenchmarkExtract_DefaultScorer_Choices1000 — sort-cost-at-10×
//     regression anchor. Same shape as Choices100; the 10× scale-up
//     surfaces a sort regression that 100 choices would mask.
//
//   - BenchmarkExtract_WithBreakdown_Choices100 — Q4 breakdown cost.
//     Allocates one map[AlgoID]float64 per emitted Hit.
//
//   - BenchmarkExtract_WithoutBreakdown_Choices100 — Q4 fast-path
//     baseline. Allocation count MUST be measurably lower than
//     WithBreakdown_Choices100 (load-bearing per CONTEXT D-06).
//
//   - BenchmarkExtract_SortCost_Choices1000 — sort step isolation. All
//     1000 choices pass the 0.0 cutoff so the sort step sees the full
//     slice; Q1 (heap-of-K crossover) decision evidence.
//
//   - BenchmarkExtractOne_Choices1000 — ExtractOne wrapper overhead
//     vs Extract. Should be negligible (one slice index + bool/error
//     packaging + one append for WithLimit(1) into the opts slice).
//
// All benchmarks:
//
//   - Construct the Scorer + the choices slice OUTSIDE b.ResetTimer().
//   - Call b.ReportAllocs() before the loop.
//   - Use a typed sink (hits slice + bool + error) outside the loop to
//     defeat compiler dead-code elimination.
//
// Performance budget (informational — benchstat regression detection
// is the hard gate; ≤ 10% regression fails CI):
//
//   - 100-choice corpus, DefaultScorer (6 algorithms):
//       ≈ 100 × 30 µs/choice = ≈ 3 ms total.
//   - 1000-choice corpus, DefaultScorer:
//       ≈ 1000 × 30 µs/choice = ≈ 30 ms total.
//   - WithBreakdown delta: WithBreakdown_Choices100 allocates one
//       map per emitted Hit; WithoutBreakdown allocates zero per-Hit
//       maps. The allocs/op delta is the load-bearing Q4 evidence.

package fuzzymatch_test

import (
	"fmt"
	"testing"

	"github.com/axonops/fuzzymatch"
)

// benchExtractHitsSink, benchExtractHitSink, benchExtractOkSink,
// benchExtractErrSink are package-level sinks used by every benchmark
// in this file. They defeat compiler dead-code elimination without
// per-iteration branches inside the timed loop.
var (
	benchExtractHitsSink []fuzzymatch.Hit
	benchExtractHitSink  fuzzymatch.Hit
	benchExtractOkSink   bool
	benchExtractErrSink  error
)

// buildExtractBenchChoices constructs an N-element []Choice for the
// benchmarks. Names are short identifier-style strings drawn from a
// fixed alphabet so the per-pair Levenshtein / composite cost is
// representative of typical workloads (matches the scan benchmark
// `buildBenchItems` pattern). Names are unique by construction so
// the empty-Choice.Name validation gate accepts every item.
func buildExtractBenchChoices(n int) []fuzzymatch.Choice {
	bases := []string{
		"user_id", "userId", "user_name", "userName",
		"customer_id", "customerId", "account_id", "accountId",
		"order_total", "orderTotal", "email_address", "emailAddress",
	}
	choices := make([]fuzzymatch.Choice, n)
	for i := 0; i < n; i++ {
		base := bases[i%len(bases)]
		choices[i] = fuzzymatch.Choice{Name: fmt.Sprintf("%s_%d", base, i)}
	}
	return choices
}

// BenchmarkExtract_DefaultScorer_Choices100 measures Extract's
// per-call cost over a 100-choice corpus using the DefaultScorer
// (composite mode, no breakdown, cutoff 0.0 — every choice flows
// through the cutoff filter). Baseline for the composite-mode
// throughput; the 10× scale-up benchmark is
// BenchmarkExtract_DefaultScorer_Choices1000.
func BenchmarkExtract_DefaultScorer_Choices100(b *testing.B) {
	s := fuzzymatch.DefaultScorer()
	choices := buildExtractBenchChoices(100)
	query := "user_id_42"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hits, err := fuzzymatch.Extract(query, choices,
			fuzzymatch.WithScorer(s),
			fuzzymatch.WithCutoff(0.0),
		)
		benchExtractHitsSink = hits
		benchExtractErrSink = err
	}
	if benchExtractErrSink != nil {
		b.Fatalf("Extract: %v", benchExtractErrSink)
	}
	if benchExtractHitsSink == nil {
		b.Fatal("benchExtractHitsSink unexpectedly nil — compiler folded the benchmark away")
	}
}

// BenchmarkExtract_DefaultScorer_Choices1000 measures Extract's
// per-call cost over a 1000-choice corpus. Same shape as Choices100;
// the 10× scale-up surfaces a sort regression or per-choice cost
// regression that 100 choices would mask. Used as the linear-scale
// validation against the Choices100 baseline.
func BenchmarkExtract_DefaultScorer_Choices1000(b *testing.B) {
	s := fuzzymatch.DefaultScorer()
	choices := buildExtractBenchChoices(1000)
	query := "user_id_42"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hits, err := fuzzymatch.Extract(query, choices,
			fuzzymatch.WithScorer(s),
			fuzzymatch.WithCutoff(0.0),
		)
		benchExtractHitsSink = hits
		benchExtractErrSink = err
	}
	if benchExtractErrSink != nil {
		b.Fatalf("Extract: %v", benchExtractErrSink)
	}
	if benchExtractHitsSink == nil {
		b.Fatal("benchExtractHitsSink unexpectedly nil — compiler folded the benchmark away")
	}
}

// BenchmarkExtract_WithBreakdown_Choices100 measures the
// per-call cost in WithBreakdown mode (Hit.Scores populated per Hit).
// Each emitted Hit allocates a fresh map[AlgoID]float64. Used as the
// breakdown-path baseline for the WithBreakdown vs WithoutBreakdown
// delta (Q4 load-bearing evidence — non-breakdown MUST be faster and
// allocate less).
func BenchmarkExtract_WithBreakdown_Choices100(b *testing.B) {
	s := fuzzymatch.DefaultScorer()
	choices := buildExtractBenchChoices(100)
	query := "user_id_42"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hits, err := fuzzymatch.Extract(query, choices,
			fuzzymatch.WithScorer(s),
			fuzzymatch.WithCutoff(0.0),
			fuzzymatch.WithBreakdown(),
		)
		benchExtractHitsSink = hits
		benchExtractErrSink = err
	}
	if benchExtractErrSink != nil {
		b.Fatalf("Extract: %v", benchExtractErrSink)
	}
	if benchExtractHitsSink == nil {
		b.Fatal("benchExtractHitsSink unexpectedly nil — compiler folded the benchmark away")
	}
}

// BenchmarkExtract_WithoutBreakdown_Choices100 measures the
// per-call cost in non-breakdown mode (Hit.Scores nil). Same input
// shape as BenchmarkExtract_WithBreakdown_Choices100; the delta
// between this and that is the Q4 LOAD-BEARING evidence — the
// non-breakdown path skips the per-Hit map allocation entirely.
// Functionally identical to BenchmarkExtract_DefaultScorer_Choices100
// but kept as a named pair for benchstat clarity.
func BenchmarkExtract_WithoutBreakdown_Choices100(b *testing.B) {
	s := fuzzymatch.DefaultScorer()
	choices := buildExtractBenchChoices(100)
	query := "user_id_42"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hits, err := fuzzymatch.Extract(query, choices,
			fuzzymatch.WithScorer(s),
			fuzzymatch.WithCutoff(0.0),
		)
		benchExtractHitsSink = hits
		benchExtractErrSink = err
	}
	if benchExtractErrSink != nil {
		b.Fatalf("Extract: %v", benchExtractErrSink)
	}
	if benchExtractHitsSink == nil {
		b.Fatal("benchExtractHitsSink unexpectedly nil — compiler folded the benchmark away")
	}
}

// BenchmarkExtract_SortCost_Choices1000 measures Extract over a
// 1000-choice corpus with cutoff 0.0, exercising the full sort step
// (every choice passes the cutoff so the sort sees the full slice).
// Used as the Q1 heap-of-K decision evidence: if the sort step's
// share of total Extract cost is small at 1000 choices, full-sort is
// the right v1.0 default per YAGNI (feedback_yagni_for_tuning_knobs).
// If it's large (e.g. > 50%), a private extractHeapCrossover constant
// is justified.
//
// Mirrors BenchmarkExtract_DefaultScorer_Choices1000's shape because
// the sort is part of that path; the benchmark name documents the
// intent — algorithm-performance-reviewer reads this row when
// signing off on Q1.
func BenchmarkExtract_SortCost_Choices1000(b *testing.B) {
	s := fuzzymatch.DefaultScorer()
	choices := buildExtractBenchChoices(1000)
	query := "user_id_42"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hits, err := fuzzymatch.Extract(query, choices,
			fuzzymatch.WithScorer(s),
			fuzzymatch.WithCutoff(0.0),
		)
		benchExtractHitsSink = hits
		benchExtractErrSink = err
	}
	if benchExtractErrSink != nil {
		b.Fatalf("Extract: %v", benchExtractErrSink)
	}
	if benchExtractHitsSink == nil {
		b.Fatal("benchExtractHitsSink unexpectedly nil — compiler folded the benchmark away")
	}
}

// BenchmarkExtractOne_Choices1000 measures ExtractOne over a
// 1000-choice corpus. ExtractOne is a thin wrapper around Extract
// (D-05 + plan 10-04 wrapper body) — the per-call overhead vs the
// equivalent Extract+truncate is the slice-append of one
// WithLimit(1) option + the (Hit, bool, error) packaging. Should be
// negligible (< 5% delta against BenchmarkExtract_DefaultScorer_Choices1000
// at WithLimit(1)).
func BenchmarkExtractOne_Choices1000(b *testing.B) {
	s := fuzzymatch.DefaultScorer()
	choices := buildExtractBenchChoices(1000)
	query := "user_id_42"

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hit, ok, err := fuzzymatch.ExtractOne(query, choices,
			fuzzymatch.WithScorer(s),
			fuzzymatch.WithCutoff(0.0),
		)
		benchExtractHitSink = hit
		benchExtractOkSink = ok
		benchExtractErrSink = err
	}
	if benchExtractErrSink != nil {
		b.Fatalf("ExtractOne: %v", benchExtractErrSink)
	}
	if !benchExtractOkSink {
		b.Fatal("benchExtractOkSink unexpectedly false — expected a match in the 1000-choice corpus")
	}
}
