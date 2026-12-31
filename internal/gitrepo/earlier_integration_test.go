//go:build integration

package gitrepo

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/julianzh0/plimsoll/internal/gitrepo/gitrepotest"
)

// after is the time the given days after the start, to the second, as git keeps it.
func after(start time.Time, days float64) time.Time {
	return start.Add(time.Duration(days * 24 * float64(time.Hour))).Round(time.Second)
}

// at is a commit made the given days after the start whose src/a.ts holds its own name; the author date is another.
func at(start time.Time, days float64, name string) gitrepotest.Commit {
	return gitrepotest.Commit{Message: name, At: after(start, days), Files: map[string]string{"src/a.ts": name + "\n"}}
}

func TestIntegrationReadFindsTheCommitGrowthIsMeasuredFrom(t *testing.T) {
	spring, first := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC), time.Date(1970, 1, 3, 0, 0, 0, 0, time.UTC)
	type made struct {
		days float64
		name string
	}
	const second = 1.0 / 86400
	for _, tc := range []struct {
		name    string
		start   time.Time
		commits []made
		own     string // the head's own file
		want    string // the commit found, by the content src/a.ts had there
	}{
		{"exactly old enough", spring, []made{{0, "v0"}, {1, "v1"}, {15, "head"}}, "", "v1"},
		{"a second too young", spring, []made{{0, "v0"}, {1 + second, "v1"}, {15, "head"}}, "", "v0"},
		{"several commits a day", spring, []made{{0, "v0"}, {1, "v1"}, {1.2, "v2"}, {1.4, "v3"}, {15.3, "head"}}, "", "v2"},
		{"a long stretch without commits", spring, []made{{0, "v0"}, {60, "head"}}, "", "v0"},
		{"dates out of order: the first one back, not the newest", spring, []made{{0, "v0"}, {1.5, "v1"}, {20, "v2"}, {0.5, "v3"}, {16, "head"}}, "", "v3"},
		{"none old enough", spring, []made{{2, "v0"}, {15, "head"}}, "", ""},
		{"a window of the repository's own", spring, []made{{0, "v0"}, {1, "v1"}, {4, "head"}}, "[limits]\ngrowth_days = 3\n", "v1"},
		{"a window that reaches before 1970", spring, []made{{0, "v0"}, {15, "head"}}, "[limits]\ngrowth_days = 99999999\n", ""},
		{"the longest window", spring, []made{{0, "v0"}, {15, "head"}}, "[limits]\ngrowth_days = 9007199254740992\n", ""},
		{"a cut-off in the first days of 1970", first, []made{{0, "v0"}, {1, "v1"}, {3, "v2"}, {16, "head"}}, "", "v1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := gitrepotest.New(t)
			for i, m := range tc.commits {
				c := at(tc.start, m.days, m.name)
				if i == len(tc.commits)-1 && tc.own != "" {
					c.Files[".plimsoll.toml"] = tc.own
				}
				repo.Commit(c)
			}
			source, err := read(t, repo.Dir, "HEAD")
			if err != nil {
				t.Fatal(err)
			}
			got := source.Earlier
			if tc.want == "" {
				if got.Time != 0 || got.Unread || got.Files != nil {
					t.Fatalf("Read(%s).Earlier = %+v, want none", tc.name, got)
				}
				return
			}
			date := after(tc.start, tc.commits[slices.IndexFunc(tc.commits, func(m made) bool { return m.name == tc.want })].days).Unix()
			if content(got.Files, "src/a.ts") != tc.want+"\n" || got.Time != date || got.HoldsBase {
				t.Errorf("Read(%s).Earlier = %+v, want the commit %s of %d, without the base", tc.name, got, tc.want, date)
			}
		})
	}
}

// The commit is looked for on the head's own line: a commit of a merged branch is no size this line ever had.
func TestIntegrationReadLooksForTheEarlierCommitAlongFirstParents(t *testing.T) {
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	repo := gitrepotest.New(t, at(start, 0, "v0"), at(start, 0.5, "v1"))
	repo.Git("switch", "-q", "-c", "side", "HEAD~1")
	side := repo.Commit(gitrepotest.Commit{Message: "side", At: after(start, 1), Files: map[string]string{"src/side.ts": "side\n"}})
	repo.Git("switch", "-q", "main")
	repo.Commit(at(start, 14, "v2"))
	repo.Git("merge", "-q", "--no-ff", "-m", "merge", "side")
	repo.Commit(at(start, 16, "head"))
	for base, holds := range map[string]bool{"HEAD~4": true, "HEAD~3": true, "HEAD~2": false, side: false} {
		source, err := read(t, repo.Dir, base)
		if err != nil {
			t.Fatal(err)
		}
		if got := source.Earlier; content(got.Files, "src/a.ts") != "v1\n" || content(got.Files, "src/side.ts") != "<absent>" || got.HoldsBase != holds {
			t.Errorf("Read(base %s).Earlier = %+v, want v1 without the side branch's file, holding the base: %v", base, got, holds)
		}
	}
}

func TestIntegrationReadReadsOfTheEarlierCommitOnlyTheCountedFilesThatDiffer(t *testing.T) {
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	files := func(mark string) map[string]string {
		return map[string]string{
			"src/a.ts": "a " + mark + "\n", "src/same.ts": "same\n", "tool": "#!/bin/sh\necho " + mark + "\n", "src/a.test.ts": mark + "\n", "tests/tool": "#!/bin/sh\necho " + mark + "\n",
			"src/a.d.ts": mark + "\n", "src/View.Designer.cs": "class " + mark + " {}\n", "package.json": `{"name": "` + mark + `"}`, "package-lock.json": `{"name": "` + mark + `"}`, "go.mod": "module " + mark + "\n",
			".env.example": mark + "=1\n", ".plimsoll.toml": "# " + mark + "\n", "LICENSE": mark + "\n", "README.md": mark + "\n", "compose.yml": "# " + mark + "\n",
		}
	}
	then := files("A")
	then["src/gone.ts"], then["src/old.ts"], then["tests/moved.ts"] = "gone\n", "1\n2\n3\n", "4\n5\n6\n"
	now := files("B")
	now["src/new.ts"], now["src/moved.ts"] = "1\n2\n3\n", "4\n5\n6\n"
	repo := gitrepotest.New(t, gitrepotest.Commit{Message: "then", At: start, Files: then},
		gitrepotest.Commit{Message: "now", At: after(start, 20), Files: now, Remove: []string{"src/gone.ts", "src/old.ts", "tests/moved.ts"}})
	before := gitrepotest.Fingerprint(t, repo.Dir)
	source, err := read(t, repo.Dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	var withContent []string
	for _, entry := range source.Earlier.Files {
		if entry.Content != nil {
			withContent = append(withContent, entry.Path)
		}
	}
	if want := []string{"src/a.ts", "src/gone.ts", "src/old.ts", "tool"}; !slices.Equal(withContent, want) || len(source.Earlier.Files) != len(then) {
		t.Errorf("Read().Earlier holds the content of %q of %d files, want of %q of %d", withContent, len(source.Earlier.Files), want, len(then))
	}
	renamed := map[string]string{}
	for _, c := range source.Earlier.Changes {
		if c.From != "" {
			renamed[c.Path] = c.From
		}
	}
	if renamed["src/new.ts"] != "src/old.ts" {
		t.Errorf("Read().Earlier renames = %v, want src/new.ts from src/old.ts", renamed)
	}
	if gitrepotest.Fingerprint(t, repo.Dir) != before {
		t.Error("Read of the earlier commit changed the repository folder")
	}
}

// A partial clone would fetch the earlier commit's content on demand; the read leaves it out and says so.
func TestIntegrationReadOfTheEarlierCommitFetchesNothing(t *testing.T) {
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	origin := gitrepotest.New(t, at(start, 0, "v0"), at(start, 20, "head"))
	origin.Git("config", "uploadpack.allowFilter", "true")
	clone := filepath.Join(t.TempDir(), "clone")
	origin.Git("clone", "-q", "--filter=blob:none", "file://"+origin.Dir, clone)
	before := gitrepotest.Fingerprint(t, clone)
	source, err := read(t, clone, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if got := source.Earlier; got.Time != start.Unix() || len(got.Files) != 1 || got.Files[0].Content != nil || len(got.Changes) != 1 {
		t.Errorf("Read(partial clone).Earlier = %+v, want the commit found, src/a.ts changed and its content lacking", got)
	}
	if gitrepotest.Fingerprint(t, clone) != before {
		t.Error("Read of the earlier commit changed the clone")
	}
}
