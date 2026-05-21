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

// extract_steps.go contains the godog step definitions for the Phase 10
// one-to-many Extract / ExtractOne search surface. The ExtractContext
// struct holds state between steps within a scenario; each scenario
// instantiates a fresh ExtractContext via InitExtractSteps (called from
// algorithms_steps.go's InitializeScenario alongside the other init
// hooks).
//
// All Extract scenarios live under the @extract Gherkin tag in
// features/extract.feature.
//
// goleak.VerifyTestMain in tests/bdd/bdd_test.go gates the implicit
// "no goroutine leak" invariant — Extract is documented as a pure-
// function library (no goroutines, no channels, no mutexes) so any
// regression that introduces background work fails the @extract
// @goleak scenario AND every other BDD scenario in the suite.
//
// testify is permitted in tests/bdd/ per CLAUDE.md's test-dependency
// allowlist; the steps below follow the existing scan_steps.go
// convention of returning fmt.Errorf assertions rather than relying on
// testify, for consistency across the BDD step packages.

package steps

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
	messages "github.com/cucumber/messages/go/v21"

	"github.com/axonops/fuzzymatch"
)

// ExtractContext holds state between BDD steps within an Extract
// scenario. Each scenario instantiates a fresh ExtractContext to ensure
// isolation (steps within one scenario share state; steps across
// scenarios do not).
//
// query is the search string under test for the scenario; set via the
// "the Extract query is" step.
//
// choices is the []fuzzymatch.Choice under test; populated by the
// "the Extract choices are" table step. The "(empty)" sentinel in the
// name column yields the empty string for the empty-Choice.Name
// validation scenario.
//
// hits stores the []fuzzymatch.Hit result of fuzzymatch.Extract.
//
// hit, ok store the (Hit, bool) result of fuzzymatch.ExtractOne; ok is
// the comma-ok form per the D-05 three-state return shape.
//
// lastErr is the error result of the most recent Extract / ExtractOne
// invocation; consumed by the errors.Is-style assertion steps.
type ExtractContext struct {
	query   string
	choices []fuzzymatch.Choice
	hits    []fuzzymatch.Hit
	hit     fuzzymatch.Hit
	ok      bool
	lastErr error
}

// iHaveExtractQueryAndChoices is the Background step. It resets the
// context to empty values so each scenario starts from a known shape.
// Step regex: `^I have an Extract query and choices list$`
func (ec *ExtractContext) iHaveExtractQueryAndChoices() error {
	ec.query = ""
	ec.choices = nil
	ec.hits = nil
	ec.hit = fuzzymatch.Hit{}
	ec.ok = false
	ec.lastErr = nil
	return nil
}

// theExtractQueryIs sets the query string for the scenario.
// Step regex: `^the Extract query is "([^"]*)"$`
func (ec *ExtractContext) theExtractQueryIs(query string) error {
	ec.query = query
	return nil
}

// theExtractChoicesAre parses a godog table of choices. Columns:
// name (required), tag (optional). The "(empty)" sentinel in the name
// column yields the empty string — used by the empty-Choice.Name
// validation scenario. The tag column accepts any string; an empty
// cell leaves Choice.Tag as nil.
// Step regex: `^the Extract choices are$`
func (ec *ExtractContext) theExtractChoicesAre(table *godog.Table) error {
	choices, err := parseExtractChoices(table)
	if err != nil {
		return fmt.Errorf("parseExtractChoices: %w", err)
	}
	ec.choices = choices
	return nil
}

// iCallExtractWithDefaultScorerCutoffLimit invokes fuzzymatch.Extract
// with WithScorer(DefaultScorer()) + WithCutoff(cutoff) + WithLimit(limit).
// Step regex: `^I call fuzzymatch\.Extract with the default Scorer and cutoff (-?\d+\.?\d*) and limit (-?\d+)$`
func (ec *ExtractContext) iCallExtractWithDefaultScorerCutoffLimit(cutoff float64, limit int) error {
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
		fuzzymatch.WithCutoff(cutoff),
		fuzzymatch.WithLimit(limit),
	)
	return nil
}

// iCallExtractWithAlgoCutoffLimit invokes fuzzymatch.Extract with
// WithAlgorithmID(algo) + WithCutoff(cutoff) + WithLimit(limit).
// Step regex: `^I call fuzzymatch\.Extract with algorithm "([^"]+)" and cutoff (-?\d+\.?\d*) and limit (-?\d+)$`
func (ec *ExtractContext) iCallExtractWithAlgoCutoffLimit(algoName string, cutoff float64, limit int) error {
	algo, err := parseExtractAlgo(algoName)
	if err != nil {
		return err
	}
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithAlgorithmID(algo),
		fuzzymatch.WithCutoff(cutoff),
		fuzzymatch.WithLimit(limit),
	)
	return nil
}

// iCallExtractWithAlgoAndCutoff invokes fuzzymatch.Extract with
// WithAlgorithmID + WithCutoff (no explicit limit — unlimited).
// Step regex: `^I call fuzzymatch\.Extract with algorithm "([^"]+)" and cutoff (-?\d+\.?\d*)$`
func (ec *ExtractContext) iCallExtractWithAlgoAndCutoff(algoName string, cutoff float64) error {
	algo, err := parseExtractAlgo(algoName)
	if err != nil {
		return err
	}
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithAlgorithmID(algo),
		fuzzymatch.WithCutoff(cutoff),
	)
	return nil
}

// iCallExtractWithAlgoAndCutoffSpecial invokes fuzzymatch.Extract with
// WithAlgorithmID + WithCutoff using a special-value cutoff (NaN,
// +Inf, -Inf). Used by the invalid-cutoff scenario outline; the
// regex captures the symbolic name and parseSpecialCutoff resolves
// to the corresponding float64.
// Step regex: `^I call fuzzymatch\.Extract with algorithm "([^"]+)" and cutoff (NaN|\+Inf|-Inf)$`
func (ec *ExtractContext) iCallExtractWithAlgoAndCutoffSpecial(algoName, cutoffName string) error {
	algo, err := parseExtractAlgo(algoName)
	if err != nil {
		return err
	}
	cutoff, err := parseSpecialCutoff(cutoffName)
	if err != nil {
		return err
	}
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithAlgorithmID(algo),
		fuzzymatch.WithCutoff(cutoff),
	)
	return nil
}

// iCallExtractWithAlgoNoCutoff invokes fuzzymatch.Extract with
// WithAlgorithmID and no WithCutoff (exercises D-11 single-algo
// fallback to 0.0).
// Step regex: `^I call fuzzymatch\.Extract with algorithm "([^"]+)" and no cutoff$`
func (ec *ExtractContext) iCallExtractWithAlgoNoCutoff(algoName string) error {
	algo, err := parseExtractAlgo(algoName)
	if err != nil {
		return err
	}
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithAlgorithmID(algo),
	)
	return nil
}

// iCallExtractWithScorerThresholdAndCutoff invokes fuzzymatch.Extract
// with a custom-threshold Scorer + an explicit WithCutoff (exercises
// the cutoff-overrides-threshold path).
// Step regex: `^I call fuzzymatch\.Extract with a Scorer of threshold (-?\d+\.?\d*) and cutoff (-?\d+\.?\d*)$`
func (ec *ExtractContext) iCallExtractWithScorerThresholdAndCutoff(threshold, cutoff float64) error {
	s, err := newThresholdScorer(threshold)
	if err != nil {
		return err
	}
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithScorer(s),
		fuzzymatch.WithCutoff(cutoff),
	)
	return nil
}

// iCallExtractWithScorerThresholdNoCutoff invokes fuzzymatch.Extract
// with a custom-threshold Scorer and no WithCutoff (exercises the
// Scorer-mode contextual default — effective cutoff is Scorer.Threshold).
// Step regex: `^I call fuzzymatch\.Extract with a Scorer of threshold (-?\d+\.?\d*) and no cutoff$`
func (ec *ExtractContext) iCallExtractWithScorerThresholdNoCutoff(threshold float64) error {
	s, err := newThresholdScorer(threshold)
	if err != nil {
		return err
	}
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithScorer(s),
	)
	return nil
}

// iCallExtractWithDefaultScorerOnly invokes fuzzymatch.Extract with
// just the DefaultScorer — no breakdown, no explicit cutoff.
// Step regex: `^I call fuzzymatch\.Extract with the default Scorer$`
func (ec *ExtractContext) iCallExtractWithDefaultScorerOnly() error {
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
	)
	return nil
}

// iCallExtractWithDefaultScorerAndLimit invokes fuzzymatch.Extract
// with DefaultScorer + WithLimit (used by the negative-limit
// validation scenario).
// Step regex: `^I call fuzzymatch\.Extract with the default Scorer and limit (-?\d+)$`
func (ec *ExtractContext) iCallExtractWithDefaultScorerAndLimit(limit int) error {
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
		fuzzymatch.WithLimit(limit),
	)
	return nil
}

// iCallExtractWithDefaultScorerAndBreakdown invokes fuzzymatch.Extract
// with DefaultScorer + WithBreakdown.
// Step regex: `^I call fuzzymatch\.Extract with the default Scorer and breakdown$`
func (ec *ExtractContext) iCallExtractWithDefaultScorerAndBreakdown() error {
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
		fuzzymatch.WithBreakdown(),
	)
	return nil
}

// iCallExtractWithBothScorerAndAlgo invokes fuzzymatch.Extract with
// BOTH WithScorer and WithAlgorithmID (exercises the XOR-conflict
// validation path).
// Step regex: `^I call fuzzymatch\.Extract with the default Scorer and algorithm "([^"]+)"$`
func (ec *ExtractContext) iCallExtractWithBothScorerAndAlgo(algoName string) error {
	algo, err := parseExtractAlgo(algoName)
	if err != nil {
		return err
	}
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices,
		fuzzymatch.WithScorer(fuzzymatch.DefaultScorer()),
		fuzzymatch.WithAlgorithmID(algo),
	)
	return nil
}

// iCallExtractWithNoScoringOption invokes fuzzymatch.Extract with
// NO WithScorer and NO WithAlgorithmID (exercises the
// ErrMissingScorer validation path).
// Step regex: `^I call fuzzymatch\.Extract with no scoring option$`
func (ec *ExtractContext) iCallExtractWithNoScoringOption() error {
	ec.hits, ec.lastErr = fuzzymatch.Extract(ec.query, ec.choices)
	return nil
}

// iCallExtractOneWithAlgoAndCutoff invokes fuzzymatch.ExtractOne with
// WithAlgorithmID + WithCutoff.
// Step regex: `^I call fuzzymatch\.ExtractOne with algorithm "([^"]+)" and cutoff (-?\d+\.?\d*)$`
func (ec *ExtractContext) iCallExtractOneWithAlgoAndCutoff(algoName string, cutoff float64) error {
	algo, err := parseExtractAlgo(algoName)
	if err != nil {
		return err
	}
	ec.hit, ec.ok, ec.lastErr = fuzzymatch.ExtractOne(ec.query, ec.choices,
		fuzzymatch.WithAlgorithmID(algo),
		fuzzymatch.WithCutoff(cutoff),
	)
	return nil
}

// extractCallReturnsNoError asserts the stored lastErr is nil.
// Step regex: `^the Extract call returns no error$`
func (ec *ExtractContext) extractCallReturnsNoError() error {
	if ec.lastErr != nil {
		return fmt.Errorf("expected nil error; got: %w", ec.lastErr)
	}
	return nil
}

// extractCallReturnsAnErrorMatching asserts the stored lastErr matches
// the named sentinel via errors.Is.
// Step regex: `^the Extract call returns an error matching fuzzymatch\.(ErrInvalidChoice|ErrInvalidLimit|ErrInvalidCutoff|ErrInvalidAlgoID|ErrConflictingScorer|ErrMissingScorer|ErrEmptyScorer)$`
func (ec *ExtractContext) extractCallReturnsAnErrorMatching(sentinel string) error {
	if ec.lastErr == nil {
		return fmt.Errorf("expected error matching fuzzymatch.%s; got nil", sentinel)
	}
	var want error
	switch sentinel {
	case "ErrInvalidChoice":
		want = fuzzymatch.ErrInvalidChoice
	case "ErrInvalidLimit":
		want = fuzzymatch.ErrInvalidLimit
	case "ErrInvalidCutoff":
		want = fuzzymatch.ErrInvalidCutoff
	case "ErrInvalidAlgoID":
		want = fuzzymatch.ErrInvalidAlgoID
	case "ErrConflictingScorer":
		want = fuzzymatch.ErrConflictingScorer
	case "ErrMissingScorer":
		want = fuzzymatch.ErrMissingScorer
	case "ErrEmptyScorer":
		want = fuzzymatch.ErrEmptyScorer
	default:
		return fmt.Errorf("unknown sentinel fuzzymatch.%s", sentinel)
	}
	if !errors.Is(ec.lastErr, want) {
		return fmt.Errorf("error does not match fuzzymatch.%s: %w", sentinel, ec.lastErr)
	}
	return nil
}

// extractErrorMentionsIndexAndIndex asserts the error message string
// contains both named indices. Used by the empty-Choice.Name collect-
// all scenario where errors.Join wraps one entry per offending index.
// Step regex: `^the Extract error mentions index (\d+) and index (\d+)$`
func (ec *ExtractContext) extractErrorMentionsIndexAndIndex(i, j int) error {
	if ec.lastErr == nil {
		return fmt.Errorf("expected non-nil error; got nil")
	}
	msg := ec.lastErr.Error()
	for _, idx := range []int{i, j} {
		needle := fmt.Sprintf("index %d", idx)
		if !strings.Contains(msg, needle) {
			return fmt.Errorf("error message %q does not mention %q", msg, needle)
		}
	}
	return nil
}

// extractResultHasAtMostNHits asserts the hits slice contains at most
// n entries.
// Step regex: `^the Extract result has at most (\d+) hits?$`
func (ec *ExtractContext) extractResultHasAtMostNHits(n int) error {
	if len(ec.hits) > n {
		return fmt.Errorf("extract result has %d hits; want at most %d", len(ec.hits), n)
	}
	return nil
}

// extractResultHasNHits asserts the hits slice contains exactly n
// entries.
// Step regex: `^the Extract result has (\d+) hits?$`
func (ec *ExtractContext) extractResultHasNHits(n int) error {
	if len(ec.hits) != n {
		return fmt.Errorf("extract result has %d hits; want %d", len(ec.hits), n)
	}
	return nil
}

// extractHitsAreSortedByScoreDescending walks the hits slice and
// asserts each adjacent pair respects the score-descending invariant
// (hits[i-1].Score >= hits[i].Score).
// Step regex: `^the Extract hits are sorted by score descending$`
func (ec *ExtractContext) extractHitsAreSortedByScoreDescending() error {
	for i := 1; i < len(ec.hits); i++ {
		if ec.hits[i-1].Score < ec.hits[i].Score {
			return fmt.Errorf(
				"hits not score-desc at position %d: %v before %v",
				i, ec.hits[i-1].Score, ec.hits[i].Score,
			)
		}
	}
	return nil
}

// extractHitsAreOrderedByAscendingIndexOnTies walks the hits slice and
// asserts that on equal-Score adjacent pairs the lower Index comes
// first (D-16 tie-break).
// Step regex: `^the Extract hits are ordered by ascending index on ties$`
func (ec *ExtractContext) extractHitsAreOrderedByAscendingIndexOnTies() error {
	for i := 1; i < len(ec.hits); i++ {
		prev, cur := ec.hits[i-1], ec.hits[i]
		if prev.Score == cur.Score && prev.Index >= cur.Index {
			return fmt.Errorf(
				"equal-Score pair at position %d not Index-asc: prev.Index=%d cur.Index=%d",
				i, prev.Index, cur.Index,
			)
		}
	}
	return nil
}

// topExtractHitHasChoiceName asserts the first hit's Choice.Name
// equals the expected value.
// Step regex: `^the top Extract hit has Choice\.Name "([^"]*)"$`
func (ec *ExtractContext) topExtractHitHasChoiceName(name string) error {
	if len(ec.hits) == 0 {
		return fmt.Errorf("extract result is empty; cannot check top hit Choice.Name")
	}
	if ec.hits[0].Choice.Name != name {
		return fmt.Errorf("top hit Choice.Name = %q; want %q", ec.hits[0].Choice.Name, name)
	}
	return nil
}

// extractHitAtPositionHasIndex asserts the hit at position n has the
// expected Index.
// Step regex: `^the Extract hit at position (\d+) has Index (\d+)$`
func (ec *ExtractContext) extractHitAtPositionHasIndex(pos, want int) error {
	if pos < 0 || pos >= len(ec.hits) {
		return fmt.Errorf("extract result has %d hits; cannot access position %d", len(ec.hits), pos)
	}
	if ec.hits[pos].Index != want {
		return fmt.Errorf("hits[%d].Index = %d; want %d", pos, ec.hits[pos].Index, want)
	}
	return nil
}

// extractHitAtPositionHasChoiceTag asserts the hit at position n has
// the expected Choice.Tag (compared as a string after fmt.Sprintf
// rendering).
// Step regex: `^the Extract hit at position (\d+) has Choice\.Tag "([^"]*)"$`
func (ec *ExtractContext) extractHitAtPositionHasChoiceTag(pos int, want string) error {
	if pos < 0 || pos >= len(ec.hits) {
		return fmt.Errorf("extract result has %d hits; cannot access position %d", len(ec.hits), pos)
	}
	got := fmt.Sprintf("%v", ec.hits[pos].Choice.Tag)
	if got != want {
		return fmt.Errorf("hits[%d].Choice.Tag = %q; want %q", pos, got, want)
	}
	return nil
}

// extractHitAtPositionHasScoresPopulated asserts the hit at position
// n has a non-nil Scores map with at least one entry (the
// WithBreakdown contract).
// Step regex: `^the Extract hit at position (\d+) has Scores populated$`
func (ec *ExtractContext) extractHitAtPositionHasScoresPopulated(pos int) error {
	if pos < 0 || pos >= len(ec.hits) {
		return fmt.Errorf("extract result has %d hits; cannot access position %d", len(ec.hits), pos)
	}
	if ec.hits[pos].Scores == nil {
		return fmt.Errorf("hits[%d].Scores is nil; want populated map", pos)
	}
	if len(ec.hits[pos].Scores) == 0 {
		return fmt.Errorf("hits[%d].Scores is empty; want at least one entry", pos)
	}
	return nil
}

// extractHitAtPositionHasScoresNil asserts the hit at position n has
// a nil Scores map (the no-breakdown default).
// Step regex: `^the Extract hit at position (\d+) has Scores nil$`
func (ec *ExtractContext) extractHitAtPositionHasScoresNil(pos int) error {
	if pos < 0 || pos >= len(ec.hits) {
		return fmt.Errorf("extract result has %d hits; cannot access position %d", len(ec.hits), pos)
	}
	if ec.hits[pos].Scores != nil {
		return fmt.Errorf("hits[%d].Scores = %v; want nil (no WithBreakdown)", pos, ec.hits[pos].Scores)
	}
	return nil
}

// extractOneOkIs asserts the stored ok value matches the expected
// boolean.
// Step regex: `^the ExtractOne ok is (true|false)$`
func (ec *ExtractContext) extractOneOkIs(want string) error {
	b, err := strconv.ParseBool(want)
	if err != nil {
		return fmt.Errorf("parse ok bool %q: %w", want, err)
	}
	if ec.ok != b {
		return fmt.Errorf("ExtractOne ok = %v; want %v", ec.ok, b)
	}
	return nil
}

// extractOneHitIsZero asserts the stored hit equals the zero-value
// fuzzymatch.Hit. Used by the no-match scenario.
// Step regex: `^the ExtractOne Hit is the zero value$`
func (ec *ExtractContext) extractOneHitIsZero() error {
	zero := fuzzymatch.Hit{}
	if !reflect.DeepEqual(ec.hit, zero) {
		return fmt.Errorf("ExtractOne Hit = %+v; want zero value", ec.hit)
	}
	return nil
}

// extractOneHitHasChoiceName asserts the stored hit's Choice.Name
// equals the expected value. Used by the happy-path ExtractOne
// scenario.
// Step regex: `^the ExtractOne Hit has Choice\.Name "([^"]*)"$`
func (ec *ExtractContext) extractOneHitHasChoiceName(name string) error {
	if ec.hit.Choice.Name != name {
		return fmt.Errorf("ExtractOne Hit Choice.Name = %q; want %q", ec.hit.Choice.Name, name)
	}
	return nil
}

// extractChoiceColumns captures the column indices for an extract-
// choices table. idxTag is -1 when the tag column is omitted.
type extractChoiceColumns struct {
	idxName, idxTag int
}

// resolveExtractChoiceColumns walks the header row and returns the
// column indices for name (required) and tag (optional).
func resolveExtractChoiceColumns(headerCells []*messages.PickleTableCell) (extractChoiceColumns, error) {
	cols := extractChoiceColumns{idxName: -1, idxTag: -1}
	for i, cell := range headerCells {
		switch strings.TrimSpace(cell.Value) {
		case "name":
			cols.idxName = i
		case "tag":
			cols.idxTag = i
		}
	}
	if cols.idxName < 0 {
		return cols, fmt.Errorf("extract-choices table must have a 'name' column; got header %v", headerCells)
	}
	return cols, nil
}

// parseExtractChoiceRow converts one godog row into a fuzzymatch.Choice.
// The "(empty)" sentinel in the name column yields the empty string —
// used by the empty-Choice.Name validation scenario. An empty tag cell
// leaves Choice.Tag as nil.
func parseExtractChoiceRow(cells []*messages.PickleTableCell, cols extractChoiceColumns) fuzzymatch.Choice {
	name := decodeExtractEmptySentinel(cells[cols.idxName].Value)
	var tag any
	if cols.idxTag >= 0 && cols.idxTag < len(cells) {
		raw := cells[cols.idxTag].Value
		if raw != "" {
			tag = raw
		}
	}
	return fuzzymatch.Choice{Name: name, Tag: tag}
}

// parseExtractChoices converts a godog.Table into a []fuzzymatch.Choice.
// Header-only tables (e.g. a degenerate empty-corpus scenario) return
// nil without error so the Background step can establish an empty
// state and a later step can populate it.
func parseExtractChoices(table *godog.Table) ([]fuzzymatch.Choice, error) {
	if table == nil || len(table.Rows) == 0 {
		return nil, fmt.Errorf("extract-choices table needs a header row")
	}
	cols, err := resolveExtractChoiceColumns(table.Rows[0].Cells)
	if err != nil {
		return nil, err
	}
	if len(table.Rows) == 1 {
		return nil, nil
	}
	choices := make([]fuzzymatch.Choice, 0, len(table.Rows)-1)
	for _, row := range table.Rows[1:] {
		choices = append(choices, parseExtractChoiceRow(row.Cells, cols))
	}
	return choices, nil
}

// decodeExtractEmptySentinel maps the "(empty)" string literal to "" so
// Gherkin tables can express empty-name rows for the empty-Choice.Name
// validation scenario.
func decodeExtractEmptySentinel(s string) string {
	if s == "(empty)" {
		return ""
	}
	return s
}

// parseExtractAlgo maps a Gherkin algorithm-name string to the
// corresponding fuzzymatch.AlgoID. Only the AlgoIDs used by extract
// scenarios are mapped; adding a new scenario that needs a different
// algorithm requires extending this switch.
func parseExtractAlgo(name string) (fuzzymatch.AlgoID, error) {
	switch name {
	case "Levenshtein":
		return fuzzymatch.AlgoLevenshtein, nil
	case "JaroWinkler":
		return fuzzymatch.AlgoJaroWinkler, nil
	default:
		return 0, fmt.Errorf("unknown algorithm %q in extract step", name)
	}
}

// parseSpecialCutoff resolves the symbolic cutoff names used by the
// invalid-cutoff scenario outline (NaN, +Inf, -Inf) to their
// corresponding float64 values.
func parseSpecialCutoff(name string) (float64, error) {
	switch name {
	case "NaN":
		return math.NaN(), nil
	case "+Inf":
		return math.Inf(1), nil
	case "-Inf":
		return math.Inf(-1), nil
	default:
		return 0, fmt.Errorf("unknown special cutoff %q", name)
	}
}

// newThresholdScorer constructs a single-algorithm Scorer with the
// supplied WithThreshold value. Used by the cutoff-overrides-threshold
// and contextual-cutoff scenarios so the test does not depend on
// DefaultScorer's specific threshold value.
func newThresholdScorer(threshold float64) (*fuzzymatch.Scorer, error) {
	s, err := fuzzymatch.NewScorer(
		fuzzymatch.WithAlgorithm(fuzzymatch.AlgoLevenshtein, 1.0),
		fuzzymatch.WithThreshold(threshold),
	)
	if err != nil {
		return nil, fmt.Errorf("newThresholdScorer(%v): %w", threshold, err)
	}
	return s, nil
}

// InitExtractSteps registers all extract step regexes with the supplied
// godog ScenarioContext. Each scenario gets a fresh ExtractContext via
// the Before-scenario hook so cross-scenario state never leaks.
//
// Called from algorithms_steps.go's InitializeScenario alongside
// InitScorerSteps / InitValidateSteps / InitNormalisationSteps /
// InitDeterminismSteps / InitScanSteps.
func InitExtractSteps(ctx *godog.ScenarioContext) {
	ec := &ExtractContext{}

	// Given — input setup.
	ctx.Step(
		`^I have an Extract query and choices list$`,
		ec.iHaveExtractQueryAndChoices,
	)
	ctx.Step(
		`^the Extract query is "([^"]*)"$`,
		ec.theExtractQueryIs,
	)
	ctx.Step(
		`^the Extract choices are$`,
		ec.theExtractChoicesAre,
	)

	// When — Extract / ExtractOne invocation.
	ctx.Step(
		`^I call fuzzymatch\.Extract with the default Scorer and cutoff (-?\d+\.?\d*) and limit (-?\d+)$`,
		ec.iCallExtractWithDefaultScorerCutoffLimit,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with algorithm "([^"]+)" and cutoff (-?\d+\.?\d*) and limit (-?\d+)$`,
		ec.iCallExtractWithAlgoCutoffLimit,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with algorithm "([^"]+)" and cutoff (-?\d+\.?\d*)$`,
		ec.iCallExtractWithAlgoAndCutoff,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with algorithm "([^"]+)" and cutoff (NaN|\+Inf|-Inf)$`,
		ec.iCallExtractWithAlgoAndCutoffSpecial,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with algorithm "([^"]+)" and no cutoff$`,
		ec.iCallExtractWithAlgoNoCutoff,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with a Scorer of threshold (-?\d+\.?\d*) and cutoff (-?\d+\.?\d*)$`,
		ec.iCallExtractWithScorerThresholdAndCutoff,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with a Scorer of threshold (-?\d+\.?\d*) and no cutoff$`,
		ec.iCallExtractWithScorerThresholdNoCutoff,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with the default Scorer$`,
		ec.iCallExtractWithDefaultScorerOnly,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with the default Scorer and limit (-?\d+)$`,
		ec.iCallExtractWithDefaultScorerAndLimit,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with the default Scorer and breakdown$`,
		ec.iCallExtractWithDefaultScorerAndBreakdown,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with the default Scorer and algorithm "([^"]+)"$`,
		ec.iCallExtractWithBothScorerAndAlgo,
	)
	ctx.Step(
		`^I call fuzzymatch\.Extract with no scoring option$`,
		ec.iCallExtractWithNoScoringOption,
	)
	ctx.Step(
		`^I call fuzzymatch\.ExtractOne with algorithm "([^"]+)" and cutoff (-?\d+\.?\d*)$`,
		ec.iCallExtractOneWithAlgoAndCutoff,
	)

	// Then — assertions.
	ctx.Step(
		`^the Extract call returns no error$`,
		ec.extractCallReturnsNoError,
	)
	ctx.Step(
		`^the Extract call returns an error matching fuzzymatch\.(ErrInvalidChoice|ErrInvalidLimit|ErrInvalidCutoff|ErrInvalidAlgoID|ErrConflictingScorer|ErrMissingScorer|ErrEmptyScorer)$`,
		ec.extractCallReturnsAnErrorMatching,
	)
	ctx.Step(
		`^the Extract error mentions index (\d+) and index (\d+)$`,
		ec.extractErrorMentionsIndexAndIndex,
	)
	ctx.Step(
		`^the Extract result has at most (\d+) hits?$`,
		ec.extractResultHasAtMostNHits,
	)
	ctx.Step(
		`^the Extract result has (\d+) hits?$`,
		ec.extractResultHasNHits,
	)
	ctx.Step(
		`^the Extract hits are sorted by score descending$`,
		ec.extractHitsAreSortedByScoreDescending,
	)
	ctx.Step(
		`^the Extract hits are ordered by ascending index on ties$`,
		ec.extractHitsAreOrderedByAscendingIndexOnTies,
	)
	ctx.Step(
		`^the top Extract hit has Choice\.Name "([^"]*)"$`,
		ec.topExtractHitHasChoiceName,
	)
	ctx.Step(
		`^the Extract hit at position (\d+) has Index (\d+)$`,
		ec.extractHitAtPositionHasIndex,
	)
	ctx.Step(
		`^the Extract hit at position (\d+) has Choice\.Tag "([^"]*)"$`,
		ec.extractHitAtPositionHasChoiceTag,
	)
	ctx.Step(
		`^the Extract hit at position (\d+) has Scores populated$`,
		ec.extractHitAtPositionHasScoresPopulated,
	)
	ctx.Step(
		`^the Extract hit at position (\d+) has Scores nil$`,
		ec.extractHitAtPositionHasScoresNil,
	)
	ctx.Step(
		`^the ExtractOne ok is (true|false)$`,
		ec.extractOneOkIs,
	)
	ctx.Step(
		`^the ExtractOne Hit is the zero value$`,
		ec.extractOneHitIsZero,
	)
	ctx.Step(
		`^the ExtractOne Hit has Choice\.Name "([^"]*)"$`,
		ec.extractOneHitHasChoiceName,
	)
}
