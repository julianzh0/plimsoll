package snapshot

import (
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/parse"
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
}

func TestAFullCacheDropsOnlyReadingsNoLaterQuestionUsed(t *testing.T) {
	parser, err := parse.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parser.Close)
	readings := NewReadings(parser)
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
	parser, err := parse.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parser.Close)
	readings := NewReadings(parser)
	language, _ := conventions.Default().LanguageOf("a.go")
	question := readings.begin()
	made := KeptReadings + 1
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
	parser, err := parse.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parser.Close)
	readings := NewReadings(parser)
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
	parser, err := parse.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parser.Close)
	readings := NewReadings(parser)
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

// A reading the parser could not finish (a failure of the moment) leaves no prints or identifiers behind: a later
// question that reads the same content gives what a fresh read gives.
func TestWhatAnUnfinishedReadingGaveIsNotKept(t *testing.T) {
	parser, err := parse.New(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(parser.Close)
	readings := NewReadings(parser)
	language, _ := conventions.Default().LanguageOf("a.go")
	content := []byte("package a\n\nfunc Run() int { return 1 }\n")
	question := readings.begin()
	readings.printsOfReading(language, "go", content, reading{unread: true}, question)
	readings.identifiersOf(language, "go", content, reading{unread: true}, question, func() bool { return true })
	if len(readings.prints.kept)+len(readings.identifiers.kept) != 0 {
		t.Fatalf("kept %d prints and %d identifiers of an unfinished reading, want none", len(readings.prints.kept), len(readings.identifiers.kept))
	}
	r := readings.of(language, "go", content, question, wanted{declarations: true})
	if got := readings.printsOfReading(language, "go", content, r, question); len(got.units) != len(r.units) || len(r.units) == 0 {
		t.Errorf("after recovery: %d unit prints for %d units", len(got.units), len(r.units))
	}
}
