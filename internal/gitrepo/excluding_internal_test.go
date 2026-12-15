package gitrepo

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
)

func TestExcludingNamesAFolderWithoutContentOnce(t *testing.T) {
	missing := []string{"data/x/a.bin", "data/x/b.bin", "src/c.ts", "gone/old.ts"}
	tracked := []string{"data/x/a.bin", "data/x/b.bin", "src/c.ts", "src/d.ts"}
	want := []string{"--", ".", ":(exclude)data", ":(exclude)gone", ":(exclude)src/c.ts"}
	if got, dropped := excluding(missing, tracked, 0); !slices.Equal(got, want) || dropped != nil {
		t.Errorf("excluding(%q, %q) = %q, %q dropped; want %q, none", missing, tracked, got, dropped, want)
	}
	if got, _ := excluding(nil, tracked, 0); got != nil {
		t.Errorf("excluding(nothing missing) = %q, want nil", got)
	}
}

// Thousands of missing paths scattered among files with content: the pathspec stays within its byte budget by
// widening entries to their folders, every missing path stays excluded, and the files with content a widened entry
// covers are named, while a folder no entry reaches keeps its files.
func TestExcludingStaysWithinItsBudgetAndNamesWhatWideningDrops(t *testing.T) {
	var missing, tracked, kept []string
	for i := range 3000 {
		folder := fmt.Sprintf("pkg/module%04d/internal", i)
		missing = append(missing, folder+"/a_file_whose_old_content_the_partial_clone_lacks.go")
		kept = append(kept, folder+"/kept.go")
	}
	tracked = slices.Concat(missing, kept, []string{"src/main.go"})
	spec, dropped := excluding(missing, tracked, pathspecBytes)
	size := 0
	for _, arg := range spec {
		size += len(arg) + 1
	}
	if size > pathspecBytes {
		t.Errorf("excluding(3000 scattered paths) = %d bytes, want at most %d", size, pathspecBytes)
	}
	for _, p := range missing {
		if !slices.ContainsFunc(spec, func(arg string) bool {
			entry, isEntry := strings.CutPrefix(arg, ":(exclude)")
			return isEntry && (p == entry || strings.HasPrefix(p, entry+"/"))
		}) {
			t.Fatalf("excluding(3000 scattered paths) = %q, leaves %s in", spec, p)
		}
	}
	slices.Sort(kept)
	if !slices.Equal(dropped, kept) {
		t.Errorf("excluding(3000 scattered paths) drops %d files, want the %d kept.go files and not src/main.go", len(dropped), len(kept))
	}
}

// The full pathspec is tried first, as a system takes far more than the budget; only when starting git fails because
// the command line is too long (as a fork/exec reports it) is it widened to the budget, and the dropped files named.
func TestChangesWidenThePathspecOnlyWhenTheSystemRefusesIt(t *testing.T) {
	var missing, tracked []string
	for i := range 3000 {
		missing = append(missing, fmt.Sprintf("pkg/module%04d/internal/a_file_whose_old_content_the_clone_lacks.go", i))
		tracked = append(tracked, missing[i], fmt.Sprintf("pkg/module%04d/internal/kept.go", i))
	}
	for _, limit := range []int{1 << 30, pathspecBytes * 2} {
		var calls int
		run := func(_ []byte, args ...string) ([]byte, error) {
			calls++
			size := 0
			for _, arg := range args {
				size += len(arg) + 1
			}
			if size > limit {
				return nil, &os.PathError{Op: "fork/exec", Path: "/usr/bin/git", Err: syscall.E2BIG}
			}
			return nil, nil
		}
		_, exclude, dropped, err := changesWithin(run, "base", missing, tracked)
		widened := limit < 1<<30
		if err != nil || (len(dropped) == 3000) != widened || (len(exclude) == len(missing)+2) == widened || calls != map[bool]int{false: 1, true: 2}[widened] {
			t.Errorf("changesWithin(limit %d) = %d excludes, %d dropped, %d calls, %v; want the full spec in one call, or the widened one after a refusal",
				limit, len(exclude), len(dropped), calls, err)
		}
	}
	other := func([]byte, ...string) ([]byte, error) { return nil, errors.New("git: fatal") }
	if _, _, _, err := changesWithin(other, "base", missing, tracked); err == nil {
		t.Errorf("changesWithin(another failure) = nil error, want it returned")
	}
}
