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

// extract_internal_test.go pins the Phase 10 plan 10-03 white-box
// assertion contract: assertExtractSortKeyComplete panics with a
// recovered value wrapping ErrInternalInvariantViolated when its
// input contains adjacent Hits sharing the same Index, and does NOT
// panic on input with all-unique Indices. The helper is unexported,
// so the test sits inside the fuzzymatch package (white-box) rather
// than in extract_test.go's black-box package fuzzymatch_test.
//
// Under correct usage the panic path is unreachable — D-15 guarantees
// Index uniqueness because every Choice in the input slice gets its
// own Hit with its own Index. The assertion is defence-in-depth per
// Pattern 6 in 10-PATTERNS.md and Q5 in 10-RESEARCH.md (the in-line
// completeness assertion adopts Phase 9 D-06's scan equivalent
// verbatim, reusing ErrInternalInvariantViolated rather than
// declaring a new sentinel per A6 minimal-sentinel discipline).
//
// Stdlib testing only — no testify in root per CLAUDE.md.

package fuzzymatch

import (
	"errors"
	"testing"
)

// TestAssertExtractSortKeyComplete_PanicOnDuplicate constructs an
// adjacent-duplicate-Index input and asserts the helper panics with a
// recovered value that wraps ErrInternalInvariantViolated. This is
// the load-bearing positive assertion that the Q5 defence-in-depth
// gate fires when (hypothetically) the sort step produces a
// duplicate-Index pair — a state that is unreachable from Extract's
// public surface because D-15 + the scoring-loop's `Index: i`
// assignment guarantees uniqueness.
func TestAssertExtractSortKeyComplete_PanicOnDuplicate(t *testing.T) {
	t.Parallel()
	hits := []Hit{
		{Score: 0.9, Index: 0},
		{Score: 0.9, Index: 0}, // contrived duplicate — unreachable in production
	}
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("assertExtractSortKeyComplete([{Index:0},{Index:0}]): expected panic; got nil")
		}
		err, ok := r.(error)
		if !ok {
			t.Fatalf("recovered value is not an error: %T %v", r, r)
		}
		if !errors.Is(err, ErrInternalInvariantViolated) {
			t.Errorf("recovered error does not wrap ErrInternalInvariantViolated: %v", err)
		}
	}()
	assertExtractSortKeyComplete(hits)
}

// TestAssertExtractSortKeyComplete_NoPanicOnUniqueIndices constructs
// the canonical happy-path input (all-unique adjacent Indices) and
// asserts the helper returns without panic. This is the negative
// assertion that the gate does NOT misfire on valid input — i.e. the
// adjacent-pair loop is correctly comparing only the Index field, not
// arbitrary fields that might happen to duplicate.
func TestAssertExtractSortKeyComplete_NoPanicOnUniqueIndices(t *testing.T) {
	t.Parallel()
	hits := []Hit{
		{Score: 0.95, Index: 0},
		{Score: 0.85, Index: 1},
		{Score: 0.75, Index: 2},
	}
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("assertExtractSortKeyComplete(unique-indices): unexpected panic: %v", r)
		}
	}()
	assertExtractSortKeyComplete(hits)
}

// TestAssertExtractSortKeyComplete_EmptySlice asserts the helper
// returns cleanly on an empty input — the adjacent-pair loop starts
// at i=1 and never executes when len(hits) < 2. Edge-case coverage
// for the no-matches return path (Extract returning []Hit{} via D-08).
func TestAssertExtractSortKeyComplete_EmptySlice(t *testing.T) {
	t.Parallel()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("assertExtractSortKeyComplete([]): unexpected panic: %v", r)
		}
	}()
	assertExtractSortKeyComplete([]Hit{})
}

// TestAssertExtractSortKeyComplete_SingletonSlice asserts the helper
// returns cleanly on a single-element input — the adjacent-pair loop
// starts at i=1 and never executes when len(hits) == 1. Edge-case
// coverage for the ExtractOne happy-path return shape (plan 10-04
// wraps Extract with an effective WithLimit(1) that may emit a
// single-element hits slice).
func TestAssertExtractSortKeyComplete_SingletonSlice(t *testing.T) {
	t.Parallel()
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("assertExtractSortKeyComplete(singleton): unexpected panic: %v", r)
		}
	}()
	assertExtractSortKeyComplete([]Hit{{Score: 0.9, Index: 0}})
}
