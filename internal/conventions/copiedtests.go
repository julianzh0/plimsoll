package conventions

import "regexp"

// CopiedTestRules are the numbers and forms of the copied-test mark: a test a change adds that is nearly the same as at
// least two other tests of the test files the change touched. They are the rule measured blind on agent pull requests
// (US-100, rule R4); a change to them is a new measurement.
type CopiedTestRules struct {
	Lines, Tokens, Statements int // a test counts from this many lines (an added one), tokens and statements of its body
	Window                    int // tokens in one compared window
	// Alike is the share of the two tests' windows, together, that both hold, from which two tests are alike, as a
	// fraction: Alike[0] / Alike[1].
	Alike  [2]int
	Others int // other tests alike that make an added test a copy
	// Call is a call whose closure argument is a test (TypeScript's it and test, Dart's test and testWidgets, ...); it
	// is looked for this many nodes above the closure.
	Call      *regexp.Regexp
	CallDepth int
	// HeadLines and AttributeLines are where a declared test's head is read: its first lines, and the attribute or
	// annotation lines right above it.
	HeadLines, AttributeLines int
	// Files and Comparisons bound one question's work (docs/guarantees.md, "Work"): the touched files with test code
	// read, in path order, and the comparisons of an added test with another; the rest are counted as not compared.
	Files, Comparisons int
	// PerFile is how many copied tests of one file are listed, so asking `report` for that file reaches each one
	// (docs/guarantees.md, "Answer size"); the rest are counted.
	PerFile int
	// AttributeOpeners start the attribute or annotation lines above a declared test that are read as its head.
	AttributeOpeners []string
	// Source is where the rule's limit comes from, as an answer says it.
	Source string
}

func defaultCopiedTestRules() CopiedTestRules {
	return CopiedTestRules{
		Lines: 20, Tokens: 20, Statements: 2, Window: 5, Alike: [2]int{4, 5}, Others: 2,
		Call:      regexp.MustCompile(`^(?:t\.)?(?P<word>it|test|testWidgets)(?:\.\w+)*[ \t]*\(`),
		CallDepth: 5, HeadLines: 4, AttributeLines: 3,
		Files: 20, Comparisons: 100000, PerFile: 20, AttributeOpeners: []string{"#[", "@", "["},
		Source: "plimsoll's rule, read blind on agent pull requests: 26 of 40 such tests were worth acting on",
	}
}

// withTestWords gives each language entry its literal words and case lists.
//
// The literal words are the words that are values in a test's body (true, null, ...), as the rule was measured: one
// list that each entry carries. The case lists open the cases a parametrized test declares in its head, so a test that
// gains a case keeps its key (US-100, rule R4); an opener holding "[" stands for its whole bracket.
func withTestWords(languages []Language) []Language {
	literalWords := []string{"true", "false", "nil", "null", "None", "True", "False", "undefined", "nullptr", "NULL", "YES", "NO"}
	caseLists := map[string][]string{
		"java": {"@ValueSource", "@CsvSource", "@EnumSource"}, "kotlin": {"@ValueSource", "@CsvSource", "@EnumSource"},
		"csharp": {"[InlineData", "[TestCase", "[DataRow"}, "typescript": {".each"}, "python": {"parametrize"},
		"rust": {"#[case"}, "swift": {"arguments:"},
	}
	for i := range languages {
		languages[i].LiteralWords, languages[i].CaseLists = literalWords, caseLists[languages[i].Name]
	}
	return languages
}
