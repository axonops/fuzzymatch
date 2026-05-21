# Phase 10 BDD coverage: one-to-many Extract / ExtractOne search API.
#
# Mandatory scenario classes per 10-CONTEXT.md §7 (the bdd-scenario-
# reviewer gate). Every public-API shape and every documented behaviour
# has at least one scenario; the scenario titles use consumer language
# (search-API vocabulary — "hit", "cutoff", "limit") rather than
# internal decision tags so the feature file reads cleanly on its own.
#
#   1.  Happy path with composite Scorer + cutoff + limit
#   2.  Single-algorithm scoring path returns top-N
#   3.  Explicit cutoff overrides the Scorer threshold
#   4.  Missing cutoff in Scorer mode falls back to the Scorer threshold
#   5.  Missing cutoff in Algo mode falls back to zero
#   6.  Limit of zero returns every passing match
#   7.  Limit larger than the corpus returns every passing match
#   8.  Equal scores ordered by ascending input index (tie-break)
#   9.  ExtractOne returns no-match when no choice passes the cutoff
#  10.  ExtractOne returns the top match when one exists
#  11.  WithBreakdown populates per-algorithm scores
#  12.  Empty Choice.Name returns a validation error listing every offending index
#  13.  Negative limit returns a validation error
#  14.  Invalid cutoff values return a validation error
#  15.  Supplying both a Scorer and an algorithm returns a validation error
#  16.  Supplying neither a Scorer nor an algorithm returns a validation error
#  17.  Choice.Tag round-trips unchanged into Hit.Choice.Tag
#  18.  Duplicate Choice names with distinct Tags both appear in the result
#  19.  Extract is pure-function — goleak confirms no goroutine leaks
#
# goleak.VerifyTestMain (tests/bdd/bdd_test.go) gates scenario 19's
# implicit "no goroutine leak" invariant. Extract is documented as a
# pure-function library — no goroutines, no channels, no mutexes — so
# any future regression that introduces background work fails this gate.

@extract
Feature: One-to-many Extract API (Phase 10)
  The Extract and ExtractOne functions return the top candidates in a
  choices slice most similar to a query string, scored either by a
  composite Scorer (WithScorer) or by a single algorithm
  (WithAlgorithmID). Results are sorted by (Score desc, Index asc) and
  filtered by an inclusive cutoff. Background is documented in
  docs/requirements.md §13 and docs/extract.md.

  Background:
    Given I have an Extract query and choices list

  @extract @happy
  Scenario: Composite Scorer returns top matches above the cutoff
    Given the Extract query is "user_id"
    And the Extract choices are
      | name      | tag |
      | userId    |     |
      | unrelated |     |
      | USER_ID   |     |
    When I call fuzzymatch.Extract with the default Scorer and cutoff 0.7 and limit 2
    Then the Extract call returns no error
    And the Extract result has at most 2 hits
    And the Extract hits are sorted by score descending

  @extract @algo
  Scenario: Single-algorithm scoring returns top matches above the cutoff
    Given the Extract query is "hello"
    And the Extract choices are
      | name  | tag |
      | hello |     |
      | hellp |     |
      | world |     |
    When I call fuzzymatch.Extract with algorithm "Levenshtein" and cutoff 0.0 and limit 3
    Then the Extract call returns no error
    And the Extract result has at most 3 hits
    And the top Extract hit has Choice.Name "hello"

  @extract @cutoff
  Scenario: Explicit cutoff overrides the Scorer threshold
    Given the Extract query is "hello"
    And the Extract choices are
      | name  | tag |
      | hello |     |
      | world |     |
    When I call fuzzymatch.Extract with a Scorer of threshold 1.0 and cutoff 0.0
    Then the Extract call returns no error
    And the Extract result has 2 hits

  @extract @cutoff @contextual
  Scenario: Missing cutoff in Scorer mode falls back to the Scorer threshold
    Given the Extract query is "hello"
    And the Extract choices are
      | name  | tag |
      | hello |     |
      | world |     |
    When I call fuzzymatch.Extract with a Scorer of threshold 1.0 and no cutoff
    Then the Extract call returns no error
    And the Extract result has 1 hits
    And the top Extract hit has Choice.Name "hello"

  @extract @cutoff @contextual
  Scenario: Missing cutoff in Algo mode falls back to zero
    Given the Extract query is "hello"
    And the Extract choices are
      | name                 | tag |
      | hello                |     |
      | world                |     |
      | completely-unrelated |     |
    When I call fuzzymatch.Extract with algorithm "Levenshtein" and no cutoff
    Then the Extract call returns no error
    And the Extract result has 3 hits

  @extract @limit
  Scenario: Limit of zero returns every passing match
    Given the Extract query is "x"
    And the Extract choices are
      | name | tag |
      | x    |     |
      | y    |     |
      | z    |     |
      | aa   |     |
      | bb   |     |
    When I call fuzzymatch.Extract with algorithm "Levenshtein" and cutoff 0.0 and limit 0
    Then the Extract call returns no error
    And the Extract result has 5 hits

  @extract @limit
  Scenario: Limit larger than the corpus returns every passing match
    Given the Extract query is "x"
    And the Extract choices are
      | name | tag |
      | x    |     |
      | y    |     |
      | z    |     |
    When I call fuzzymatch.Extract with algorithm "Levenshtein" and cutoff 0.0 and limit 100
    Then the Extract call returns no error
    And the Extract result has 3 hits

  @extract @tiebreak
  Scenario: Equal scores ordered by ascending input index
    Given the Extract query is "x"
    And the Extract choices are
      | name | tag |
      | y    |     |
      | z    |     |
    When I call fuzzymatch.Extract with algorithm "Levenshtein" and cutoff 0.0
    Then the Extract call returns no error
    And the Extract result has 2 hits
    And the Extract hits are ordered by ascending index on ties
    And the Extract hit at position 0 has Index 0

  @extract @extractone
  Scenario: ExtractOne returns no-match when no choice passes the cutoff
    Given the Extract query is "zzzzzzzzz"
    And the Extract choices are
      | name   | tag |
      | userId |     |
    When I call fuzzymatch.ExtractOne with algorithm "Levenshtein" and cutoff 0.99
    Then the Extract call returns no error
    And the ExtractOne ok is false
    And the ExtractOne Hit is the zero value

  @extract @extractone
  Scenario: ExtractOne returns the top match when one exists
    Given the Extract query is "hello"
    And the Extract choices are
      | name  | tag |
      | hello |     |
      | world |     |
    When I call fuzzymatch.ExtractOne with algorithm "Levenshtein" and cutoff 0.0
    Then the Extract call returns no error
    And the ExtractOne ok is true
    And the ExtractOne Hit has Choice.Name "hello"

  @extract @breakdown
  Scenario: WithBreakdown populates per-algorithm scores
    Given the Extract query is "hello"
    And the Extract choices are
      | name  | tag |
      | hello |     |
    When I call fuzzymatch.Extract with the default Scorer and breakdown
    Then the Extract call returns no error
    And the Extract result has 1 hits
    And the Extract hit at position 0 has Scores populated

  @extract @breakdown
  Scenario: Omitting WithBreakdown leaves Hit.Scores nil
    Given the Extract query is "hello"
    And the Extract choices are
      | name  | tag |
      | hello |     |
    When I call fuzzymatch.Extract with the default Scorer
    Then the Extract call returns no error
    And the Extract result has 1 hits
    And the Extract hit at position 0 has Scores nil

  @extract @validation @empty-name
  Scenario: Empty Choice.Name returns a validation error listing every offending index
    Given the Extract query is "q"
    And the Extract choices are
      | name    | tag |
      | a       |     |
      | (empty) |     |
      | b       |     |
      | (empty) |     |
    When I call fuzzymatch.Extract with the default Scorer
    Then the Extract call returns an error matching fuzzymatch.ErrInvalidChoice
    And the Extract error mentions index 1 and index 3

  @extract @validation @limit
  Scenario: Negative limit returns a validation error
    Given the Extract query is "q"
    And the Extract choices are
      | name | tag |
      | x    |     |
    When I call fuzzymatch.Extract with the default Scorer and limit -1
    Then the Extract call returns an error matching fuzzymatch.ErrInvalidLimit

  @extract @validation @cutoff
  Scenario Outline: Invalid cutoff values return a validation error
    Given the Extract query is "q"
    And the Extract choices are
      | name | tag |
      | x    |     |
    When I call fuzzymatch.Extract with algorithm "Levenshtein" and cutoff <cutoff>
    Then the Extract call returns an error matching fuzzymatch.ErrInvalidCutoff

    Examples:
      | cutoff | note         |
      | NaN    | not a number |
      | +Inf   | positive Inf |
      | -Inf   | negative Inf |
      | -0.5   | below zero   |
      | 1.5    | above one    |

  @extract @validation @scorer-xor
  Scenario: Supplying both a Scorer and an algorithm returns a validation error
    Given the Extract query is "q"
    And the Extract choices are
      | name | tag |
      | x    |     |
    When I call fuzzymatch.Extract with the default Scorer and algorithm "Levenshtein"
    Then the Extract call returns an error matching fuzzymatch.ErrConflictingScorer

  @extract @validation @scorer-xor
  Scenario: Supplying neither a Scorer nor an algorithm returns a validation error
    Given the Extract query is "q"
    And the Extract choices are
      | name | tag |
      | x    |     |
    When I call fuzzymatch.Extract with no scoring option
    Then the Extract call returns an error matching fuzzymatch.ErrMissingScorer

  @extract @passthrough
  Scenario: Choice.Tag round-trips unchanged into Hit.Choice.Tag
    Given the Extract query is "x"
    And the Extract choices are
      | name | tag      |
      | x    | my-token |
    When I call fuzzymatch.Extract with algorithm "Levenshtein" and cutoff 0.0
    Then the Extract call returns no error
    And the Extract hit at position 0 has Choice.Tag "my-token"

  @extract @duplicate
  Scenario: Duplicate Choice names with distinct Tags both appear in the result
    Given the Extract query is "id"
    And the Extract choices are
      | name | tag          |
      | id   | users-table  |
      | id   | orders-table |
    When I call fuzzymatch.Extract with algorithm "Levenshtein" and cutoff 0.0
    Then the Extract call returns no error
    And the Extract result has 2 hits
    And the Extract hit at position 0 has Choice.Tag "users-table"
    And the Extract hit at position 1 has Choice.Tag "orders-table"

  @extract @goleak
  Scenario: Extract leaves no goroutines behind (pure-function guarantee)
    # Extract is documented as pure-function: no goroutines, no
    # channels, no mutexes. goleak.VerifyTestMain in
    # tests/bdd/bdd_test.go gates the implicit invariant — any
    # regression that introduces background work fails this scenario
    # AND every other BDD scenario in the suite.
    Given the Extract query is "hello"
    And the Extract choices are
      | name  | tag |
      | hello |     |
      | world |     |
    When I call fuzzymatch.Extract with algorithm "Levenshtein" and cutoff 0.0
    Then the Extract call returns no error
    And the Extract result has 2 hits
