package shape

import (
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/answer"
	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

func TestFolderGrowthMarks(t *testing.T) {
	lines := snapshottest.Lines
	type tree = map[string]string
	src := func(n int) tree { return tree{"src/a.ts": lines(n)} }
	// from is a source with the given files at the earlier commit, at the base and now.
	from := func(then, base, now tree) snapshot.Source {
		return snapshottest.Since(snapshottest.Files(base, now), then)
	}
	renamed := func(to, old string) snapshot.Change { return snapshot.Change{Path: to, From: old} }
	limits := func(own string, then, base, now int) snapshot.Source {
		with := func(n int) tree { return tree{"src/a.ts": lines(n), ".plimsoll.toml": "[limits]\n" + own + "\n"} }
		return from(with(then), with(base), with(now))
	}
	within := func(source snapshot.Source) snapshot.Source {
		source.Earlier.HoldsBase = true
		return source
	}
	for _, tc := range []struct {
		name   string
		source snapshot.Source
		want   string // each mark as "<change> <identifier> +<gain> to <size now>"
	}{
		{"passes both limits in this change", from(src(1600), src(2000), src(2100)), "new shape.growth:src/ +500 to 2100"},
		{"exactly the share", from(src(1600), src(2079), src(2080)), "new shape.growth:src/ +480 to 2080"},
		{"a line below the share", from(src(1600), src(1600), src(2079)), ""},
		{"growing at the base already", from(src(1600), src(2100), src(2500)), "standing shape.growth:src/ +900 to 2500"},
		{"cut back in this change", from(src(1600), src(2100), src(1700)), "resolved shape.growth:src/ +100 to 1700"},
		{"cut to less than it had", from(src(1600), src(2100), src(1500)), "resolved shape.growth:src/ -100 to 1500"},
		{"exactly the folder limit", from(src(900), src(900), src(1500)), ""},
		{"over the folder limit since", from(src(900), src(1500), src(1501)), "new shape.growth:src/ +601 to 1501"},
		{"steady", from(src(2100), src(2100), src(2100)), ""},
		{"a base older than the window", within(from(src(1600), src(2100), src(2100))), "new shape.growth:src/ +500 to 2100"},
		{"new since then", from(nil, src(1600), src(2100)), ""},
		{"only an empty file then", from(tree{"src/__init__.py": ""}, src(1600), src(2100)), ""},
		{"no code left", from(src(1600), src(2100), nil), ""},
		{"no earlier commit", snapshottest.Files(src(1600), src(2100)), ""},
		{"a new folder at the base", from(src(1600), nil, src(2100)), "new shape.growth:src/ +500 to 2100"},
		{"many small files, comments and tests", from(tree{"src/a.ts": lines(800), "src/b.ts": lines(800)}, src(1600),
			tree{"src/a.ts": lines(800) + strings.Repeat("// c\n\n", 400), "src/b.ts": lines(800), "src/c.ts": lines(400), "src/c.test.ts": lines(900), "src/c.d.ts": lines(900)}), ""},
		{"moved and grown since", snapshottest.Since(snapshottest.Files(tree{"b/a.ts": lines(1600)}, tree{"b/a.ts": lines(2200)}), tree{"a/a.ts": lines(1600)}, renamed("b/a.ts", "a/a.ts")),
			"new shape.growth:b/ +600 to 2200"},
		{"a folder moved into it", snapshottest.Since(snapshottest.Files(tree{"core/y.ts": lines(1000)}, tree{"core/y.ts": lines(1000), "core/x.ts": lines(800)}),
			tree{"core/y.ts": lines(1000), "util/x.ts": lines(800)}, renamed("core/x.ts", "util/x.ts")), "new shape.growth:core/ +800 to 1800"},
		{"the folder limit of the repository", limits("folder_lines = 2200", 1600, 1600, 2200), ""},
		{"the share of the repository", limits("growth_share = 10", 4000, 4000, 4400), "new shape.growth:src/ +400 to 4400"},
		{"the lines decide under a low share", limits("growth_share = 10", 1600, 1600, 1899), ""},
		{"the lines of the repository", limits("growth_lines = 100\ngrowth_share = 5", 1600, 1600, 1700), "new shape.growth:src/ +100 to 1700"},
	} {
		var got []string
		for _, m := range marksOf(detect(t, tc.source, conventions.Default()), "growth") {
			sign := "+"
			if m.Measured.Value < 0 {
				sign = ""
			}
			got = append(got, strings.ReplaceAll(string(m.Change)+" "+m.ID+" "+sign+answer.Decimal(m.Measured.Value)+" to "+answer.Decimal(*m.Measured.Total), ".0", ""))
			if want := strings.TrimPrefix(m.ID, "shape.growth:"); m.Subject.Kind != "folder" || !slices.Equal(m.Subject.Paths, []string{want}) || m.Measured.Unit != "code lines since 2026-03-01" {
				t.Errorf("%s: subject %+v, unit %q; want the folder %s and the day", tc.name, m.Subject, m.Measured.Unit, want)
			}
		}
		if text := strings.Join(got, ", "); text != tc.want {
			t.Errorf("Detect(%s) growth marks = %q, want %q", tc.name, text, tc.want)
		}
	}
}

func TestWhatGrowthCouldNotBeMeasuredForIsSaid(t *testing.T) {
	lines := snapshottest.Lines
	source := func(change func(*snapshot.Source)) snapshot.Source {
		s := snapshottest.Since(snapshottest.Files(map[string]string{"src/a.ts": lines(1500), "src/b.ts": lines(100), "lib/a.ts": lines(1600)}, map[string]string{"src/a.ts": lines(2000), "src/b.ts": lines(100), "lib/a.ts": lines(2100)}),
			map[string]string{"src/a.ts": lines(1500), "src/b.ts": lines(100), "lib/a.ts": lines(1600), "lib/a.test.ts": lines(5)})
		change(&s)
		return s
	}
	lacking := func(path string) func(*snapshot.Source) {
		return func(s *snapshot.Source) {
			for i := range s.Earlier.Files {
				if s.Earlier.Files[i].Path == path {
					s.Earlier.Files[i].Content = nil
				}
			}
		}
	}
	both := []string{"shape.growth:lib/", "shape.growth:src/"}
	for _, tc := range []struct {
		name   string
		source snapshot.Source
		marks  []string
		line   string
	}{
		{"everything read", source(func(*snapshot.Source) {}), both, ""},
		{"no commit old enough", source(func(s *snapshot.Source) { s.Earlier = snapshot.Earlier{} }), nil, "folder growth was not measured: no commit in this clone's history is 14 days older than HEAD"},
		{"git failed", source(func(s *snapshot.Source) { s.Earlier = snapshot.Earlier{Unread: true} }), nil, "folder growth was not measured: git could not read the commit from 14 days before HEAD"},
		{"content lacking", source(lacking("src/a.ts")), both[:1], "growth was not measured for 1 folder: this clone lacks the content some of its files had on 2026-03-01"},
		{"a test file's content lacking", source(lacking("lib/a.test.ts")), both, ""},
	} {
		findings := detect(t, tc.source, conventions.Default())
		var got []string
		for _, m := range marksOf(findings, "growth") {
			got = append(got, m.ID)
		}
		said := slices.DeleteFunc(slices.Clone(findings.NotAnalysed), func(line string) bool { return !strings.Contains(line, "growth") })
		if !slices.Equal(got, tc.marks) || strings.Join(said, "|") != tc.line {
			t.Errorf("Detect(%s) = growth marks %q, lines %q; want %q, %q", tc.name, got, said, tc.marks, tc.line)
		}
	}
}
