package answer

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// A repository with thousands of standing items, as one with a planning record per story has, and a change that
// resolves thousands more, as deleting such a folder does, still get an answer whose JSON an agent's client shows
// whole, with every item left out counted.
func TestAnAnswerOfThousandsOfItemsStaysWithinWhatAClientShows(t *testing.T) {
	var f Findings
	for i := range 12 {
		f.Marks = append(f.Marks, fileMark(fmt.Sprintf("src/new%02d.ts", i), New))
	}
	cycle := fileMark("src/cycle/a0000.ts", New) // a cycle of 3,000 files is one mark
	for i := range 3000 {
		cycle.Subject.Paths = append(cycle.Subject.Paths, fmt.Sprintf("src/cycle/a%04d.ts", i))
	}
	f.Marks = append([]Mark{cycle}, f.Marks...)
	pair := fileMark("docs/plans/a.md", Standing) // a sentence names both files of a pair
	pair.Subject.Paths = append(pair.Subject.Paths, "docs/plans/b.md")
	f.Marks = append(f.Marks, pair)
	for i := range 3000 {
		f.Marks = append(f.Marks, fileMark(fmt.Sprintf("docs/plans/2026/story-%04d/record.md", i), Standing))
	}
	for i := range 3000 {
		f.Marks = append(f.Marks, fileMark(fmt.Sprintf("docs/notes/2026/story-%04d/record.md", i), Resolved))
	}
	for _, q := range []Question{Status, Report} {
		a := Fit(Assemble(q, "0.1.0", sample(), []Result{{"shape", f}}), wording())
		encoded, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		if len(encoded) > answerBytes || len(a.Marks)+a.More+a.Left.Marks != 13 ||
			len(a.Marks[0].Subject.Paths)+a.Marks[0].Subject.Left != 3001 || len(a.Standing)+a.Left.Standing != 3001 || len(a.Standing[0].Subject.Paths) != 2 ||
			len(a.Resolved)+a.Left.Resolved != 3000 {
			t.Errorf("Fit(%s) = %d bytes, %d+%d marks, %d+%d standing; want at most %d bytes, 13 marks and 3001 standing counted, the pair first with both files",
				q, len(encoded), len(a.Marks), a.More, len(a.Standing), a.Left.Standing, answerBytes)
		}
		want := fmt.Sprintf("%d more left out", a.Left.Standing) // report lists the items, ending with those left out
		if q == Status {
			want = "Standing (already at the base, not grown): 3001 standing." // status counts every item
		}
		if text := Render(a, wording()); !strings.Contains(text, want) {
			t.Errorf("Render(%s) =\n%s\nwant it to hold %q", q, text, want)
		}
	}
}
