package conventions

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestEveryLanguageNamesItsInterpretersOrWhyNone(t *testing.T) {
	doc, err := os.ReadFile("../../docs/rules.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string][2]string{} // per entry: its interpreters as the table writes them, and its source or reason
	row := regexp.MustCompile("(?m)^\\| `([a-z+#]+)` \\| ([^|]*) \\| ([^|]+) \\|$")
	_, section, _ := strings.Cut(string(doc), "### Scripts without a suffix")
	section, _, _ = strings.Cut(section, "\n### ")
	for _, m := range row.FindAllStringSubmatch(section, -1) {
		rows[m[1]] = [2]string{strings.TrimSpace(m[2]), strings.TrimSpace(m[3])}
	}
	for _, l := range Default().Languages {
		written, found := rows[l.Name]
		var quoted []string
		for _, interpreter := range l.Interpreters {
			quoted = append(quoted, "`"+interpreter+"`")
		}
		if want := strings.Join(quoted, ", "); !found || written[0] != want || written[1] == "" {
			t.Errorf("docs/rules.md, scripts without a suffix, row of %s = %q, found %v; want the interpreters %q and a source or a reason", l.Name, written, found, want)
		}
	}
	if len(rows) != len(Default().Languages) {
		t.Errorf("docs/rules.md, scripts without a suffix: %d rows, want one per language entry (%d)", len(rows), len(Default().Languages))
	}
}

func TestAShebangNamesTheLanguageOfItsInterpreter(t *testing.T) {
	rules := Default()
	for head, want := range map[string]string{
		"#!/usr/bin/env python3\nimport sys\n":        "python",
		"#!/usr/bin/python3.12 -u\n":                  "python",
		"#! /usr/bin/env -S uv run --script\n":        "python",
		"#!/usr/bin/env -S uv tool run x\n":           "",
		"#!/usr/bin/env node\n":                       "typescript",
		"#!/usr/bin/env -S deno run --allow-read\n":   "typescript",
		"#!/usr/bin/env dart\n":                       "dart",
		"#!/usr/bin/swift\n":                          "swift",
		"#!/usr/bin/java --source 21\n":               "java",
		"#!/usr/bin/java -jar x\n":                    "",
		"#!/usr/bin/env -S cargo +nightly -Zscript\n": "rust",
		"#!/usr/bin/env rust-script\n":                "rust",
		"#!/usr/bin/env dotnet\n":                     "csharp",
		"#!/bin/sh\nexec python3 \"$0\"\n":            "",
		"#!/usr/bin/env bash\n":                       "",
		"import sys\n":                                "",
		"\n#!/usr/bin/env python3\n":                  "",
		"#!/usr/bin/env FOO=1 python3\n":              "python",
		"#!/usr/bin/env\n":                            "",
		"#!/usr/bin/env pythonista\n":                 "",
	} {
		if got := rules.ScriptLanguage([]byte(head)); got != want {
			t.Errorf("ScriptLanguage(%q) = %q, want %q", head, got, want)
		}
	}
}

// FuzzScriptLanguage reads any content as a shebang: it never panics, and names an entry only when the content opens
// with `#!` and the entry is one of the rules.
func FuzzScriptLanguage(f *testing.F) {
	for _, seed := range []string{"#!/usr/bin/env -S uv run --script\n", "#!/usr/bin/java --source 21\n", "#!", "#!/usr/bin/env\n", "#!   \n", ""} {
		f.Add([]byte(seed))
	}
	rules := Default()
	f.Fuzz(func(t *testing.T, content []byte) {
		got := rules.ScriptLanguage(content)
		if got == "" {
			return
		}
		if !strings.HasPrefix(string(content), "#!") || !slices.ContainsFunc(rules.Languages, func(l Language) bool { return l.Name == got }) {
			t.Errorf("ScriptLanguage(%q) = %q, want an entry's name only after #!", content, got)
		}
	})
}
