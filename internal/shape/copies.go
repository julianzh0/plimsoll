package shape

import (
	"fmt"
	"slices"

	"github.com/julianzh0/plimsoll/internal/answer"
	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// ruleCopiedTest is a test the change added that is nearly the same as at least two other tests of the test files it
// touched (shown in `report` only).
const ruleCopiedTest = "copied-test"

// testID names a test: its path, its name (a closure test's call word), and #n from the second test of that name in
// its file on.
func testID(t snapshot.TestAt) string {
	if t.Nth > 1 {
		return fmt.Sprintf("%s:%s#%d", t.Path, t.Name, t.Nth)
	}
	return t.Path + ":" + t.Name
}

// testNamed names a test in an answer: its path, its name, and its lines.
func testNamed(t snapshot.TestAt) string {
	return fmt.Sprintf("`%s` `%s` (lines %d–%d)", t.Path, t.Name, t.Line, t.EndLine)
}

// copiedTestMarks are the items of the tests the change added beside at least two tests alike.
func copiedTestMarks(s snapshot.Snapshot) []answer.Mark {
	others := float64(s.CopiedTests.Others)
	var marks []answer.Mark
	for _, c := range s.CopiedTests.Copies {
		marks = append(marks, answer.Mark{
			ID:         answer.ID(name, ruleCopiedTest, testID(c.TestAt)),
			Change:     answer.New,
			Subject:    answer.Subject{Kind: "test", Paths: []string{c.Path}, Names: []string{c.Name}},
			Confidence: answer.Candidate,
			Measured: answer.Measured{Value: float64(len(c.Others)), Limit: &others, Unit: "other tests alike",
				LimitSource: "plimsoll's rule, read blind on agent pull requests: 26 of 40 such tests were worth acting on"},
			Hint: fmt.Sprintf("read lines %d–%d beside %s, one of the %d tests it is alike; `explain` names each.",
				c.Line, c.EndLine, testNamed(c.Others[0]), len(c.Others)),
		})
	}
	return marks
}

// copiedTestSentence says a test the change added is nearly the same as other tests.
func copiedTestSentence(m answer.Mark) string {
	return fmt.Sprintf("`%s` `%s` is new in this change and nearly the same as %s of the test files the change touched, "+
		"values aside: it could be one more case of one of them.",
		m.Subject.Paths[0], m.Subject.Names[0], answer.Plural(int(m.Measured.Value), "other test"))
}

// copiedTestsNotAnalysed are the touched test files and added tests the copied-test rule did not compare.
func copiedTestsNotAnalysed(c snapshot.TestCopies) []string {
	var found []string
	if c.FilesOver > 0 {
		found = append(found, fmt.Sprintf("%s for copied tests (at most %d are, in path order)",
			answer.Agree(c.FilesOver, "touched file with test code was not compared", "touched files with test code were not compared"), c.Files))
	}
	if c.CandidatesOver > 0 {
		found = append(found, answer.Agree(c.CandidatesOver, "added test was not compared with the other tests, past the bound on comparisons",
			"added tests were not compared with the other tests, past the bound on comparisons"))
	}
	if c.Unlisted > 0 {
		found = append(found, fmt.Sprintf("%s, past %d in one file: %s", answer.Agree(c.Unlisted,
			"added test nearly the same as other tests is not listed", "added tests nearly the same as other tests are not listed"),
			c.PerFile, answer.Named(c.UnlistedIn)))
	}
	if len(c.NoBase) > 0 {
		found = append(found, fmt.Sprintf("the base content of %s is missing, so %s tests were not compared for copies: %s",
			answer.Plural(len(c.NoBase), "touched test file"), answer.Its(len(c.NoBase)), answer.Named(c.NoBase)))
	}
	return found
}

// copiedTestsInStanding is the status clause of the copied-test items: how many.
func copiedTestsInStanding(items []answer.Mark) string {
	n, others := 0, 0
	for _, m := range items {
		if answer.RuleOf(m.ID) == ruleCopiedTest {
			n, others = n+1, int(*m.Measured.Limit)
		}
	}
	if n == 0 {
		return ""
	}
	return answer.Agree(n, fmt.Sprintf("added test nearly the same as at least %d others is listed", others),
		fmt.Sprintf("added tests nearly the same as at least %d others are listed", others))
}

// copiedTestEvidence is what a copied test was compared with: its lines, every other test alike, and how tests are
// compared. Only paths, names, lines and counts.
func copiedTestEvidence(s snapshot.Snapshot, m answer.Mark) []string {
	i := slices.IndexFunc(s.CopiedTests.Copies, func(c snapshot.CopiedTest) bool { return answer.ID(name, ruleCopiedTest, testID(c.TestAt)) == m.ID })
	if i < 0 {
		return nil
	}
	c, rule := s.CopiedTests.Copies[i], s.CopiedTests
	lines := []string{fmt.Sprintf("lines now: %d–%d (%s); added in this change: no test of its name and head at the base",
		c.Line, c.EndLine, answer.Plural(c.EndLine-c.Line+1, "line"))}
	for k, o := range c.Others {
		role := "alike"
		if k == 0 {
			role = "alike, the one it is named a copy of"
		}
		lines = append(lines, fmt.Sprintf("%s: %s", testNamed(o), role))
	}
	return append(lines, fmt.Sprintf("compared: the bodies' windows of %d tokens, values (strings, numbers, true, null and the like) "+
		"as one; two tests are alike when at least %d in %d of the windows either holds are in both; a test is a copy when "+
		"at least %d others are alike; only the test files the change touched (at most %d) are compared",
		rule.Window, rule.Alike[0], rule.Alike[1], rule.Others, rule.Files))
}
