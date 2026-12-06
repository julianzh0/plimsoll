package answer

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A repository with thousands of standing items, as one with a planning record per story has, and a change that
// resolves thousands more, as deleting such a folder does, still get an answer whose JSON an agent's client shows
// whole, with every item left out counted, and each rule's first items kept: a rule listed last is not hidden behind
// the thousands of another.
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
	ring := fileMark("src/ring/a.ts", Standing)
	ring.ID = ID("shape", "ring", "src/ring/a.ts")
	f.Marks = append(f.Marks, ring)
	for i := range 3000 {
		f.Marks = append(f.Marks, fileMark(fmt.Sprintf("docs/notes/2026/story-%04d/record.md", i), Resolved))
	}
	f.Radius = &Radius{State: RadiusCounted, Files: 3000, Product: 3000} // a radius of 3,000 files lists the first
	for i := range 3000 {
		f.Radius.Paths = append(f.Radius.Paths, fmt.Sprintf("src/user/u%04d.ts", i))
	}
	f.Statistics = []Statistic{{Name: RadiusRow, Note: "3,000 files"}}
	for _, q := range []Question{Status, Report} {
		a := Fit(Assemble(q, "0.1.0", sample(), []Result{{"shape", f}}), wording())
		encoded, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		if len(encoded) > answerBytes || len(a.Marks)+a.More+a.Left.Marks != 13 ||
			len(a.Marks[0].Subject.Paths)+a.Marks[0].Subject.Left != 3001 || len(a.Standing)+Items(a.Left.Standing) != 3002 || len(a.Standing[0].Subject.Paths) != 2 ||
			len(a.Resolved)+Items(a.Left.Resolved) != 3000 {
			t.Errorf("Fit(%s) = %d bytes, %d+%d marks, %d+%d standing; want at most %d bytes, 13 marks and 3002 standing counted, the pair first with both files",
				q, len(encoded), len(a.Marks), a.More, len(a.Standing), Items(a.Left.Standing), answerBytes)
		}
		left := Items(a.Left.Standing) // report lists the items of each rule, then counts those left out by folder
		want := fmt.Sprintf("id: %s\n- %s more `shape.file-size` items, in `docs/plans/` %d\n- ", a.Standing[len(a.Standing)-2].ID, Count(float64(left)), left)
		if q == Status {
			want = "Standing (already at the base, not grown): 3002 standing." // status counts every item
		}
		if len(a.Radius.Paths)+a.Radius.Omitted != 3000 || a.Radius.Omitted == 0 {
			t.Errorf("Fit(%s) radius = %d paths + %d omitted, want 3000 with some omitted", q, len(a.Radius.Paths), a.Radius.Omitted)
		}
		if q == Report && !strings.Contains(Render(a, wording()), fmt.Sprintf(" and %s more (%s product, 0 test)\n", Count(float64(a.Radius.Omitted)), Count(float64(a.Radius.Omitted)))) {
			t.Errorf("Render(report) does not count the %d radius files left out", a.Radius.Omitted)
		}
		if !slices.ContainsFunc(a.Standing, func(m Mark) bool { return m.ID == ring.ID }) {
			t.Errorf("Fit(%s) left out the only mark of its rule, %s", q, ring.ID)
		}
		if text := Render(a, wording()); !strings.Contains(text, want) {
			t.Errorf("Render(%s) =\n%s\nwant it to hold %q", q, text, want)
		}
	}
}
