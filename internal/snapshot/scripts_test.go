package snapshot_test

import (
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

func TestAShebangScriptIsCodeOfItsLanguage(t *testing.T) {
	cases := []struct {
		shebang, body, language string // language "": the file is no code
	}{
		{"#!/usr/bin/env python3", "import os\nprint(os.name)\n", "python"},
		{"#!/usr/bin/env node", "const fs = require(\"fs\");\nconsole.log(fs);\n", "typescript"},
		{"#!/usr/bin/env dart", "void main() {\n  print('x');\n}\n", "dart"},
		{"#!/usr/bin/java --source 21", "class Tool {\n  public static void main(String[] a) {}\n}\n", "java"},
		{"#!/usr/bin/env rust-script", "fn main() {\n    println!(\"x\");\n}\n", "rust"},
		{"#!/usr/bin/env dotnet", "System.Console.WriteLine(\"x\");\n", "csharp"},
		{"#!/usr/bin/swift", "print(\"x\")\n", "swift"},
		{"#!/bin/sh", "echo x\n", ""},
		{"", "print(\"x\")\n", ""},
	}
	w := snapshot.WantsOf(conventions.Default())
	if !w.Path("product/hooks/provision") || w.Path(".gitignore") || w.Path("vendor/x/tool") {
		t.Errorf("WantsOf(default).Path = %v for a file without a suffix, %v for a dotfile, %v under a skipped folder; want true, false, false",
			w.Path("product/hooks/provision"), w.Path(".gitignore"), w.Path("vendor/x/tool"))
	}
	for _, tc := range cases {
		content := tc.body
		if tc.shebang != "" {
			content = tc.shebang + "\n" + tc.body
		}
		tree := map[string]string{"bin/tool": content}
		s := snapshot.Build(snapshottest.Files(nil, tree), conventions.Default(), snapshottest.Readings(t))
		var got *snapshot.File
		for i, f := range s.Now.Files {
			if f.Path == "bin/tool" {
				got = &s.Now.Files[i]
			}
		}
		switch {
		case tc.language == "" && got != nil:
			t.Errorf("%q: Now.Files holds %+v, want no code file", tc.shebang, *got)
		case tc.language != "" && (got == nil || got.Language != tc.language || !got.Script || got.Lines == 0):
			t.Errorf("%q: Now.Files bin/tool = %+v, want a script of %s with its lines", tc.shebang, got, tc.language)
		case tc.language != "" && s.Footprint.Product.Added == 0:
			t.Errorf("%q: footprint %+v, want the script's lines in the product", tc.shebang, s.Footprint)
		}
	}
	python, shell := map[string]string{"bin/tool": "#!/usr/bin/env python3\nimport os\nprint(os.name)\n"}, map[string]string{"bin/tool": "#!/bin/sh\necho x\n"}
	for _, side := range []struct {
		name         string
		base, now    map[string]string
		baseLanguage string
	}{{"python rewritten as shell", python, shell, "python"}, {"shell rewritten as python", shell, python, ""}} {
		s := snapshot.Build(snapshottest.Files(side.base, side.now), conventions.Default(), snapshottest.Readings(t))
		language := ""
		for _, f := range s.Before.Files {
			if f.Path == "bin/tool" {
				language = f.Language
			}
		}
		if language != side.baseLanguage || len(s.SyntaxErrors) != 0 {
			t.Errorf("%s: base language %q, syntax errors %q; want %q and none", side.name, language, s.SyntaxErrors, side.baseLanguage)
		}
	}
}

func TestAScriptIsAUseOfAnAddedName(t *testing.T) {
	base := map[string]string{"product/lib/bounds.py": "def other():\n    pass\n"}
	now := map[string]string{
		"product/lib/bounds.py":   "def other():\n    pass\n\n\ndef check_bounds(x):\n    return x\n",
		"product/hooks/provision": "#!/usr/bin/env python3\nfrom bounds import check_bounds\n\ncheck_bounds(1)\n",
	}
	s := snapshot.Build(snapshottest.Files(base, now), conventions.Default(), snapshottest.Readings(t))
	for _, a := range s.Additions {
		if a.Name == "check_bounds" && !a.Used {
			t.Errorf("Additions = %+v, want check_bounds used by the script", s.Additions)
		}
	}
}
