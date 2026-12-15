package snapshot_test

import (
	"fmt"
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
