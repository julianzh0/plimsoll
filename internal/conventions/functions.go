package conventions

import "regexp"

// FunctionKinds names, by the kinds of a grammar's nodes, what a function is and what counts in it.
type FunctionKinds struct {
	Declared      []string // kinds that declare a function when they hold a body
	Bodies        []string // kinds of a function's body
	BodyAfter     bool     // the body is the node after the signature, not a child of it (Dart)
	Closures      []string // functions written inside an expression: measured on their own, never counted in the one around
	NamedClosures []string // closures that are listed when a NamedBy parent names them outside every function
	NamedBy       []string // parents that give such a closure its name
	Ifs           []string
	ElseClauses   []string // a node that holds an else branch, where the grammar has one
	FlatBranches  []string // branches that count 1 without nesting (Python's elif)
	Nesting       []string // loops, switches, catches, conditional expressions: 1 plus their nesting, and one level deeper inside
	Logic         []string // boolean operator tokens
	Parentheses   []string // kinds a tree of boolean operators continues through
	Markup        []string // kinds inside which nothing counts
	DepthIfs      []string // for the nesting measure: the if kinds
	Depth         []string // for the nesting measure: the other kinds that open a level
	Blocks        []string // kinds whose named children are a block's statements
	SwitchBlocks  []string // of Blocks, those whose children count only when their kind ends in "statement" or "declaration"
	Declarators   []string // kinds the name search descends through to the innermost one (C, C++: int *f(), T& A::f())
	Names         []string // kinds that name a function besides identifiers (C++: ~Foo, operator+)
	MisreadIn     []string // kinds a declared function never stands in directly: one there is a macro the grammar misread (C, C++)
}

// FunctionRules are the shared rules of the function marks: what is left out, and every number but the two limits.
type FunctionRules struct {
	BlockStatements, BlockTokens      int     // a repeated block: at least this many sibling statements and tokens
	Run                               int     // tokens in one compared run
	MovedShare, CopyShare             float64 // the share of a function's tokens found moved, or copied, that leaves it out
	ExtractedShare, LikeBody          float64 // a new function with fewer added lines than this share is extracted; bodies this alike match
	CopyFiles, LongNames              int     // files compared per copy search; long names searched for
	LongNameLength, NameLength        int     // a long name has at least this many characters; a shorter function name is not searched
	MinifiedLineBytes                 int     // a file whose lines are longer than this on average is minified
	BenchmarkWords                    []string
	SkippedFolders                    []string // folders whose functions are not measured, beside Additions.SkippedFolders
	VendorFolders                     []string // folders that hold another project's code when they also hold a licence file
	VendorLicence, RootLicence        *regexp.Regexp
	HeaderLines, NearFiles, NearAgree int // the lines of a header read; base files compared for the own holder; how many must agree
	Copyright, LicensedTo, PartOf     *regexp.Regexp
	CodeHost, Ported                  *regexp.Regexp
	HolderStopWords                   []string
}

// NamesShown is how many items one sentence or row of an answer names before it counts the rest ("a, b, c, d, e and
// 2 more"), and how many functions it lists per measure. A limit, kept for G-14: the answer's size bound drops whole
// items, never part of a sentence, so a sentence bounds its own length; without it a line naming every file a partial
// clone misses grows with the repository past the bound (TestAnAnswerOfThousandsOfItemsStaysWithinWhatAClientShows).
// The mark's subject holds every name, and explain lists them. Five is the largest of the lists' own caps it
// replaced: read blind, lists of five named whole were preferred over three named and two counted.
const NamesShown = 5

func defaultFunctionRules() FunctionRules {
	return FunctionRules{
		BlockStatements: 4, BlockTokens: 40, Run: 10,
		MovedShare: 0.70, CopyShare: 0.70, ExtractedShare: 0.5, LikeBody: 0.6,
		CopyFiles: 20, LongNames: 4, LongNameLength: 8, NameLength: 3, MinifiedLineBytes: 110,
		BenchmarkWords: []string{"bench", "benches", "benchmark", "benchmarks"},
		SkippedFolders: []string{"scripts", "docs"},
		VendorFolders:  []string{"third_party", "third-party", "thirdparty", "3rdparty", "vendor", "external", "upstream"},
		VendorLicence:  regexp.MustCompile(`(?i)^(?:license|licence|copying)`),
		RootLicence:    regexp.MustCompile(`(?i)^(?:license|licence|copying|notice)`),
		HeaderLines:    40, NearFiles: 300, NearAgree: 3,
		// a notice starts its comment line: prose that speaks of copyright is no notice
		Copyright:  regexp.MustCompile(`(?i)^[\s/*#!;\-'"]*@?(?:copyright\b|©|\(c\)\s*\d{4}|spdx-filecopyrighttext)`),
		LicensedTo: regexp.MustCompile(`(?i)licensed to (.+?) under`),
		PartOf:     regexp.MustCompile(`(?i)this file is part of (.+)`),
		CodeHost:   regexp.MustCompile(`https?://(?:www\.)?(?:github\.com|gitlab\.com|bitbucket\.org|gist\.github\.com|raw\.githubusercontent\.com|codeberg\.org|sourceforge\.net|[^/\s]*googlesource\.com)/([^/\s)"'>]+)/([^/\s#?)"'>]+)`),
		Ported:     regexp.MustCompile(`(?i)\b(ported from|copied from)\b`),
		HolderStopWords: []string{"copyright", "c", "all", "rights", "reserved", "by", "the", "and", "inc", "llc", "ltd", "gmbh",
			"corp", "co", "authors", "author", "contributors", "contributor", "project", "licensed", "to", "under", "this", "file",
			"is", "part", "of", "its", "affiliates", "other", "others", "et", "al", "see", "for", "details", "license", "licence",
			"spdx", "identifier"},
	}
}

// The string forms the token patterns are built from. A string ends at its line's end, unless a backslash right
// before it goes on with the string on the next line (C, C++, Python, JavaScript); elsewhere such a string is no
// string.
const (
	doubleQuoted    = `"(?:\\.|[^"\\\n])*"` // ends at its line's end (Java, Go, C#)
	continuedQuoted = `"(?:\\(?:\r\n|[\s\S])|[^"\\\n])*"`
	// cDoubleQuoted joins a backslash-ended line to the next before it reads an escape, as C and C++ do: a splice joins
	// one line end, and an escaped character is never a line end
	cDoubleQuoted = `"(?:\\(?:\r?\n|(?:\\\r?\n)*.)|[^"\\\n])*"`
	singleQuoted  = `'(?:\\(?:\r\n|[\s\S])|[^'\\\n])*'`
	linesQuoted   = `"(?:\\[\s\S]|[^"\\])*"` // a string that holds line ends as written
	character     = `'(?:\\[^'\n]{1,10}|[^'\\\n])'`
	backQuoted    = "`[^`]*`" // a raw string: no escape
	tripleQuoted  = `"""(?:\\[\s\S]|[^\\])*?"""`
	tripleSingle  = `'''(?:\\[\s\S]|[^\\])*?'''`
)

// Tokens is how a language's code is split into tokens: the pattern, with the groups ws, com, lit, id and p, and the
// string forms a scanner reads before the pattern, whose holes are read as code. NestedComments says that a /* inside
// a block comment opens another, which needs its own */.
type Tokens struct {
	Pattern        *regexp.Regexp
	Strings        StringSyntax
	NestedComments bool
}

// StringSyntax names the string forms the scanner reads for a language; the others the token pattern reads.
type StringSyntax int

const (
	PlainStrings    StringSyntax = iota // none: the token pattern reads every string
	CppRawStrings                       // R"d(…)d", with u8, u, U or L before it
	RustRawStrings                      // r"…", r#"…"# with any number of #, with b or c before it
	SwiftStrings                        // "…", """…""", with any number of # around; holes \(…), \#(…)
	CSharpStrings                       // raw """…""" with any number of $, verbatim @"…", interpolated $"…"; holes {…}
	PythonStrings                       // f-strings with any prefix holding f; holes {…} with conversion and format text
	TemplateStrings                     // `…` with holes ${…}
	KotlinStrings                       // "…", """…"""; holes ${…} and $name
	DartStrings                         // "…", '…', triple-quoted, raw r"…"; holes ${…} and $name
)

// Line comments: one ends at its line's end; in C and C++ a backslash right before the line's end joins the next
// line to it first, comment included.
const (
	lineComment          = `//[^\n]*`
	continuedLineComment = `//(?:\\\r?\n|[^\n])*`
)

// cLikeTokens splits code with // and /* */ comments into tokens; literals are the language's string forms.
func cLikeTokens(literals string, strings StringSyntax) Tokens {
	return commentedTokens(lineComment, literals, strings)
}

// nestingTokens are cLikeTokens for a language whose block comments nest.
func nestingTokens(literals string, strings StringSyntax) Tokens {
	tokens := cLikeTokens(literals, strings)
	tokens.NestedComments = true
	return tokens
}

// commentedTokens splits code with line comments of the form line and /* */ comments into tokens.
func commentedTokens(line, literals string, strings StringSyntax) Tokens {
	if literals != "" { // "" for a language whose scanner reads every string
		literals += "|"
	}
	return Tokens{Strings: strings, Pattern: regexp.MustCompile(`(?P<ws>\s+)|(?P<com>` + line + `|/\*[\s\S]*?(?:\*/|\z))|(?P<lit>` + literals +
		`[0-9][\pL\pN_.]*|\.[0-9][\pL\pN_]*)|(?P<id>[\pL_$][\pL\pN_$]*)|(?P<p>.)`)}
}

func pythonTokens() Tokens {
	return Tokens{Strings: PythonStrings, Pattern: regexp.MustCompile(`(?P<ws>\s+)|(?P<com>#[^\n]*)|(?P<lit>(?i:[rbu]{0,2})(?:` + tripleQuoted + "|" + tripleSingle + `|` + continuedQuoted + `|` + singleQuoted + `)|[0-9][\pL\pN_.]*|\.[0-9][\pL\pN_]*)|(?P<id>[\pL_][\pL\pN_]*)|(?P<p>.)`)}
}

// rustLiterals are Rust's strings and characters the token pattern reads; the scanner reads raw strings.
const rustLiterals = `[bc]?` + linesQuoted + `|b?` + character

// AnswerBytes is the most bytes an answer's JSON may take: Claude Code warns when one tool's output exceeds 10,000
// tokens (code.claude.com/docs/en/mcp, "MCP output limits and warnings"), and shows the agent the JSON. derived: the
// densest answer measured took 2.33 bytes per token (status and report of this repository, 2.33 to 2.46 bytes per token
// counted on Claude Opus 5.5, Sonnet 5.5 and Haiku 5.5, which gave the same counts), so 23,300 bytes take at most
// 10,000 tokens and raise no warning.
const AnswerBytes = 23_300
