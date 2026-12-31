package gitrepo

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// earlier finds the commit the growth of folders is measured from and reads it as the base is read, but of its
// contents only the counted ones. It never refuses the question: when git fails on that commit, the result says so.
func earlier(run runner, source snapshot.Source, own []byte, missing, tracked []string, wants snapshot.Wants) snapshot.Earlier {
	found, err := readEarlier(run, source, own, missing, tracked, wants)
	if err != nil {
		return snapshot.Earlier{Unread: true}
	}
	return found
}

func readEarlier(run runner, source snapshot.Source, own []byte, missing, tracked []string, wants snapshot.Wants) (snapshot.Earlier, error) {
	_, head, err := commitAt(run, source.Head)
	if err != nil {
		return snapshot.Earlier{}, err
	}
	cutoff, possible := wants.Cutoff(own, head)
	if !possible {
		return snapshot.Earlier{}, nil
	}
	// The raw filter: a cut-off in the first years after 1970 written as a date is read as about now.
	commit, date, err := commitAt(run, "--first-parent", "--min-age="+strconv.FormatInt(cutoff, 10), source.Head)
	if err != nil || commit == "" {
		return snapshot.Earlier{}, err
	}
	found := snapshot.Earlier{Time: date, HoldsBase: true}
	if _, err := run(nil, "merge-base", "--is-ancestor", source.Base, commit); err != nil {
		if failure, ok := errors.AsType[*gitError](err); !ok || failure.code != 1 {
			return snapshot.Earlier{}, err
		}
		found.HoldsBase = false
	}
	var dropped []string
	if found.Changes, _, dropped, err = changesWithin(run, commit, missing, tracked); err != nil {
		return snapshot.Earlier{}, err
	}
	if found.Changes, err = withMissingChanges(run, commit, slices.Concat(missing, dropped), found.Changes); err != nil {
		return snapshot.Earlier{}, err
	}
	// Both names of a rename, each on its own: a file that did not count there is not read because it counts now.
	var differing []snapshot.Change
	for _, change := range found.Changes {
		differing = append(differing, snapshot.Change{Path: change.Path}, snapshot.Change{Path: change.From})
	}
	wants.Path = wants.Counted
	found.Files, _, _, err = before(run, commit, differing, wants)
	return found, err
}

// commitAt is the first commit rev-list gives for args and its committer date; "" when it gives none.
func commitAt(run runner, args ...string) (commit string, date int64, err error) {
	output, err := run(nil, append([]string{"rev-list", "--max-count=1", "--no-commit-header", "--format=%H %ct"}, args...)...)
	if err != nil {
		return "", 0, err
	}
	commit, seconds, found := strings.Cut(strings.TrimSpace(string(output)), " ")
	if !found {
		return "", 0, nil
	}
	date, err = strconv.ParseInt(seconds, 10, 64)
	return commit, date, err
}
