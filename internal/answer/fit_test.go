package answer

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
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
	for i := range 600 { // one file in 600 pairs: narrowed to it, they do not fit; narrowed to both files, a pair does
		hub := fileMark("docs/hub.md", Touched)
		hub.ID, hub.Subject.Paths = ID("shape", "pair", fmt.Sprintf("docs/hub.md+docs/pairs/p%04d.md", i)), append(hub.Subject.Paths, fmt.Sprintf("docs/pairs/p%04d.md", i))
		f.Marks = append(f.Marks, hub)
	}
	for i := range 3000 {
		f.Marks = append(f.Marks, fileMark(fmt.Sprintf("docs/plans/2026/story-%04d/record.md", i), Standing))
	}
	ring := fileMark("src/ring/a.ts", Standing)
	ring.ID = ID("shape", "ring", "src/ring/a.ts")
	f.Marks = append(f.Marks, ring)
	for i := range 3000 { // in 3,000 folders: a line that counts them by folder names five
		f.Marks = append(f.Marks, fileMark(fmt.Sprintf("notes/n%04d/record.md", i), Resolved))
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
		s.Unparsed = append(s.Unparsed, fmt.Sprintf("src/big%04d.ts", i))
		s.SyntaxErrors[0].Files = append(s.SyntaxErrors[0].Files, fmt.Sprintf("src/bad%04d.ts", i))
		f.Statistics = append(f.Statistics, Statistic{Name: "new product file without an importer", Subject: fmt.Sprintf("src/n%04d.ts", i)})
		only := fileMark(fmt.Sprintf("src/only%04d.ts", i), New)
		only.ID = ID("shape", "test-ratio", only.Subject.Paths[0])
		acknowledged := fileMark(fmt.Sprintf("docs/ack/a%04d.md", i), Standing)
		f.Marks = append(f.Marks, only, acknowledged)
		s.Acknowledged.IDs = append(s.Acknowledged.IDs, acknowledged.ID)
	}
	small := Findings{Statistics: []Statistic{{Name: "tracked planning files"}, {Name: "documentation churn"}}, Notes: []string{"planning paths"}}
	hub := Findings{Statistics: slices.Clone(small.Statistics), Notes: small.Notes} // rows of 600 pairs of one hub file
	for i := range 600 {
		hub.Statistics = append(hub.Statistics, Statistic{Name: "co-changing pair", Subject: fmt.Sprintf("src/hub.ts + src/h%04d.ts", i)})
	}
	for _, q := range []Question{Status, Report} {
		asked := Assemble(q, "0.1.0", s, []Result{{"process", hub}, {"shape", f}})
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
		if len(encoded) > answerBytes || len(a.Marks)+a.Left.Marks != 13 ||
			len(a.Marks[0].Subject.Paths)+a.Marks[0].Subject.PathsLeft != 3001 || len(a.Marks[0].Subject.Names)+a.Marks[0].Subject.NamesLeft != 3000 || len(a.Standing)+Items(a.Left.Standing) != 3002 || len(a.Standing[0].Subject.Paths) != 2 ||
			len(a.Resolved)+Items(a.Left.Resolved) != 3000 {
			t.Errorf("Fit(%s) = %d bytes, %d+%d marks, %d+%d standing; want at most %d bytes, 13 marks and 3002 standing counted, the pair first with both files",
				q, len(encoded), len(a.Marks), a.Left.Marks, len(a.Standing), Items(a.Left.Standing), answerBytes)
		}
		left := Items(a.Left.Standing) // report lists the items of each rule, then counts those left out by folder
		want := fmt.Sprintf("id: %s\n- %s more `shape.file-size` items, in `docs/plans/` %d; %s\n- ", a.Standing[len(a.Standing)-2].ID, Count(float64(left)), left, narrowHint)
		if q == Status { // status counts every item
			want = "; 3000 more in `report` only\n"
			if text := Render(a, wording()); !strings.Contains(text, "Standing (already at the base, not counted as grown): 3002 standing.") ||
				!strings.Contains(text, "3,000 standing items acknowledged in `.plimsoll.toml`; `report` lists them.") {
				t.Errorf("Render(status) =\n%s\nwant 3002 standing and 3,000 acknowledged", text)
			}
		}
		if len(a.Radius.Paths)+a.Radius.Omitted != 3000 || a.Radius.Omitted == 0 {
			t.Errorf("Fit(%s) radius = %d paths + %d omitted, want 3000 with some omitted", q, len(a.Radius.Paths), a.Radius.Omitted)
		}
		if q == Report && !strings.Contains(Render(a, wording()), fmt.Sprintf(" and %s more (%s product, 0 test)%s; %s\n", Count(float64(a.Radius.Omitted)), Count(float64(a.Radius.Omitted)), placesText(a.Radius.OmittedIn), narrowHint)) {
			t.Errorf("Render(report) does not count the %d radius files left out", a.Radius.Omitted)
		}
		if !slices.ContainsFunc(a.Standing, func(m Mark) bool { return m.ID == ring.ID }) {
			t.Errorf("Fit(%s) left out the only mark of its rule, %s", q, ring.ID)
		}
		if text := Render(a, wording()); !strings.Contains(text, want) {
			t.Errorf("Render(%s) =\n%s\nwant it to hold %q", q, text, want)
		}
		if q == Report {
			asked.Evidence = nil // report carries none
			// a tree of thousands of items, each folder holding fewer files than an answer names: every one is reached
			// the way a reader goes (a flat folder of thousands of files cannot be named in one answer)
			var tree Findings
			tree.Radius = &Radius{State: RadiusCounted, Files: 1000, Product: 1000}
			tree.Statistics = []Statistic{{Name: RadiusRow, Note: "1,000 files"}}
			for g := range 10 {
				for i := range 100 {
					tree.Marks = append(tree.Marks, fileMark(fmt.Sprintf("docs/plans/s%02d/f%03d.md", g, i), Standing),
						fileMark(fmt.Sprintf("notes/n%02d/r%03d.md", g, i), Resolved))
					if i < 10 {
						tree.Marks = append(tree.Marks, fileMark(fmt.Sprintf("src/new/g%02d/n%02d.ts", g, i), New))
					}
					if i < 20 { // a hub file in 200 pairs, as marks and as rows
						hub := fileMark("docs/hub.md", Touched)
						other := fmt.Sprintf("docs/pairs/g%02d/p%03d.md", g, i)
						hub.ID, hub.Subject.Paths = ID("shape", "pair", "docs/hub.md+"+other), append(hub.Subject.Paths, other)
						tree.Marks = append(tree.Marks, hub)
						tree.Statistics = append(tree.Statistics, Statistic{Name: "co-changing pair", Subject: fmt.Sprintf("src/hub.ts + src/h/g%02d/h%03d.ts", g, i)})
					}
					if g == 0 { // files at the top, named in several lists: the top place joins no other
						tree.Marks = append(tree.Marks, fileMark(fmt.Sprintf("top%03d.md", i), Resolved))
						tree.Statistics = append(tree.Statistics, Statistic{Name: "new product file without an importer", Subject: fmt.Sprintf("top%03d.md", i)})
					}
					tree.Radius.Paths = append(tree.Radius.Paths, fmt.Sprintf("src/user/g%02d/u%03d.ts", g, i))
					tree.Statistics = append(tree.Statistics, Statistic{Name: "new product file without an importer", Subject: fmt.Sprintf("src/n/g%02d/f%03d.ts", g, i)})
				}
			}
			words := strings.Fields("tcp udp pipe fs poll timer signal spawn tty thread loop handle async idle ref walk dlerror getaddrinfo ip env")
			flat := func(i int) string {
				return fmt.Sprintf("flat/test-%s-%s.c", words[i%len(words)], strconv.Itoa(i*7919%10007))
			}
			for i := range 1000 { // a folder of more files than one answer names, reached by the starts of their names
				tree.Statistics = append(tree.Statistics, Statistic{Name: "largest code file", Subject: flat(i)})
			}
			for c := 'A'; c <= 'Z'; c++ { // short starts of names, which only their folder holds
				for i := range 2 {
					tree.Statistics = append(tree.Statistics, Statistic{Name: "largest code file", Subject: fmt.Sprintf("flat/%c%d.ts", c, i)})
				}
			}
			var links Findings // the same files in a second detector's rows: a place either names reaches both
			for i := range 1000 {
				links.Statistics = append(links.Statistics, Statistic{Name: "most imports", Subject: flat(i)})
				if i < 300 {
					links.Statistics = append(links.Statistics, Statistic{Name: "most imports", Subject: fmt.Sprintf("spread/x%04d/f.ts", i)})
				}
			}
			var settings Findings // marks without a path: no place leads to them, so they are only counted
			for i := range 400 {
				key := fmt.Sprintf("KEY_%03d", i)
				settings.Marks = append(settings.Marks, Mark{ID: ID("settings", "compose-only", key), Change: []Change{New, Standing}[i%2], Confidence: Exact,
					Subject: Subject{Kind: "setting", Names: []string{key}}, Hint: "read compose.yaml."})
			}
			whole := Assemble(Report, "0.1.0", sample(), []Result{{"shape", tree}, {"links", links}, {"settings", settings}})
			if text := Render(Fit(whole, wording()), wording()); !strings.Contains(text, "more `settings.compose-only` items; they have no place to narrow to and are only counted\n") ||
				!regexp.MustCompile(`; [0-9]+ of them have no place to narrow to and are only counted\.\n`).MatchString(text) {
				t.Fatalf("Render(Fit(report with 400 marks without a path)) = %s, want them only counted", text)
			}
			reachEveryItemTheWayAReaderGoes(t, whole)
			// narrowed to its 3,000 radius files: the paths asked for are counted too, and the radius files left out are
			// not split by the whole change's parts
			n := Fit(narrow(asked, asked.Radius.Paths), wording())
			text := Render(n, wording())
			if encoded, _ := json.Marshal(n); len(encoded) > answerBytes || len(n.Narrowed)+n.Left.Narrowed != 3000 || n.Left.Narrowed == 0 ||
				!strings.Contains(text, fmt.Sprintf(" and %s more%s; %s\n", Count(float64(n.Radius.Omitted)), placesText(n.Radius.OmittedIn), narrowHint)) || !strings.Contains(text, inline(n.Left.Narrowed)) {
				t.Errorf("Fit(report narrowed to 3,000 files) = %d bytes, %d+%d paths asked:\n%s\nwant at most %d bytes, both lists counted without parts",
					len(encoded), len(n.Narrowed), n.Left.Narrowed, text, answerBytes)
			}
			if kept := narrow(Answer{Marks: []Mark{{ID: "process.planning-files"}}}, []string{"src"}); len(kept.Marks) != 0 {
				t.Errorf("narrow(a mark without paths) = %v, want it gone: it lies in no place", kept.Marks)
			}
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

// reachEveryItemTheWayAReaderGoes asks as a reader can: from the fitted answer, again narrowed to the places it names
// for what it left out (twenty places at a time, a place named again after that alone, a file named outside the one
// place asked together with it, as a pair's two files), then to the places those answers name; and wants every mark,
// radius file and row with a path shown by one of the answers.
func reachEveryItemTheWayAReaderGoes(t *testing.T, whole Answer) {
	t.Helper()
	type item struct{ kind, key string }
	shown := map[item]bool{}
	var all []item
	items := func(a Answer, add func(item)) {
		for _, m := range slices.Concat(a.Marks, a.Standing, a.Touched, a.ReportOnly, a.Resolved, a.Acknowledged) {
			if len(m.Subject.Paths) > 0 {
				add(item{"marks", m.ID})
			}
		}
		for _, p := range a.Radius.Paths {
			add(item{"radius", p})
		}
		for _, section := range a.Sections {
			for _, row := range section.Statistics {
				if row.Subject != "" {
					add(item{"rows", row.Name + " " + row.Subject})
				}
			}
		}
	}
	items(whole, func(i item) { all = append(all, i) })
	type visit struct {
		place string
		alone bool
	}
	asked := map[visit]bool{}
	var queue []visit
	ask := func(a Answer, paths []string) {
		a = Fit(a, wording())
		items(a, func(i item) { shown[i] = true })
		named := a.Left.MarksIn
		named = append(named, a.Radius.OmittedIn...)
		for _, g := range slices.Concat(a.Left.Acknowledged, a.Left.Standing, a.Left.Touched, a.Left.ReportOnly, a.Left.Resolved) {
			named = append(named, g.Folders...)
		}
		for _, section := range a.Sections {
			named = append(named, section.OmittedIn...)
		}
		further := slices.DeleteFunc(slices.Clone(named), func(place FolderCount) bool {
			return slices.Contains(paths, cmp.Or(strings.TrimSuffix(place.Folder, "/"), "."))
		})
		if text := Render(a, wording()); len(further) == 0 && strings.Contains(text, narrowHint) {
			t.Fatalf("Render(Fit(narrowed to %v)) names no other place but says %q", paths, narrowHint)
		}
		for _, place := range named {
			p := cmp.Or(strings.TrimSuffix(place.Folder, "/"), ".")
			if len(paths) == 1 && !slices.ContainsFunc(paths, func(asked string) bool { return p == asked || strings.HasPrefix(p, strings.TrimSuffix(asked, "*")) }) {
				p = paths[0] + "\n" + p // a pair's other file: both files named
			}
			v := visit{p, strings.Contains(p, "\n")}
			if asked[v] { // named again after a visit with others: alone, as a pair always is
				v.alone = true
			}
			if !asked[v] && !slices.Contains(queue, v) {
				queue = append(queue, v)
			}
		}
	}
	ask(whole, nil)
	for len(queue) > 0 { // twenty places at a time, a place named again alone
		var paths []string
		taken := 0
		for _, v := range queue[:min(20, len(queue))] {
			if v.alone != queue[0].alone || v.alone && taken == 1 {
				break
			}
			asked[v] = true
			paths = append(paths, strings.Split(v.place, "\n")...)
			taken++
		}
		queue = queue[taken:]
		ask(narrow(whole, paths), paths)
	}
	left := slices.DeleteFunc(all, func(i item) bool { return shown[i] })
	if len(left) > 0 {
		t.Fatalf("Fit(report) and the places it names never show %d of %d items, such as %v", len(left), len(all), left[:min(len(left), 3)])
	}
}

// A folder mark and its row lie in the folder they name, beside every folder below it. Asked for that folder, an answer
// too long for all of them keeps the folder's own first; and a long run of rows gives way before the marks do.
func TestAnAnswerOfHundredsOfFoldersKeepsTheirMarksAndTheAskedFolder(t *testing.T) {
	folderMark := func(folder string, change Change) Mark {
		m := fileMark(folder, change)
		m.Subject.Kind = "folder"
		return m
	}
	f := Findings{Radius: &Radius{State: RadiusCounted}}
	for i := range 500 {
		folder := fmt.Sprintf("src/in/d%03d/", i)
		f.Marks = append(f.Marks, folderMark(folder, Standing))
		f.Statistics = append(f.Statistics, Statistic{Name: "uses", Subject: folder, Note: "uses 1 folder"})
	}
	f.Marks = append(f.Marks, folderMark("src/in/", Standing), folderMark("./", Standing))
	f.Statistics = append(f.Statistics, Statistic{Name: "uses", Subject: "src/in/", Note: "uses 2 folders"}, Statistic{Name: "uses", Subject: "./", Note: "uses 3 folders"})
	whole := Assemble(Report, "0.1.0", sample(), []Result{{"shape", f}})
	for asked, want := range map[string]string{"src/in": "src/in/", ".": "./"} {
		a := Fit(narrow(whole, []string{asked}), wording())
		if got, row := a.Standing[0].Subject.Paths[0], a.Sections[0].Statistics[0].Subject; got != want || row != want || len(a.Left.Standing) == 0 {
			t.Errorf("Fit(narrowed to %s) shows the mark of %s and the row of %s first, leaves out %+v; want both of %s, others left out", asked, got, row, a.Left.Standing, want)
		}
		if rows := a.Sections[0].Statistics; len(rows) < 2 || rows[1].Subject != "src/in/d000/" {
			t.Errorf("Fit(narrowed to %s) keeps the rows %+v; want the asked folder's and the first of the others", asked, rows)
		}
	}
	reachEveryItemTheWayAReaderGoes(t, whole)

	f.Marks = f.Marks[:30]
	a := Fit(Assemble(Report, "0.1.0", sample(), []Result{{"shape", f}}), wording())
	if encoded, _ := json.Marshal(a); len(encoded) > answerBytes || len(a.Standing) != 30 || len(a.Sections[0].Statistics) < rowsFirst {
		t.Errorf("Fit(30 marks, 502 rows) = %d bytes, %d marks, %d rows; want at most %d bytes, every mark, at least %d rows",
			len(encoded), len(a.Standing), len(a.Sections[0].Statistics), answerBytes, rowsFirst)
	}
}

func TestItemsWithoutAPlaceAreCountedInTheirNumber(t *testing.T) {
	for _, c := range []struct {
		n      int
		places []FolderCount
		want   string
	}{
		{1, nil, "; it has no place to narrow to and is only counted"},
		{2, nil, "; they have no place to narrow to and are only counted"},
		{3, []FolderCount{{"src/", 2}}, placesText([]FolderCount{{"src/", 2}}) + "; " + narrowHint + "; 1 of them has no place to narrow to and is only counted"},
		{4, []FolderCount{{"src/", 2}}, placesText([]FolderCount{{"src/", 2}}) + "; " + narrowHint + "; 2 of them have no place to narrow to and are only counted"},
	} {
		if got := reach(c.n, c.places); got != c.want {
			t.Errorf("reach(%d, %v) = %q, want %q", c.n, c.places, got, c.want)
		}
	}
}
