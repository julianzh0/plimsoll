package gitrepo

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestExcludingNamesAFolderWithoutContentOnce(t *testing.T) {
	missing := []string{"data/x/a.bin", "data/x/b.bin", "src/c.ts", "gone/old.ts"}
	tracked := []string{"data/x/a.bin", "data/x/b.bin", "src/c.ts", "src/d.ts"}
	want := []string{"--", ".", ":(exclude)data", ":(exclude)gone", ":(exclude)src/c.ts"}
	if got, dropped := excluding(missing, tracked); !slices.Equal(got, want) || dropped != nil {
		t.Errorf("excluding(%q, %q) = %q, %q dropped; want %q, none", missing, tracked, got, dropped, want)
	}
	if got, _ := excluding(nil, tracked); got != nil {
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
	spec, dropped := excluding(missing, tracked)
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
