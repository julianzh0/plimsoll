//go:build integration

package gitrepo

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/gitrepo/gitrepotest"
	"github.com/julianzh0/plimsoll/internal/snapshot"
)

func TestIntegrationReadLeavesTheRepositoryUnchanged(t *testing.T) {
	cases := map[string]func(repo *gitrepotest.Repo){
		"a stale index entry": func(repo *gitrepotest.Repo) {
			later := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
			if err := os.Chtimes(filepath.Join(repo.Dir, "a.ts"), later, later); err != nil {
				t.Fatal(err)
			}
		},
		"a file monitor in the configuration": func(repo *gitrepotest.Repo) { repo.Git("config", "core.fsmonitor", "true") },
		"a clean filter that writes": func(repo *gitrepotest.Repo) {
			repo.Commit(gitrepotest.Commit{Message: "filtered", Files: map[string]string{".gitattributes": "*.dat filter=x\n", "a.dat": "one\n"}})
			repo.Git("config", "filter.x.clean", "touch .git/WRITTEN_BY_FILTER; cat")
			repo.Write("a.dat", "two\n")
		},
		"staged and unstaged changes": func(repo *gitrepotest.Repo) {
			repo.Write("a.ts", "changed\n")
			repo.Git("add", "a.ts")
			repo.Write("b.ts", "unstaged\n")
		},
	}
	for name, prepare := range cases {
		t.Run(name, func(t *testing.T) {
			repo := gitrepotest.New(t, gitrepotest.Commit{Message: "base", Files: map[string]string{"a.ts": "a\n", "b.ts": "b\n", ".plimsoll.toml": "[defaults]\nbase = \"main\"\n"}})
			prepare(repo)
			before := gitrepotest.Fingerprint(t, repo.Dir)
			for _, base := range []string{"HEAD", ""} {
				if _, err := read(t, repo.Dir, base); err != nil {
					t.Fatalf("Read(%q) = %v", base, err)
				}
			}
			if got := gitrepotest.Fingerprint(t, repo.Dir); got != before {
				t.Errorf("Read changed the repository folder")
			}
			if _, err := os.Stat(filepath.Join(repo.Dir, ".git", "fsmonitor--daemon")); err == nil {
				t.Errorf("Read started a file monitor daemon")
			}
		})
	}
}

func TestIntegrationReadParsesTheHistory(t *testing.T) {
	repo := gitrepotest.New(t)
	base := repo.Commit(gitrepotest.Commit{Message: "base", Files: map[string]string{"docs/a b.md": "a\n"}})
	repo.Commit(gitrepotest.Commit{Message: "umlaut", Files: map[string]string{"src/grüße.ts": "a\nb\n"}})
	// A name with a line break cannot exist in a Windows working tree, so this commit is made in the index alone and
	// the file is kept out of the working tree.
	file := filepath.Join(t.TempDir(), "blob")
	if err := os.WriteFile(file, []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	blob := repo.Git("hash-object", "-w", file)
	repo.Git("config", "core.protectNTFS", "false") // Git for Windows refuses the name in the index otherwise
	repo.Git("update-index", "--add", "--cacheinfo", "100644,"+blob+",src/line\nbreak.ts")
	repo.Git("commit", "-q", "-m", "newline")
	repo.Git("update-index", "--skip-worktree", "src/line\nbreak.ts")
	repo.Git("mv", "src/grüße.ts", "src/moved.ts")
	repo.Commit(gitrepotest.Commit{Message: "rename"})
	repo.Commit(gitrepotest.Commit{Message: "binary", Files: map[string]string{"logo.bin": "BIN\x00"}})
	repo.Git("switch", "-q", "-c", "side")
	repo.Commit(gitrepotest.Commit{Message: "side", Files: map[string]string{"side.ts": "s\n"}})
	repo.Git("switch", "-q", "main")
	repo.Git("merge", "-q", "--no-ff", "-m", "merge", "side")

	src, err := read(t, repo.Dir, base)
	if err != nil {
		t.Fatalf("Read = %v", err)
	}
	var got [][]snapshot.FileChange
	for _, commit := range src.Commits {
		got = append(got, commit.Files)
	}
	want := [][]snapshot.FileChange{
		{{Path: "side.ts", Added: 1}},
		{{Path: "logo.bin"}},
		{{Path: "src/moved.ts", From: "src/grüße.ts"}},
		{{Path: "src/line\nbreak.ts", Added: 1}},
		{{Path: "src/grüße.ts", Added: 2}},
		{{Path: "docs/a b.md", Added: 1}},
	}
	if fmt.Sprintf("%#v", got) != fmt.Sprintf("%#v", want) {
		t.Errorf("Read.Commits files = %+v, want %+v", got, want)
	}
	if len(src.Since) != 6 || src.Since[len(src.Since)-1] == base {
		t.Errorf("Read.Since = %v, want the six commits after the base, newest first", src.Since)
	}
	if src.Commits[len(src.Commits)-1].ID != base {
		t.Errorf("Read.Commits ends with %s, want the base commit %s", src.Commits[len(src.Commits)-1].ID, base)
	}
}

func TestIntegrationReadIsTheSameEverywhere(t *testing.T) {
	repo := gitrepotest.New(t,
		gitrepotest.Commit{Message: "base", Files: map[string]string{"a.ts": "a\n"}},
		gitrepotest.Commit{Message: "second", Files: map[string]string{"b.ts": "b\n"}},
	)
	first, err := read(t, repo.Dir, "HEAD~1")
	if err != nil {
		t.Fatalf("Read = %v", err)
	}
	if second, _ := read(t, repo.Dir, "HEAD~1"); fmt.Sprintf("%#v", first) != fmt.Sprintf("%#v", second) {
		t.Errorf("two reads differ: %+v and %+v", first, second)
	}
	clone := filepath.Join(t.TempDir(), "clone")
	repo.Git("clone", "-q", repo.Dir, clone)
	if fromClone, _ := read(t, clone, "HEAD~1"); fmt.Sprintf("%#v", first) != fmt.Sprintf("%#v", fromClone) {
		t.Errorf("a clone reads %+v, want %+v", fromClone, first)
	}
	other := gitrepotest.New(t, gitrepotest.Commit{Message: "other", Files: map[string]string{"x.ts": "x\n"}})
	redirected := NewReader(append(os.Environ(), "GIT_DIR="+filepath.Join(other.Dir, ".git")))
	got, err := redirected.Read(context.Background(), repo.Dir, "HEAD~1", snapshot.WantsOf(conventions.Default()))
	if err != nil || fmt.Sprintf("%#v", got) != fmt.Sprintf("%#v", first) {
		t.Errorf("a reader with GIT_DIR set reads %+v, %v; want the named repository", got, err)
	}
}

func TestIntegrationKeptHistoryEqualsAFreshRead(t *testing.T) {
	repo := gitrepotest.New(t, gitrepotest.Commit{Message: "base", Files: map[string]string{"a.ts": "a\n"}})
	reader := NewReader(os.Environ())
	wants := snapshot.WantsOf(conventions.Default())
	first, err := reader.Read(context.Background(), repo.Dir, "HEAD", wants)
	if err != nil {
		t.Fatalf("Read = %v", err)
	}
	kept, _ := reader.Read(context.Background(), repo.Dir, "HEAD", wants)
	fresh, _ := NewReader(os.Environ()).Read(context.Background(), repo.Dir, "HEAD", wants)
	if fmt.Sprintf("%#v", kept) != fmt.Sprintf("%#v", first) || fmt.Sprintf("%#v", kept) != fmt.Sprintf("%#v", fresh) {
		t.Errorf("a kept history reads %+v, want %+v", kept, fresh)
	}
	next := repo.Commit(gitrepotest.Commit{Message: "next", Files: map[string]string{"b.ts": "b\n"}})
	after, _ := reader.Read(context.Background(), repo.Dir, "HEAD", wants)
	if len(after.Commits) != 2 || after.Commits[0].ID != next {
		t.Errorf("after a new commit the reader keeps %d commits, newest %v; want 2, %s", len(after.Commits), after.Commits, next)
	}

	// Whatever the reader keeps, after each step a question reads as a fresh reader does.
	same := func(step string) { t.Helper(); readsAsFresh(t, reader, repo.Dir, "HEAD~1", step) }
	repo.Git("mv", "b.ts", "c.ts")
	repo.Commit(gitrepotest.Commit{Message: "rename"})
	same("a rename")
	repo.Git("commit", "-q", "--amend", "-m", "rename, amended")
	same("an amend")
	repo.Git("switch", "-q", "-c", "side", "HEAD~1")
	repo.Commit(gitrepotest.Commit{Message: "side", Files: map[string]string{"s.ts": "s\n"}})
	same("a branch switch")
	repo.Git("rebase", "-q", "main")
	same("a rebase")
	repo.Git("switch", "-q", "main")
	repo.Git("merge", "-q", "--no-ff", "-m", "merge", "side")
	same("a merge")
}

// readsAsFresh fails the test unless the reader's history of a repository equals a fresh reader's, and returns it.
func readsAsFresh(t *testing.T, reader *Reader, dir, base, step string) snapshot.Source {
	t.Helper()
	wants := snapshot.WantsOf(conventions.Default())
	kept, err := reader.Read(context.Background(), dir, base, wants)
	if err != nil {
		t.Fatalf("%s: Read = %v", step, err)
	}
	fresh, err := NewReader(os.Environ()).Read(context.Background(), dir, base, wants)
	if err != nil {
		t.Fatalf("%s: fresh Read = %v", step, err)
	}
	if fmt.Sprintf("%#v", kept.Commits) != fmt.Sprintf("%#v", fresh.Commits) || fmt.Sprintf("%#v", kept.Names) != fmt.Sprintf("%#v", fresh.Names) {
		t.Errorf("%s: kept history %+v, want the fresh read's %+v", step, kept.Commits, fresh.Commits)
	}
	return kept
}

// A partial clone reads with excluded paths. A side commit whose change main also made is read with its files by a
// walk as by a read of that commit alone, so a reader that saw the head before the merge reads as a fresh one.
func TestIntegrationAPartialCloneKeepsWhatAFreshReadReads(t *testing.T) {
	big := strings.Repeat("x\n", 20000) // 40 kB, over the clone's limit
	origin := gitrepotest.New(t,
		gitrepotest.Commit{Message: "base", Files: map[string]string{"src/a.ts": "a\n", "data/big.txt": big}},
		gitrepotest.Commit{Message: "grow", Files: map[string]string{"data/big.txt": big + "y\n"}},
	)
	origin.Git("switch", "-q", "-c", "side")
	origin.Commit(gitrepotest.Commit{Message: "side", Files: map[string]string{"src/a.ts": "a\nb\n"}})
	origin.Git("switch", "-q", "main")
	origin.Commit(gitrepotest.Commit{Message: "main", Files: map[string]string{"src/a.ts": "a\nb\n"}})
	origin.Git("config", "uploadpack.allowFilter", "true")
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.CommandContext(t.Context(), "git", "clone", "-q", "-c", "core.autocrlf=false", "--filter=blob:limit=10k", "file://"+origin.Dir, clone).CombinedOutput(); err != nil {
		t.Fatalf("partial clone: %v: %s", err, out)
	}
	reader := NewReader(os.Environ())
	readsAsFresh(t, reader, clone, "HEAD~1", "before the merge")
	git := func(args ...string) {
		if out, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", clone, "-c", "user.name=S", "-c", "user.email=s@example.test"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("fetch", "-q", "origin", "side")
	git("merge", "-q", "--no-ff", "-m", "merge", "FETCH_HEAD")
	kept := readsAsFresh(t, reader, clone, "HEAD~1", "after the merge")
	changed := 0
	for _, c := range kept.Commits {
		for _, f := range c.Files {
			if f.Path == "src/a.ts" {
				changed++
			}
		}
	}
	if changed != 3 {
		t.Errorf("after the merge: %d commits read with their change to src/a.ts, want 3 (base, side, main)", changed)
	}
}

// A shallow clone deepened: its old boundary commit gains a parent, and the reader reads it again.
func TestIntegrationADeepenedCloneReadsAsAFreshReadDoes(t *testing.T) {
	origin := gitrepotest.New(t,
		gitrepotest.Commit{Message: "one", Files: map[string]string{"a.ts": "a\n"}},
		gitrepotest.Commit{Message: "two", Files: map[string]string{"a.ts": "a\nb\n"}},
		gitrepotest.Commit{Message: "three", Files: map[string]string{"a.ts": "a\nb\nc\n"}},
	)
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.CommandContext(t.Context(), "git", "clone", "-q", "-c", "core.autocrlf=false", "--depth", "1", "file://"+origin.Dir, clone).CombinedOutput(); err != nil {
		t.Fatalf("shallow clone: %v: %s", err, out)
	}
	reader := NewReader(os.Environ())
	wants := snapshot.WantsOf(conventions.Default())
	if _, err := reader.Read(context.Background(), clone, "HEAD", wants); err != nil {
		t.Fatalf("Read = %v", err)
	}
	if out, err := exec.CommandContext(t.Context(), "git", "-C", clone, "fetch", "-q", "--deepen", "2").CombinedOutput(); err != nil {
		t.Fatalf("deepen: %v: %s", err, out)
	}
	if kept := readsAsFresh(t, reader, clone, "HEAD", "after deepening"); len(kept.Commits) != 3 {
		t.Errorf("after deepening: %d commits, want three", len(kept.Commits))
	}
}

// The same in a linked worktree whose shared git folder lies under a path with a space: git names the shallow file by
// its absolute path there.
func TestIntegrationADeepenedWorktreeUnderASpaceReadsAsAFreshReadDoes(t *testing.T) {
	origin := gitrepotest.New(t,
		gitrepotest.Commit{Message: "one", Files: map[string]string{"a.ts": "a\n"}},
		gitrepotest.Commit{Message: "two", Files: map[string]string{"a.ts": "a\nb\n"}},
		gitrepotest.Commit{Message: "three", Files: map[string]string{"a.ts": "a\nb\nc\n"}},
	)
	clone := filepath.Join(t.TempDir(), "my repo", "clone")
	worktree := filepath.Join(filepath.Dir(clone), "linked tree")
	for _, args := range [][]string{
		{"clone", "-q", "-c", "core.autocrlf=false", "--depth", "1", "file://" + origin.Dir, clone},
		{"-C", clone, "worktree", "add", "-q", "--detach", worktree},
	} {
		if out, err := exec.CommandContext(t.Context(), "git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	reader := NewReader(os.Environ())
	if _, err := reader.Read(context.Background(), worktree, "HEAD", snapshot.WantsOf(conventions.Default())); err != nil {
		t.Fatalf("Read = %v", err)
	}
	if out, err := exec.CommandContext(t.Context(), "git", "-C", worktree, "fetch", "-q", "--deepen", "2").CombinedOutput(); err != nil {
		t.Fatalf("deepen: %v: %s", err, out)
	}
	if kept := readsAsFresh(t, reader, worktree, "HEAD", "after deepening"); len(kept.Commits) != 3 {
		t.Errorf("after deepening: %d commits, want three", len(kept.Commits))
	}
}

// Questions may be answered at the same time; they share one reader and its kept histories.
func TestIntegrationReadsAtTheSameTimeShareOneReader(t *testing.T) {
	repo := gitrepotest.New(t, gitrepotest.Commit{Message: "base", Files: map[string]string{"a.ts": "a\n"}})
	reader := NewReader(os.Environ())
	wants := snapshot.WantsOf(conventions.Default())
	fresh, err := NewReader(os.Environ()).Read(context.Background(), repo.Dir, "HEAD", wants)
	if err != nil {
		t.Fatalf("Read = %v", err)
	}
	var wg sync.WaitGroup
	sources := make([]snapshot.Source, 4)
	for i := range sources {
		wg.Go(func() { sources[i], _ = reader.Read(context.Background(), repo.Dir, "HEAD", wants) })
	}
	wg.Wait()
	for i, source := range sources {
		if fmt.Sprintf("%#v", source) != fmt.Sprintf("%#v", fresh) {
			t.Errorf("read %d at the same time = %+v, want %+v", i, source, fresh)
		}
	}
}

func TestIntegrationReadIgnoresCommitSignatures(t *testing.T) {
	repo := gitrepotest.New(t)
	key := filepath.Join(t.TempDir(), "key")
	if output, err := exec.CommandContext(t.Context(), "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key).CombinedOutput(); err != nil {
		t.Fatalf("ssh-keygen: %v\n%s", err, output)
	}
	repo.Git("config", "gpg.format", "ssh")
	repo.Git("config", "user.signingkey", key)
	repo.Git("config", "commit.gpgsign", "true")
	repo.Git("config", "log.showSignature", "true")
	repo.Commit(gitrepotest.Commit{Message: "base", Files: map[string]string{"a.ts": "a\n"}})
	repo.Commit(gitrepotest.Commit{Message: "signed", Files: map[string]string{"b.ts": "b\n"}})
	src, err := read(t, repo.Dir, "HEAD~1")
	if err != nil || len(src.Commits) != 2 {
		t.Fatalf("Read of signed commits = %d commits, %v; want 2 and no refusal", len(src.Commits), err)
	}
}

// A partial clone lacks the content of old commits and would fetch it from its remote on demand; a read must not.
func TestIntegrationReadFetchesNothingFromARemote(t *testing.T) {
	origin := gitrepotest.New(t,
		gitrepotest.Commit{Message: "base", Files: map[string]string{"src/a.ts": "old\n"}},
		gitrepotest.Commit{Message: "change", Files: map[string]string{"src/a.ts": "new\n"}},
	)
	origin.Git("config", "uploadpack.allowFilter", "true")
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.CommandContext(t.Context(), "git", "clone", "-q", "--filter=blob:none", "file://"+origin.Dir, clone).CombinedOutput(); err != nil {
		t.Fatalf("partial clone: %v: %s", err, out)
	}
	objects := func() string {
		out, err := exec.CommandContext(t.Context(), "git", "-C", clone, "count-objects", "-v").Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	before := objects()
	_, _ = read(t, clone, "HEAD~1") // the old content is missing; whether the read refuses or reads around it, it fetches nothing
	if after := objects(); after != before {
		t.Errorf("Read fetched objects from the remote:\nbefore %s\nafter %s", before, after)
	}
}

func TestIntegrationAPartialCloneIsReadAroundItsMissingContent(t *testing.T) {
	big := func(fill string) string { return strings.Repeat(fill+"\n", 20000) } // 40 kB, over the clone's limit
	origin := gitrepotest.New(t,
		gitrepotest.Commit{Message: "base", Files: map[string]string{"src/a.ts": "a\n", "data/big.txt": big("1"), "package.json": `{"dependencies": {"x": "1"}}`}},
		gitrepotest.Commit{Message: "grow", Files: map[string]string{"src/a.ts": "a\nb\n", "data/big.txt": big("2")}},
		gitrepotest.Commit{Message: "only the big file", Files: map[string]string{"data/big.txt": big("4")}},
		gitrepotest.Commit{Message: "change", Files: map[string]string{"src/a.ts": "a\nb\nc\n", "src/b.ts": "b\n", "data/big.txt": big("3")}},
	)
	origin.Git("config", "uploadpack.allowFilter", "true")
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.CommandContext(t.Context(), "git", "clone", "-q", "-c", "core.autocrlf=false", "--filter=blob:limit=10k", "file://"+origin.Dir, clone).CombinedOutput(); err != nil {
		t.Fatalf("partial clone: %v: %s", err, out)
	}
	partial, err := read(t, clone, "HEAD~3")
	if err != nil {
		t.Fatalf("Read(partial clone) = %v, want an answer", err)
	}
	if want := []string{"data/big.txt"}; !slices.Equal(partial.Missing, want) {
		t.Errorf("Read(partial clone).Missing = %q, want %q", partial.Missing, want)
	}
	full, err := read(t, origin.Dir, "HEAD~3")
	if err != nil {
		t.Fatal(err)
	}
	without := func(source snapshot.Source) ([]snapshot.Commit, []snapshot.Change) {
		var commits []snapshot.Commit
		for _, c := range source.Commits {
			c.Files = slices.DeleteFunc(slices.Clone(c.Files), func(f snapshot.FileChange) bool { return f.Path == "data/big.txt" })
			if len(c.Files) == 0 {
				c.Files = nil // a commit that only changed the missing file stays, with no files
			}
			commits = append(commits, c)
		}
		return commits, slices.DeleteFunc(slices.Clone(source.Changes), func(c snapshot.Change) bool { return c.Path == "data/big.txt" })
	}
	fullCommits, fullChanges := without(full)
	// the missing file changed: it is listed, with no lines counted
	fullChanges = append(fullChanges, snapshot.Change{Path: "data/big.txt"})
	slices.SortFunc(fullChanges, func(a, b snapshot.Change) int { return strings.Compare(a.Path, b.Path) })
	if fmt.Sprintf("%#v", partial.Commits) != fmt.Sprintf("%#v", fullCommits) || !slices.Equal(partial.Changes, fullChanges) {
		t.Errorf("partial clone: commits %+v, changes %+v; want the full clone's without data/big.txt: %+v, %+v", partial.Commits, partial.Changes, fullCommits, fullChanges)
	}
	if fmt.Sprintf("%#v", partial.Now) != fmt.Sprintf("%#v", full.Now) {
		t.Errorf("partial clone: Now = %v, want the full clone's %v", paths(partial.Now), paths(full.Now))
	}
}

// A partial clone that lacks old content of files scattered among files with content needs a pathspec over its budget:
// it is widened to folders, and the files with content it then leaves out are named and still listed as changed.
func TestIntegrationAPartialCloneWithScatteredMissingContentNamesWhatItLeavesOut(t *testing.T) {
	big, base, now := strings.Repeat("x\n", 6000), map[string]string{}, map[string]string{} // 12 kB, over the clone's limit
	var kept []string
	for i := range 250 {
		folder := fmt.Sprintf("pkg/module%03d", i)
		base[folder+"/a_file_whose_old_content_the_clone_lacks.txt"], now[folder+"/a_file_whose_old_content_the_clone_lacks.txt"] = big, "small\n"
		base[folder+"/kept.go"] = "package m\n"
		kept = append(kept, folder+"/kept.go")
	}
	now["pkg/module000/kept.go"] = "package m\n\nvar x = 1\n"
	origin := gitrepotest.New(t, gitrepotest.Commit{Message: "base", Files: base}, gitrepotest.Commit{Message: "change", Files: now})
	origin.Git("config", "uploadpack.allowFilter", "true")
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.CommandContext(t.Context(), "git", "clone", "-q", "-c", "core.autocrlf=false", "--filter=blob:limit=10k", "file://"+origin.Dir, clone).CombinedOutput(); err != nil {
		t.Fatalf("partial clone: %v: %s", err, out)
	}
	source, err := read(t, clone, "HEAD~1")
	if err != nil {
		t.Fatalf("Read(partial clone, 250 scattered missing files) = %v, want an answer", err)
	}
	if len(source.Missing) != 250 || !slices.Equal(source.Dropped, kept) {
		t.Errorf("Read(partial clone).Missing = %d files, Dropped = %q; want 250 and the 250 kept.go files", len(source.Missing), source.Dropped)
	}
	if !slices.Contains(source.Changes, snapshot.Change{Path: "pkg/module000/kept.go"}) {
		t.Errorf("Read(partial clone).Changes = %+v, want pkg/module000/kept.go listed without lines", source.Changes)
	}
}

// Content that only merges bring in (a conflict resolved by hand) is looked for in a partial clone too: a base on such
// a merge is read around it, not refused.
func TestIntegrationAPartialCloneIsReadAroundContentOnlyAMergeBringsIn(t *testing.T) {
	big := func(fill string) string { return strings.Repeat(fill+"\n", 20000) } // 40 kB, over the clone's limit
	origin := gitrepotest.New(t, gitrepotest.Commit{Message: "base", Files: map[string]string{"src/a.ts": "a\n"}})
	mergeWithBigFile := func(branch, fill string) {
		origin.Git("switch", "-q", "-c", branch)
		origin.Commit(gitrepotest.Commit{Message: branch, Files: map[string]string{"src/" + branch + ".ts": "s\n"}})
		origin.Git("switch", "-q", "main")
		origin.Commit(gitrepotest.Commit{Message: "main " + branch, Files: map[string]string{"src/a.ts": "a\n" + branch + "\n"}})
		origin.Git("merge", "-q", "--no-ff", "--no-commit", branch)
		origin.Commit(gitrepotest.Commit{Message: "merge " + branch, Files: map[string]string{"data/big.txt": big(fill)}})
	}
	mergeWithBigFile("one", "1")
	mergeWithBigFile("two", "2")
	origin.Git("config", "uploadpack.allowFilter", "true")
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.CommandContext(t.Context(), "git", "clone", "-q", "-c", "core.autocrlf=false", "--filter=blob:limit=10k", "file://"+origin.Dir, clone).CombinedOutput(); err != nil {
		t.Fatalf("partial clone: %v: %s", err, out)
	}
	partial, err := read(t, clone, "HEAD^1")
	if err != nil {
		t.Fatalf("Read(partial clone, base holds content only a merge brought in) = %v, want an answer", err)
	}
	if want := []string{"data/big.txt"}; !slices.Equal(partial.Missing, want) {
		t.Errorf("Read(partial clone).Missing = %q, want %q", partial.Missing, want)
	}
}

// A partial clone can lack the old content of more files than one command line can name; the read goes on.
func TestIntegrationAPartialCloneMissingManyFilesIsRead(t *testing.T) {
	folder := "data/" + strings.Repeat("a-long-folder-name/", 4)
	old, now := map[string]string{"src/a.ts": "a\n"}, map[string]string{"src/a.ts": "a\nb\n"}
	for i := range 12000 { // 12,000 paths of about 100 bytes: over the 1 MiB a command line may hold
		path := fmt.Sprintf("%sfile-%05d-with-a-long-name.txt", folder, i)
		old[path], now[path] = "1\n", "2\n"
	}
	origin := gitrepotest.New(t, gitrepotest.Commit{Message: "base", Files: old}, gitrepotest.Commit{Message: "change", Files: now})
	origin.Git("config", "uploadpack.allowFilter", "true")
	clone := filepath.Join(t.TempDir(), "clone")
	if out, err := exec.CommandContext(t.Context(), "git", "clone", "-q", "--filter=blob:none", "file://"+origin.Dir, clone).CombinedOutput(); err != nil {
		t.Fatalf("partial clone: %v: %s", err, out)
	}
	source, err := read(t, clone, "HEAD~1")
	if err != nil {
		t.Fatalf("Read(partial clone missing 12,000 old contents) = %v, want an answer", err)
	}
	if len(source.Missing) < 12000 {
		t.Errorf("Read(partial clone missing 12,000 old contents) = %d missing, want the 12,000 named", len(source.Missing))
	}
}
