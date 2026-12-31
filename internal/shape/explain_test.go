package shape

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/answer"
	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

func explain(t *testing.T, source snapshot.Source, rule string) []string {
	t.Helper()
	s, m := markOf(t, source, rule)
	return Detector{}.Explain(s, m)
}

func markOf(t *testing.T, source snapshot.Source, rule string) (snapshot.Snapshot, answer.Mark) {
	t.Helper()
	s := snapshot.Build(source, conventions.Default(), snapshottest.Readings(t))
	findings := Detector{}.Detect(s)
	for _, m := range findings.Marks {
		if strings.HasPrefix(m.ID, "shape."+rule+":") {
			return s, m
		}
	}
	t.Fatalf("no %s mark among %+v", rule, findings.Marks)
	return s, answer.Mark{}
}

// The explain answer of a function's complexity states how it counts once: in the verify line of a complexity mark,
// in the evidence of a nesting mark.
func TestAnExplainAnswerStatesTheCountingRuleOnce(t *testing.T) {
	for rule, source := range map[string]snapshot.Source{
		"function-complexity": snapshottest.Files(nil, map[string]string{"src/run.ts": snapshottest.Function("run", 7, 0)}),
		"function-nesting":    snapshottest.Files(map[string]string{"src/a.ts": snapshottest.Function("walk", 3, 0)}, map[string]string{"src/a.ts": snapshottest.Function("walk", 4, 0)}),
	} {
		s, m := markOf(t, source, rule)
		evidence := answer.NewEvidence(m.ID, Detector{}.Explain(s, m))
		w := answer.WordingOf([]answer.Detector{Detector{}})
		text := answer.Render(answer.Fit(answer.Answer{Question: answer.Explain, Marks: []answer.Mark{m}, Evidence: &evidence}, w), w)
		if n := strings.Count(text, complexityCounting); n != 1 {
			t.Errorf("Render(explain %s) states the counting rule %d times, want once:\n%s", m.ID, n, text)
		}
	}
}

func TestExplainGivesTheEvidenceOfEachRule(t *testing.T) {
	holders := map[string]string{}
	for i := 1; i <= 25; i++ {
		holders[fmt.Sprintf("src/m%02d.ts", i)] = "export const syncAll = 1;\n"
	}
	sizeSource := snapshottest.Files(map[string]string{"src/a.ts": snapshottest.Lines(1480)}, map[string]string{"src/a.ts": snapshottest.Lines(1620)})
	busy := snapshottest.Files(map[string]string{"src/a.ts": snapshottest.Lines(1480)}, map[string]string{"src/a.ts": snapshottest.Lines(1620)})
	busy.Commits = []snapshot.Commit{snapshottest.Commit("c2", "src/a.ts"), snapshottest.Commit("c1", "src/a.ts", "src/b.ts"), snapshottest.Commit("c0", "src/b.ts")}
	renamed := snapshottest.Files(map[string]string{"old/a.ts": snapshottest.Lines(1600)}, map[string]string{"src/a.ts": snapshottest.Lines(1600)})
	renamed.Changes = []snapshot.Change{{Path: "src/a.ts", From: "old/a.ts"}}
	defining := "test(\"x\", () => {});\n" + snapshottest.Lines(14)
	ratioSource := snapshottest.Files(
		map[string]string{"src/a.ts": snapshottest.Lines(10), "tests/a.test.ts": defining, "scripts/x.ts": snapshottest.Lines(1)},
		map[string]string{"src/a.ts": snapshottest.Lines(10), "tests/a.test.ts": defining, "tests/support/b.ts": snapshottest.Lines(10), "tests/support/c.ts": "x\n", "scripts/x.ts": snapshottest.Lines(1)},
	)
	additions := snapshottest.Files(
		map[string]string{"package.json": `{"dependencies": {"a": "1", "b": "1"}}`, ".env.example": "ALPHA=1\n"},
		map[string]string{"package.json": `{"dependencies": {"a": "1", "b": "1", "c": "1"}}`, ".env.example": "ALPHA=1\nBETA=2\nGAMMA=3\n"},
	)
	grownSinceTheBase := snapshottest.Since(snapshottest.Files(nil, map[string]string{"src/a.ts": snapshottest.Lines(1200), "src/b.ts": snapshottest.Lines(900)}),
		map[string]string{"src/a.ts": snapshottest.Lines(1000)})
	grownSinceTheBase.Earlier.HoldsBase = true
	cases := []struct {
		name   string
		source snapshot.Source
		rule   string
		want   []string
	}{
		{"file size", sizeSource, "file-size", []string{
			"lines now: 1,620", "lines at the base: 1,480", "counted as: product code (typescript)",
			"limit: 1,000 lines (plimsoll's default, the same limit as Pylint's and SonarQube's)",
			"a code file by the shared rules: not documentation or data by suffix, not in a skipped folder, not binary, not generated",
		}},
		{"a file with history", busy, "file-size", []string{
			"lines now: 1,620", "lines at the base: 1,480", "counted as: product code (typescript)",
			"limit: 1,000 lines (plimsoll's default, the same limit as Pylint's and SonarQube's)",
			"a code file by the shared rules: not documentation or data by suffix, not in a skipped folder, not binary, not generated",
			"changes to it in the 3 usable commits read: 2",
		}},
		{"a renamed file", renamed, "file-size", []string{
			"lines now: 1,600", "lines at the base: 1,600, as `old/a.ts`", "counted as: product code (typescript)",
			"limit: 1,000 lines (plimsoll's default, the same limit as Pylint's and SonarQube's)",
			"a code file by the shared rules: not documentation or data by suffix, not in a skipped folder, not binary, not generated",
		}},
		{"folder size", snapshottest.Files(map[string]string{"src/a.ts": snapshottest.Lines(900), "src/b.ts": snapshottest.Lines(550)},
			map[string]string{"src/a.ts": snapshottest.Lines(900), "src/b.ts": snapshottest.Lines(950), "src/c.ts": snapshottest.Lines(5), "src/b.test.ts": snapshottest.Lines(5)}), "folder-size", []string{
			"code lines now: 1,855", "code lines at the base: 1,450",
			"limit: 1,500 code lines (plimsoll's default)",
			"counted: the lines of the product files directly in it that are neither blank nor comment, without test code, generated files and declaration files",
			"`src/b.ts`: 950 code lines, 550 at the base", "`src/a.ts`: 900 code lines, 900 at the base", "`src/c.ts`: 5 code lines, not there at the base under this name",
		}},
		{"a moved folder", renamed, "folder-size", []string{
			"code lines now: 1,600", "code lines at the base: 1,600, as `old/`: more than half of its code lines were moved here, as far as git sees the renames",
			"limit: 1,500 code lines (plimsoll's default)",
			"counted: the lines of the product files directly in it that are neither blank nor comment, without test code, generated files and declaration files",
			"`src/a.ts`: 1,600 code lines",
		}},
		{"a folder still growing", snapshottest.Since(snapshottest.Files(map[string]string{"src/a.ts": snapshottest.Lines(1700)}, map[string]string{"src/a.ts": snapshottest.Lines(2100)}),
			map[string]string{"old/a.ts": snapshottest.Lines(1600)}, snapshot.Change{Path: "src/a.ts", From: "old/a.ts"}), "growth", []string{
			"code lines now: 2,100", "code lines at the base: 1,700",
			"code lines on 2026-03-01: 1,600, as `old/`: more than half of its code lines were moved here, as far as git sees the renames",
			"2026-03-01: the day (UTC) of the first commit back from HEAD, along first parents, that is at least 14 days older than HEAD (plimsoll's default)",
			"limits: over 1,500 code lines now (plimsoll's default), a gain of at least 300 (plimsoll's default) and of at least 30 % (plimsoll's default)",
			"counted: the lines of the product files directly in it that are neither blank nor comment, without test code, generated files and declaration files",
			"`src/a.ts`: 2,100 code lines",
		}},
		{"a folder growing since a commit that holds the base", grownSinceTheBase, "growth", []string{
			"code lines now: 2,100", "no code at the base", "code lines on 2026-03-01: 1,000",
			"2026-03-01: the day (UTC) of the first commit back from HEAD, along first parents, that is at least 14 days older than HEAD (plimsoll's default)",
			"the base is older than that commit or the same, so the whole gain since 2026-03-01 is part of this change and the item is new",
			"limits: over 1,500 code lines now (plimsoll's default), a gain of at least 300 (plimsoll's default) and of at least 30 % (plimsoll's default)",
			"counted: the lines of the product files directly in it that are neither blank nor comment, without test code, generated files and declaration files",
			"`src/a.ts`: 1,200 code lines, 1,000 on 2026-03-01", "`src/b.ts`: 900 code lines, not there on 2026-03-01 under this name",
		}},
		{"a folder over the limit that grew", snapshottest.Files(map[string]string{"src/a.ts": snapshottest.Lines(1600)}, map[string]string{"src/a.ts": snapshottest.Lines(1950)}), "folder-size", []string{
			"code lines now: 1,950", "code lines at the base: 1,600",
			"limit: 1,500 code lines (plimsoll's default); a folder already over it counts as grown from a rise of 300",
			"counted: the lines of the product files directly in it that are neither blank nor comment, without test code, generated files and declaration files",
			"`src/a.ts`: 1,950 code lines, 1,600 at the base",
		}},
		{"test ratio with a declared folder", declaredRatioSource(), "test-ratio", []string{
			"test lines now: 30 in 1 file; at the base: 30 in 1 file", "product lines now: 10 in 1 file; at the base: 10 in 1 file",
			"other code, outside the ratio: 0 lines in 0 files", "test code recognized by: " + conventions.Default().TestRule(),
			"test folders declared in `pyproject.toml` (`[tool.pytest.ini_options]` `testpaths`): `checks/`",
			"limit: 2.0 (plimsoll's rule: test code at most twice the product code)", "`checks/check_h.py`: 30 lines, test infrastructure",
		}},
		{"test ratio with a folder the own file declares", snapshottest.Files(
			map[string]string{"src/a.ts": snapshottest.Lines(10), "checks/h.ts": snapshottest.Lines(30)},
			map[string]string{"src/a.ts": snapshottest.Lines(10), "checks/h.ts": snapshottest.Lines(30), ".plimsoll.toml": "[layout]\ntest_folders = [\"checks\"]\n"}), "test-ratio", []string{
			"test lines now: 30 in 1 file; at the base: 30 in 1 file", "product lines now: 10 in 1 file; at the base: 10 in 1 file",
			"other code, outside the ratio: 0 lines in 0 files", "test code recognized by: " + conventions.Default().TestRule(),
			"test folders declared in `.plimsoll.toml` (`[layout]` `test_folders`): `checks/`",
			"limit: 2.0 (plimsoll's rule: test code at most twice the product code)", "`checks/h.ts`: 30 lines, test infrastructure",
		}},
		{"test ratio", ratioSource, "test-ratio", []string{
			"test lines now: 26 in 3 files; at the base: 15 in 1 file", "product lines now: 10 in 1 file; at the base: 10 in 1 file",
			"other code, outside the ratio: 1 line in 1 file", "test code recognized by: " + conventions.Default().TestRule(),
			"limit: 2.0 (plimsoll's rule: test code at most twice the product code)",
			"`tests/a.test.ts`: 15 lines, defines a test", "`tests/support/b.ts`: 10 lines, test infrastructure",
			"`tests/support/c.ts`: 1 line, test infrastructure",
		}},
		{"test ratio with test code inside a product file", snapshottest.Files(nil, map[string]string{"src/a.rs": rustLines(2, 10), "src/b.rs": rustLines(1, 0)}), "test-ratio", []string{
			"test lines now: 10 in 1 file; at the base: 0 in 0 files", "product lines now: 3 in 2 files; at the base: 0 in 0 files",
			"other code, outside the ratio: 0 lines in 0 files", "test code recognized by: " + conventions.Default().TestRule(),
			"limit: 2.0 (plimsoll's rule: test code at most twice the product code)",
			"`src/a.rs`: 10 lines, test code inside a product file",
		}},
		{"dependencies", additions, "dependencies", []string{"`package.json` at the base: a, b", "`package.json` now: a, b, c", "added: c"}},
		{"settings", additions, "settings", []string{"names at the base: 1", "names now: 3", "added: BETA, GAMMA"}},
		{"function complexity", snapshottest.Files(nil, map[string]string{"src/sync.ts": snapshottest.Function("syncAll", 7, 0)}), "function-complexity", []string{
			"lines now: 1–17 (17 lines); new in this change",
			"cognitive complexity now: 28; limit 25 (plimsoll's rule, read blind on agent pull requests; measured with SonarSource's cognitive complexity metric); a function that existed counts from a rise of 8",
			"deepest nesting now: 7 levels at line 8",
			"lines of it this change added: 17 of 17",
			"found in lines this change removed: 0% of its tokens (70% or more counts as moved code)",
			"no file at the base holds its name or its longest names",
			"its file is new in this change; its first 40 lines name no other project",
		}},
		{"function complexity, compared without a match", snapshottest.Files(map[string]string{"src/old.ts": "export const syncAll = 1;\n"},
			map[string]string{"src/old.ts": "export const syncAll = 1;\n", "src/sync.ts": snapshottest.Function("syncAll", 7, 0)}), "function-complexity", []string{
			"lines now: 1–17 (17 lines); new in this change",
			"cognitive complexity now: 28; limit 25 (plimsoll's rule, read blind on agent pull requests; measured with SonarSource's cognitive complexity metric); a function that existed counts from a rise of 8",
			"deepest nesting now: 7 levels at line 8",
			"lines of it this change added: 17 of 17",
			"found in lines this change removed: 0% of its tokens (70% or more counts as moved code)",
			"compared with 1 file at the base that holds its name or its longest names; none holds a run of 10 of its tokens",
			"its file is new in this change; its first 40 lines name no other project",
		}},
		{"function complexity, compared with the nearest holders", snapshottest.Files(holders, maps.Collect(func(yield func(string, string) bool) {
			for k, v := range holders {
				if !yield(k, v) {
					return
				}
			}
			yield("src/sync.ts", snapshottest.Function("syncAll", 7, 0))
		})), "function-complexity", []string{
			"lines now: 1–17 (17 lines); new in this change",
			"cognitive complexity now: 28; limit 25 (plimsoll's rule, read blind on agent pull requests; measured with SonarSource's cognitive complexity metric); a function that existed counts from a rise of 8",
			"deepest nesting now: 7 levels at line 8",
			"lines of it this change added: 17 of 17",
			"found in lines this change removed: 0% of its tokens (70% or more counts as moved code)",
			"compared with the nearest 20 of 25 files at the base that hold its name or its longest names; none holds a run of 10 of its tokens",
			"its file is new in this change; its first 40 lines name no other project",
		}},
		{"function complexity that existed, compared with its own base file", snapshottest.Files(map[string]string{"src/sync.ts": snapshottest.Function("syncAll", 3, 0)},
			map[string]string{"src/sync.ts": snapshottest.Function("syncAll", 7, 0)}), "function-complexity", []string{
			"lines now: 1–17 (17 lines); at the base: lines 1–9 of `src/sync.ts`, matched by its name",
			"cognitive complexity now: 28; at the base: 6; limit 25 (plimsoll's rule, read blind on agent pull requests; measured with SonarSource's cognitive complexity metric); a function that existed counts from a rise of 8",
			"deepest nesting now: 7 levels at line 8; at the base: 3",
			"lines of it this change added: 8 of 17",
			"found in lines this change removed: 0% of its tokens (70% or more counts as moved code)",
			"compared with its own file at the base, without its old body; none holds a run of 10 of its tokens",
			"its first 40 lines name no other project",
		}},
	}
	for _, tc := range cases {
		if got := explain(t, tc.source, tc.rule); !slices.Equal(got, tc.want) {
			t.Errorf("Explain(%s) =\n%q\nwant\n%q", tc.name, got, tc.want)
		}
	}
}

func TestExplainHoldsNoFileContentOrSettingValue(t *testing.T) {
	secret := strings.Replace(snapshottest.Function("zzsecretName", 7, 0), "  return a;", "  const zzsecretLocal = 'zzsecret';\n  return a;", 1)
	source := snapshottest.Files(map[string]string{"src/w.ts": snapshottest.Function("zzsecretWalk", 3, 0)}, map[string]string{
		".env.example": "SECRET_TOKEN=hunter2\n", "src/a.ts": "const password = 'swordfish'\n" + snapshottest.Lines(1600),
		"tests/a.ts": snapshottest.Lines(4000), "src/f.ts": secret,
		"src/w.ts": strings.Replace(snapshottest.Function("zzsecretWalk", 4, 0), "  return a;", "  const zzsecretLocal = 'zzsecret';\n  return a;", 1),
	})
	s := snapshot.Build(source, conventions.Default(), snapshottest.Readings(t))
	for _, m := range (Detector{}).Detect(s).Marks {
		for _, line := range (Detector{}).Explain(s, m) {
			if strings.Contains(line, "hunter2") || strings.Contains(line, "swordfish") || strings.Contains(line, "zzsecretLocal") || strings.Contains(line, "'zzsecret'") {
				t.Errorf("Explain(%s) holds file content: %q", m.ID, line)
			}
		}
	}
}

func TestExplainGivesTheEvidenceOfAFunctionNestedDeeper(t *testing.T) {
	walk := explain(t, snapshottest.Files(map[string]string{"src/a.ts": snapshottest.Function("walk", 3, 0)}, map[string]string{"src/a.ts": snapshottest.Function("walk", 4, 0)}), "function-nesting")
	want := []string{
		"lines now: 1–11 (11 lines); at the base: lines 1–9 of `src/a.ts`, matched by its name",
		"deepest nesting now: 4 levels at line 5; at the base: 3; limit 4 (CodeScene's threshold for deep nesting)",
		"cognitive complexity now: 10; at the base: 6; " + complexityCounting,
	}
	if len(walk) < 3 || !slices.Equal(walk[:3], want) {
		t.Errorf("Explain(a function nested deeper) =\n%q\nwant it to start with\n%q", walk, want)
	}
	s := snapshot.Build(snapshottest.Files(nil, map[string]string{"src/run.ts": snapshottest.Function("run", 7, 0) + snapshottest.Function("run", 7, 0)}),
		conventions.Default(), snapshottest.Readings(t))
	for _, m := range (Detector{}).Detect(s).Marks {
		if m.ID == "shape.function-complexity:src/run.ts:run#2" {
			if got := (Detector{}).Explain(s, m); len(got) == 0 || got[0] != "lines now: 18–34 (17 lines); new in this change" {
				t.Errorf("Explain(%s) = %q, want the second function's lines", m.ID, got)
			}
		}
	}
}
