package snapshot

import (
	"crypto/sha256"
	"fmt"
	"math/bits"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/parse"
	"github.com/julianzh0/plimsoll/internal/parse/parsetest"
)

func TestAReadingTheParserCouldNotStartIsNotKept(t *testing.T) {
	parser, err := parse.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	parser.Close() // a closed parser fails for the moment, not for the file
	readings := NewReadings(parser)
	language, _ := conventions.Default().LanguageOf("a.go")
	if r := readings.of(language, "go", []byte("package a\n"), readings.begin(), wanted{}); !r.unread {
		t.Fatalf("of(a closed parser) = %+v, want unread", r)
	}
	if len(readings.kept) != 0 {
		t.Errorf("readings kept %d entries after a failure of the moment, want none", len(readings.kept))
	}
	rust, _ := conventions.Default().LanguageOf("a.rs") // its files hold test code, so a count needs the reading
	if readings.codeLinesOf(rust, "rust", []byte("fn a() {}\n"), reading{}, readings.begin()); len(readings.codeLines.kept) != 0 {
		t.Errorf("readings kept %d code-line counts after a failure of the moment, want none", len(readings.codeLines.kept))
	}
}

// A changed file is read with more than the test code its count needs; parsing it once more for the count costs seconds
// on large files.
func TestACountOfCodeLinesParsesNoFileThatIsParsedAlready(t *testing.T) {
	readings, rules := NewReadings(parsetest.Parser(t)), conventions.Default()
	files := []File{{Path: "a.rs", Role: Product}}
	content := map[string][]byte{"a.rs": []byte("fn a() {}\n#[cfg(test)]\nmod tests {\n    fn b() {}\n}\n")}
	question, named := readings.begin(), map[string]bool{"a.rs": true}
	made := readings.side(rules, content, files, question, named, named)
	withCodeLines(rules, files, content, made, readings, question)
	if files[0].CodeLines != 1 || len(readings.kept) != 1 {
		t.Errorf("withCodeLines(a file parsed already) = %d code lines after %d parses, want 1 after 1", files[0].CodeLines, len(readings.kept))
	}
}

func TestAFullCacheDropsOnlyReadingsNoLaterQuestionUsed(t *testing.T) {
	readings := NewReadings(parsetest.Parser(t))
	readings.bound = 2
	language, _ := conventions.Default().LanguageOf("a.go")
	a, b, c := []byte("package a\n"), []byte("package b\n"), []byte("package c\n")
	first := readings.begin()
	readings.of(language, "go", a, first, wanted{})
	readings.of(language, "go", b, first, wanted{})
	readings.end(first)
	second := readings.begin()
	readings.of(language, "go", a, second, wanted{})
	readings.of(language, "go", c, second, wanted{})
	readings.end(second)
	kept := func(content []byte) bool {
		_, found := readings.kept[goKey(content)]
		return found
	}
	if !kept(a) || kept(b) || !kept(c) {
		t.Errorf("kept a, b, c = %v, %v, %v after a second question read a and c over a bound of 2, want true, false, true",
			kept(a), kept(b), kept(c))
	}
}

func TestReadingsOverTheBoundStayForTheirQuestionAndGoWhenALaterOneEnds(t *testing.T) {
	readings := NewReadings(parsetest.Parser(t))
	readings.bound = 2
	language, _ := conventions.Default().LanguageOf("a.go")
	question := readings.begin()
	made := readings.bound + 1
	for i := range made {
		readings.of(language, "go", fmt.Appendf(nil, "package p%d\n", i), question, wanted{})
	}
	readings.end(question)
	if len(readings.kept) != made {
		t.Errorf("readings kept %d entries after one question read %d files, more than it keeps, want all %d", len(readings.kept), made, made)
	}
	later := readings.begin()
	readings.of(language, "go", []byte("package other\n"), later, wanted{})
	readings.end(later)
	if len(readings.kept) >= made {
		t.Errorf("readings kept %d entries after a later question read one other file, want fewer than the %d the first one made", len(readings.kept), made)
	}
}

// An edit gives one file new content: the next question reads it first and must still find every older reading it
// goes on to use (swc after one edit: 31.8 s instead of 5 s when they were dropped at the first new content).
func TestAQuestionOverTheBoundKeepsTheOlderReadingsItUsesAfterNewContent(t *testing.T) {
	readings := NewReadings(parsetest.Parser(t))
	readings.bound = 2
	language, _ := conventions.Default().LanguageOf("a.go")
	a, b, edited := []byte("package a\n"), []byte("package b\n"), []byte("package a // edited\n")
	first := readings.begin()
	readings.of(language, "go", a, first, wanted{})
	readings.of(language, "go", b, first, wanted{})
	readings.end(first)
	before := readings.kept[goKey(b)]
	second := readings.begin()
	readings.of(language, "go", edited, second, wanted{})
	readings.of(language, "go", b, second, wanted{})
	if after := readings.kept[goKey(b)]; after != before {
		t.Errorf("of(b) in a second question after new content = a new reading, want the one the first question made")
	}
}

// goKey is the key of a Go file's plain reading.
func goKey(content []byte) readingKey {
	return readingKey{entry: "go", grammar: "go", content: sha256.Sum256(content)}
}

// One TypeScript entry reads .ts and .tsx with two grammars that split the same content into different units, so the
// prints of one must not stand for the other: a print per unit is what compareUnits pairs.
func TestPrintsAreKeptPerGrammar(t *testing.T) {
	readings := NewReadings(parsetest.Parser(t))
	content := []byte("const a = <string>y;\n\nfunction g() { return 1 }\n\nconst b = 2;\n")
	question := readings.begin()
	for _, p := range []string{"a.tsx", "a.ts"} {
		language, _ := conventions.Default().LanguageOf(p)
		grammar := language.GrammarOf(p)
		r := readings.of(language, grammar, content, question, wanted{declarations: true})
		got := readings.printsOfReading(language, grammar, content, r, question)
		if len(got.units) != len(r.units) {
			t.Errorf("%s: %d unit prints for %d units", p, len(got.units), len(r.units))
		}
	}
}

// A reading the parser could not finish (a failure of the moment) leaves no prints, identifiers or code-line count behind: a later
// question that reads the same content gives what a fresh read gives.
func TestWhatAnUnfinishedReadingGaveIsNotKept(t *testing.T) {
	readings := NewReadings(parsetest.Parser(t))
	language, _ := conventions.Default().LanguageOf("a.go")
	content := []byte("package a\n\nfunc Run() int { return 1 }\n")
	question := readings.begin()
	readings.printsOfReading(language, "go", content, reading{unread: true}, question)
	readings.identifiersOf(language, "go", content, reading{unread: true}, question, func() bool { return true })
	rust, _ := conventions.Default().LanguageOf("a.rs") // its files hold test code, so a count needs the reading
	counted := func(r reading) int {
		read := make(chan struct{})
		close(read)
		readings.kept[readingKey{entry: rust.Name, grammar: "rust", content: sha256.Sum256(content)}] = &keptReading{read: read, r: r, question: question}
		return readings.codeLinesOf(rust, "rust", content, reading{}, question)
	}
	counted(reading{unread: true, passing: true})
	if len(readings.prints.kept)+len(readings.identifiers.kept)+len(readings.codeLines.kept) != 0 {
		t.Fatalf("kept %d prints, %d identifiers and %d code-line counts of an unfinished reading, want none",
			len(readings.prints.kept), len(readings.identifiers.kept), len(readings.codeLines.kept))
	}
	// A content the parser can never read keeps its count, so a later question does not read it again.
	if got, kept := counted(reading{unread: true}), len(readings.codeLines.kept); got != 2 || kept != 1 {
		t.Errorf("codeLinesOf(a content no parser reads) = %d with %d counts kept, want 2 with 1", got, kept)
	}
	r := readings.of(language, "go", content, question, wanted{declarations: true})
	if got := readings.printsOfReading(language, "go", content, r, question); len(got.units) != len(r.units) || len(r.units) == 0 {
		t.Errorf("after recovery: %d unit prints for %d units", len(got.units), len(r.units))
	}
	before := len(readings.codeLines.kept)
	if readings.codeLinesOf(rust, "rust", []byte("fn a() {}\n"), reading{}, question); len(readings.codeLines.kept) != before+1 {
		t.Errorf("after recovery: %d code-line counts kept, want %d", len(readings.codeLines.kept), before+1)
	}
}

// Readings kept under a small bound equal fresh ones: over any sequence of questions, each reading a choice of contents
// with or without their declarations and functions, every reading is the one new readings make, and once a question
// ends no more are kept than the bound or the readings that question used itself.
func FuzzKeptReadingsEqualFreshOnes(f *testing.F) {
	f.Add([]byte{0x0f, 0xf0, 0x33, 0xcc, 0xff, 0x01})
	f.Add([]byte{0x01, 0x02, 0x04, 0x08, 0x10, 0x20, 0x40, 0x80})
	parser := parsetest.Parser(f)
	rules := conventions.Default()
	language, _ := rules.LanguageOf("a.go")
	pool := [][]byte{
		[]byte("package a\n\nfunc Run() {\n\tif true {\n\t}\n}\n"), []byte("package a\n\nimport \"m/b\"\n\ntype T struct{}\n"),
		[]byte("package a\n\nfunc TestRun(t *testing.T) {}\n"), []byte("package a\n\nvar (\n"),
	}
	type choice struct {
		content                 int
		declarations, functions bool
	}
	fresh := map[choice]string{} // what new readings give, printed: one per content and choice of what it is read with
	f.Fuzz(func(t *testing.T, questions []byte) {
		readings := NewReadings(parser)
		readings.bound = 2
		for _, asked := range questions {
			question := readings.begin()
			for i, content := range pool {
				if asked&(1<<i) == 0 {
					continue
				}
				w := wanted{declarations: asked&(1<<(4+i%2)) != 0, functions: asked&(1<<(6+i%2)) != 0, functionRules: &rules.FunctionRules}
				c := choice{i, w.declarations, w.functions}
				if _, made := fresh[c]; !made {
					fresh[c] = fmt.Sprintf("%#v", NewReadings(parser).of(language, "go", content, 1, w))
				}
				if got := fmt.Sprintf("%#v", readings.of(language, "go", content, question, w)); got != fresh[c] {
					t.Fatalf("after questions %x, of(%q, %+v) = %s, fresh readings give %s", questions, content, w, got, fresh[c])
				}
			}
			readings.end(question)
			if used := bits.OnesCount8(asked & 0x0f); len(readings.kept) > max(readings.bound, used) {
				t.Fatalf("after questions %x, %d readings are kept, more than the bound %d or the %d the last question used", questions, len(readings.kept), readings.bound, used)
			}
		}
	})
}
