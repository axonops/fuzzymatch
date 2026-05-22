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

// main_test.go pins the extract-demo program's stdout byte-for-byte
// across runs and platforms. Mirror of the scan-demo example's
// stdout golden pattern (os.Pipe redirect + line-by-line diff with
// strconv.Itoa line numbering).
//
// The committed `want` constant captures the exact bytes Extract /
// ExtractOne produce on the four demonstration sections. Any drift in
// any of the following sources surfaces here:
//
//   - Scorer or algorithm score values (algorithm internals change,
//     Normalise change, weight-normalisation change).
//   - Extract sort key — (Score desc, Index asc).
//   - Cutoff filter inclusion semantics.
//   - WithBreakdown map population (key set must remain stable across
//     the Scorer composition).
//   - AlgoIDs() canonical iota order (printBreakdown iterates it).
//   - DefaultScorer composition field set.
//
// The same drift would ALSO surface in
// testdata/golden/extract-default.json. The two gates corroborate.
//
// Regeneration workflow: write `const want = ""` placeholder, run
// `go test`, copy the printed "got" lines into want, re-run — must
// pass. Every update must be deliberate and reviewed: the score
// values are evidence that Extract + DefaultScorer produce the
// documented Phase 10 outputs on this corpus.

package main

import (
	"bytes"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

// want is the committed, byte-stable expected stdout of the
// extract-demo example. Regenerate by running `go run .` from
// examples/extract-demo/ and pasting the output here. Any diff
// requires a deliberate, reviewed update.
const want = `Section 1: WithScorer + WithCutoff + WithLimit (top-3 matches)

  Index  Name                      Score
  -----  ------------------------  ------
  [  0]  user_id                   1.0000
  [  1]  userId                    1.0000
  [  2]  USER_ID                   1.0000
  (3 hit(s))

Section 2: WithAlgorithmID (single-algorithm Levenshtein, top-3)

  Index  Name                      Score
  -----  ------------------------  ------
  [  0]  user_id                   1.0000
  [  1]  userId                    0.7143
  [  3]  user_id_v2                0.7000
  (3 hit(s))

Section 3: WithBreakdown (per-algorithm breakdown map)

  Index  Name                      Score
  -----  ------------------------  ------
  [  0]  user_id                   1.0000
      DamerauLevenshteinOSA     1.0000
      JaroWinkler               1.0000
      QGramJaccard              1.0000
      SorensenDice              1.0000
      TokenJaccard              1.0000
      DoubleMetaphone           1.0000
  (1 hit(s))

Section 4: ExtractOne (single best + no-match path)

  happy:  [  0]  user_id                   1.0000
  no-match: (zero-Hit, false, nil)
`

// TestExample_Output captures the example's stdout by redirecting
// os.Stdout to a pipe, running main(), and restoring os.Stdout. It
// compares the captured bytes to the committed `want` constant.
//
// The test is in package main (not main_test) so it can call main()
// directly without spawning a subprocess — this avoids requiring a Go
// toolchain at test time and keeps the test deterministic on all CI
// platforms (mirrors examples/scan-demo/main_test.go).
func TestExample_Output(t *testing.T) {
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("TestExample_Output: os.Pipe: %v", err)
	}
	os.Stdout = w
	defer func() { os.Stdout = origStdout }()

	main()

	if err := w.Close(); err != nil {
		t.Fatalf("TestExample_Output: pipe close: %v", err)
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("TestExample_Output: io.Copy from pipe: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("TestExample_Output: pipe close (reader): %v", err)
	}

	got := buf.String()
	if got == want {
		return
	}
	gotLines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	wantLines := strings.Split(strings.TrimRight(want, "\n"), "\n")
	if len(gotLines) != len(wantLines) {
		t.Errorf("TestExample_Output: line count mismatch (got %d, want %d).\nFull diff below:\n--- got ---\n%s\n--- want ---\n%s",
			len(gotLines), len(wantLines), got, want)
		return
	}
	var differing []string
	for i := range wantLines {
		if gotLines[i] != wantLines[i] {
			differing = append(differing,
				"  line "+strconv.Itoa(i+1)+":\n    got:  "+gotLines[i]+"\n    want: "+wantLines[i])
		}
	}
	t.Errorf("TestExample_Output: %d line(s) differ. Update the `want` constant if the change is intentional.\n%s",
		len(differing), strings.Join(differing, "\n"))
}
