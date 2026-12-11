package snapshot_test

import (
	"maps"
	"slices"
	"strings"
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
	readings := snapshottest.Readings(f)
	f.Fuzz(func(t *testing.T, content string) {
		files := maps.Clone(importingFiles)
		for _, name := range []string{"tsconfig.json", "base.json", "package.json", "packages/pkg/package.json", "go.mod", "Cargo.toml", "Package.swift", "pubspec.yaml", "CMakeLists.txt"} {
			files[name] = content
		}
		for _, l := range snapshot.Build(snapshottest.Files(nil, files), conventions.Default(), readings).Now.Links.List {
			lines := strings.Count(importingFiles[l.From], "\n")
			reached := slices.ContainsFunc(l.Files, func(p string) bool { _, code := importingFiles[p]; return !code })
			if l.Line < 1 || l.Line > lines || len(l.Files) == 0 || reached || !l.Folder && !slices.Equal(l.Files, []string{l.To}) {
				t.Fatalf("Build(prefix files %q) links %+v: not from a line of a code file to tracked code", content, l)
			}
		}
	})
}
