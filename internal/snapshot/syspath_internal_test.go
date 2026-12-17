package snapshot

import (
	"path"
	"testing"
)

// FuzzRootOf evaluates any text as a root expression: it never panics, and a folder it gives lies in the repository.
func FuzzRootOf(f *testing.F) {
	for _, seed := range []string{
		`str(Path(__file__).resolve().parents[1] / "lib")`, `os.path.join(os.path.dirname(__file__), "..", "lib")`,
		`pathlib.Path(__file__).parent.parent / 'lib'`, `Path(__file__).parents[99]`, `os.environ['LIB']`, `(((`, `__file__.parents[`,
	} {
		f.Add("a/b/c.py", seed)
	}
	f.Fuzz(func(t *testing.T, file, expression string) {
		folder, known := rootOf(path.Clean("x/"+file), expression)
		if known && (leaves(folder) || path.IsAbs(folder) || folder != path.Clean(folder)) {
			t.Errorf("rootOf(%q, %q) = %q, want a folder in the repository", file, expression, folder)
		}
	})
}
