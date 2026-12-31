package gitrepo

import (
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// Growth is one part of an answer: git failing on the earlier commit, at any step, is said and refuses nothing.
func TestAGitFailureOnTheEarlierCommitIsSaid(t *testing.T) {
	for _, tc := range []struct {
		fails string // the git command that fails
		code  int
		want  snapshot.Earlier
	}{
		{"", 0, snapshot.Earlier{Time: 9000000, HoldsBase: true}},
		{"merge-base", 1, snapshot.Earlier{Time: 9000000}}, // git's answer that the base is no ancestor
		{"rev-list", 128, snapshot.Earlier{Unread: true}},
		{"merge-base", 128, snapshot.Earlier{Unread: true}},
		{"diff-index", 128, snapshot.Earlier{Unread: true}},
		{"ls-tree", 128, snapshot.Earlier{Unread: true}},
	} {
		run := func(_ []byte, args ...string) ([]byte, error) {
			if args[0] == tc.fails {
				return nil, &gitError{code: tc.code, line: "fatal: unable to read tree"}
			}
			if args[0] == "rev-list" {
				return []byte("c1 9000000\n"), nil
			}
			return nil, nil
		}
		got := earlier(run, snapshot.Source{Head: "c2", Base: "c0"}, nil, nil, nil, snapshot.WantsOf(conventions.Default()))
		if got.Time != tc.want.Time || got.HoldsBase != tc.want.HoldsBase || got.Unread != tc.want.Unread {
			t.Errorf("earlier(git %s exits with %d) = %+v, want %+v", tc.fails, tc.code, got, tc.want)
		}
	}
}
