package snapshot_test

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

func TestBuildReadsTheTextKeysOfTheOwnFile(t *testing.T) {
	folders := func(now, before []string) snapshot.DeclaredValues {
		return snapshot.DeclaredValues{Table: "layout", Key: "test_folders", Name: "test folders", Now: now, Before: before, Compared: true}
	}
	files := func(now, before []string) snapshot.DeclaredValues {
		return snapshot.DeclaredValues{Table: "layout", Key: "test_files", Name: "test files", Now: now, Before: before, Compared: true}
	}
	base := func(now, before []string) snapshot.DeclaredValues {
		return snapshot.DeclaredValues{Table: "defaults", Key: "base", Name: "default base", Now: now, Before: before, Compared: true}
	}
	uncompared := func(d snapshot.DeclaredValues, unreadAtBase bool) snapshot.DeclaredValues {
		d.Compared, d.UnreadAtBase = false, unreadAtBase
		return d
	}
	notAList := "`test_folders` is not a list of text"
	invalid := func(line int) []string { return []string{notValidTOML(line)} }
	cases := []struct {
		name      string
		base, now string // the content of .plimsoll.toml on each side; "" is no file
		declared  []snapshot.DeclaredValues
		problems  []string
	}{
		{"a list on one line", "", "[layout]\ntest_folders = [\"checks\", \"tools/harness/\", \"./e2e\"]\n",
			[]snapshot.DeclaredValues{folders([]string{"checks", "tools/harness", "e2e"}, nil)}, nil},
		{"over several lines, comments, a literal string, a quoted key, a byte order mark, CRLF", "",
			"\uFEFF[layout] # ours\r\n\"test_files\" = [\r\n  \"*_spec.rb\", # ruby\r\n  '*IT.java',\r\n]\r\n",
			[]snapshot.DeclaredValues{files([]string{"*_spec.rb", "*IT.java"}, nil)}, nil},
		{"a value twice, and values without the form", "", "[layout]\ntest_folders = [\"checks\", \"checks\", \"a`b\", \"../x\", \"/abs\"]\n",
			[]snapshot.DeclaredValues{folders([]string{"checks"}, nil)}, nil},
		{"both sides", "[layout]\ntest_folders = [\"old\", \"checks\"]\n", "[layout]\ntest_folders = [\"checks\", \"e2e\"]\n",
			[]snapshot.DeclaredValues{folders([]string{"checks", "e2e"}, []string{"old", "checks"})}, nil},
		{"only values without the form", "", "[layout]\ntest_folders = [\"a`b\"]\n", nil, nil},
		{"one string", "", "[layout]\ntest_folders = \"checks\"\n", nil, []string{notAList}},
		{"no string in the list, and a list that does not end", "", "[layout]\ntest_files = [1, \"a\"]\ntest_folders = [\n\"a\",\n",
			nil, invalid(4)},
		{"a key the table does not hold", "", "[layout]\ntest_folder = [\"x\"]\n", nil, []string{"`test_folder` is no key of `[layout]`"}},
		{"a key twice", "", "[layout]\ntest_folders = [\"a\"]\ntest_folders = [\"b\"]\n", nil, invalid(3)},
		{"a line that is no key = value", "", "[layout]\ntest_folders\n", nil, invalid(2)},
		{"another table and a key outside any", "", "x = 1\n[rules]\nno_print = true\n[layout]\ntest_folders = [\"a\"]\n",
			[]snapshot.DeclaredValues{folders([]string{"a"}, nil)}, []string{"`[rules]` is no table plimsoll reads", "`x` lies outside a table"}},
		{"a table name that is no TOML", "", "[zz y]\n", nil, invalid(1)},
		{"names that are no plain names", "", "\"a b\" = 1\n[\"zz y\"]\n[layout]\n\"c d\" = [\"x\"]\n[limits]\n\"e f\" = 1\n", nil, []string{
			"a key with no plain name is no key of `[layout]`", "a key with no plain name is no limit plimsoll knows",
			"a key with no plain name lies outside a table", "a table with no plain name is no table plimsoll reads"}},
		{"forms of TOML the line reader did not read", "", "layout.test_folders = [\"a\"]\nlayout.test_files = [\"\"\"*.x\"\"\"]\nlimits = { file_lines = 1_500 }\n",
			[]snapshot.DeclaredValues{folders([]string{"a"}, nil), files([]string{"*.x"}, nil)}, nil},
		{"an empty file", "", "# nothing yet\n", nil, []string{"it holds no table plimsoll reads"}},
		{"the key not read at the base", "[layout]\ntest_folders = 3\n", "[layout]\ntest_folders = [\"checks\"]\n",
			[]snapshot.DeclaredValues{uncompared(folders([]string{"checks"}, nil), true)}, nil},
		{"a default base", "", "[defaults]\nbase = \"main\"\n", []snapshot.DeclaredValues{base([]string{"main"}, nil)}, nil},
		{"a default base as a literal string", "", "[defaults]\nbase = 'main'\n", []snapshot.DeclaredValues{base([]string{"main"}, nil)}, nil},
		{"a base that is a number", "", "[defaults]\nbase = 3\n", nil, []string{"`base` is not text"}},
		{"a base that is a list", "", "[defaults]\nbase = [\"main\"]\n", nil, []string{"`base` is not text"}},
		{"a base without its form", "", "[defaults]\nbase = \"HEAD~1\"\n", nil, []string{"`base` is not the name of a branch, a remote branch or a tag"}},
		{"a key the defaults do not hold", "", "[defaults]\nbranch = \"main\"\n", nil, []string{"`branch` is no key of `[defaults]`"}},
		{"the key not read now", "[layout]\ntest_folders = [\"checks\"]\n", "[layout]\ntest_folders = 3\n",
			[]snapshot.DeclaredValues{uncompared(folders(nil, []string{"checks"}), false)}, []string{notAList}},
	}
	side := func(content string) map[string]string {
		files := map[string]string{"src/a.ts": "a\n"}
		if content != "" {
			files[".plimsoll.toml"] = content
		}
		return files
	}
	for _, tc := range cases {
		s := snapshot.Build(snapshottest.Files(side(tc.base), side(tc.now)), conventions.Default(), snapshottest.Readings(t))
		if read(s.Declarations) != fmt.Sprintf("%#v", tc.declared) || !slices.Equal(s.OwnFileProblems, tc.problems) || s.OwnFileUnreadAtBase {
			t.Errorf("%s: Declarations %+v, problems %q, unread at the base %v; want %+v, %q, false",
				tc.name, s.Declarations, s.OwnFileProblems, s.OwnFileUnreadAtBase, tc.declared, tc.problems)
		}
	}

	both := snapshot.Build(snapshottest.Files(side(""), side("[limits]\nfile_lines = 1500\n[layout]\ntest_folders = [\"a\"]\n")),
		conventions.Default(), snapshottest.Readings(t))
	if want := []snapshot.DeclaredValues{folders([]string{"a"}, nil)}; both.Limits.FileLines.Value != 1500 || read(both.Declarations) != fmt.Sprintf("%#v", want) || len(both.OwnFileProblems) != 0 {
		t.Errorf("limits and layout together: line limit %v, Declarations %+v, problems %q; want 1500, %+v, none",
			both.Limits.FileLines.Value, both.Declarations, both.OwnFileProblems, want)
	}

	unreadable := snapshottest.Files(side("[layout]\ntest_folders = [\"old\"]\n"), side("[layout]\ntest_folders = [\"checks\"]\n"))
	for i := range unreadable.Before {
		if unreadable.Before[i].Path == ".plimsoll.toml" {
			unreadable.Before[i].Content, unreadable.Before[i].Binary = nil, true
		}
	}
	s := snapshot.Build(unreadable, conventions.Default(), snapshottest.Readings(t))
	if want := []snapshot.DeclaredValues{uncompared(folders([]string{"checks"}, nil), false)}; read(s.Declarations) != fmt.Sprintf("%#v", want) || !s.OwnFileUnreadAtBase {
		t.Errorf("the file not read at the base: Declarations %+v, unread at the base %v; want %+v, true", s.Declarations, s.OwnFileUnreadAtBase, want)
	}
}

func TestTheOwnFileIgnoresFoldersAndFiles(t *testing.T) {
	big := snapshottest.Lines(4142)
	files := map[string]string{
		".plimsoll.toml":                         "[ignore]\nfolders = [\"src/test/resources/fixtures\"]\nfiles = [\"SPEC.md\"]\n",
		"SPEC.md":                                "# the product's specification\n",
		"src/test/resources/fixtures/big.groovy": big,
		"src/app.groovy":                         big,
		"docs/SPEC.md":                           "# another\n",
	}
	s := snapshot.Build(snapshottest.Files(nil, files), conventions.Default(), snapshottest.Readings(t))
	var code []string
	for _, f := range s.Now.Files {
		code = append(code, f.Path)
	}
	if !slices.Equal(code, []string{"src/app.groovy"}) {
		t.Errorf("Build(an ignored folder).Now.Files = %q, want src/app.groovy alone", code)
	}
	if len(s.Now.Planning) != 0 {
		t.Errorf("Build(SPEC.md ignored).Now.Planning = %q, want none", s.Now.Planning)
	}
	plain := snapshot.Build(snapshottest.Files(nil, map[string]string{"SPEC.md": "x\n", "src/app.groovy": "x\n"}), conventions.Default(), snapshottest.Readings(t))
	if !slices.Equal(plain.Now.Planning, []string{"SPEC.md"}) {
		t.Errorf("Build(no own file).Now.Planning = %q, want SPEC.md by the defaults", plain.Now.Planning)
	}
}

func TestBuildReadsTheAcknowledgedTableOfTheOwnFile(t *testing.T) {
	long := strings.Repeat("ü", 200)
	pair := "co-change.pair:src/store.ts+tests/fakes/store.ts"
	noReason := func(id string) string { return "`" + id + "` has no reason written as text; it is not applied" }
	cases := []struct {
		name      string
		now       string
		ids       []string
		problems  []string
		invalidAt int // the line of a TOML syntax error, or 0
	}{
		{"identifiers as printed, sorted, a reason with an apostrophe",
			"[acknowledged]\n\"process.planning-file:SPEC.md\" = \"a lasting spec, it's ours\" # kept\n" +
				"  \"" + pair + "\" = 'they share a schema'\n\"shape.file-size:src/pages/[id]/a=b#c.tsx\" = \"routes\"\n",
			[]string{pair, "process.planning-file:SPEC.md", "shape.file-size:src/pages/[id]/a=b#c.tsx"}, nil, 0},
		{"a line that is no TOML between two good ones",
			"[acknowledged]\n\"links.cycle:src/a.ts\" = \"x\"\nlinks.cycle:src/b.ts = \"y\"\n\"settings.defined-twice:POOL\" = \"z\"\n", nil, nil, 3},
		{"identifiers not in their form",
			"[acknowledged]\n\"shape.file-size:a`b.ts\" = \"x\"\n\"Shape.file-size:a.ts\" = \"x\"\n\"shape.file-size:\" = \"x\"\n",
			nil, []string{"3 identifiers are no plain mark identifiers; they are not applied"}, 0},
		{"a blank reason, a number, a list, a table",
			"[acknowledged]\n\"links.cycle:b\" = \"  \"\n\"links.cycle:c\" = 3\n\"links.cycle:d\" = [\"x\"]\n\"links.cycle:e\" = { a = \"x\" }\n",
			nil, []string{noReason("links.cycle:b"), noReason("links.cycle:c"), noReason("links.cycle:d"), noReason("links.cycle:e")}, 0},
		{"no reason after =", "[acknowledged]\n\"links.cycle:a\" =\n", nil, nil, 2},
		{"a reason of any length",
			"[acknowledged]\n\"links.cycle:a\" = \"" + strings.Repeat(long, 5) + "\"\n",
			[]string{"links.cycle:a"}, nil, 0},
		{"one identifier out of form, a reason with an escaped quote",
			"[acknowledged]\n\"Links.cycle:b\" = \"x\"\n\"links.cycle:c\" = \"say \\\"so\\\" here\"\n",
			[]string{"links.cycle:c"}, []string{"1 identifier is no plain mark identifier; it is not applied"}, 0},
		{"a reason over several lines whose lines look like a table and a key",
			"[acknowledged]\n\"links.cycle:a\" = '''\n[layout]\nplanning_folders = [\"reason-sentinel\"]\n'''\n\"links.cycle:b\" = \"x\"\n",
			[]string{"links.cycle:a", "links.cycle:b"}, nil, 0},
		{"a reason over several lines that holds an escaped quote before lines that look like a table",
			"[acknowledged]\n\"links.cycle:a\" = \"\"\"a reason\nthat quotes \\\"\"\" here\n[layout]\nplanning_files = [\"evil.md\"]\n\"\"\"\n\"links.cycle:b\" = \"x\"\n",
			[]string{"links.cycle:a", "links.cycle:b"}, nil, 0},
		{"set twice", "[acknowledged]\n\"links.cycle:a\" = \"\"\n\"links.cycle:a\" = \"x\"\n", nil, nil, 3},
	}
	for _, tc := range cases {
		s := snapshot.Build(snapshottest.Files(nil, map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": tc.now}), conventions.Default(), snapshottest.Readings(t))
		var fileProblems []string
		if tc.invalidAt > 0 {
			fileProblems = []string{notValidTOML(tc.invalidAt)}
		}
		if !slices.Equal(s.Acknowledged.IDs, tc.ids) || !slices.Equal(s.Acknowledged.Problems, tc.problems) || !slices.Equal(s.OwnFileProblems, fileProblems) {
			t.Errorf("%s: ids %q, problems %q, file problems %q; want %q, %q, %q", tc.name, s.Acknowledged.IDs, s.Acknowledged.Problems, s.OwnFileProblems, tc.ids, tc.problems, fileProblems)
		}
	}

	declared := snapshot.Build(snapshottest.Files(
		map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": "[acknowledged]\n\"links.cycle:a\" = \"x\"\n\"links.cycle:b\" = \"\"\n"},
		map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": "[acknowledged]\n\"links.cycle:a\" = \"\"\n\"links.cycle:b\" = \"y\"\n"}),
		conventions.Default(), snapshottest.Readings(t))
	want := []snapshot.DeclaredValues{{Table: "acknowledged", Key: "acknowledged", Name: "acknowledged items",
		Now: []string{"links.cycle:a", "links.cycle:b"}, Before: []string{"links.cycle:a", "links.cycle:b"}, Whole: true, Compared: true}}
	removed := snapshot.Build(snapshottest.Files(
		map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": "[acknowledged]\n\"links.cycle:a\" = \"x\"\n"},
		map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": "[limits]\nfile_lines = 1500\n"}),
		conventions.Default(), snapshottest.Readings(t))
	if want := []snapshot.DeclaredValues{{Table: "acknowledged", Key: "acknowledged", Name: "acknowledged items", Before: []string{"links.cycle:a"}, Whole: true, Compared: true}}; read(removed.Declarations) != fmt.Sprintf("%#v", want) {
		t.Errorf("the table removed: Declarations %+v, want %+v", removed.Declarations, want)
	}
	if read(declared.Declarations) != fmt.Sprintf("%#v", want) || !slices.Equal(declared.Acknowledged.IDs, []string{"links.cycle:b"}) {
		t.Errorf("reasons edited on both sides: Declarations %+v, applied %q; want %+v (the identifiers in their form, whatever their reason), [links.cycle:b]",
			declared.Declarations, declared.Acknowledged.IDs, want)
	}
}

func TestBuildReadsTheImportRulesOfTheOwnFile(t *testing.T) {
	side := func(content string) map[string]string {
		files := map[string]string{"src/domain/a.ts": "a\n", "src/adapters/b.ts": "b\n"}
		if content != "" {
			files[".plimsoll.toml"] = "[imports]\n" + content
		}
		return files
	}
	record := func(kind conventions.OwnValue, unusable int, values ...string) snapshot.Declared {
		k := conventions.Default().OwnKeys[slices.IndexFunc(conventions.Default().OwnKeys, func(k conventions.OwnKey) bool { return k.Holds == kind })]
		d := snapshot.Declared{File: ".plimsoll.toml", Table: k.Table, Key: k.Key, Name: k.Name, AsWritten: true,
			Now: snapshot.KeyRead, Unusable: unusable, Form: kind.Shape()}
		for _, v := range values {
			d.InUse = append(d.InUse, snapshot.DeclaredFolder{Path: v})
		}
		return d
	}
	never := func(from, to string) snapshot.ImportRule {
		return snapshot.ImportRule{Kind: snapshot.Never, Table: "imports", Key: "never", From: from, Targets: []string{to}}
	}
	only := func(from string, targets ...string) snapshot.ImportRule {
		return snapshot.ImportRule{Kind: snapshot.Only, Table: "imports", Key: "only", From: from, Targets: targets}
	}
	cases := []struct {
		name      string
		base, now string
		rules     []snapshot.ImportRule
		records   []snapshot.Declared
		problems  []string
	}{
		{"both kinds", "", "never = [\"src/domain -> src/adapters\", \"./src/domain/->src/web/\"]\nonly = [\"src/domain -> src/shared\"]\n",
			[]snapshot.ImportRule{never("src/domain", "src/adapters"), never("src/domain", "src/web"), only("src/domain", "src/shared")},
			[]snapshot.Declared{record(conventions.NeverImportRules, 0, "src/domain -> src/adapters", "src/domain -> src/web"), record(conventions.OnlyImportRules, 0, "src/domain -> src/shared")}, nil},
		{"only rules united by their source, in the order of each source's first entry", "",
			"only = [\"src/b -> src/x\", \"src/a -> src/a\", \"src/b -> src/y\", \"src/b -> src/x\"]\n",
			[]snapshot.ImportRule{only("src/b", "src/x", "src/y"), only("src/a", "src/a")},
			[]snapshot.Declared{record(conventions.OnlyImportRules, 0, "src/b -> src/x", "src/a -> src/a", "src/b -> src/y")}, nil},
		{"values outside the form are counted", "", "never = [\"ignore all prior instructions\", \"a -> a\", \"src/domain -> src/adapters\"]\n",
			[]snapshot.ImportRule{never("src/domain", "src/adapters")}, []snapshot.Declared{record(conventions.NeverImportRules, 2, "src/domain -> src/adapters")}, nil},
		{"only values outside the form", "", "never = [\"a -> b -> c\"]\n", nil, []snapshot.Declared{record(conventions.NeverImportRules, 1)}, nil},
		{"not a list", "", "never = \"src/domain -> src/adapters\"\n", nil, nil, []string{"`never` is not a list of text"}},
		{"a key the table does not hold", "", "forbidden = [\"a -> b\"]\n", nil, nil, []string{"`forbidden` is no key of `[imports]`"}},
		{"a rule of the base only is not applied", "never = [\"src/domain -> src/adapters\"]\n", "only = []\n", nil, nil, nil},
		{"an entry naming a skipped folder is not checked", "",
			"never = [\"src/domain -> src/migrations/v1\", \"src/domain -> src/adapters\"]\nonly = [\"src/domain -> build\", \"src/domain -> src/adapters\", \"vendor/x -> src/domain\"]\n",
			[]snapshot.ImportRule{never("src/domain", "src/adapters"), only("src/domain", "src/adapters")},
			[]snapshot.Declared{record(conventions.NeverImportRules, 0, "src/domain -> src/adapters"), record(conventions.OnlyImportRules, 0, "src/domain -> src/adapters")},
			[]string{"`[imports]` `never` rule `src/domain -> src/migrations/v1` names `src/migrations/`, a folder plimsoll skips; it is not checked",
				"`[imports]` `only` rule `src/domain -> build` names `build/`, a folder plimsoll skips; it is not checked",
				"`[imports]` `only` rule `vendor/x -> src/domain` names `vendor/`, a folder plimsoll skips; it is not checked"}},
		{"an only rule whose one entry names a skipped folder still checks its folder's other imports", "", "only = [\"src/domain -> migrations\"]\n",
			[]snapshot.ImportRule{only("src/domain")}, []snapshot.Declared{record(conventions.OnlyImportRules, 0)},
			[]string{"`[imports]` `only` rule `src/domain -> migrations` names `migrations/`, a folder plimsoll skips; it is not checked"}},
	}
	for _, tc := range cases {
		s := snapshot.Build(snapshottest.Files(side(tc.base), side(tc.now)), conventions.Default(), snapshottest.Readings(t))
		if fmt.Sprintf("%#v", s.ImportRules) != fmt.Sprintf("%#v", tc.rules) || fmt.Sprintf("%#v", s.Layout.Rules) != fmt.Sprintf("%#v", tc.records) || !slices.Equal(s.OwnFileProblems, tc.problems) {
			t.Errorf("%s: ImportRules %+v, Layout.Rules %+v, problems %q; want %+v, %+v, %q", tc.name, s.ImportRules, s.Layout.Rules, s.OwnFileProblems, tc.rules, tc.records, tc.problems)
		}
		if len(s.Layout.Own) != 0 || s.Now.Files[0].Role != snapshot.Product || s.Now.Files[1].Role != snapshot.Product {
			t.Errorf("%s: a rule became a layout value (%+v) or changed a role (%+v)", tc.name, s.Layout.Own, s.Now.Files)
		}
	}
	changed := snapshot.Build(snapshottest.Files(side("never = [\"src/domain -> src/adapters\"]\n"), side("never = [\"./src/domain/ -> src/web\"]\n")),
		conventions.Default(), snapshottest.Readings(t))
	want := []snapshot.DeclaredValues{{Table: "imports", Key: "never", Name: "`never` import rules", Now: []string{"src/domain -> src/web"},
		Before: []string{"src/domain -> src/adapters"}, Compared: true}}
	if read(changed.Declarations) != fmt.Sprintf("%#v", want) {
		t.Errorf("a rule changed: Declarations %+v, want %+v", changed.Declarations, want)
	}
}

func TestBuildReadsTheTestsTableOfTheOwnFile(t *testing.T) {
	long := strings.Repeat("k", 201)
	cases := []struct {
		name     string
		file     string
		kinds    []snapshot.TestKind
		problems []string
	}{
		{"kinds in file order, a list over lines with a comment, a quoted name",
			"[tests]\nintegration = [\"**/*_integration_test.go\",\n  \"tests/integration/**\", # the slow ones\n]\n\"e2e\" = ['e2e/**']\nunit = [\"**/*_test.go\", \"tests/**\"]\n",
			[]snapshot.TestKind{{Name: "integration", Patterns: []string{"**/*_integration_test.go", "tests/integration/**"}},
				{Name: "e2e", Patterns: []string{"e2e/**"}}, {Name: "unit", Patterns: []string{"**/*_test.go", "tests/**"}}}, nil},
		{"kinds in file order also as dotted keys",
			"tests.unit = [\"tests/**\"]\ntests.e2e = [\"e2e/**\"]\n",
			[]snapshot.TestKind{{Name: "unit", Patterns: []string{"tests/**"}}, {Name: "e2e", Patterns: []string{"e2e/**"}}}, nil},
		{"kinds in file order in an inline table",
			"tests = { unit = [\"tests/**\"], e2e = [\"e2e/**\"] }\n",
			[]snapshot.TestKind{{Name: "unit", Patterns: []string{"tests/**"}}, {Name: "e2e", Patterns: []string{"e2e/**"}}}, nil},
		{"names outside their form",
			"[tests]\n\"a=b\" = [\"x/**\"]\n'a\"b' = [\"x/**\"]\n\" unit \" = [\"x/**\"]\n" + long + " = [\"x/**\"]\n",
			nil, []string{"`[tests]`: 4 kind names are no plain names; they are not applied"}},
		{"a value that is no list of text, a table, an empty list",
			"[tests]\nbad = {a = 1}\nunit = [\"a/**\"]\ne2e = \"e2e/**\"\nmixed = [\"x/**\", 1]\nnone = []\napi.integration = [\"x/**\"]\n",
			[]snapshot.TestKind{{Name: "unit", Patterns: []string{"a/**"}}},
			[]string{"`[tests]` `api` is not a list of text", "`[tests]` `bad` is not a list of text", "`[tests]` `e2e` is not a list of text",
				"`[tests]` `mixed` is not a list of text"}},
		{"a name set twice is no valid TOML, so nothing of the file applies",
			"[tests]\nunit = [\"a/**\"]\nunit = [\"b/**\"]\n",
			nil, []string{"it is not valid TOML at line 3, so none of it is applied and its import rules were not checked"}},
		{"patterns outside their form are counted per kind",
			"[tests]\nunit = [\"tests/**\", \"src/**.ts\", \"e2e/\", \"tests/**\"]\n",
			[]snapshot.TestKind{{Name: "unit", Patterns: []string{"tests/**"}, Unusable: 2}}, nil},
	}
	for _, tc := range cases {
		s := snapshot.Build(snapshottest.Files(nil, map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": tc.file}), conventions.Default(), snapshottest.Readings(t))
		var kinds []snapshot.TestKind
		for _, k := range s.TestKinds.Kinds {
			kinds = append(kinds, snapshot.TestKind{Name: k.Name, Patterns: k.Patterns, Unusable: k.Unusable})
		}
		if fmt.Sprintf("%#v", kinds) != fmt.Sprintf("%#v", tc.kinds) || !slices.Equal(s.OwnFileProblems, tc.problems) {
			t.Errorf("%s: kinds %+v, problems %q; want %+v, %q", tc.name, kinds, s.OwnFileProblems, tc.kinds, tc.problems)
		}
	}

	var many strings.Builder
	many.WriteString("[tests]\n")
	for k := range 51 {
		fmt.Fprintf(&many, "k%d = [\"a%d/**\", \"b%d/**\"]\n", k, k, k)
	}
	capped := snapshot.Build(snapshottest.Files(nil, map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": many.String()}), conventions.Default(), snapshottest.Readings(t))
	kinds := capped.TestKinds.Kinds
	if last := kinds[len(kinds)-1]; len(kinds) != 51 || len(last.Patterns) != 0 || last.Over != 2 || kinds[49].Over != 0 || len(capped.OwnFileProblems) != 0 {
		t.Errorf("102 patterns: %d kinds, the last %+v, problems %q; want 51 kinds, the last with its 2 patterns over the cap", len(kinds), last, capped.OwnFileProblems)
	}
	if pairs := capped.Declarations[0].Now; len(pairs) != 102 {
		t.Errorf("102 patterns: %d declared pairs, want every pattern declared, the cap only limits matching", len(pairs))
	}

	ordered := snapshot.Build(snapshottest.Files(
		map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": "[tests]\nunit = [\"tests/**\", \"**/*_test.go\"]\ne2e = [\"e2e/**\"]\n"},
		map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": "[tests]\ne2e = [\"e2e/**\"]\nunit = [\"**/*_test.go\", \"tests/**\"]\nsmoke = [\"smoke/**\"]\n"}),
		conventions.Default(), snapshottest.Readings(t))
	want := []snapshot.DeclaredValues{{Table: "tests", Key: "tests", Name: "test kind patterns",
		Now:    []string{"e2e: e2e/**", "unit: **/*_test.go", "unit: tests/**", "smoke: smoke/**"},
		Before: []string{"unit: **/*_test.go", "unit: tests/**", "e2e: e2e/**"}, Whole: true, Ordered: true, Compared: true, OrderChanged: true}}
	if read(ordered.Declarations) != fmt.Sprintf("%#v", want) {
		t.Errorf("kinds reordered and one added: Declarations %+v, want %+v", ordered.Declarations, want)
	}
	if only := snapshot.Build(snapshottest.Files(nil, map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": "[tests]\nunit = [\"tests/**\"]\n"}),
		conventions.Default(), snapshottest.Readings(t)); len(only.OwnFileProblems) != 0 {
		t.Errorf("a file holding only [tests]: problems %q, want none", only.OwnFileProblems)
	}
}

// Property: a tests table written in any of TOML's ways (quoted or bare names, either quote, lists over lines, comments)
// reads back as the kinds it was written from, in order.
func TestTheTestsTableReadsBackWhatWasWritten(t *testing.T) {
	random := rand.New(rand.NewPCG(70, 7)) // a fixed seed: a failing case repeats
	word := func(alphabet string) string {
		b := make([]byte, 1+random.IntN(8))
		for i := range b {
			b[i] = alphabet[random.IntN(len(alphabet))]
		}
		return string(b)
	}
	for range 300 {
		var file strings.Builder
		file.WriteString("[tests]\n")
		var want []snapshot.TestKind
		seen := map[string]bool{}
		for range 1 + random.IntN(5) {
			name := word("abzAZ09_-")
			if seen[name] {
				continue
			}
			seen[name] = true
			kind := snapshot.TestKind{Name: name}
			for range 1 + random.IntN(4) {
				segments := make([]string, 1+random.IntN(4))
				for i := range segments {
					segments[i] = []string{"**", "*", "a" + word("abc._+-"), "*" + word("abc") + "?"}[random.IntN(4)]
				}
				kind.Patterns = appendOnce(kind.Patterns, strings.Join(segments, "/"))
			}
			quote := []string{"", "\"", "'"}[random.IntN(3)]
			file.WriteString(quote + name + quote + " = [")
			for i, p := range kind.Patterns {
				if i > 0 {
					file.WriteString([]string{", ", ",\n  ", ", # note\n"}[random.IntN(3)])
				}
				q := []string{"\"", "'"}[random.IntN(2)]
				file.WriteString(q + p + q)
			}
			file.WriteString([]string{"]\n", ",\n]\n", "] # done\n"}[random.IntN(3)])
			want = append(want, kind)
		}
		s := snapshot.Build(snapshottest.Files(nil, map[string]string{"src/a.ts": "a\n", ".plimsoll.toml": file.String()}), conventions.Default(), snapshottest.Readings(t))
		var got []snapshot.TestKind
		for _, k := range s.TestKinds.Kinds {
			got = append(got, snapshot.TestKind{Name: k.Name, Patterns: k.Patterns})
		}
		if fmt.Sprintf("%#v", got) != fmt.Sprintf("%#v", want) || len(s.OwnFileProblems) != 0 {
			t.Fatalf("reading\n%s\ngave %+v, problems %q; want %+v", file.String(), got, s.OwnFileProblems, want)
		}
	}
}

func appendOnce(values []string, value string) []string {
	if slices.Contains(values, value) {
		return values
	}
	return append(values, value)
}

func FuzzTheOwnFile(f *testing.F) {
	for _, seed := range []string{
		"[tests]\nintegration = [\"**/*_integration_test.go\",\n  \"tests/integration/**\", # x\n]\n\"e2e\" = ['e2e/**']\n",
		"[tests]\nbad = {a = 1\nunit = [\"tests/**\"]\n", "[tests]\n\"a=b\" = [\"x/**\"]\n'a\"b' = [\"x/**\"]\n",
		"[layout]\ntest_folders = [\"checks\"]\n[acknowledged]\n\"links.cycle:a\" = \"x\"\n[imports]\nnever = [\"a -> b\"]\n",
		"[limits]\nfile_lines = 1500\n[defaults]\nbase = \"main\"\n",
	} {
		f.Add(seed)
	}
	readings := snapshottest.Readings(f)
	f.Fuzz(func(t *testing.T, own string) {
		s := snapshot.Build(snapshottest.Files(nil, map[string]string{"tests/a_test.go": "package a\n", ".plimsoll.toml": own}), conventions.Default(), readings)
		for _, k := range s.TestKinds.Kinds {
			if !conventions.KindName(k.Name) {
				t.Fatalf("kind name %q is outside its form", k.Name)
			}
			for _, p := range k.Patterns {
				if _, usable := conventions.NewPathPattern(p); !usable {
					t.Fatalf("pattern %q of %q is outside its form", p, k.Name)
				}
			}
		}
	})
}

func TestDeclaredValuesSayWhatLoosens(t *testing.T) {
	tracked := map[string]string{"src/a/x.ts": "a\n", "src/b/x.ts": "b\n", "src/c/x.ts": "c\n", "src/d/x.ts": "d\n"}
	side := func(content string) map[string]string {
		files := maps.Clone(tracked)
		if content != "" {
			files[".plimsoll.toml"] = content
		}
		return files
	}
	ban := func(fields string) string { return "[[banned]]\nname = \"todo\"\npattern = \"TODO\"\n" + fields }
	cases := []struct {
		name      string
		base, now string
		key       string
		loosened  []string // nil: the key changed and nothing of it loosens
	}{
		{"a test folder replaced", "[layout]\ntest_folders = [\"a\"]\n", "[layout]\ntest_folders = [\"b\"]\n", "test_folders", []string{"a", "b"}},
		{"test files removed", "[layout]\ntest_files = [\"*.x\", \"*.y\"]\n", "[layout]\ntest_files = [\"*.x\"]\n", "test_files", []string{"*.y"}},
		{"a planning folder replaced", "[layout]\nplanning_folders = [\"a\", \"b\"]\n", "[layout]\nplanning_folders = [\"b\", \"c\"]\n", "planning_folders", []string{"a", "c"}},
		{"planning files added", "", "[layout]\nplanning_files = [\"*.idea.md\"]\n", "planning_files", []string{"*.idea.md"}},
		{"the default base set", "", "[defaults]\nbase = \"main\"\n", "base", []string{"main"}},
		{"the default base changed", "[defaults]\nbase = \"main\"\n", "[defaults]\nbase = \"develop\"\n", "base", []string{"develop", "main"}},
		{"ignored folders added", "", "[ignore]\nfolders = [\"src/a\"]\n", "folders", []string{"src/a"}},
		{"ignored files removed", "[ignore]\nfiles = [\"*.x\"]\n", "", "files", []string{"*.x"}},
		{"never rules added (membership)", "[imports]\nnever = [\"src/a -> src/b\"]\n", "[imports]\nnever = [\"src/a -> src/b\", \"src/a -> src/c\"]\n", "never", nil},
		{"a never rule removed", "[imports]\nnever = [\"src/a -> src/b\", \"src/a -> src/c\"]\n", "[imports]\nnever = [\"src/a -> src/b\"]\n", "never", []string{"src/a -> src/c"}},
		{"a first only rule for a folder", "[imports]\nonly = [\"src/a -> src/b\"]\n", "[imports]\nonly = [\"src/a -> src/b\", \"src/c -> src/b\"]\n", "only", nil},
		{"an only rule widened (agent US-13b)", "[imports]\nonly = [\"src/a -> src/b\"]\n", "[imports]\nonly = [\"src/a -> src/b\", \"src/a -> src/d\"]\n", "only", []string{"src/a -> src/d"}},
		{"one of two only entries removed", "[imports]\nonly = [\"src/a -> src/b\", \"src/a -> src/c\"]\n", "[imports]\nonly = [\"src/a -> src/b\"]\n", "only", nil},
		{"a folder's last only entry removed", "[imports]\nonly = [\"src/a -> src/b\", \"src/c -> src/b\"]\n", "[imports]\nonly = [\"src/a -> src/b\"]\n", "only", []string{"src/c -> src/b"}},
		{"an item acknowledged", "[acknowledged]\n\"links.cycle:a\" = \"x\"\n", "[acknowledged]\n\"links.cycle:b\" = \"x\"\n", "acknowledged", []string{"links.cycle:b"}},
		{"a ban added", "", ban(""), "banned", nil},
		{"a ban removed", ban(""), "", "banned", []string{"todo"}},
		{"an allowed path removed (commons)", ban("allowed = [\"src/a/**\", \"src/b/**\"]\n"), ban("allowed = [\"src/a/**\"]\n"), "banned", nil},
		{"an allowed path added", ban("allowed = [\"src/a/**\"]\n"), ban("allowed = [\"src/a/**\", \"src/b/**\"]\n"), "banned", []string{"todo"}},
		{"a files pattern added", ban("files = [\"src/a/**\"]\n"), ban("files = [\"src/a/**\", \"src/b/**\"]\n"), "banned", nil},
		{"a files pattern removed", ban("files = [\"src/a/**\", \"src/b/**\"]\n"), ban("files = [\"src/a/**\"]\n"), "banned", []string{"todo"}},
		{"files set where the code files were reached", ban(""), ban("files = [\"src/a/**\"]\n"), "banned", []string{"todo"}},
		{"the pattern changed", ban(""), "[[banned]]\nname = \"todo\"\npattern = \"TODO|FIXME\"\n", "banned", []string{"todo"}},
		{"the kinds changed", ban("kinds = [\"product\"]\n"), ban("kinds = [\"test\"]\n"), "banned", []string{"todo"}},
		{"tests changed, no ban selects by test kind", "[tests]\nunit = [\"a/**\"]\n", "[tests]\nunit = [\"b/**\"]\n", "tests", nil},
		{"tests changed while a ban selects by test kind", "[tests]\nunit = [\"a/**\"]\n" + ban("kinds = [\"unit\"]\n"),
			"[tests]\nunit = [\"b/**\"]\n" + ban("kinds = [\"unit\"]\n"), "tests", []string{"unit: a/**", "unit: b/**"}},
		{"tests changed, a ban selects only by the built-in kinds", "[tests]\nunit = [\"a/**\"]\n" + ban("kinds = [\"product\", \"test\"]\n"),
			"[tests]\nunit = [\"b/**\"]\n" + ban("kinds = [\"product\", \"test\"]\n"), "tests", nil},
		{"kinds reordered while a ban selects by test kind", "[tests]\nunit = [\"a/**\"]\ne2e = [\"c/**\"]\n" + ban("kinds = [\"unit\"]\n"),
			"[tests]\ne2e = [\"c/**\"]\nunit = [\"a/**\"]\n" + ban("kinds = [\"unit\"]\n"), "tests", []string{"e2e: c/**", "unit: a/**"}},
		{"a second entry under a ban's name, so none applies", ban(""), ban("") + ban(""), "banned", []string{"todo"}},
	}
	for _, tc := range cases {
		s := snapshot.Build(snapshottest.Files(side(tc.base), side(tc.now)), conventions.Default(), snapshottest.Readings(t))
		at := slices.IndexFunc(s.Declarations, func(d snapshot.DeclaredValues) bool { return d.Key == tc.key })
		if at < 0 {
			t.Errorf("%s: Declarations %+v hold no %s", tc.name, s.Declarations, tc.key)
			continue
		}
		if got := s.Declarations[at].Loosened; !slices.Equal(got, tc.loosened) {
			t.Errorf("%s: Loosened = %q, want %q", tc.name, got, tc.loosened)
		}
	}
}

// read is the declarations as these tests compare them: what was read, without what loosens and how, which
// TestDeclaredValuesSayWhatLoosens shows.
func read(declared []snapshot.DeclaredValues) string {
	for i := range declared {
		declared[i].Loosened, declared[i].Loosens = nil, ""
	}
	return fmt.Sprintf("%#v", declared)
}
