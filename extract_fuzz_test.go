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

// extract_fuzz_test.go runs native Go fuzzing against fuzzymatch.Extract.
// The invariant is panic-freedom on consumer-supplied input — Extract
// MUST NEVER panic regardless of query bytes, choices bytes, or option-
// option-set composition. Errors are acceptable (ErrInvalidChoice on
// empty Choice.Name, ErrInvalidCutoff on NaN, ErrInvalidLimit on
// negative, ErrMissingScorer / ErrConflictingScorer on bad XOR, etc.).
//
// The harness fuzzes three orthogonal axes:
//
//   - query bytes (arbitrary UTF-8 or invalid byte sequences)
//   - choices bytes (length-prefixed Name decoder; truncated input is
//     handled robustly without panicking)
//   - the option set (random AlgoID, Cutoff, Limit values, with/without
//     WithScorer, with/without WithBreakdown)
//
// Seed corpus covers documented pathological scenarios:
//
//   - empty query + empty choices (degenerate)
//   - empty query + non-empty choices (Q2-lenient query path)
//   - non-empty query + empty choices (D-08 empty short-circuit)
//   - multi-KB inputs (DoS budget envelope)
//   - invalid UTF-8 bytes (resilience path)
//   - embedded NULs (resilience path)
//   - 10,000-choice corpus encoded as a single bytes blob (EXTRACT-05
//     DoS warning load test)
//   - AlgoID edge values (-1, 0, numAlgorithms-1, numAlgorithms+999)
//   - Cutoff edge values (0.0, 1.0, NaN, +Inf, -Inf)
//   - Limit edge values (math.MinInt, -1, 0, 1, math.MaxInt)
//
// The completeness-assertion panic (assertExtractSortKeyComplete in
// extract.go) is unreachable under correct usage because Index
// uniqueness is guaranteed by the scoring-loop construction. If a fuzz
// input ever triggers it, the harness re-fails with t.Fatalf so the
// invariant violation surfaces immediately rather than being silently
// recovered as "Extract panicked".
//
// Threat model: T-10-04-01 (DoS via crafted input).
//
// Stdlib testing only.

package fuzzymatch_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/axonops/fuzzymatch"
)

// decodeFuzzChoices decodes a []byte blob into a []fuzzymatch.Choice
// using a length-prefixed Name encoding:
//
//   - byte[0] = Name length (uint8 — caps each Name at 255 bytes)
//   - byte[1..1+L] = Name bytes
//   - repeat until input exhausted
//
// Truncated input (last record has length L but only L-k bytes
// remaining) returns whatever choices it decoded plus a synthetic
// final Choice whose Name is the trailing partial slice — never
// panics.
//
// The decoder caps the total number of returned choices at 10,000
// to bound the fuzz harness wall-clock budget. A pathological
// 1 MB input is still exercised but never balloons to a 1 M-choice
// scoring loop.
func decodeFuzzChoices(b []byte) []fuzzymatch.Choice {
	const maxChoices = 10000
	choices := make([]fuzzymatch.Choice, 0, 16)
	i := 0
	for i < len(b) && len(choices) < maxChoices {
		nameLen := int(b[i])
		i++
		end := i + nameLen
		if end > len(b) {
			end = len(b)
		}
		choices = append(choices, fuzzymatch.Choice{Name: string(b[i:end])})
		i = end
	}
	return choices
}

// FuzzExtract asserts panic-freedom for any consumer input across all
// scoring modes (WithScorer composite, WithAlgorithmID single-algo).
// The single hard invariant is "no panic" — every other behaviour
// (error returns, empty results, populated results) is acceptable.
// The harness tries multiple option-set permutations per fuzz input
// so the per-fuzz-input panic surface covers the full validation
// pipeline.
func FuzzExtract(f *testing.F) {
	// Seed corpus — boundary inputs covering the documented edges.
	// Each entry is (queryBytes, choicesBytes, algoID, cutoff, limit,
	// useScorer, breakdown) — the harness composes the option set
	// from those.
	type seed struct {
		query     string
		choices   []byte
		algoID    int
		cutoff    float64
		limit     int
		useScorer bool
		breakdown bool
	}
	seeds := []seed{
		// Empty-empty (degenerate)
		{"", []byte{}, int(fuzzymatch.AlgoLevenshtein), 0.0, 0, false, false},
		// Empty query, non-empty choices (Q2 query lenient)
		{"", []byte{1, 'a', 2, 'b', 'c'}, int(fuzzymatch.AlgoLevenshtein), 0.0, 0, false, false},
		// Non-empty query, empty choices (D-08 short-circuit)
		{"user_id", []byte{}, int(fuzzymatch.AlgoLevenshtein), 0.0, 0, false, false},
		// Canonical identifier pair
		{"user_id", []byte{6, 'u', 's', 'e', 'r', 'I', 'd', 5, 'a', 'b', 'c', 'd', 'e'}, int(fuzzymatch.AlgoLevenshtein), 0.0, 5, false, false},
		// WithScorer + WithBreakdown
		{"user_id", []byte{6, 'u', 's', 'e', 'r', 'I', 'd'}, 0, 0.0, 0, true, true},
		// Invalid UTF-8 query
		{"\xff\xfe\x00", []byte{3, 'a', 'b', 'c'}, int(fuzzymatch.AlgoLevenshtein), 0.0, 0, false, false},
		// Invalid UTF-8 Name
		{"abc", []byte{3, 0xff, 0xfe, 0x00}, int(fuzzymatch.AlgoLevenshtein), 0.0, 0, false, false},
		// Embedded NULs
		{"a\x00b", []byte{3, 'a', 0x00, 'b'}, int(fuzzymatch.AlgoLevenshtein), 0.0, 0, false, false},
		// Multi-KB query — DoS budget envelope (8KB)
		{strings.Repeat("x", 8192), []byte{1, 'a'}, int(fuzzymatch.AlgoLevenshtein), 0.0, 0, false, false},
		// NaN cutoff — must surface ErrInvalidCutoff, not panic.
		{"q", []byte{1, 'a'}, int(fuzzymatch.AlgoLevenshtein), math.NaN(), 0, false, false},
		// +Inf cutoff
		{"q", []byte{1, 'a'}, int(fuzzymatch.AlgoLevenshtein), math.Inf(1), 0, false, false},
		// -Inf cutoff
		{"q", []byte{1, 'a'}, int(fuzzymatch.AlgoLevenshtein), math.Inf(-1), 0, false, false},
		// Cutoff above [0,1] range
		{"q", []byte{1, 'a'}, int(fuzzymatch.AlgoLevenshtein), 1.5, 0, false, false},
		// Cutoff at upper inclusive boundary
		{"q", []byte{1, 'a'}, int(fuzzymatch.AlgoLevenshtein), 1.0, 0, false, false},
		// Limit at math.MinInt — must reject as negative
		{"q", []byte{1, 'a'}, int(fuzzymatch.AlgoLevenshtein), 0.0, math.MinInt, false, false},
		// Limit = -1
		{"q", []byte{1, 'a'}, int(fuzzymatch.AlgoLevenshtein), 0.0, -1, false, false},
		// Limit = math.MaxInt — must not panic (slice-bounds guard)
		{"q", []byte{1, 'a', 1, 'b', 1, 'c'}, int(fuzzymatch.AlgoLevenshtein), 0.0, math.MaxInt, false, false},
		// AlgoID = -1 (out of range)
		{"q", []byte{1, 'a'}, -1, 0.0, 0, false, false},
		// AlgoID = numAlgorithms+999 (out of range)
		{"q", []byte{1, 'a'}, 999, 0.0, 0, false, false},
		// AlgoID at the upper-valid boundary (numAlgorithms-1)
		{"q", []byte{1, 'a'}, int(fuzzymatch.AlgoRatcliffObershelp), 0.0, 0, false, false},
		// WithLimit = 1 (smallest positive boundary)
		{"q", []byte{1, 'a', 1, 'b', 1, 'c'}, int(fuzzymatch.AlgoLevenshtein), 0.0, 1, false, false},
		// Mixed empty + valid Name (errors.Join collect-all path)
		{"q", []byte{0, 1, 'a', 0, 1, 'b'}, int(fuzzymatch.AlgoLevenshtein), 0.0, 0, false, false},
		// Zero-width joiner + RTL marks — use explicit escape sequences
		// for the invisible codepoints so staticcheck's ST1018 lint
		// stays clean (U+200D zero-width joiner; U+202E right-to-left
		// override).
		{"a\u200d\u202eb", []byte{4, 'a', 0xe2, 0x80, 0x8d}, int(fuzzymatch.AlgoLevenshtein), 0.0, 0, false, false},
	}
	// Synthesise the 10,000-choice large corpus seed lazily so the
	// in-line seed slice stays readable.
	largeChoices := make([]byte, 0, 30000)
	for k := 0; k < 10000; k++ {
		largeChoices = append(largeChoices, 2, byte('a'+(k%26)), byte('b'+(k%26)))
	}
	seeds = append(seeds, seed{"user_id", largeChoices, int(fuzzymatch.AlgoLevenshtein), 0.0, 5, false, false})

	for _, s := range seeds {
		f.Add(s.query, s.choices, s.algoID, s.cutoff, s.limit, s.useScorer, s.breakdown)
	}

	f.Fuzz(func(t *testing.T, query string, choicesBytes []byte, algoID int, cutoff float64, limit int, useScorer bool, breakdown bool) {
		choices := decodeFuzzChoices(choicesBytes)

		// Build the option set from the fuzz parameters. The harness
		// picks one or the other (WithScorer XOR WithAlgorithmID) to
		// keep per-fuzz-input runtime bounded; the XOR-conflict path
		// (both options set) is covered by
		// TestExtract_BothScorerAndAlgo_ErrConflictingScorer in
		// extract_test.go and is expected to return an error, not
		// panic.
		var opts []fuzzymatch.ExtractOption
		if useScorer {
			opts = append(opts, fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()))
		} else {
			opts = append(opts, fuzzymatch.WithAlgorithmID(fuzzymatch.AlgoID(algoID)))
		}
		opts = append(opts, fuzzymatch.WithCutoff(cutoff))
		opts = append(opts, fuzzymatch.WithLimit(limit))
		if breakdown {
			opts = append(opts, fuzzymatch.WithBreakdown())
		}

		// Invariant: Extract MUST NOT panic on any input. Error
		// returns are acceptable. The completeness-assertion panic
		// (assertExtractSortKeyComplete) is unreachable under correct
		// usage; if a fuzz input triggers it, that's a library bug —
		// surface it as a fatal test failure rather than silently
		// recovering it as "Extract panicked".
		defer func() {
			if r := recover(); r != nil {
				if err, ok := r.(error); ok && errors.Is(err, fuzzymatch.ErrInternalInvariantViolated) {
					t.Fatalf("invariant violation in Extract: %v", err)
				}
				t.Fatalf("Extract panicked: %v", r)
			}
		}()

		// Discard the result; the only assertion is panic-freedom.
		_, _ = fuzzymatch.Extract(query, choices, opts...)
	})
}
