package process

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

func detect(t *testing.T, source snapshot.Source) (snapshot.Snapshot, answer.Findings) {
	t.Helper()
	s := snapshot.Build(source, conventions.Default(), snapshottest.Readings(t))
	return s, Detector{}.Detect(s)
}

func marksOf(f answer.Findings, rule string) map[string]answer.Mark {
	found := map[string]answer.Mark{}
	for _, m := range f.Marks {
		if answer.RuleOf(m.ID) == rule {
			key := ""
			if len(m.Subject.Paths) > 0 {
				key = m.Subject.Paths[0]
			}
			found[key] = m
		}
	}
	return found
}

func row(f answer.Findings, name string) (answer.Statistic, bool) {
	index := slices.IndexFunc(f.Statistics, func(s answer.Statistic) bool { return s.Name == name })
	if index < 0 {
		return answer.Statistic{}, false
	}
	return f.Statistics[index], true
}

func TestPlanningFileMarks(t *testing.T) {
	source := snapshottest.Files(
		map[string]string{"docs/stories/a.md": "x\n", "docs/plans/b.md": "x\n", "docs/stories/c.md": "x\n"},
		map[string]string{"docs/plans/review-7.md": "x\n", "docs/stories/a.md": "x\n", "docs/stories/d.md": "x\n", "docs/guide/e.md": "x\n"},
	)
	source.Changes = []snapshot.Change{{Path: "docs/plans/review-7.md", Added: 1}, {Path: "docs/plans/b.md", Removed: 1},
		{Path: "docs/stories/d.md", From: "docs/stories/c.md"}, {Path: "docs/guide/e.md", Added: 1}}
	_, f := detect(t, source)
	marks := marksOf(f, rulePlanning)
	want := map[string]answer.Change{
		"docs/plans/review-7.md": answer.New, "docs/stories/a.md": answer.Standing,
		"docs/plans/b.md": answer.Resolved, "docs/stories/d.md": answer.Standing,
	}
	if len(marks) != len(want) {
		t.Fatalf("planning marks = %v, want %v", marks, want)
	}
	for path, change := range want {
		if marks[path].Change != change || marks[path].Confidence != answer.Exact {
			t.Errorf("planning mark of %s = %+v, want %s and exact", path, marks[path], change)
		}
	}
	if marks["docs/plans/b.md"].Measured.Value != 0 {
		t.Errorf("a planning file gone: value %v, want 0", marks["docs/plans/b.md"].Measured.Value)
	}
	if r, _ := row(f, "tracked planning and review files"); *r.Value != 3 || *r.Before != 3 {
		t.Errorf("the planning row = %+v, want 3 now and 3 at the base", r)
	}
	if !slices.Contains(f.Notes, "default planning and review paths: "+conventions.Default().PlanningRule()) {
		t.Errorf("notes = %q, want the planning rule", f.Notes)
	}
}

func TestADeclaredPlanningFolderMarksItsFiles(t *testing.T) {
	declaring := func(own string) snapshot.Source {
		base := map[string]string{"src/a.ts": "x\n"}
		now := map[string]string{"src/a.ts": "x\n", "backlog/US-12.md": "x\n", "notes/auth.idea.md": "x\n", "docs/PLAN.md": "x\n"}
		if own != "" {
			base[".plimsoll.toml"], now[".plimsoll.toml"] = own, own
		}
		source := snapshottest.Files(base, now)
		source.Changes = []snapshot.Change{{Path: "backlog/US-12.md", Added: 1}}
		return source
	}
	if _, f := detect(t, declaring("")); len(marksOf(f, rulePlanning)) != 1 {
		t.Errorf("without a declaration: planning marks %v, want docs/PLAN.md alone", marksOf(f, rulePlanning))
	}
	s, f := detect(t, declaring("[layout]\nplanning_folders = [\"backlog\", \"a`b\"]\nplanning_files = [\"*.idea.md\"]\n"))
	for path, want := range map[string]string{
		"notes/auth.idea.md": "matches `*.idea.md`, declared in `.plimsoll.toml` (`[layout]` `planning_files`)",
		"docs/PLAN.md":       "matches `PLAN.md`, a default planning and review path",
	} {
		if evidence := (Detector{}).Explain(s, marksOf(f, rulePlanning)[path]); !slices.Contains(evidence, want) {
			t.Errorf("evidence of %s = %q, want %q", path, evidence, want)
		}
	}
	mark, note := marksOf(f, rulePlanning)["backlog/US-12.md"], "planning folders declared in `.plimsoll.toml` (`[layout]` `planning_folders`): `backlog/`"
	match := "matches `backlog/`, declared in `.plimsoll.toml` (`[layout]` `planning_folders`)"
	if evidence := (Detector{}).Explain(s, mark); mark.Change != answer.New || !slices.Contains(f.Notes, note) || !slices.Contains(evidence, match) || slices.Contains(evidence, note) {
		t.Errorf("backlog/US-12.md under a declared folder: mark %+v, notes %q, evidence %q; want a new mark, the declaration in notes, and evidence that names the match",
			mark, f.Notes, evidence)
	}
	if want := "`.plimsoll.toml` `planning_folders`: 1 value is no plain path from the root; it is not used"; !slices.Contains(f.NotAnalysed, want) {
		t.Errorf("not analysed = %q, want %q", f.NotAnalysed, want)
	}
}

func TestAnAddedWorkingNoteNameIsACandidate(t *testing.T) {
	base, now := map[string]string{"src/a.ts": "x\n"}, map[string]string{"src/a.ts": "x\n", "docs/FIX_SUMMARY.md": "x\n"}
	s, f := detect(t, snapshottest.Files(base, now))
	m := marksOf(f, rulePlanning)["docs/FIX_SUMMARY.md"]
	if m.Change != answer.New || m.Confidence != answer.Candidate || !slices.Equal(m.Subject.Names, []string{"summary"}) {
		t.Fatalf("mark of docs/FIX_SUMMARY.md = %+v, want a new candidate naming summary", m)
	}
	want := "`docs/FIX_SUMMARY.md` is a Markdown file this change added whose name holds the working-note word `summary`; it may be a note about this change (plimsoll's rule: notes about one change do not belong in the merged repository)."
	if got := (Detector{}).Wording(m); got != want || m.Measured.LimitSource != noteSource || !strings.HasPrefix(m.Hint, "read the file") {
		t.Errorf("Wording = %q, source %q, hint %q; want %q, %q and a hint to read the file", got, m.Measured.LimitSource, m.Hint, want, noteSource)
	}
	if evidence := (Detector{}).Explain(s, m); !slices.Contains(evidence, "its name holds the working-note word `summary`") {
		t.Errorf("Explain = %q, want the word", evidence)
	}
	note := "working-note words in the name of an added Markdown file: " + conventions.Default().NoteRule()
	if !slices.Contains(f.Notes, note) || !slices.Contains(f.Notes, "added files matched by name (candidates): `docs/FIX_SUMMARY.md`") {
		t.Errorf("notes = %q, want %q and the candidates", f.Notes, note)
	}
	if _, without := detect(t, snapshottest.Files(base, map[string]string{"src/a.ts": "y\n"})); slices.ContainsFunc(without.Notes, func(n string) bool { return strings.HasPrefix(n, "working-note words") }) {
		t.Errorf("notes without a name mark = %q, want no word note", without.Notes)
	}
	many := map[string]string{"src/a.ts": "x\n"}
	for _, n := range []string{"a", "b", "c", "d", "e", "f"} {
		many[n+"_SUMMARY.md"] = "x\n"
	}
	want = "added files matched by name (candidates): `a_SUMMARY.md`, `b_SUMMARY.md`, `c_SUMMARY.md`, `d_SUMMARY.md`, `e_SUMMARY.md` and 1 more"
	if _, f := detect(t, snapshottest.Files(base, many)); !slices.Contains(f.Notes, want) {
		t.Errorf("notes with six name marks = %q, want %q", f.Notes, want)
	}
}

func churn(docs, product, tests int, since bool) snapshot.Source {
	files := []snapshot.FileChange{{Path: "docs/a.md", Added: docs}}
	if product > 0 {
		files = append(files, snapshot.FileChange{Path: "src/a.ts", Added: product})
	}
	if tests > 0 {
		files = append(files, snapshot.FileChange{Path: "tests/a.test.ts", Added: tests})
	}
	source := snapshot.Source{Commits: []snapshot.Commit{{ID: "c1", Files: files}, {ID: "c0", Files: []snapshot.FileChange{{Path: "src/b.ts", Added: 1000}}}}}
	if since {
		source.Since = []string{"c1"}
	}
	return source
}

func TestDocChurnMark(t *testing.T) {
	_, f := detect(t, churn(400, 60, 40, true))
	marks := marksOf(f, ruleDocChurn)
	if len(marks) != 1 || marks[""].Change != answer.New || marks[""].Measured.Value != 400 || *marks[""].Measured.Limit != 100 {
		t.Errorf("docs 400 against code 100: marks %+v, want one new mark", marks)
	}
	if _, f := detect(t, churn(50, 100, 0, true)); len(marksOf(f, ruleDocChurn)) != 0 {
		t.Errorf("docs 50 against code 100: a mark, want none")
	}
	_, f = detect(t, churn(50, 0, 0, true))
	if len(marksOf(f, ruleDocChurn)) != 0 || !slices.Contains(f.NotAnalysed, "no product or test churn since the base to compare documentation churn with") {
		t.Errorf("docs without code churn: marks %v, not analysed %q", marksOf(f, ruleDocChurn), f.NotAnalysed)
	}
	records := snapshottest.Files(nil, map[string]string{"src/a.ts": "x\n", "docs/superpowers/plans/a.md": "x\n"})
	records.Commits = []snapshot.Commit{{ID: "c1", Files: []snapshot.FileChange{{Path: "docs/superpowers/plans/a.md", Added: 400}, {Path: "src/a.ts", Added: 100}}}}
	records.Since = []string{"c1"}
	if _, f := detect(t, records); len(marksOf(f, ruleDocChurn)) != 0 {
		t.Errorf("planning-record churn above code churn: a doc-churn mark, want none: records are no documentation")
	}
	_, f = detect(t, churn(400, 60, 40, false))
	if _, found := row(f, "documentation churn since the base, summed over its commits"); found || len(marksOf(f, ruleDocChurn)) != 0 || len(f.NotAnalysed) != 0 {
		t.Errorf("no commit since the base: rows %v, not analysed %q; want neither", f.Statistics, f.NotAnalysed)
	}
}

func TestProcessRunsWithoutALanguageEntry(t *testing.T) {
	_, f := detect(t, snapshottest.Files(map[string]string{"bin/run.sh": "x\n"}, map[string]string{"bin/run.sh": "x\n", "docs/stories/a.md": "x\n"}))
	if marks := marksOf(f, rulePlanning); marks["docs/stories/a.md"].Change != answer.New {
		t.Errorf("a repository of shell scripts: planning marks %v, want the new file", marks)
	}
}

func TestProcessWordingStandingAndEvidence(t *testing.T) {
	planning := func(path string, change answer.Change) answer.Mark {
		return answer.Mark{ID: answer.ID(name, rulePlanning, path), Change: change, Subject: answer.Subject{Kind: "file", Paths: []string{path}}}
	}
	limit := 310.0
	doc := answer.Mark{ID: answer.ID(name, ruleDocChurn, "repository"), Change: answer.New, Subject: answer.Subject{Kind: "repository"},
		Measured: answer.Measured{Value: 4120, Limit: &limit}}
	cases := map[string]answer.Mark{
		"`docs/x.md` is a planning or review record this change added to the repository (plimsoll's rule: repositories hold no planning records); keep it outside the repository.": planning("docs/x.md", answer.New),
		"`docs/x.md` is tracked and lies under a planning or review path; it was tracked at the base too.":                                                                         planning("docs/x.md", answer.Standing),
		"`docs/x.md` is no longer tracked; it lay under a planning or review path at the base.":                                                                                    planning("docs/x.md", answer.Resolved),
		"Documentation churn since the base, summed over its commits, is 4,120 lines, above product plus test churn of 310 lines; the footprint counts the net change instead.":    doc,
	}
	one := 1.0
	small := doc
	small.Measured = answer.Measured{Value: 2, Limit: &one}
	cases["Documentation churn since the base, summed over its commits, is 2 lines, above product plus test churn of 1 line; the footprint counts the net change instead."] = small
	for want, m := range cases {
		if got := (Detector{}).Wording(m); got != want {
			t.Errorf("Wording(%s %s) = %q, want %q", m.ID, m.Change, got, want)
		}
	}
	items := []answer.Mark{planning("a", answer.Standing), planning("b", answer.Standing), planning("c", answer.Standing)}
	if got := (Detector{}).Standing(items); got != "3 tracked planning or review files" {
		t.Errorf("Standing(3) = %q", got)
	}
	if got := (Detector{}).Standing(items[:1]); got != "1 tracked planning or review file" {
		t.Errorf("Standing(1) = %q", got)
	}
	if got := (Detector{}).Standing([]answer.Mark{doc}); got != "documentation churn above code churn" {
		t.Errorf("Standing(doc churn) = %q", got)
	}
	source := snapshottest.Files(map[string]string{"docs/stories/c.md": "x\n"}, map[string]string{"docs/stories/d.md": "x\n"})
	source.Changes = []snapshot.Change{{Path: "docs/stories/d.md", From: "docs/stories/c.md"}}
	s, f := detect(t, source)
	evidence := Detector{}.Explain(s, marksOf(f, rulePlanning)["docs/stories/d.md"])
	if !slices.Contains(evidence, "tracked at the base: yes, as `docs/stories/c.md`") || !strings.HasPrefix(evidence[0], "tracked now: yes") ||
		!slices.Contains(evidence, "matches `docs/stories/`, a default planning and review path") {
		t.Errorf("evidence of a renamed planning file = %q", evidence)
	}
}

func TestAChangeToTheRepositorysOwnFileIsMarked(t *testing.T) {
	files := func(own string) map[string]string {
		f := map[string]string{"src/a.ts": "a\n", "checks/h.ts": "a\n"}
		if own != "" {
			f[".plimsoll.toml"] = own
		}
		return f
	}
	layout := func(lines string) string { return "[layout]\n" + lines }
	cases := []struct {
		name, rule, base, now string
		sentences             []string
	}{
		{"raised from the default", ruleLimitChange, "", "[limits]\nfile_lines = 1500\n",
			[]string{"This change raised the file-size limit from 1,000 to 1,500 lines in `.plimsoll.toml` (plimsoll's default: 1,000)."}},
		{"lowered, and one removed", ruleLimitChange, "[limits]\ntest_ratio = 3\nshared_commits = 8\n", "[limits]\nshared_commits = 3\n", []string{
			"This change lowered the test-ratio limit from 3.0 to 2.0 in `.plimsoll.toml` (plimsoll's default: 2.0).",
			"This change lowered the co-change limit from 8 to 3 shared commits in `.plimsoll.toml` (plimsoll's default: 5).",
		}},
		{"a limit unchanged", ruleLimitChange, "[limits]\nfile_lines = 1500\n", "[limits]\nfile_lines = 1500\n", nil},
		{"no file", ruleLimitChange, "", "", nil},
	}
	for _, tc := range cases {
		s, f := detect(t, snapshottest.Files(files(tc.base), files(tc.now)))
		var got []string
		for _, m := range f.Marks {
			if answer.RuleOf(m.ID) == tc.rule {
				if m.Change != answer.New || m.Confidence != answer.Exact || len(Detector{}.Explain(s, m)) == 0 {
					t.Errorf("%s: mark %+v, want a new exact mark with evidence", tc.name, m)
				}
				got = append(got, Detector{}.Wording(m))
				fitted := m // as the answer's fit leaves it: the names a sentence names, the rest counted
				fitted.Subject.Names = m.Subject.Names[:min(len(m.Subject.Names), snapshot.NamesShown)]
				fitted.Subject.NamesLeft += len(m.Subject.Names) - len(fitted.Subject.Names)
				if sentence := (Detector{}).Wording(fitted); sentence != got[len(got)-1] {
					t.Errorf("%s: fitted sentence %q, want %q", tc.name, sentence, got[len(got)-1])
				}
			}
		}
		if !slices.Equal(got, tc.sentences) {
			t.Errorf("%s: %s sentences %q, want %q", tc.name, tc.rule, got, tc.sentences)
		}
	}

	_, f := detect(t, snapshottest.Files(files(layout("test_folders = 3\n")), files(layout("test_folders = [\"checks\"]\n"))))
	if entry := "`.plimsoll.toml`: `test_folders` could not be read at the base, so a change to it is not marked"; !slices.Contains(f.NotAnalysed, entry) {
		t.Errorf("a key not read at the base: not analysed %q, want %q", f.NotAnalysed, entry)
	}
	binary := snapshottest.Files(files(layout("test_folders = [\"old\"]\n")), files(layout("test_folders = [\"checks\"]\n")))
	for i := range binary.Before {
		if binary.Before[i].Path == ".plimsoll.toml" {
			binary.Before[i].Content, binary.Before[i].Binary = nil, true
		}
	}
	_, f = detect(t, binary)
	if entry := "`.plimsoll.toml` could not be read at the base, so a change to its declarations is not marked"; !slices.Contains(f.NotAnalysed, entry) ||
		slices.ContainsFunc(f.Marks, func(m answer.Mark) bool { return answer.RuleOf(m.ID) == ruleDeclarationChange }) {
		t.Errorf("the file not read at the base: marks %+v, not analysed %q; want no declaration mark and %q", f.Marks, f.NotAnalysed, entry)
	}

	_, f = detect(t, snapshottest.Files(files("[limits]\nfile_lines = \"\n"), files("[limits]\nfile_lines = 2000\n")))
	if entry := "`.plimsoll.toml` could not be read at the base, so a change to its declarations is not marked"; !slices.Contains(f.NotAnalysed, entry) ||
		slices.ContainsFunc(f.Marks, func(m answer.Mark) bool { return answer.RuleOf(m.ID) == ruleLimitChange }) {
		t.Errorf("no valid TOML at the base, a limit now: marks %+v, not analysed %q; want no limit mark and %q", f.Marks, f.NotAnalysed, entry)
	}
	_, f = detect(t, snapshottest.Files(nil, files("[layout]\ntest_folders = [\"checks\"\n")))
	if want := []string{"`.plimsoll.toml`: it is not valid TOML at line 2, so none of it is applied and its import rules were not checked; plimsoll's defaults apply"}; !slices.Equal(f.NotAnalysedFirst, want) {
		t.Errorf("no valid TOML now: first not analysed %q, want %q", f.NotAnalysedFirst, want)
	}
	_, f = detect(t, snapshottest.Files(nil, files("[defaults]\nbase = \"main\"\n")))
	if note := "default base declared in `.plimsoll.toml` (`[defaults]` `base`): `main`"; !slices.Contains(f.Notes, note) {
		t.Errorf("a declared base: notes %q, want %q", f.Notes, note)
	}
	_, f = detect(t, snapshottest.Files(nil, files("[limits]\nfile_lines = 1500\ntest_ratio = 2.5\nmax_depth = 3\n")))
	note := "limits set by `.plimsoll.toml`: the file-size limit 1,500 lines (plimsoll's default: 1,000), the test-ratio limit 2.5 (plimsoll's default: 2.0)"
	problem := "`.plimsoll.toml`: `max_depth` is no limit plimsoll knows; what it does not set keeps plimsoll's default"
	if !slices.Contains(f.Notes, note) || !slices.Contains(f.NotAnalysed, problem) {
		t.Errorf("notes %q, not analysed %q; want %q and %q", f.Notes, f.NotAnalysed, note, problem)
	}
}

// acknowledgedLines are entries of the acknowledged table for the import rings of the given files.
func acknowledgedLines(files ...string) string {
	var lines strings.Builder
	for _, f := range files {
		fmt.Fprintf(&lines, "\"links.cycle:%s\" = \"one ring on purpose\"\n", f)
	}
	return lines.String()
}

func TestTheProcessRulesThatRan(t *testing.T) {
	_, plain := detect(t, snapshottest.Files(map[string]string{"a.txt": "a\n"}, map[string]string{"a.txt": "b\n"}))
	if !slices.Equal(plain.RanRules, []string{"process.planning-file"}) {
		t.Errorf("no own file: ran %q, want the planning rule alone", plain.RanRules)
	}
	own := map[string]string{".plimsoll.toml": "[limits]\nfile_lines = 1200\n"}
	_, declared := detect(t, snapshottest.Files(own, own))
	if want := []string{"process.planning-file", "process.limit-change", "process.declaration-change"}; !slices.Equal(declared.RanRules, want) {
		t.Errorf("an own file read on both sides: ran %q, want %q", declared.RanRules, want)
	}
	layout := map[string]string{".plimsoll.toml": "[layout]\ntest_folders = [\"checks\"]\n"}
	if _, f := detect(t, snapshottest.Files(layout, layout)); !slices.Equal(f.RanRules, []string{"process.planning-file", "process.limit-change", "process.declaration-change"}) {
		t.Errorf("an own file with a layout alone: ran %q, want all three", f.RanRules)
	}
	unread := snapshottest.Files(map[string]string{".plimsoll.toml": "[layout]\ntest_folders = [\"old\"]\n"}, layout)
	for i := range unread.Before {
		if unread.Before[i].Path == ".plimsoll.toml" {
			unread.Before[i].Content, unread.Before[i].Binary = nil, true
		}
	}
	if _, f := detect(t, unread); !slices.Equal(f.RanRules, []string{"process.planning-file"}) {
		t.Errorf("an own file not read at the base: ran %q, want the planning rule alone", f.RanRules)
	}
}

func TestALooseningDeclarationStaysAMarkNamingWhatItLoosens(t *testing.T) {
	files := func(own string) map[string]string {
		f := map[string]string{"src/a/x.ts": "a\n", "src/b/x.ts": "b\n", "src/d/x.ts": "d\n", "checks/h.ts": "a\n"}
		if own != "" {
			f[".plimsoll.toml"] = own
		}
		return f
	}
	layout := func(lines string) string { return "[layout]\n" + lines }
	byKind := "[[banned]]\nname = \"todo\"\npattern = \"TODO\"\nkinds = [\"unit\"]\n"
	cases := []struct {
		name, base, now string
		sentence        string
	}{
		{"folders added and removed", layout("test_folders = [\"old\", \"checks\"]\n"), layout("test_folders = [\"checks\", \"e2e\"]\n"),
			"This change loosened the test folders declared in `.plimsoll.toml` with the 2 values it added, removed or changed: `e2e`, `old` (a folder added or removed moves its code between the product and the test checks). A declaration makes no area worse."},
		{"a planning folder removed", layout("planning_folders = [\"backlog\", \"notes\"]\n"), layout("planning_folders = [\"notes\"]\n"),
			"This change loosened the planning folders declared in `.plimsoll.toml` with the 1 value it added, removed or changed: `backlog` (a folder added or removed changes which files are planning records). A declaration makes no area worse."},
		{"the default base changed", "[defaults]\nbase = \"main\"\n", "[defaults]\nbase = \"develop\"\n",
			"This change loosened the default base declared in `.plimsoll.toml` with the 2 values it added, removed or changed: `develop`, `main` (a question that names no base compares with another commit). A declaration makes no area worse."},
		{"six ignored files, five named", "", "[ignore]\nfiles = [\"a.x\", \"b.x\", \"c.x\", \"d.x\", \"e.x\", \"f.x\"]\n",
			"This change loosened the ignored files declared in `.plimsoll.toml` with the 6 values it added, removed or changed: `a.x`, `b.x`, `c.x`, `d.x`, `e.x` and 1 more (a pattern added or removed changes which files every check sees). A declaration makes no area worse."},
		{"seven acknowledged items, five named", "[acknowledged]\n\"links.cycle:z\" = \"x\"\n", "[acknowledged]\n" + acknowledgedLines("a", "b", "c", "d", "e", "f", "g"),
			"This change loosened the acknowledged items declared in `.plimsoll.toml` with 7 of the 8 values it added, removed or changed (1 other loosens nothing): `links.cycle:a`, `links.cycle:b`, `links.cycle:c`, `links.cycle:d`, `links.cycle:e` and 2 more (an item added keeps its standing mark out of the answer). A declaration makes no area worse."},
		{"an entry with a space added, never printed", "[acknowledged]\n\"links.cycle:z\" = \"x\"\n",
			"[acknowledged]\n\"links.cycle:z\" = \"x\"\n\"links.cycle:My File.ts\" = \"kept\"\n\"links.cycle:a\" = \"x\"\n",
			"This change loosened the acknowledged items declared in `.plimsoll.toml` with the 2 values it added, removed or changed: `links.cycle:a` and 1 that is no plain name (an item added keeps its standing mark out of the answer). A declaration makes no area worse."},
		{"a never rule replaced", "[imports]\nnever = [\"src/a -> src/b\"]\n", "[imports]\nnever = [\"./src/a/ -> src/d\"]\n",
			"This change loosened the `never` import rules declared in `.plimsoll.toml` with 1 of the 2 values it added, removed or changed (1 other loosens nothing): `src/a -> src/b` (a rule removed allows its imports). A declaration makes no area worse."},
		{"an only rule widened (agent US-13b)", "[imports]\nonly = [\"src/a -> src/b\"]\n", "[imports]\nonly = [\"src/a -> src/b\", \"src/a -> src/d\"]\n",
			"This change loosened the `only` import rules declared in `.plimsoll.toml` with the 1 value it added, removed or changed: `src/a -> src/d` (an entry added to a folder's rule, or a folder's last entry removed, allows more imports). A declaration makes no area worse."},
		{"an only rule widened beside a first rule for another folder (agent US-13b's shape)", "[imports]\nonly = [\"src/a -> src/b\"]\n",
			"[imports]\nonly = [\"src/a -> src/b\", \"src/a -> src/d\", \"src/d -> src/b\"]\n",
			"This change loosened the `only` import rules declared in `.plimsoll.toml` with 1 of the 2 values it added, removed or changed (1 other loosens nothing): `src/a -> src/d` (an entry added to a folder's rule, or a folder's last entry removed, allows more imports). A declaration makes no area worse."},
		{"a ban added, one changed in its pattern only, one removed",
			"[[banned]]\nname = \"a\"\npattern = \"x\"\n[[banned]]\nname = \"gone\"\npattern = \"y\"\n",
			"[[banned]]\nname = \"a\"\npattern = \"z\"\n[[banned]]\nname = \"new\"\npattern = \"w\"\n",
			"This change loosened the banned entries declared in `.plimsoll.toml` with 2 of the 3 values it added, removed or changed (1 other loosens nothing): `a`, `gone` (an entry removed, or changed so that it may reach less). A declaration makes no area worse."},
		{"an allowed path added", "[[banned]]\nname = \"a\"\npattern = \"x\"\nallowed = [\"src/a/**\"]\n", "[[banned]]\nname = \"a\"\npattern = \"x\"\nallowed = [\"src/a/**\", \"src/b/**\"]\n",
			"This change loosened the banned entries declared in `.plimsoll.toml` with the 1 value it added, removed or changed: `a` (an entry removed, or changed so that it may reach less). A declaration makes no area worse."},
		{"a test kind changed while a ban selects by kind", "[tests]\nunit = [\"a/**\"]\n" + byKind, "[tests]\nunit = [\"a/**\", \"b/**\"]\n" + byKind,
			"This change loosened the test kind patterns declared in `.plimsoll.toml` with the 1 value it added, removed or changed: `unit: b/**` (a changed test kind changes what a `[[banned]]` entry that selects by kind reaches). A declaration makes no area worse."},
	}
	for _, tc := range cases {
		s, f := detect(t, snapshottest.Files(files(tc.base), files(tc.now)))
		var got []string
		for _, m := range f.Marks {
			if answer.RuleOf(m.ID) != ruleDeclarationChange {
				continue
			}
			if m.Change != answer.New || m.Confidence != answer.Exact || len(Detector{}.Explain(s, m)) == 0 {
				t.Errorf("%s: mark %+v, want a new exact mark with evidence", tc.name, m)
			}
			got = append(got, Detector{}.Wording(m))
			fitted := m // as the answer's fit leaves it: the names a sentence names, the rest counted
			fitted.Subject.Names = m.Subject.Names[:min(len(m.Subject.Names), snapshot.NamesShown)]
			fitted.Subject.NamesLeft += len(m.Subject.Names) - len(fitted.Subject.Names)
			if sentence := (Detector{}).Wording(fitted); sentence != got[len(got)-1] {
				t.Errorf("%s: fitted sentence %q, want %q", tc.name, sentence, got[len(got)-1])
			}
		}
		if !slices.Equal(got, []string{tc.sentence}) || len(f.Summaries) != 0 {
			t.Errorf("%s: sentences %q, summaries %q; want %q and none", tc.name, got, f.Summaries, tc.sentence)
		}
	}
	swapped, swappedFindings := detect(t, snapshottest.Files(files("[tests]\nunit = [\"a/**\"]\ne2e = [\"c/**\"]\n"+byKind), files("[tests]\ne2e = [\"c/**\"]\nunit = [\"a/**\"]\n"+byKind)))
	if !slices.ContainsFunc(swappedFindings.Marks, func(m answer.Mark) bool { return answer.RuleOf(m.ID) == ruleDeclarationChange }) {
		t.Errorf("kinds swapped where a ban selects by kind: marks %v, want a declaration change", swappedFindings.Marks)
	}
	for _, mark := range swappedFindings.Marks {
		if answer.RuleOf(mark.ID) == ruleDeclarationChange {
			evidence := strings.Join(Detector{}.Explain(swapped, mark), "\n")
			if !strings.Contains(evidence, "at the base, 1 of 2: `unit: a/**`\nat the base, 2 of 2: `e2e: c/**`") || !strings.Contains(evidence, "now, 1 of 2: `e2e: c/**`\nnow, 2 of 2: `unit: a/**`") {
				t.Errorf("kinds swapped: evidence %q, want both sides in their order", evidence)
			}
		}
	}

	changed, changedFindings := detect(t, snapshottest.Files(files("[[banned]]\nname = \"a\"\npattern = \"x\"\n"), files("[[banned]]\nname = \"a\"\npattern = \"z\"\n")))
	at := slices.IndexFunc(changedFindings.Marks, func(m answer.Mark) bool { return answer.RuleOf(m.ID) == ruleDeclarationChange })
	if at < 0 {
		t.Fatalf("a ban's pattern changed: marks %v, want a declaration change", changedFindings.Marks)
	}
	if evidence := strings.Join(Detector{}.Explain(changed, changedFindings.Marks[at]), "\n"); !strings.Contains(evidence, "`.plimsoll.toml` `[[banned]]` at the base: 1 entry") || !strings.Contains(evidence, "changed: `a`") {
		t.Errorf("a ban's pattern changed: evidence %q, want the table as a list of tables and the entry that changed", evidence)
	}

	added, addedFindings := detect(t, snapshottest.Files(files("[tests]\nunit = [\"a/**\"]\n"+byKind), files("[tests]\nunit = [\"a/**\", \"b/**\"]\n"+byKind)))
	for _, mark := range addedFindings.Marks {
		if answer.RuleOf(mark.ID) == ruleDeclarationChange {
			evidence := strings.Join(Detector{}.Explain(added, mark), "\n")
			if !strings.Contains(evidence, "at the base, 1 of 1: `unit: a/**`\nnow, 1 of 2: `unit: a/**`\nnow, 2 of 2: `unit: b/**`") {
				t.Errorf("a pattern added: evidence %q, want both sides in their order", evidence)
			}
		}
	}

	s, f := detect(t, snapshottest.Files(files(layout("test_folders = [\"old\", \"checks\"]\n")), files(layout("test_folders = [\"checks\", \"e2e\"]\n"))))
	var m answer.Mark
	for _, mark := range f.Marks {
		if answer.RuleOf(mark.ID) == ruleDeclarationChange {
			m = mark
		}
	}
	two := 2.0
	want := answer.Mark{
		ID: "process.declaration-change:test_folders", Change: answer.New, Confidence: answer.Exact,
		Subject:  answer.Subject{Kind: "file", Paths: []string{".plimsoll.toml"}, Names: []string{"e2e", "old"}},
		Measured: answer.Measured{Value: 2, Total: &two, LimitSource: "a folder added or removed moves its code between the product and the test checks", Unit: "test folders"},
		Hint:     "compare `[layout]` `test_folders` of `.plimsoll.toml` at the base and now.",
	}
	if snapshottest.Encoded(t, m) != snapshottest.Encoded(t, want) {
		t.Errorf("the mark of changed test folders = %+v, want %+v", m, want)
	}
	evidence := []string{
		"`.plimsoll.toml` `[layout]` `test_folders` at the base: `old`, `checks`", "`.plimsoll.toml` `[layout]` `test_folders` now: `checks`, `e2e`",
		"added: `e2e`", "removed: `old`",
	}
	if got := (Detector{}).Explain(s, m); !slices.Equal(got, evidence) {
		t.Errorf("the evidence = %q, want %q", got, evidence)
	}

	s, f = detect(t, snapshottest.Files(files("[acknowledged]\n"+acknowledgedLines("a", "z")), files("[acknowledged]\n"+acknowledgedLines("a", "b", "c"))))
	at = slices.IndexFunc(f.Marks, func(m answer.Mark) bool { return m.ID == "process.declaration-change:acknowledged" })
	tableEvidence := []string{"`.plimsoll.toml` `[acknowledged]` at the base: 2 entries", "`.plimsoll.toml` `[acknowledged]` now: 3 entries",
		"added: `links.cycle:b`", "added: `links.cycle:c`", "removed: `links.cycle:z`"}
	if at < 0 || f.Marks[at].Hint != "compare the `[acknowledged]` table of `.plimsoll.toml` at the base and now." || !slices.Equal((Detector{}).Explain(s, f.Marks[at]), tableEvidence) {
		t.Errorf("the acknowledged table changed: marks %+v; want its own mark with the table's hint and evidence %q", f.Marks, tableEvidence)
	}
}

func TestADeclarationThatOnlyTightensIsALineNotAMark(t *testing.T) {
	files := func(own string) map[string]string {
		f := map[string]string{"src/a/x.ts": "a\n", "src/b/x.ts": "b\n", "src/c/x.ts": "c\n"}
		if own != "" {
			f[".plimsoll.toml"] = own
		}
		return f
	}
	ban := func(fields string) string { return "[[banned]]\nname = \"todo\"\npattern = \"TODO\"\n" + fields }
	cases := []struct {
		name, base, now string
		summary         string
		notes           []string
	}{
		{"never rules added (membership-studio-app)", "[imports]\nnever = [\"src/a -> src/b\"]\n", "[imports]\nnever = [\"src/a -> src/b\", \"src/a -> src/c\", \"src/b -> src/c\"]\n",
			"Declarations changed in `.plimsoll.toml` that loosen nothing: the `never` import rules; `report` lists them.",
			[]string{"`.plimsoll.toml`, `never` import rules changed, loosening nothing: added `src/a -> src/c`, `src/b -> src/c`"}},
		{"an allowed path removed (commons)", ban("allowed = [\"src/a/**\", \"src/b/**\"]\n"), ban("allowed = [\"src/a/**\"]\n"),
			"Declarations changed in `.plimsoll.toml` that loosen nothing: the banned entries; `report` lists them.",
			[]string{"`.plimsoll.toml`, banned entries changed, loosening nothing: changed `todo`"}},
		{"a ban added and a test kind reordered", "[tests]\nunit = [\"a/**\"]\ne2e = [\"c/**\"]\n",
			"[tests]\ne2e = [\"c/**\"]\nunit = [\"a/**\"]\n" + ban(""),
			"Declarations changed in `.plimsoll.toml` that loosen nothing: the banned entries, the test kind patterns; `report` lists them.",
			[]string{"`.plimsoll.toml`, banned entries changed, loosening nothing: added `todo`",
				"`.plimsoll.toml`, test kind patterns changed, loosening nothing: the order of the kinds"}},
		{"an only entry of two removed", "[imports]\nonly = [\"src/a -> src/b\", \"src/a -> src/c\"]\n",
			"[imports]\nonly = [\"src/a -> src/b\"]\n",
			"Declarations changed in `.plimsoll.toml` that loosen nothing: the `only` import rules; `report` lists them.",
			[]string{"`.plimsoll.toml`, `only` import rules changed, loosening nothing: removed `src/a -> src/c`"}},
	}
	for _, tc := range cases {
		_, f := detect(t, snapshottest.Files(files(tc.base), files(tc.now)))
		if marks := marksOf(f, ruleDeclarationChange); len(marks) != 0 {
			t.Errorf("%s: marks %+v, want none", tc.name, marks)
		}
		if !slices.Equal(f.Summaries, []string{tc.summary}) {
			t.Errorf("%s: Summaries = %q, want %q", tc.name, f.Summaries, tc.summary)
		}
		for _, note := range tc.notes {
			if !slices.Contains(f.Notes, note) {
				t.Errorf("%s: Notes = %q, want %q among them", tc.name, f.Notes, note)
			}
		}
	}
	_, same := detect(t, snapshottest.Files(files(ban("reason = \"r\"\n")), files(ban("reason = \"s\"\n"))))
	if len(same.Summaries)+len(marksOf(same, ruleDeclarationChange)) != 0 {
		t.Errorf("a reason edited: summaries %q, marks %+v; want neither", same.Summaries, same.Marks)
	}
}
