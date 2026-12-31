package snapshot

import "fmt"

// Source is what the reader gives: plain data from git and the working tree, no git type.
type Source struct {
	BaseDeclared bool   // the question named no base, and the base is the one the repository declares
	AskedBase    string // the base as the caller named it
	Base, Head   string // full commit names; Base is the commit compared with
	MergeBase    bool   // Base is the merge base of the asked base and the head
	Modified     bool   // the working tree differs from the head commit
	Untracked    int
	Submodules   []string
	Unreadable   []string
	// Missing are the paths whose content a partial clone lacks in some commit, sorted; their lines and history are
	// not read.
	Missing []string
	// Dropped are tracked paths with content left out with the missing ones, as the pathspec naming those had to
	// widen to folders to fit a command line; their lines and history are not read.
	Dropped []string
	Before  []Entry // tracked regular files at the base; Content only for wanted, changed paths
	// BaseOther are the tracked paths at the base that are no regular file (links, submodules): a file at such a path
	// now was not added by the change.
	BaseOther []string
	Now       []Entry  // tracked regular files in the working tree; Content only for wanted paths
	Changes   []Change // every tracked file that differs between the base and the working tree
	Since     []string // the commits in base..head, newest first
	Commits   []Commit // the whole non-merge history, newest first
	// Names are, per commit, the names its renamed paths have at the head (NamesAtHead). Shared with the reader:
	// never changed.
	Names map[string]map[string]string
	// Earlier is the commit the growth of folders is measured from.
	Earlier Earlier
}

// Earlier is the first commit back from the head, along first parents, that Wants.Cutoff takes as old enough; the
// zero value when there is none.
type Earlier struct {
	Time      int64    // its committer date in seconds since 1970; 0 when there is no such commit
	HoldsBase bool     // the base is this commit or an ancestor of it
	Files     []Entry  // tracked regular files there; Content only for the paths Wants.Counted takes that differ from now
	Changes   []Change // every tracked file that differs between it and the working tree
	Unread    bool     // git failed on it, so nothing above is known
}

// Entry is one tracked file on one side.
type Entry struct {
	Path    string
	Content []byte
	Binary  bool
}

// Change is one file that differs between the base and now, with lines added and removed.
type Change struct {
	Path    string
	From    string // the old name of a renamed file, else empty
	Added   int
	Removed int
}

// Commit is one non-merge commit of the history. Since and Usable are set by Build.
type Commit struct {
	ID     string
	Files  []FileChange
	Since  bool // the commit is in base..head
	Usable bool // the commit touches between one and the most paths a history detector reads
}

// FileChange is one path a commit changed. Area is set by Build, from the path as the commit wrote it.
type FileChange struct {
	Path    string
	From    string // the path before a rename git reports in this commit; "" otherwise
	Name    string // the name the file has at the head, set by Build: its renames since carried over
	Added   int
	Removed int
	Area    Area
}

// Wants tells the reader which contents to read, so the reader needs no rules of its own.
type Wants struct {
	Path       func(path string) bool // whether the reader reads this path's content
	Words      func(path string) bool // whether the reader reads this path of the working tree for its words alone
	Binary     func(head []byte) bool // whether these first bytes make a file binary
	SniffBytes int                    // how many first bytes Binary needs
	// BaseFile is the file that may declare the base of a question that names none, and Base reads that base from
	// its content (nil when it could not be read): the name, or the problem that makes it unusable.
	BaseFile string
	Base     func(content []byte) (name, problem string)
	// Select turns the head's own file, read once, and the tracked paths into the paths its entries read beyond Path,
	// on both sides; nil when no entry selects files.
	Select func(own []byte, tracked []string) func(path string) bool
	// Cutoff is the latest committer date of the commit growth is measured from, for a head of the given date and the
	// head's own file (nil when there is none or it could not be read), both in seconds since 1970; found is false when
	// no commit can be that old. Of that commit, Counted says which contents to read.
	Cutoff  func(own []byte, head int64) (cutoff int64, found bool)
	Counted func(path string) bool
}

// RefusalKind says why a question cannot be answered.
type RefusalKind int

const (
	// NotARepository: the folder is not inside a git working tree.
	NotARepository RefusalKind = iota + 1
	// NoCommit: the repository has no commit yet.
	NoCommit
	// UnknownBase: git finds no commit by the base's name.
	UnknownBase
	// NoCommonHistory: the base shares no history with the head.
	NoCommonHistory
	// GitFailed: git could not run or failed otherwise.
	GitFailed
	// NoBase: the question names no base, and the repository declares none it can use.
	NoBase
	// UnknownDeclaredBase: git finds no branch, remote branch or tag by the declared base's name.
	UnknownDeclaredBase
)

// Refusal is the error of a question that cannot be answered. Detail is the base, or git's first error line.
type Refusal struct {
	Kind   RefusalKind
	Detail string
	File   string // the file that declares the base, for the two refusals about a declared base
}

func (r *Refusal) Error() string {
	return fmt.Sprintf("refused (%d): %s", r.Kind, r.Detail)
}
