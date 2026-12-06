package answer

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/snapshot"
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
		cycle.Subject.Names = append(cycle.Subject.Names, fmt.Sprintf("name%04d", i)) // each list counts its own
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
	s := sample()
	s.Missing, s.Unverified, s.Untracked = nil, nil, 0 // what the partial clone misses is the entry kept
	s.ReportOnly, s.OwnFile = []string{"shape.test-ratio"}, ".plimsoll.toml"
	s.Acknowledged = snapshot.Acknowledged{Table: "acknowledged"}
	for i := range 3000 { // a partial clone without thousands of files, thousands the parser could not read, rows of
		// thousands of new files, and thousands of marks status only counts and of items the repository acknowledges
		s.Missing = append(s.Missing, fmt.Sprintf("data/blob%04d.bin", i))
		s.Unparsed, s.SyntaxErrors = append(s.Unparsed, fmt.Sprintf("src/big%04d.ts", i)), append(s.SyntaxErrors, fmt.Sprintf("src/bad%04d.ts", i))
		f.Statistics = append(f.Statistics, Statistic{Name: "new product file without an importer", Subject: fmt.Sprintf("src/n%04d.ts", i)})
		only := fileMark(fmt.Sprintf("src/only%04d.ts", i), New)
		only.ID = ID("shape", "test-ratio", only.Subject.Paths[0])
		acknowledged := fileMark(fmt.Sprintf("docs/ack/a%04d.md", i), Standing)
		f.Marks = append(f.Marks, only, acknowledged)
		s.Acknowledged.IDs = append(s.Acknowledged.IDs, acknowledged.ID)
	}
	small := Findings{Statistics: []Statistic{{Name: "tracked planning files"}, {Name: "documentation churn"}}, Notes: []string{"planning paths"}}
	for _, q := range []Question{Status, Report} {
		asked := Assemble(q, "0.1.0", s, []Result{{"process", small}, {"shape", f}})
		asked.Evidence = &Evidence{Mark: ring.ID} // evidence of 3,000 lines, as explain of a large mark gives
		for i := range 3000 {
			asked.Evidence.Lines = append(asked.Evidence.Lines, fmt.Sprintf("`src/ring/u%04d.ts` line 1 imports `src/ring/a.ts`", i))
		}
		rows := func(a Answer) (kept, omitted int) {
			for _, section := range a.Sections {
				kept, omitted = kept+len(section.Statistics)+len(section.Notes), omitted+section.Omitted
			}
			return kept, omitted
		}
		given, _ := rows(asked)
		for _, entry := range asked.NotAnalysed { // an entry names five files and counts the rest, so any can be the one kept
			if len(entry.What) > 500 {
				t.Errorf("Assemble(%s) not-analysed entry of %d bytes: %.120s…", q, len(entry.What), entry.What)
			}
		}
		a := Fit(asked, wording())
		if kept, omitted := rows(asked); kept != given || omitted != 0 || len(asked.Radius.Paths) != 3000 || len(asked.Marks[0].Subject.Paths) != 3001 ||
			len(asked.Evidence.Lines) != 3000 || asked.Evidence.Omitted != 0 || len(asked.Standing) != 3002 {
			t.Errorf("Fit(%s) shortened the answer it was given: %d+%d rows, %d radius paths, %d cycle paths, %d evidence lines, %d standing",
				q, kept, omitted, len(asked.Radius.Paths), len(asked.Marks[0].Subject.Paths), len(asked.Evidence.Lines), len(asked.Standing))
		}
		if len(a.Evidence.Lines)+a.Evidence.Omitted != 3000 || a.Evidence.Omitted == 0 {
			t.Errorf("Fit(%s) evidence = %d lines + %d omitted, want 3000 with some omitted", q, len(a.Evidence.Lines), a.Evidence.Omitted)
		}
		if kept, omitted := rows(a); kept+omitted != given || q == Report && (len(a.Sections) != 2 || a.Sections[1].Statistics[0].Name != RadiusRow || len(a.Sections[0].Notes) != 1) {
			t.Errorf("Fit(%s) rows and notes = %d + %d omitted; want %d counted, the radius row and the first note kept", q, kept, omitted, given)
		}
		encoded, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		if len(encoded) > answerBytes || len(a.Marks)+a.More+a.Left.Marks != 13 ||
			len(a.Marks[0].Subject.Paths)+a.Marks[0].Subject.PathsLeft != 3001 || len(a.Marks[0].Subject.Names)+a.Marks[0].Subject.NamesLeft != 3000 || len(a.Standing)+Items(a.Left.Standing) != 3002 || len(a.Standing[0].Subject.Paths) != 2 ||
			len(a.Resolved)+Items(a.Left.Resolved) != 3000 {
			t.Errorf("Fit(%s) = %d bytes, %d+%d marks, %d+%d standing; want at most %d bytes, 13 marks and 3002 standing counted, the pair first with both files",
				q, len(encoded), len(a.Marks), a.More, len(a.Standing), Items(a.Left.Standing), answerBytes)
		}
		left := Items(a.Left.Standing) // report lists the items of each rule, then counts those left out by folder
		want := fmt.Sprintf("id: %s\n- %s more `shape.file-size` items, in `docs/plans/` %d\n- ", a.Standing[len(a.Standing)-2].ID, Count(float64(left)), left)
		if q == Status { // status counts every item
			want = "; 3000 more in `report` only\n"
			if text := Render(a, wording()); !strings.Contains(text, "Standing (already at the base, not grown): 3002 standing.") ||
				!strings.Contains(text, "3,000 standing items acknowledged in `.plimsoll.toml`") {
				t.Errorf("Render(status) =\n%s\nwant 3002 standing and 3,000 acknowledged", text)
			}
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
	// rows of thousands of new files are cut from their own section: a section of a few rows before it stays whole
	rows, notes := Findings{}, Findings{}
	for i := range 3000 {
		rows.Statistics = append(rows.Statistics, Statistic{Name: "new product file without an importer", Subject: fmt.Sprintf("src/n%04d.ts", i)})
		notes.Notes = append(notes.Notes, fmt.Sprintf("`src/n%04d.ts` is new and nothing imports it", i))
	}
	asked := Assemble(Report, "0.1.0", sample(), []Result{{"process", small}, {"links", rows}})
	a := Fit(asked, wording())
	if encoded, _ := json.Marshal(a); len(encoded) > answerBytes || len(a.Sections[0].Statistics) != 2 || len(a.Sections[0].Notes) != 1 ||
		len(a.Sections[1].Statistics)+a.Sections[1].Omitted != 3000 || len(a.NotAnalysed) != len(asked.NotAnalysed) || len(asked.NotAnalysed) < 2 ||
		!strings.Contains(Render(a, wording()), leftOutPhrase(a.Sections[1].Omitted)) {
		t.Errorf("Fit(rows) = %d bytes, sections %+v, %d+%d rows, %d of %d not analysed; want the small section whole, 3000 rows counted in the text, every not-analysed entry",
			len(encoded), a.Sections[0], len(a.Sections[1].Statistics), a.Sections[1].Omitted, len(a.NotAnalysed), len(asked.NotAnalysed))
	}
	// thousands of notes are cut after every section is down to its first row, the first note kept
	a = Fit(Assemble(Report, "0.1.0", sample(), []Result{{"process", small}, {"links", notes}}), wording())
	if encoded, _ := json.Marshal(a); len(encoded) > answerBytes || len(a.Sections[1].Notes) == 0 || len(a.Sections[1].Notes)+a.Sections[1].Omitted != 3000 ||
		!strings.Contains(Render(a, wording()), leftOutPhrase(a.Sections[1].Omitted)) {
		t.Errorf("Fit(notes) = %d bytes, %d+%d notes; want at most %d bytes, 3000 notes counted in the text, the first kept",
			len(encoded), len(a.Sections[1].Notes), a.Sections[1].Omitted, answerBytes)
	}
}
