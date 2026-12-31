// Package snapshottest builds a snapshot.Source from sample folders or from maps, for tests.
package snapshottest

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// Load reads dir/now and, when it exists, dir/base; without a base folder the base equals now.
func Load(t testing.TB, dir string) snapshot.Source {
	t.Helper()
	now := readTree(t, dir+"/now")
	base := now
	if _, err := os.Stat(dir + "/base"); err == nil {
		base = readTree(t, dir+"/base")
	}
	return Files(base, now)
}

// Files builds a source from two maps of path to content; a nil base equals an empty one.
// Every path whose content differs gets a Change with all lines of now added and all lines of the base removed.
func Files(base, now map[string]string) snapshot.Source {
	source := snapshot.Source{Before: entries(base), Now: entries(now)}
	paths := make([]string, 0, len(base)+len(now))
	for p := range base {
		paths = append(paths, p)
	}
	for p := range now {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	for _, p := range slices.Compact(paths) {
		before, inBase := base[p]
		after, inNow := now[p]
		if inBase && inNow && before == after {
			continue
		}
		source.Changes = append(source.Changes, snapshot.Change{Path: p, Added: LineCount(after), Removed: LineCount(before)})
	}
	return source
}

// Lacking is a source as a partial clone gives it: the base content of each changed path in lacking is not there, and
// every path in lacking or inHistory is missing, as one an older commit lacks is.
func Lacking(source snapshot.Source, lacking, inHistory []string) snapshot.Source {
	source.Before = without(source.Before, lacking)
	source.Missing = slices.Sorted(slices.Values(slices.Concat(lacking, inHistory)))
	return source
}

// Unreadable is a source whose paths could not be read in the working tree.
func Unreadable(source snapshot.Source, paths ...string) snapshot.Source {
	source.Now, source.Unreadable = without(source.Now, paths), paths
	return source
}

// without are the entries, those of the paths without their content.
func without(entries []snapshot.Entry, paths []string) []snapshot.Entry {
	entries = slices.Clone(entries)
	for i := range entries {
		if slices.Contains(paths, entries[i].Path) {
			entries[i].Content = nil
		}
	}
	return entries
}

// LackingEarlier is a source as a partial clone gives it that lacks the paths' content at the earlier commit.
func LackingEarlier(source snapshot.Source, paths ...string) snapshot.Source {
	source.Earlier.Files = without(source.Earlier.Files, paths)
	return source
}

// Since is the source with the given files at the commit growth is measured from, of 2026-03-01; the base is after it.
func Since(source snapshot.Source, files map[string]string, renames ...snapshot.Change) snapshot.Source {
	now := map[string]string{}
	for _, entry := range source.Now {
		now[entry.Path] = string(entry.Content)
	}
	then := Files(files, now)
	source.Earlier = snapshot.Earlier{Time: 1772366400, Files: then.Before, Changes: append(renames, then.Changes...)}
	return source
}

// Commit is a commit that adds one line to each path.
func Commit(id string, paths ...string) snapshot.Commit {
	commit := snapshot.Commit{ID: id}
	for _, p := range paths {
		commit.Files = append(commit.Files, snapshot.FileChange{Path: p, Added: 1})
	}
	return commit
}

// Lines returns n lines of text.
func Lines(n int) string {
	return strings.Repeat("line\n", n)
}

func entries(files map[string]string) []snapshot.Entry {
	list := make([]snapshot.Entry, 0, len(files))
	for p, content := range files {
		list = append(list, snapshot.Entry{Path: p, Content: []byte(content)})
	}
	slices.SortFunc(list, func(a, b snapshot.Entry) int { return strings.Compare(a.Path, b.Path) })
	return list
}

// LineCount is how many lines a content has: its last one counts without a line end.
func LineCount(content string) int {
	count := strings.Count(content, "\n")
	if content != "" && !strings.HasSuffix(content, "\n") {
		count++
	}
	return count
}

func readTree(t testing.TB, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	root := os.DirFS(dir)
	err := fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(root, name)
		files[name] = string(content)
		return err
	})
	if err != nil {
		t.Fatalf("reading sample %s: %v", dir, err)
	}
	return files
}
