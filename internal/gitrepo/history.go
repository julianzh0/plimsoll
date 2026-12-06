package gitrepo

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// logOptions are the options of every history command: fixed on the command line, so that a commit's record depends
// on nothing but the commit, the parents git reports for it, the excluded paths and the attributes git reads (see
// view). -M50% is git's rename similarity; renameLimit is git's rename-detection limit, the most candidates it compares
// in one commit, not a count of commits. --full-history keeps a walk with excluded paths from skipping a merged side
// branch, so a walk reads every commit as --no-walk reads it.
// renameLimit fixes git's rename-detection limit at git's own default, so that no user's diff.renameLimit changes an
// answer. git-config(1), diff.renameLimit: "If not set, the default value is currently 1000."
const renameLimit = "-l1000"

func logOptions() []string {
	return []string{"--no-merges", "--full-history", "--no-show-signature", "--root", "--numstat", "-z", "-M50%", renameLimit,
		"--diff-algorithm=myers", "--no-textconv", "--no-ext-diff", "--format=%x01%H"}
}

// repoHistory is what a reader keeps of one repository: the histories of its most recent heads and the reads in
// flight. A published history is never changed.
type repoHistory struct {
	view    string                 // the excluded paths, the shallow boundary and info/attributes the records were read under
	recent  []string               // the heads of the most recent published reads, newest first
	byHead  map[string]keptHistory // the published reads of the recent heads
	reading map[string]*readInFlight
}

// recordKey identifies a commit's record: its id and the parents git lists for it, space-separated (a shallow
// boundary has none), so a commit that gains a parent is read again.
func recordKey(id, parents string) string { return id + " " + parents }

// keptHistory is the history of one head: its non-merge commits, newest first, the record key of each, and the names
// their renamed paths have at the head, carried along every commit the head reaches, merges included.
type keptHistory struct {
	commits []snapshot.Commit
	keys    []string
	names   map[string]map[string]string
}

// readInFlight is one read of a head: ready when read is closed.
type readInFlight struct {
	read    chan struct{}
	history keptHistory
	err     error
}

// keptHeads is how many heads' records a reader keeps per repository, so that what it holds does not grow with the
// heads it was asked about (G-12). derived: one question reads two heads, the change's and its base's, so a question
// asked again reads neither again.
const keptHeads = 2

// history returns the non-merge history of a head, newest first, and the names its renamed paths have at the head. Commits
// already read under the same parents and view are taken from the kept records; only the others are read. One read
// of a head runs at a time: a question that comes while it runs waits for it, or until it is cancelled itself. A read
// publishes its head's complete record set only when it succeeds, under the reader's lock, into the records as they
// are then; a failed or cancelled read publishes nothing, and a waiting question then reads itself.
func (r *Reader) history(ctx context.Context, run runner, top, head string, exclude []string) (keptHistory, error) {
	for {
		view, err := historyView(run, top, exclude)
		if err != nil {
			return keptHistory{}, err
		}
		r.mu.Lock()
		repo := r.histories[top]
		if repo == nil || repo.view != view {
			repo = &repoHistory{view: view, byHead: map[string]keptHistory{}, reading: map[string]*readInFlight{}}
			r.histories[top] = repo
		}
		if kept, found := repo.byHead[head]; found {
			r.mu.Unlock()
			return kept, nil
		}
		if inFlight, found := repo.reading[head]; found {
			r.mu.Unlock()
			select {
			case <-inFlight.read:
			case <-ctx.Done():
				return keptHistory{}, gitFailed(ctx.Err())
			}
			if inFlight.err != nil && ctx.Err() == nil {
				continue
			}
			return inFlight.history, inFlight.err
		}
		inFlight := &readInFlight{read: make(chan struct{})}
		repo.reading[head] = inFlight
		heads := make([]keptHistory, 0, len(repo.recent))
		for _, h := range repo.recent {
			heads = append(heads, repo.byHead[h])
		}
		r.mu.Unlock()

		kept, err := readHistory(run, head, exclude, records(heads))
		unchanged := false
		if err == nil {
			after, viewErr := historyView(run, top, exclude)
			unchanged = viewErr == nil && after == view // else the boundary or the attributes changed during the read: keep nothing
		}
		r.mu.Lock()
		inFlight.history, inFlight.err = kept, err
		delete(repo.reading, head)
		if unchanged && r.histories[top] == repo {
			repo.publish(head, kept)
		}
		r.mu.Unlock()
		close(inFlight.read)
		return kept, err
	}
}

// publish adds a head's history to the kept ones as they are now, makes it the most recent head and keeps the most
// recent heads only. It runs under the reader's lock.
func (repo *repoHistory) publish(head string, kept keptHistory) {
	repo.recent = slices.Insert(slices.DeleteFunc(repo.recent, func(h string) bool { return h == head }), 0, head)
	repo.byHead[head] = kept
	if len(repo.recent) > keptHeads {
		for _, gone := range repo.recent[keptHeads:] {
			delete(repo.byHead, gone)
		}
		repo.recent = repo.recent[:keptHeads]
	}
}

// records are the commit records of kept histories, by record key.
func records(heads []keptHistory) map[string]snapshot.Commit {
	found := map[string]snapshot.Commit{}
	for _, h := range heads {
		for i, key := range h.keys {
			found[key] = h.commits[i]
		}
	}
	return found
}

// historyView is what a commit's record depends on besides the commit and its parents: the excluded paths, the
// shallow boundary (a deepened clone gives its old boundary commits parents) and info/attributes, the one attributes
// file the fixed attribute source does not replace. Both are read through a root on the repository's common git
// folder (a linked worktree shares it), so a path with a space stays one path and no link leads out of that folder.
func historyView(run runner, top string, exclude []string) (string, error) {
	out, err := run(nil, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", gitFailed(err)
	}
	common := strings.TrimSuffix(string(out), "\n") // git's one line end; the path's own bytes stay
	if !filepath.IsAbs(common) {
		common = filepath.Join(top, common)
	}
	var view strings.Builder
	view.WriteString(strings.Join(exclude, "\x00"))
	root, err := os.OpenRoot(common) // the folder git just named: it holds the files when it opens
	for _, name := range []string{"shallow", "info/attributes"} {
		var content []byte
		if err == nil {
			content, _ = root.ReadFile(name) // missing: nothing
		}
		view.WriteString("\x01")
		view.Write(content)
	}
	if err == nil {
		_ = root.Close()
	}
	return view.String(), nil
}

// readHistory reads a head's history: the non-merge commits it reaches in git's order, and the names of renamed paths
// at the head, from the parents of every commit, merges included. A commit whose record the kept records hold under
// the same parents is taken from there; the others are read in one git log, all of them when nothing is kept.
func readHistory(run runner, head string, exclude []string, kept map[string]snapshot.Commit) (keptHistory, error) {
	graph, err := run(nil, "rev-list", "--parents", head)
	if err != nil {
		return keptHistory{}, gitFailed(err)
	}
	var history keptHistory
	parents := map[string][]string{}
	type listed struct{ id, parents string }
	var ids []listed
	var unknown []string
	for line := range strings.Lines(string(graph)) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		parents[fields[0]] = fields[1:]
		if len(fields) > 2 {
			continue // a merge: an edge of the graph, never a record
		}
		id, parents := fields[0], strings.Join(fields[1:], " ")
		ids = append(ids, listed{id, parents})
		if _, found := kept[recordKey(id, parents)]; !found {
			unknown = append(unknown, id)
		}
	}
	readNow := map[string]snapshot.Commit{}
	if len(unknown) > 0 {
		args := append([]string{"log"}, logOptions()...)
		var input []byte
		if len(unknown) == len(ids) {
			args = append(args, head) // nothing kept: one walk, as a fresh read
		} else {
			args, input = append(args, "--no-walk=unsorted", "--stdin"), []byte(strings.Join(unknown, "\n")+"\n")
		}
		output, err := run(input, append(args, exclude...)...)
		if err != nil {
			return keptHistory{}, gitFailed(err)
		}
		commits, err := parseLog(output)
		if err != nil {
			return keptHistory{}, gitFailed(err)
		}
		for _, c := range commits {
			readNow[c.ID] = c
		}
	}
	history.commits, history.keys = make([]snapshot.Commit, 0, len(ids)), make([]string, 0, len(ids))
	for _, l := range ids {
		key := recordKey(l.id, l.parents)
		c, found := kept[key]
		if !found {
			// A commit the excluded paths leave without changes is not in the log's output; it stays, with no files,
			// so the history keeps its length and every window over it stays the same.
			if c, found = readNow[l.id]; !found {
				c = snapshot.Commit{ID: l.id}
			}
		}
		history.commits, history.keys = append(history.commits, c), append(history.keys, key)
	}
	history.names = snapshot.NamesAtHead(history.commits, parents)
	return history, nil
}
