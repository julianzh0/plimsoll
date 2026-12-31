package links

import (
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

// useRows are the folder-use rows of an answer, each as "folder: note", in their order.
func useRows(t *testing.T, source snapshot.Source) []string {
	t.Helper()
	var rows []string
	for _, row := range statisticsNamed(detect(t, source), "folder use") {
		if row.Value != nil || row.Before != nil {
			t.Errorf("the row of %s holds a number to compare: %+v", row.Subject, row)
		}
		rows = append(rows, row.Subject+": "+row.Note)
	}
	return rows
}

func TestFolderUseInEachLanguage(t *testing.T) {
	eachLanguage(t, func(t *testing.T, _ string, c languageCase) {
		files := map[string]string{}
		for from, targets := range map[string][]string{"a": {"b", "c"}, "b": {"c"}, "c": nil, "d": nil} {
			var paths []string
			for _, target := range targets {
				paths = append(paths, c.placed(target, "x"))
			}
			files[c.placed(from, "x")] = c.importing(c.placed(from, "x"), paths, c.outside[0]) // so each has a code line
		}
		var got []string
		for _, row := range useRows(t, same(c.tree(files))) {
			counts, _, _ := strings.Cut(row, ";")    // the code lines differ by language
			if strings.HasPrefix(row, c.under+"/") { // not the files every tree of the language needs
				got = append(got, counts)
			}
		}
		folder := func(name string) string { return snapshot.FolderOf(c.placed(name, "x")) }
		want := []string{
			folder("c") + ": used by 2 folders, uses 0", folder("b") + ": used by 1 folder, uses 1",
			folder("a") + ": used by 0 folders, uses 2", folder("d") + ": used by 0 folders, uses 0",
		}
		if !slices.Equal(got, want) {
			t.Errorf("folder-use rows = %q, want %q", got, want)
		}
	})
}

func TestFolderUseCountsOnlyWhatTheListSays(t *testing.T) {
	const code = "export const v = 1;\n"
	cargo := "[package]\nname = \"m\"\nversion = \"0.1.0\"\nedition = \"2021\"\n"
	overLimit := map[string]string{"py/app/__init__.py": "", "py/app/a.py": "import app.gone\n", "src/a.ts": code}
	cases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{"a parent, its child and the top folder", map[string]string{"main.ts": "import \"./src/a.ts\";\n", "src/a.ts": "import \"./in/b.ts\";\nimport \"./c.ts\";\n", "src/in/b.ts": "import \"../a.ts\";\nimport \"../c.ts\";\n", "src/c.ts": code},
			[]string{"src/: used by 2 folders, uses 1; 3 code lines directly in it", "src/in/: used by 1 folder, uses 1; 2 code lines directly in it", "./: used by 0 folders, uses 1; 1 code line directly in it"}},
		{"a type-only import counts", map[string]string{"a/x.ts": "import type { V } from \"../b/y.ts\";\n", "b/y.ts": code},
			[]string{"b/: used by 1 folder, uses 0; 1 code line directly in it", "a/: used by 0 folders, uses 1; 1 code line directly in it"}},
		{"test code neither uses nor is used", map[string]string{"a/x.ts": code, "a/x.test.ts": "import \"../b/y.ts\";\ntest(\"x\", () => {});\n", "b/y.ts": "import \"../a/x.test.ts\";\n"},
			[]string{"a/: used by 0 folders, uses 0; 1 code line directly in it", "b/: used by 0 folders, uses 0; 1 code line directly in it"}},
		{"a declaration file stands for a folder with code, and makes none", map[string]string{"a/x.ts": "import \"../b/y\";\nimport \"../types/z\";\n", "b/y.d.ts": code, "b/w.ts": code, "types/z.d.ts": "import \"../b/w\";\n" + code},
			[]string{"b/: used by 1 folder, uses 0; 1 code line directly in it", "a/: used by 0 folders, uses 1; 2 code lines directly in it"}},
		{"a module's declaration is no use, nor is an import in test code", map[string]string{"Cargo.toml": cargo, "src/lib.rs": "mod a;\nmod b;\n", "src/a/mod.rs": "pub fn f() {}\n#[cfg(test)]\nmod tests {\n    use crate::b::g;\n}\n", "src/b/mod.rs": "use crate::a::f;\npub fn g() {}\n"},
			[]string{"src/a/: used by 1 folder, uses 0; 1 code line directly in it", "src/b/: used by 0 folders, uses 1; 2 code lines directly in it", "src/: used by 0 folders, uses 0; 2 code lines directly in it"}},
		{"a language over the limit has no row", overLimit, []string{"src/: used by 0 folders, uses 0; 1 code line directly in it"}},
		{"the lines are of every language", map[string]string{"py/app/__init__.py": "", "src/a.py": "import app.gone\n", "src/a.ts": code}, []string{"src/: used by 0 folders, uses 0; 2 code lines directly in it"}},
	}
	for _, tc := range cases {
		if got := useRows(t, same(tc.files)); !slices.Equal(got, tc.want) {
			t.Errorf("%s: folder-use rows = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestFolderUseNamesWhereAGoProgramIsPutTogether(t *testing.T) {
	files := map[string]string{
		"go.mod":        "module " + goModule + "\n",
		"cmd/run/a.go":  "package main\n\nimport (\n\t\"" + goModule + "/b\"\n\t\"" + goModule + "/c\"\n)\n\nvar _, _ = b.V, c.V\n",
		"b/b.go":        "package b\n\nimport \"" + goModule + "/c\"\n\nvar V = c.V\n",
		"c/c.go":        "package c\n\nvar V = 1\n",
		"main/print.go": "package printing\n\nfunc Print() {}\n",
	}
	want := []string{
		"c/: used by 2 folders, uses 0; 2 code lines directly in it", "b/: used by 1 folder, uses 1; 3 code lines directly in it",
		"cmd/run/: used by 0 folders, uses 2; 6 code lines directly in it; composition: a program that puts other folders together", "main/: used by 0 folders, uses 0; 2 code lines directly in it",
	}
	// Built now, with nothing at the base: the list is of now alone.
	if got := useRows(t, snapshottest.Files(nil, files)); !slices.Equal(got, want) {
		t.Errorf("folder-use rows = %q, want %q", got, want)
	}
}
