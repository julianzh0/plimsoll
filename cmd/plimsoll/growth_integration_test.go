//go:build integration

package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/julianzh0/plimsoll/internal/gitrepo/gitrepotest"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

// A repository's five weeks, each day asked against the commit of the day before: a folder that passes the folder limit
// is new that day and not before; one that was over it is still growing from the first day it is 300 lines and 30 %
// above its size 14 days earlier, until that earlier size has grown too; one that is big only with its subfolders gets a
// row and no mark. Some days have two commits and three have none, so 14 commits back is another commit than 14 days
// back, and every author date is another one than the committer date.
func TestIntegrationFoldersAreFollowedDayByDay(t *testing.T) {
	code := func(n int) string { return snapshottest.Lines(n) + strings.Repeat("// a comment\n\n", 60) }
	sizes := map[string]map[int]int{ // a folder's code lines from a day on
		"first/":  {0: 900, 2: 1450, 17: 1550, 18: 1700, 19: 1850, 20: 2000},
		"second/": {0: 1600, 18: 1800, 19: 2000, 20: 2200},
	}
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	repo := gitrepotest.New(t)
	head := repo.Commit(gitrepotest.Commit{Message: "start", At: start, Files: map[string]string{
		"first/a.ts": code(500), "first/b.ts": code(400), "second/a.ts": code(700), "second/b.ts": code(900), "third/a.ts": code(1400), "third/in/a.ts": code(150), "third/out/a.ts": code(250),
	}})
	fixed := map[string]int{"first/": 500, "second/": 700} // the lines of a.ts; b.ts holds the rest
	days := map[string][]string{}                          // each mark's changes, in the order of the days
	for day := 1; day <= 33; day++ {
		if day >= 9 && day <= 11 {
			continue
		}
		at, base := start.AddDate(0, 0, day), head
		files := map[string]string{"notes.md": fmt.Sprintf("day %d\n", day)}
		for folder, from := range sizes {
			if n, changes := from[day]; changes {
				files[folder+"b.ts"] = code(n - fixed[folder])
			}
		}
		if day == 12 { // a branch with a big folder, merged
			repo.Git("switch", "-q", "-c", "side")
			repo.Commit(gitrepotest.Commit{Message: "side", At: at.Add(-time.Hour), Files: map[string]string{"side/a.ts": code(3000)}})
			repo.Git("switch", "-q", "main")
			repo.Git("merge", "-q", "--no-ff", "-m", "merge", "side")
		}
		head = repo.Commit(gitrepotest.Commit{Message: "work", At: at, Files: files})
		responses, _ := exchange(t, call(1, "report", map[string]any{"repository": repo.Dir, "base": base}))
		report := result(t, responses[0])
		structured := as[map[string]any](t, report["structuredContent"])
		for _, list := range []string{"reportOnly", "standing", "resolved"} {
			for _, item := range as[[]any](t, structured[list]) {
				mark := as[map[string]any](t, item)
				if id := as[string](t, mark["id"]); strings.HasSuffix(id, "/") && id != "shape.folder-size:side/" { // a folder's
					days[id] = append(days[id], fmt.Sprintf("%s %d", mark["change"], day))
				}
			}
		}
		if row := "folder `third/`: 1,400 code lines in this folder; 400 in its subfolders (`out`, `in`); 1,800 together"; !strings.Contains(text(t, report), row) {
			t.Fatalf("report of day %d lacks %q:\n%s", day, row, text(t, report))
		}
		if day >= 22 && day <= 23 {
			head = repo.Commit(gitrepotest.Commit{Message: "evening", At: at.Add(8 * time.Hour), Files: map[string]string{"notes.md": "evening\n"}})
		}
	}
	standing := func(first, last int) []string {
		var list []string
		for day := first; day <= last; day++ {
			if day < 9 || day > 11 {
				list = append(list, fmt.Sprintf("standing %d", day))
			}
		}
		return list
	}
	want := map[string][]string{
		"shape.folder-size:first/":  append([]string{"new 17"}, standing(18, 33)...),
		"shape.folder-size:second/": standing(1, 33),
		"shape.growth:first/":       append([]string{"new 20"}, standing(21, 30)...), // on day 31 it had 1,550 lines 14 days earlier
		"shape.growth:second/":      append([]string{"new 20"}, standing(21, 31)...), // on day 32, 1,800, to the second
	}
	if !maps.EqualFunc(days, want, slices.Equal) {
		t.Errorf("the marks of 33 days = %v, want %v", days, want)
	}
}
