package snapshot_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

// copied is one copied test as the planted changes give it: the added test and the other test it names.
type copied struct {
	path  string
	line  int
	other string
	at    int
}

func copiedTestsIn(t *testing.T, dir string) []copied {
	t.Helper()
	s := snapshot.Build(snapshottest.Load(t, "testdata/copiedtests/"+dir), conventions.Default(), snapshottest.Readings(t))
	var got []copied
	for _, c := range s.CopiedTests.Copies {
		got = append(got, copied{c.Path, c.Line, c.Others[0].Path, c.Others[0].Line})
	}
	return got
}

// Each planted change adds, beside a test of at least 20 lines, its copy with other values and its copy with one more
// statement (the long plants of spike-notes.md, addendum 5). Both copies match the base test and each other, so both
// are marked and name the base test; the same change with one copy only (long1) marks nothing: a copy needs two
// others alike (addendum 6).
func TestBuildListsATestCopiedFromTwoOthersInEveryLanguage(t *testing.T) {
	for _, tc := range []struct {
		plant string
		want  []copied
	}{
		{"long-go", []copied{{"calc_test.go", 27, "calc_test.go", 5}, {"calc_test.go", 49, "calc_test.go", 5}}},
		{"long-python", []copied{{"tests/test_calc.py", 25, "tests/test_calc.py", 4}, {"tests/test_calc.py", 46, "tests/test_calc.py", 4}}},
		{"long-typescript", []copied{{"src/calc.test.ts", 25, "src/calc.test.ts", 3}, {"src/calc.test.ts", 47, "src/calc.test.ts", 3}}},
		{"long-rust", []copied{{"src/lib.rs", 31, "src/lib.rs", 8}, {"src/lib.rs", 54, "src/lib.rs", 8}}},
		{"long-java", []copied{{"src/test/java/calc/CalcTest.java", 29, "src/test/java/calc/CalcTest.java", 6}, {"src/test/java/calc/CalcTest.java", 52, "src/test/java/calc/CalcTest.java", 6}}},
		{"long-kotlin", []copied{{"src/test/kotlin/CalcTest.kt", 27, "src/test/kotlin/CalcTest.kt", 4}, {"src/test/kotlin/CalcTest.kt", 50, "src/test/kotlin/CalcTest.kt", 4}}},
		{"long-csharp", []copied{{"tests/Calc.Tests/CalcTests.cs", 29, "tests/Calc.Tests/CalcTests.cs", 5}, {"tests/Calc.Tests/CalcTests.cs", 53, "tests/Calc.Tests/CalcTests.cs", 5}}},
		{"long-swift", []copied{{"Tests/CalcTests/CalcTests.swift", 27, "Tests/CalcTests/CalcTests.swift", 5}, {"Tests/CalcTests/CalcTests.swift", 49, "Tests/CalcTests/CalcTests.swift", 5}}},
		{"long-dart", []copied{{"test/calc_test.dart", 27, "test/calc_test.dart", 5}, {"test/calc_test.dart", 49, "test/calc_test.dart", 5}}},
		{"long-cpp", []copied{{"tests/calc_test.cpp", 26, "tests/calc_test.cpp", 4}, {"tests/calc_test.cpp", 48, "tests/calc_test.cpp", 4}}},
	} {
		t.Run(tc.plant, func(t *testing.T) {
			if got := copiedTestsIn(t, tc.plant); fmt.Sprint(got) != fmt.Sprint(tc.want) {
				t.Errorf("Build(%s).CopiedTests = %v, want %v", tc.plant, got, tc.want)
			}
			single := "long1" + tc.plant[len("long"):]
			if got := copiedTestsIn(t, single); len(got) != 0 {
				t.Errorf("Build(%s).CopiedTests = %v, want none: one copy has one other test alike", single, got)
			}
		})
	}
}

// A parametrized or table test that gains a case is no new test, in every form that holds its cases (Java and Kotlin
// @ValueSource, C# [InlineData], Swift @Test(arguments:), TypeScript test.each, Go tables, Python parametrize, Dart
// loops): each stands beside two tests alike, and none is marked (spike-notes.md, addendum 7).
func TestBuildDoesNotListATestThatGainsACase(t *testing.T) {
	if got := copiedTestsIn(t, "parametrized"); len(got) != 0 {
		t.Errorf("Build(parametrized).CopiedTests = %v, want none", got)
	}
}

// goTest is a Go test whose body is n statements over the values first, first+1, ...: tests of one n are alike
// whatever their values, and it spans n+2 lines.
func goTest(name string, n, first int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "func %s(t *testing.T) {\n", name)
	for i := range n {
		fmt.Fprintf(&b, "\tif got := Add(%d, %d); got != %d {\n\t\tt.Fail()\n\t}\n", first+i, -(first + i), 0)
	}
	b.WriteString("}\n")
	return b.String()
}

// goTestFile is a Go test file of the given tests.
func goTestFile(tests ...string) string {
	return "package calc\n\nimport \"testing\"\n\n" + strings.Join(tests, "\n")
}

func copiesOf(t *testing.T, rules conventions.Rules, source snapshot.Source) snapshot.TestCopies {
	t.Helper()
	return snapshot.Build(source, rules, snapshottest.Readings(t)).CopiedTests
}

// An added test counts from 20 lines, from its first line to its last.
func TestBuildListsACopiedTestFromTwentyLines(t *testing.T) {
	for _, tc := range []struct {
		statements int // each statement spans 3 lines; the test 3n+2
		want       int
	}{{5, 0}, {6, 1}} { // 17 lines, then 20
		n := tc.statements
		base := map[string]string{"calc_test.go": goTestFile(goTest("TestA", n, 1), goTest("TestB", n, 10))}
		now := map[string]string{"calc_test.go": goTestFile(goTest("TestA", n, 1), goTest("TestB", n, 10), goTest("TestC", n, 20))}
		if got := copiesOf(t, conventions.Default(), snapshottest.Files(base, now)).Copies; len(got) != tc.want {
			t.Errorf("Build(a test of %d lines added beside two alike).CopiedTests = %v, want %d", 3*n+2, got, tc.want)
		}
	}
}

// Three alike tests added together in a new file: the first is named by the other two and not marked itself.
func TestBuildNamesTheFirstOfTestsAddedTogether(t *testing.T) {
	now := map[string]string{"calc_test.go": goTestFile(goTest("TestA", 7, 1), goTest("TestB", 7, 10), goTest("TestC", 7, 20))}
	got := copiesOf(t, conventions.Default(), snapshottest.Files(nil, now)).Copies
	var named []string
	for _, c := range got {
		var others []string
		for _, o := range c.Others {
			others = append(others, o.Name)
		}
		named = append(named, fmt.Sprintf("%s->%s", c.Name, strings.Join(others, ",")))
	}
	if want := "[TestB->TestA,TestC TestC->TestA,TestB]"; fmt.Sprint(named) != want {
		t.Errorf("Build(three alike tests in a new file).CopiedTests = %v, want %s", named, want)
	}
}

// A renamed test file keeps its tests: they are found at the base under the old path, so none was added.
func TestBuildReadsARenamedTestFileAtItsOldPath(t *testing.T) {
	tests := goTestFile(goTest("TestA", 7, 1), goTest("TestB", 7, 10), goTest("TestC", 7, 20))
	source := snapshottest.Files(map[string]string{"old_test.go": tests}, map[string]string{"new_test.go": tests + "\n"})
	source.Changes = []snapshot.Change{{Path: "new_test.go", From: "old_test.go", Added: 1}}
	if got := copiesOf(t, conventions.Default(), source).Copies; len(got) != 0 {
		t.Errorf("Build(a renamed test file).CopiedTests = %v, want none", got)
	}
}

// A file whose base content a partial clone lacks is not compared: its tests are not taken for added ones.
func TestBuildDoesNotCompareATestFileWithoutItsBase(t *testing.T) {
	base := map[string]string{"calc_test.go": goTestFile(goTest("TestA", 7, 1), goTest("TestB", 7, 10), goTest("TestC", 7, 20))}
	now := map[string]string{"calc_test.go": base["calc_test.go"] + "\n"}
	got := copiesOf(t, conventions.Default(), snapshottest.Lacking(snapshottest.Files(base, now), []string{"calc_test.go"}, nil))
	if len(got.Copies) != 0 || fmt.Sprint(got.NoBase) != "[calc_test.go]" {
		t.Errorf("Build(a test file without its base).CopiedTests = %v, NoBase %v, want none and [calc_test.go]", got.Copies, got.NoBase)
	}
}

// The touched test files are read in path order up to the bound; past it, a file is counted, not compared. Every test
// of a and b is added and alike, so all but the first are marked. The comparisons are bounded too: the added tests past
// the bound are counted.
func TestBuildBoundsTheTestFilesAndComparisonsItReads(t *testing.T) {
	now := map[string]string{}
	for _, f := range []string{"a", "b", "c"} {
		now[f+"_test.go"] = goTestFile(goTest("TestA", 7, 1), goTest("TestB", 7, 10), goTest("TestC", 7, 20))
	}
	rules := conventions.Default()
	rules.CopiedTestRules.Files = 2
	got := copiesOf(t, rules, snapshottest.Files(nil, now))
	var paths []string
	for _, c := range got.Copies {
		paths = append(paths, c.Path)
	}
	if fmt.Sprint(paths) != "[a_test.go a_test.go b_test.go b_test.go b_test.go]" || got.FilesOver != 1 || got.Files != 2 {
		t.Errorf("Build(3 test files, bound 2) = %v, %d over, files %d, want the five after the first of a and b, 1 over, files 2", paths, got.FilesOver, got.Files)
	}
	rules.CopiedTestRules.Comparisons = 6 + 6 // two of the six added tests, each with the six read
	if got := copiesOf(t, rules, snapshottest.Files(nil, now)); len(got.Copies) != 1 || got.CandidatesOver != 4 {
		t.Errorf("Build(bound of 12 comparisons) = %v, %d over, want 1 copy (the first names none), 4 over", got.Copies, got.CandidatesOver)
	}
	rules.CopiedTestRules.Comparisons, rules.CopiedTestRules.PerFile = 100000, 2
	got = copiesOf(t, rules, snapshottest.Files(nil, now))
	paths = nil
	for _, c := range got.Copies {
		paths = append(paths, c.Path+":"+c.Name)
	}
	if fmt.Sprint(paths) != "[a_test.go:TestB a_test.go:TestC b_test.go:TestA b_test.go:TestB]" || got.Unlisted != 1 || fmt.Sprint(got.UnlistedIn) != "[b_test.go]" || got.PerFile != 2 {
		t.Errorf("Build(2 listed per file) = %v, %d unlisted in %v, per file %d, want the first two of a and of b, 1 unlisted in b_test.go, per file 2", paths, got.Unlisted, got.UnlistedIn, got.PerFile)
	}
}

// C test functions, Catch2 and doctest cases are no functions the walk reads as tests: they are never marked.
func TestBuildDoesNotReadCOrCatchTests(t *testing.T) {
	body := strings.Repeat("    CHECK(add(1, 2) == 3);\n", 22)
	c, catch := "", ""
	for _, name := range []string{"one", "two", "three"} {
		c += "void test_" + name + "(void) {\n" + strings.ReplaceAll(body, "CHECK", "TEST_ASSERT") + "}\n\n"
		catch += "TEST_CASE(\"" + name + "\") {\n" + body + "}\n\n"
	}
	now := map[string]string{"tests/test_calc.c": c, "tests/calc_test.cpp": "#include <catch2/catch_test_macros.hpp>\n\n" + catch,
		"tests/calc_doctest.cpp": "#include <doctest/doctest.h>\n\n" + catch}
	if got := copiesOf(t, conventions.Default(), snapshottest.Files(nil, now)).Copies; len(got) != 0 {
		t.Errorf("Build(C, Catch2 and doctest tests alike).CopiedTests = %v, want none", got)
	}
}

// A sign before a number is part of the value: a copy whose values lost their minus signs is still alike.
func TestBuildReadsASignedNumberAsOneValue(t *testing.T) {
	base := map[string]string{"calc_test.go": goTestFile(goTest("TestA", 7, 1), goTest("TestB", 7, 10))}
	now := map[string]string{"calc_test.go": goTestFile(goTest("TestA", 7, 1), goTest("TestB", 7, 10),
		strings.ReplaceAll(goTest("TestC", 7, 20), ", -", ", "))}
	if got := copiesOf(t, conventions.Default(), snapshottest.Files(base, now)).Copies; len(got) != 1 {
		t.Errorf("Build(a copy with its signs dropped).CopiedTests = %v, want it listed", got)
	}
}

// A test under the floor of tokens or of statements is not compared, however many lines it spans; with the floor
// lowered, the same tests are.
func TestBuildComparesTestsFromTheFloorsOfTokensAndStatements(t *testing.T) {
	oneStatement := func(name string) string { // one call over 22 lines
		return "func " + name + "(t *testing.T) {\n\tcheck(t,\n" + strings.Repeat("\t\t1,\n", 20) + "\t)\n}\n"
	}
	fewTokens := func(name string) string { // two calls, 6 tokens, over 24 lines
		return "func " + name + "(t *testing.T) {\n\ta()\n" + strings.Repeat("\n", 20) + "\tb()\n}\n"
	}
	for _, tc := range []struct {
		name  string
		test  func(string) string
		lower func(*conventions.CopiedTestRules)
	}{
		{"one statement", oneStatement, func(c *conventions.CopiedTestRules) { c.Statements = 1 }},
		{"6 tokens", fewTokens, func(c *conventions.CopiedTestRules) { c.Tokens = 1 }},
	} {
		base := map[string]string{"calc_test.go": goTestFile(tc.test("TestA"), tc.test("TestB"))}
		now := map[string]string{"calc_test.go": goTestFile(tc.test("TestA"), tc.test("TestB"), tc.test("TestC"))}
		rules := conventions.Default()
		if got := copiesOf(t, rules, snapshottest.Files(base, now)).Copies; len(got) != 0 {
			t.Errorf("Build(tests of %s).CopiedTests = %v, want none", tc.name, got)
		}
		tc.lower(&rules.CopiedTestRules)
		if got := copiesOf(t, rules, snapshottest.Files(base, now)).Copies; len(got) != 1 {
			t.Errorf("Build(tests of %s, floor lowered).CopiedTests = %v, want one", tc.name, got)
		}
	}
}

// A declared test that holds a test call is a test, and so is the call's closure; the two are never alike with each
// other, so a suite of two statements, a test and one more, added beside one test alike is no copy.
func TestBuildDoesNotCompareATestWithTheTestInsideIt(t *testing.T) {
	var body string
	for i := range 22 {
		body += fmt.Sprintf("  expect(add%d(1, 2)).toBe(3);\n", i)
	}
	base := map[string]string{"tests/calc.test.ts": "it('adds', () => {\n" + body + "});\n"}
	now := map[string]string{"tests/calc.test.ts": base["tests/calc.test.ts"] +
		"\nexport function suite() {\n  it('adds again', () => {\n" + body + "  });\n  done();\n}\n"}
	if got := copiesOf(t, conventions.Default(), snapshottest.Files(base, now)).Copies; len(got) != 0 {
		t.Errorf("Build(a suite holding a test, beside one test alike).CopiedTests = %v, want none", got)
	}
}

// A test added above the tests it is like is still a copy, named after the earliest test the change did not add; a
// test of the same length unlike them is none.
func TestBuildListsATestAddedAboveItsLookalikesAndNoTestUnlikeThem(t *testing.T) {
	unlike := func(name string) string { // as long as goTest(name, 7, ...) and as many windows, with other calls
		var b strings.Builder
		fmt.Fprintf(&b, "func %s(t *testing.T) {\n", name)
		for i := range 7 {
			fmt.Fprintf(&b, "\ts := NewStore(t.TempDir())\n\tdefer s.Close()\n\ts.Put(\"k\", %d)\n", i)
		}
		b.WriteString("}\n")
		return b.String()
	}
	base := map[string]string{"calc_test.go": goTestFile(goTest("TestA", 7, 1), goTest("TestB", 7, 10))}
	now := map[string]string{"calc_test.go": goTestFile(goTest("TestC", 7, 20), goTest("TestA", 7, 1), goTest("TestB", 7, 10), unlike("TestD"))}
	got := copiesOf(t, conventions.Default(), snapshottest.Files(base, now)).Copies
	if len(got) != 1 || got[0].Name != "TestC" || got[0].Others[0].Name != "TestA" {
		t.Errorf("Build(TestC added above TestA and TestB, TestD unlike them).CopiedTests = %v, want TestC named after TestA", got)
	}
}
