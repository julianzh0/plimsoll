package shape

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/answer"
	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

// alikeGoTests is a Go test file of tests alike: each n statements over its own values.
func alikeGoTests(names ...string) string {
	var b strings.Builder
	b.WriteString("package calc\n\nimport \"testing\"\n")
	for k, name := range names {
		fmt.Fprintf(&b, "\nfunc %s(t *testing.T) {\n", name)
		for i := range 7 {
			fmt.Fprintf(&b, "\tif got := Add(%d, %d); got != 0 {\n\t\tt.Fail()\n\t}\n", 10*k+i, -(10*k + i))
		}
		b.WriteString("}\n")
	}
	return b.String()
}

func TestDetectMarksATestCopiedFromTwoOthers(t *testing.T) {
	base := map[string]string{"calc_test.go": alikeGoTests("TestA", "TestB")}
	now := map[string]string{"calc_test.go": alikeGoTests("TestA", "TestB", "TestC")}
	source := snapshottest.Files(base, now)
	found := detect(t, source, conventions.Default())
	got := marksOf(found, ruleCopiedTest)
	wantHint := "read lines 53–75 beside `calc_test.go` `TestA` (lines 5–27), one of the 2 tests like it; `explain` names them all."
	if len(got) != 1 || got[0].ID != "shape.copied-test:calc_test.go:TestC" || got[0].Change != answer.New || got[0].Confidence != answer.Candidate ||
		got[0].Subject.Kind != "test" || !slices.Equal(got[0].Subject.Paths, []string{"calc_test.go"}) || !slices.Equal(got[0].Subject.Names, []string{"TestC"}) ||
		got[0].Measured.Value != 2 || *got[0].Measured.Limit != 2 || got[0].Hint != wantHint {
		t.Errorf("Detect(a test added beside two alike) copied-test marks = %+v, want one new candidate, 2 tests alike, hint %q", got, wantHint)
	}
	if len(got) == 1 {
		if sentence := (Detector{}).Wording(got[0]); !strings.Contains(sentence, "`calc_test.go` `TestC`") || !strings.Contains(sentence, "2 other tests") {
			t.Errorf("Wording(copied test) = %q, want the test and its 2 other tests named", sentence)
		}
		evidence := strings.Join((Detector{}).Explain(snapshot.Build(source, conventions.Default(), snapshottest.Readings(t)), got[0]), "\n")
		if slices.ContainsFunc(found.NotAnalysed, func(s string) bool { return strings.Contains(s, "copied tests") || strings.Contains(s, "copies") }) {
			t.Errorf("Detect(nothing past a bound).NotAnalysed = %q, want no copied-test entry", found.NotAnalysed)
		}
		for _, want := range []string{"lines now: 53–75 (23 lines)", "(lines 5–27): alike, the one it is named a copy of", "(lines 29–51): alike\n", "`calc_test.go` `TestA` (lines 5–27)", "`calc_test.go` `TestB` (lines 29–51)", "windows of 5 tokens"} {
			if !strings.Contains(evidence, want) {
				t.Errorf("Explain(copied test) = %q, want it to hold %q", evidence, want)
			}
		}
		for _, c := range []struct {
			marks []answer.Mark
			want  string
		}{
			{got, "1 added test, nearly the same as at least 2 other tests of the touched test files, is listed"},
			{[]answer.Mark{got[0], got[0]}, "2 added tests, each nearly the same as at least 2 other tests of the touched test files, are listed"},
		} {
			if clause := copiedTestsInStanding(c.marks); clause != c.want {
				t.Errorf("copiedTestsInStanding(%d copied tests) = %q, want %q", len(c.marks), clause, c.want)
			}
		}
	}
}

func TestDetectSaysWhichTestFilesItDidNotCompare(t *testing.T) {
	now := map[string]string{}
	for _, f := range []string{"a", "b", "c"} {
		now[f+"_test.go"] = alikeGoTests("TestA", "TestB", "TestC")
	}
	rules := conventions.Default()
	rules.CopiedTestRules.Files, rules.CopiedTestRules.PerFile = 2, 1
	found := detect(t, snapshottest.Files(nil, now), rules)
	for _, want := range []string{"1 touched file with test code was not compared for copied tests (at most 2 are, in path order)",
		"3 added tests nearly the same as other tests are not listed, past 1 in one file: `a_test.go`, `b_test.go`"} {
		if !slices.ContainsFunc(found.NotAnalysed, func(s string) bool { return strings.Contains(s, want) }) {
			t.Errorf("Detect(3 test files, bound 2, 1 listed per file).NotAnalysed = %q, want %q", found.NotAnalysed, want)
		}
	}
}
