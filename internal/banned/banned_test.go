package banned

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

const own = "[[banned]]\nname = \"no-call\"\npattern = '\\bforbidden\\('\n[[banned]]\nname = \"no-hack\"\npattern = 'HACK'\nmatches = \"comments\"\n"

func detect(t *testing.T, source snapshot.Source) (snapshot.Snapshot, answer.Findings) {
	t.Helper()
	s := snapshot.Build(source, conventions.Default(), snapshottest.Readings(t))
	return s, Detector{}.Detect(s)
}

// marks are findings as "id change sentence | hint".
func marks(f answer.Findings) []string {
	var out []string
	for _, m := range f.Marks {
		out = append(out, fmt.Sprintf("%s %s %s | %s", m.ID, m.Change, Detector{}.Wording(m), m.Hint))
	}
	return out
}

// In every language a code entry marks the line added in code, not the same text in a comment or a string, nor a
// near miss; a comments entry marks the comment alone.
func TestAnAddedOccurrenceIsMarkedInEveryLanguage(t *testing.T) {
	for _, suffix := range []string{".ts", ".js", ".go", ".py", ".dart", ".java", ".kt", ".rs", ".cs", ".swift", ".c", ".cpp"} {
		comment := "//"
		if suffix == ".py" {
			comment = "#"
		}
		path := "src/a" + suffix
		text := comment + " forbidden(x) HACK\ns = \"forbidden(x) HACK\"\nforbidden(y)\nforbidden_(z) HACK\n"
		_, f := detect(t, snapshottest.Files(map[string]string{".plimsoll.toml": own, path: "x\n"}, map[string]string{".plimsoll.toml": own, path: text}))
		want := []string{
			fmt.Sprintf("banned.occurrence:no-call:%s new This change added text that the banned `no-call` matches to `%s`: 1 line now, 0 at the base. | new at line 3; the entry `no-call` of `.plimsoll.toml` gives its reason; `explain` lists the lines.", path, path),
			fmt.Sprintf("banned.occurrence:no-hack:%s new This change added text that the banned `no-hack` matches to `%s`: 1 line now, 0 at the base. | new at line 1; the entry `no-hack` of `.plimsoll.toml` gives its reason; `explain` lists the lines.", path, path),
		}
		if got := marks(f); !slices.Equal(got, want) {
			t.Errorf("%s: marks %q, want %q", suffix, got, want)
		}
	}
}

func TestStandingGrownAndResolvedBans(t *testing.T) {
	many := strings.Repeat("forbidden(x)\n", 7)
	source := snapshottest.Files(
		map[string]string{".plimsoll.toml": own, "src/old.go": "forbidden(a)\nforbidden(b)\n", "src/gone.go": "forbidden(a)\n", "src/many.go": "x\n", "src/grown.go": "forbidden(a)\n"},
		map[string]string{".plimsoll.toml": own, "src/old.go": "forbidden(a)\nforbidden(b)\n", "src/many.go": many, "src/grown.go": "forbidden(b)\n"})
	s, f := detect(t, source)
	want := []string{
		"banned.occurrence:no-call:src/gone.go resolved This change removed every line that the banned `no-call` matches from `src/gone.go`; 1 at the base. | the entry `no-call` of `.plimsoll.toml` gives its reason; `explain` lists the lines.",
		"banned.occurrence:no-call:src/grown.go grown This change added text that the banned `no-call` matches to `src/grown.go`: 1 line now, 1 at the base. | new at line 1; the entry `no-call` of `.plimsoll.toml` gives its reason; `explain` lists the lines.",
		"banned.occurrence:no-call:src/many.go new This change added text that the banned `no-call` matches to `src/many.go`: 7 lines now, 0 at the base. | new at lines 1, 2, 3, 4, 5 and 2 more; the entry `no-call` of `.plimsoll.toml` gives its reason; `explain` lists the lines.",
		"banned.occurrence:no-call:src/old.go standing `src/old.go` holds 2 lines that the banned `no-call` matches, as at the base. | the entry `no-call` of `.plimsoll.toml` gives its reason; `explain` lists the lines.",
	}
	got := marks(f)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("marks %q, want %q", got, want)
	}
	other := f.Marks[0] // two entries' marks in one file are one file of the standing line
	other.Subject.Names = []string{"another"}
	if got := (Detector{}).Standing([]answer.Mark{f.Marks[0], other, f.Marks[1]}); got != "2 files with text a `[[banned]]` entry bans" {
		t.Errorf("standing of three marks in two files: %q, want 2 files", got)
	}
	for _, m := range f.Marks {
		evidence := strings.Join(Detector{}.Explain(s, m), "\n")
		switch m.Subject.Paths[0] {
		case "src/old.go":
			if evidence != "now: 2 lines; at the base: 2 lines\nstanding: line 1\nstanding: line 2" {
				t.Errorf("explain of a standing mark: %q, want its lines", evidence)
			}
		case "src/many.go":
			if !strings.HasSuffix(evidence, "new: line 6\nnew: line 7") {
				t.Errorf("explain of a new mark: %q, want every new line", evidence)
			}
		}
	}
	long := strings.Repeat("forbidden(x)\n", 2000) // more lines than a mark keeps: the evidence counts the rest
	for _, base := range []string{"", long} {
		kept, keptFindings := detect(t, snapshottest.Files(map[string]string{".plimsoll.toml": own, "src/long.go": base},
			map[string]string{".plimsoll.toml": own, "src/long.go": long}))
		listed, rest := 0, 0
		for _, line := range (Detector{}).Explain(kept, keptFindings.Marks[0])[1:] {
			if _, err := fmt.Sscanf(line, "and %d more", &rest); err != nil {
				listed++
			}
		}
		if listed == 0 || rest == 0 || listed+rest != 2000 {
			t.Errorf("explain of 2,000 lines with %d at the base: %d listed and %d counted, want some listed and the rest counted", len(base)/13, listed, rest)
		}
	}
	s.BansUnchecked = []string{"costly"} // an entry the question's budget did not admit is named, never dropped silently
	if got := (Detector{}).Detect(s).NotAnalysed; !slices.Equal(got, []string{"banned entry `costly` of `.plimsoll.toml` not checked: too costly here"}) {
		t.Errorf("not analysed %q, want the unchecked entry named", got)
	}
	s.BansUnchecked, s.BansReachingNothing, s.BansNotCompared = nil, []string{"typo"}, []string{"src/a.go"} // each says so
	if got := (Detector{}).Detect(s).NotAnalysed; !slices.Equal(got, []string{
		"banned entries of `.plimsoll.toml` not compared in 1 file without content in this partial clone: `src/a.go`",
		"banned entry `typo` of `.plimsoll.toml` checks nothing: it reaches no tracked file"}) {
		t.Errorf("not analysed %q, want the file not compared and the entry that reaches nothing named", got)
	}
}
