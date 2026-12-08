package conventions

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/parse/parsetest"
)

func TestEveryKindAFunctionTableNamesIsInItsGrammar(t *testing.T) {
	parser := parsetest.Parser(t)
	for _, l := range Default().Languages {
		// every language plimsoll reads has its functions measured: no entry is left out
		if len(l.Functions.Declared) == 0 {
			t.Errorf("%s: Functions.Declared = none, want the kinds that declare a function", l.Name)
			continue
		}
		if l.Tokens.Pattern == nil || l.Tokens.Pattern.SubexpIndex("ws") < 0 || l.Tokens.Pattern.SubexpIndex("com") < 0 || l.Tokens.Pattern.SubexpIndex("lit") < 0 ||
			l.Tokens.Pattern.SubexpIndex("id") < 0 || l.Tokens.Pattern.SubexpIndex("p") < 0 {
			t.Errorf("%s: Tokens = %v, want a pattern with the groups ws, com, lit, id and p", l.Name, l.Tokens)
		}
		known := map[string]bool{}
		for _, grammar := range append([]string{l.Grammar}, slices.Collect(maps.Values(l.GrammarBySuffix))...) {
			tree, err := parser.Nodes(grammar, nil)
			if err != nil {
				t.Fatalf("Nodes(%s) error = %v", grammar, err)
			}
			for _, kind := range tree.Kinds {
				known[kind] = true
			}
		}
		k := l.Functions
		for _, kind := range slices.Concat(k.Declared, k.Bodies, k.Closures, k.NamedClosures, k.NamedBy, k.Ifs, k.ElseClauses, k.FlatBranches,
			k.Nesting, k.Logic, k.Parentheses, k.Markup, k.DepthIfs, k.Depth, k.Blocks, k.SwitchBlocks, k.Declarators, k.Names, k.MisreadIn) {
			if !known[kind] {
				t.Errorf("%s: its function table names the kind %q, which none of its grammars has", l.Name, kind)
			}
		}
	}
}

// A string's continuation: how a backslash before a line end reads.
const (
	noContinuation = iota // the string ends there (Java, Go, C#)
	escapedLineEnd        // the escape takes the line end, CRLF whole (Python, JavaScript)
	splicedLines          // the lines are joined before escapes are read (C, C++)
)

// stringEnd reads an ordinary string from its opening quote by a model of how its compiler reads it, and returns the
// offset after its closing quote, or -1 when the string is still open at a line end or the text's end. The model agrees
// with go/scanner, CPython, node and clang on the texts tried; javac and csc were not run.
func stringEnd(text string, continuation int) int {
	lineEnd := func(i int) int { // the length of the line end at i, or 0
		switch {
		case strings.HasPrefix(text[i:], "\r\n"):
			return 2
		case strings.HasPrefix(text[i:], "\n"):
			return 1
		}
		return 0
	}
	splice := func(i int) int { // the length of the splice at i, or 0
		if continuation == splicedLines && text[i] == '\\' && i+1 < len(text) && lineEnd(i+1) > 0 {
			return 1 + lineEnd(i+1)
		}
		return 0
	}
	for i := 1; i < len(text); {
		if n := splice(i); n > 0 {
			i += n
			continue
		}
		switch {
		case text[i] == '"':
			return i + 1
		case lineEnd(i) > 0:
			return -1
		case text[i] == '\\':
			for i++; i < len(text) && splice(i) > 0; {
				i += splice(i)
			}
			switch {
			case i >= len(text):
				return -1
			case continuation == escapedLineEnd && lineEnd(i) > 0:
				i += lineEnd(i) - 1
			case lineEnd(i) > 0:
				return -1
			}
		}
		i++
	}
	return -1
}

func TestAStringEndsWhereAModelOfItsCompilerEndsIt(t *testing.T) {
	const alphabet = "a\\\"\r\n"
	for file, c := range map[string]struct {
		continuation int
		other        string // a form the pattern reads first: a text starting with it is that form's
	}{"a.c": {splicedLines, ""}, "a.cpp": {splicedLines, ""}, "a.go": {noContinuation, ""}, "a.java": {noContinuation, `"""`},
		"a.cs": {noContinuation, `"""`}, "a.py": {escapedLineEnd, `"""`}, "a.ts": {escapedLineEnd, ""}} {
		language, _ := Default().LanguageOf(file)
		pattern := language.Tokens.Pattern
		literal := pattern.SubexpIndex("lit")
		var body []byte
		var each func(n int)
		each = func(n int) {
			text := `"` + string(body) + `"`
			got := -1
			if m := pattern.FindStringSubmatchIndex(text); m != nil && m[0] == 0 && m[2*literal] == 0 {
				got = m[2*literal+1]
			}
			if want := stringEnd(text, c.continuation); got != want && (c.other == "" || !strings.HasPrefix(text, c.other)) {

				t.Errorf("%s: the literal of %q ends at %d, want %d", file, text, got, want)
			}
			if n == 0 {
				return
			}
			for _, b := range []byte(alphabet) {
				body = append(body, b)
				each(n - 1)
				body = body[:len(body)-1]
			}
		}
		each(6)
	}
}
