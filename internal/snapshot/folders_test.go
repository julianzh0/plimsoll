package snapshot_test

import (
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
