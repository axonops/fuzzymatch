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

// extract_test.go pins the Phase 10 plan 10-01 foundation contract:
//
//   - Choice and Hit type presence + field types (D-01..D-03)
//   - Extract stub returns the "phase 10-03" placeholder error
//   - ExtractOne stub returns the (Hit, bool, error) three-return
//     arity with the "phase 10-04" placeholder error (D-05)
//   - Hit.Scores carries the typed-enum-key map[fuzzymatch.AlgoID]
//     float64 SPEC OVERRIDE chain (D-03 extending Phase 8 §8.3 +
//     Phase 9 §12.1)
//
// Stub-body tests are intentional: plan 10-01 ships compilable
// declarations without business logic. Plans 10-03 + 10-04 replace
// the placeholder errors with real implementations and the
// behavioural Test* lands then.
//
// Stdlib testing only — no testify in root per CLAUDE.md.

package fuzzymatch_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/axonops/fuzzymatch"
)

// TestExtract_StubReturnsError asserts the foundation-skeleton stub
// returns the documented EXPERIMENTAL placeholder error and a nil
// result slice. Replaced by behavioural tests once the real Extract
// body lands.
func TestExtract_StubReturnsError(t *testing.T) {
	t.Parallel()
	got, err := fuzzymatch.Extract("q", []fuzzymatch.Choice{{Name: "x"}})
	if got != nil {
		t.Errorf("Extract stub: got = %v; want nil", got)
	}
	if err == nil {
		t.Fatal("Extract stub: err = nil; want non-nil placeholder error")
	}
	if !strings.Contains(err.Error(), "EXPERIMENTAL") {
		t.Errorf("Extract stub: err = %q; must contain %q to mark it as the foundation-skeleton placeholder", err.Error(), "EXPERIMENTAL")
	}
	const prefix = "fuzzymatch: "
	if !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("Extract stub: err = %q; must begin with %q", err.Error(), prefix)
	}
}

// TestExtractOne_StubReturnsError asserts the foundation-skeleton stub
// returns the documented EXPERIMENTAL placeholder error, the zero-value
// Hit, and ok=false. The three-return arity per D-05 is verified by the
// signature alone (the call site below would not compile otherwise).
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
// functional-options shape mirroring ScorerOption (Phase 8). The full
// 5 With* constructors land in plan 10-02 (extract_options.go); this
// test only pins the public type's shape so a future refactor cannot
// silently drift the signature.
//
// Additionally exercises the type as a value (via an empty option
// slice passed to Extract / ExtractOne) so the Floor-3 exported-symbol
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
	// syntactically and reaches the stub. Pins the variadic shape on
	// both Extract and ExtractOne so plan 10-02's option additions are
	// non-breaking.
	var opts []fuzzymatch.ExtractOption
	_, _ = fuzzymatch.Extract("q", []fuzzymatch.Choice{{Name: "x"}}, opts...)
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
