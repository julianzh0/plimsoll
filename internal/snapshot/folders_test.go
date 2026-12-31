package snapshot_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

func TestBuildCountsTheCodeLinesOfAFile(t *testing.T) {
	for _, tc := range []struct {
		path, content string
		want          int
	}{
		{"a.go", "package a\n\n// c\nvar x = 1 // d\n/* e\n\n f */ var y = 2\n", 3},
		{"a.go", "package a\nvar x = `one\n\n// two\n`\n", 4},
		{"a.go", "var x = 1 /* c\n*/ var y = 2\n", 2},
		{"a.go", "package a", 1},
		{"a.go", "", 0},
		{"a.go", "// only a comment\n", 0},
		{"a.py", "def f():\n    \"\"\"One.\n\n    Two.\n    \"\"\"\n    return 1  # c\n", 5},
		{"a.rs", "fn a() {}\n/* a /* b */\nc */\n#[cfg(test)]\nmod tests {\n    fn b() {}\n}\nfn c() {}\n", 2},
		{"a.ts", "const a = `x ${ /* c */ 1 }`;\r\n\r\n\t\r\nconst b = 1;\r\n", 2},
		{"a.ts", "const broken = (;\nconst b = 1;\n", 2},
		{"a.d.ts", "export const a: number;\n", 0},
		{"a.test.ts", "test('a', () => {});\n", 0},
		{"a.groovy", "def a = 1\n", 0},
	} {
		s := snapshot.Build(snapshottest.Files(nil, map[string]string{tc.path: tc.content}), conventions.Default(), snapshottest.Readings(t))
		if len(s.Now.Files) != 1 || s.Now.Files[0].CodeLines != tc.want {
			t.Errorf("Build(%s %q) files = %+v, want %d code lines", tc.path, tc.content, s.Now.Files, tc.want)
		}
	}
}

// One content read as two languages has two counts: what is kept for one never answers for the other.
func TestAKeptCountOfCodeLinesBelongsToItsLanguage(t *testing.T) {
	readings := snapshottest.Readings(t)
	content := "x = 1\n# c\n# d\n// e\n"
	for path, want := range map[string]int{"a.py": 2, "a.go": 3} {
		for range 2 {
			s := snapshot.Build(snapshottest.Files(nil, map[string]string{path: content}), conventions.Default(), readings)
			if got := s.Now.Files[0].CodeLines; got != want {
				t.Errorf("Build(%s) on kept readings = %d code lines, want %d", path, got, want)
			}
		}
	}
}

// A file is read with more queries when a question's change names it, so the parser gives up on it at a smaller size:
// the lines counted must not depend on which question came first. This one lies between the two sizes.
func TestAKeptCountOfCodeLinesIsTheSameForAChangedFile(t *testing.T) {
	const constants = 17000
	var code strings.Builder
	for i := range constants {
		fmt.Fprintf(&code, "pub const C%d: u32 = %d;\n", i, i)
	}
	code.WriteString("#[cfg(test)]\nmod tests {\n" + strings.Repeat("    fn t() {}\n", 2000) + "}\n")
	now := map[string]string{"src/a.rs": code.String()}
	edited, unchanged := snapshottest.Files(map[string]string{"src/a.rs": "fn x() {}\n"}, now), snapshottest.Files(now, now)
	for _, order := range [][]snapshot.Source{{edited, unchanged}, {unchanged, edited}} {
		readings := snapshottest.Readings(t)
		for i, source := range order {
			if got := snapshot.Build(source, conventions.Default(), readings).Now.Files[0].CodeLines; got != constants {
				t.Errorf("Build(src/a.rs, %d changes) as question %d = %d code lines, want %d", len(source.Changes), i+1, got, constants)
			}
		}
	}
}

// The earlier commit's files are counted by the rules of now: its test code inside a file and its scripts are found by
// their content then, and a test folder declared since holds no code then either.
func TestBuildCountsTheEarlierSizeByTheSameRules(t *testing.T) {
	rust := func(n int) string {
		return snapshottest.Lines(n) + "#[cfg(test)]\nmod tests {\n    fn b() {}\n}\n"
	}
	now := map[string]string{"rs/a.rs": rust(9), "run/tool": "#!/usr/bin/env python3\nprint(1)\n", "run/b.py": "b\n", "src/checks/a.ts": "a\nb\n", "src/b.ts": "b\n", ".plimsoll.toml": "[layout]\ntest_folders = [\"src/checks\"]\n"}
	then := map[string]string{"rs/a.rs": rust(4), "run/tool": "#!/bin/sh\necho 1\n", "run/b.py": "b\n", "src/checks/a.ts": "a\n", "src/b.ts": "b\n"}
	s := snapshot.Build(snapshottest.Since(snapshottest.Files(now, now), then), conventions.Default(), snapshottest.Readings(t))
	got := map[string]int{}
	for _, f := range s.Folders {
		if f.Earlier.Name != "" {
			got[f.Earlier.Name] = f.Earlier.Lines
		}
	}
	if want := map[string]int{"rs/": 4, "run/": 1, "src/": 1}; !maps.Equal(got, want) || s.GrowthStart.Day != "2026-03-01" {
		t.Errorf("Build().Folders at the earlier commit = %v of %q, want %v of 2026-03-01", got, s.GrowthStart.Day, want)
	}
}

func TestAFolderOfGoProgramCodeAloneIsComposition(t *testing.T) {
	files := map[string]string{
		"tagged/a.go": "//go:build linux\n\npackage main\n", "tagged/b.go": "package main\n\nfunc (\n", "tagged/a_test.go": "package main_test\n",
		"mixed/a.go": "package main\n", "mixed/gen.go": "package gen\n",
		"script/a.go": "package main\n", "script/b.py": "x = 1\n",
		"longer/a.go": "package mainly\n",
		"said/a.go":   "// package main\npackage said\n\nconst s = `\npackage main\n`\n",
		"tests/a.go":  "package main\n",
	}
	source := snapshottest.Files(files, files)
	source.Now = append(source.Now, snapshot.Entry{Path: "unread/b.go"})
	source.Now = append(source.Now, snapshot.Entry{Path: "unread/a.go", Content: []byte("package main\n")})
	var got []string
	for _, f := range snapshot.Build(source, conventions.Default(), snapshottest.Readings(t)).Folders {
		if f.Composition {
			got = append(got, f.Name)
		}
	}
	if want := []string{"tagged/"}; !slices.Equal(got, want) {
		t.Errorf("composition folders = %q, want %q", got, want)
	}
}
