package snapshot_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

// Any content in every file that gives import prefixes (tsconfig and what it extends, package.json workspaces and
// exports, go.mod, Cargo.toml, Package.swift, pubspec.yaml, CMakeLists.txt) ends, and every link it yields runs from
// a line of a tracked code file to tracked code: no text of those files becomes a file or a line.
func FuzzBuildFollowsImportsUnderAnyPrefixFile(f *testing.F) {
	for _, seed := range []string{
		`{"extends": "./base.json", "compilerOptions": {"baseUrl": ".", "paths": {"@app/*": ["src/*"]}}, "references": [{"path": "./packages/pkg"}]}`,
		`{"name": "pkg", "workspaces": ["packages/*"], "exports": {"./sub": {"import": "./src/sub.ts", "default": "./src/*.ts"}}}`,
		"module m\n\ngo 1.27\n\nreplace x => ./internal/x\n", "[package]\nname = \"app\"\n\n[workspace]\nmembers = [\".\", \"crates/*\"]\n",
		"let package = Package(name: \"x\", targets: [.target(name: \"Lib\"), .executableTarget(name: \"App\", path: \"Sources/App\")])\n",
		"name: app\ndependencies:\n  b:\n    path: ../b\n", "project(app)\ninclude_directories(include \"${CMAKE_CURRENT_SOURCE_DIR}/src\")\nadd_subdirectory(x)\n",
	} {
		f.Add(seed)
	}
	// Code files that import, in every language, through the files that give the import prefixes.
	importingFiles := map[string]string{
		"src/a.ts": "import b from \"@app/b\";\nimport s from \"pkg/sub\";\nimport \"./b\";\n", "src/b.ts": "export const b = 1;\n",
		"packages/pkg/src/sub.ts": "export const s = 1;\n", "cmd/main.go": "package main\n\nimport \"m/internal/x\"\n", "internal/x/x.go": "package x\n",
		"src/lib.rs": "mod a;\nuse crate::a::f;\nuse other::g;\n", "src/a.rs": "pub fn f() {}\n",
		"Sources/App/main.swift": "import Lib\n", "Sources/Lib/lib.swift": "public let x = 1\n",
		"lib/main.dart": "import 'package:app/b.dart';\n", "lib/b.dart": "const b = 1;\n", "src/main.c": "#include \"b.h\"\n", "include/b.h": "int b;\n",
		"app/A.cs": "using App.Lib;\nnamespace App;\n", "lib/B.cs": "namespace App.Lib;\nclass B {}\n",
	}
	rules, readings := conventions.Default(), snapshottest.Readings(f)
	f.Fuzz(func(t *testing.T, content string) {
		files := maps.Clone(importingFiles)
		for _, name := range []string{"tsconfig.json", "base.json", "package.json", "packages/pkg/package.json", "go.mod", "Cargo.toml", "Package.swift", "pubspec.yaml", "CMakeLists.txt"} {
			files[name] = content
		}
		checkLinksStayInCode(t, importingFiles, snapshot.Build(snapshottest.Files(nil, files), rules, readings).Now.Links.List, content)
	})
}

// checkLinksStayInCode fails when a link does not run from a line of one of the code files to code files alone, or
// when a link to a file reaches more than that file: no text of a file becomes a file or a line.
func checkLinksStayInCode(t *testing.T, code map[string]string, links []snapshot.Link, input string) {
	t.Helper()
	for _, l := range links {
		notCode := slices.ContainsFunc(l.Files, func(p string) bool { _, isCode := code[p]; return !isCode })
		if l.Line < 1 || l.Line > snapshottest.LineCount(code[l.From]) || len(l.Files) == 0 || notCode || !l.Folder && !slices.Equal(l.Files, []string{l.To}) {
			t.Fatalf("Build(%q) links %+v: not from a line of a code file to tracked code", input, l)
		}
	}
}
