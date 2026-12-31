// Package snapshot holds the common model of one question: both sides of a repository, the changes between
// them and the history, classified by the shared rules. It is pure: it knows nothing of git, MCP or any detector.
package snapshot

import (
	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/parse"
)

// ParserCapMiB is the memory the parser may use to read one file; a file that needs more is listed in Unparsed.
const ParserCapMiB = parse.MemoryCapMiB

// NamesShown is how many items an answer names in one list before it counts the rest.
const NamesShown = conventions.NamesShown

// AnswerBytes is the most bytes an answer's JSON may take.
const AnswerBytes = conventions.AnswerBytes

// Snapshot is the common model every detector reads.
type Snapshot struct {
	AskedBase  string
	Base, Head string
	MergeBase  bool
	Modified   bool
	Limits     conventions.Limits // the limits over the repository: plimsoll's, or those its limits file sets now
	// ReportOnly are the kinds of mark shown in report only, as "<detector>.<rule>".
	ReportOnly []string
	Areas      []conventions.Area // the headline's areas, in order
	// OwnFile is the file in which a repository sets its own limits and declares its layout. DeclaredLimits are the
	// limits it sets on either side, Declarations the text keys it declares on either side, and OwnFileProblems what
	// the file says now that is not read, each a phrase. OwnFileUnreadAtBase says the file could not be read at the
	// base, so a change to its declarations is not compared.
	BaseDeclared   bool // the question named no base; Base is the one the repository declares
	OwnFile        string
	DeclaredLimits []DeclaredLimit
	Declarations   []DeclaredValues
	// ImportRules are the import rules now's own file declares; they apply to both sides.
	ImportRules []ImportRule
	// Acknowledged is what now's own file acknowledges: the mark identifiers whose entries apply, and its problems.
	Acknowledged Acknowledged
	// TestKinds are the kinds of test code now's own file declares, with what each holds on both sides.
	TestKinds           TestKinds
	OwnFileProblems     []string
	Bans                []Ban     // the entries of the own file's banned table that apply, in file order
	Banned              []BanFile // their occurrences, file by file
	BansUnchecked       []string  // the applied entries the question's budget did not admit, in table order
	BansReachingNothing []string  // the applied entries that reach no file on either side, in table order
	BansNotCompared     []string  // the files an admitted entry reaches that a partial clone lacks content of, sorted
	OwnFileUnreadAtBase bool
	OwnFileUnread       bool // the own file is tracked now and could not be read or is no valid TOML
	Before              Tree
	Now                 Tree
	Changes             []Change
	Footprint           Footprint
	History             History
	Layout              Layout // what the project declares in its own standard files, for both sides
	TestRule            string // how test code was recognized, as an answer prints it
	PlanningRule        string // the planning and review paths, as an answer prints them
	NoteRule            string // the working-note words of added file names, as an answer prints them
	// PlanningMatches is, per planning file of either side, the entry it matches.
	PlanningMatches map[string]PlanningMatch
	renamedFrom     map[string]string // the old name per new name of a renamed file, made once by Build; nil otherwise
	Unverified      []Extension       // code extensions without a proven language
	Untracked       int
	Submodules      []string
	Unreadable      []string
	Missing         []string   // paths whose content a partial clone lacks; their lines and history are not counted
	Dropped         []string   // paths with content left out with them (Source.Dropped)
	Unparsed        []string   // code files, on either side, that the parser could not read; sorted, each once
	Additions       []Addition // the top-level names the change declared in product files, with their uses; sorted
	// SkippedChanges are the skipped folders that hold changed files, each with how many: "`dist/` (3 files)", sorted.
	SkippedChanges []string
	// SyntaxErrors are the changed code files whose reading on either side met a syntax error, each once, grouped by
	// their language's syntax note: the files without one first, then by note.
	SyntaxErrors []SyntaxErrors
	// Functions are the functions of the changed product files that the change made complex or nested deeper.
	Functions Functions
	// CopiedTests are the tests the change added that are nearly the same as two other tests of the files it touched.
	CopiedTests TestCopies
	// Radius is the state of each changed code file and the files that use what it altered or removed.
	Radius Radius
	// Folders are the folders with code on either side, the top folder first, then by name.
	Folders     []Folder
	GrowthStart GrowthStart
	Named       []string // the files the caller named, cleaned, sorted, each once; nil when none
}

// PlanningMatch is the entry of the planning and review paths that a file matches, as an answer prints it: a default
// entry, or a value that the own file declares under Table and Key ("" for a default).
type PlanningMatch struct {
	Entry, Table, Key string
	// Word is the working-note word of an added file's name (conventions.Rules.NoteWord); then Entry is empty.
	Word string
}

// Tree is one side of the repository.
type Tree struct {
	Paths     []string      // every tracked regular file, sorted
	Files     []File        // the code files, sorted by path
	Settings  *Settings     // nil when there is no .env.example at the root
	Manifests []Manifest    // the known manifests found: at the root, and a nested format's wherever it is tracked
	Broken    []string      // known manifests found that could not be read as their format
	Planning  []string      // tracked files under a planning or review path, sorted
	Compose   []ComposeFile // sorted by path
	Links     Links         // the imports of its code files, as far as they could be followed
}

// File is one code file.
type File struct {
	Path      string
	Language  string // an entry's name, or "" when no entry speaks for the suffix
	Role      Role
	Lines     int
	CodeLines int               // the lines that count toward its folder: neither blank, comment nor test code; 0 for a file that does not
	Program   bool              // its code says it is a program (Go's `package main`); of a file with CodeLines
	TestLines int               // lines of test code inside a product file, by the blocks its language names; part of Lines
	Kind      string            // the declared kind of test code that owns a test-code file, or ""
	Limit     conventions.Limit // the line limit that applies: plimsoll's, or the one the repository's limits file sets
	Record    bool              // lies under a planning, review or measurement path; the history detectors leave it out
	Script    bool              // has no suffix and its shebang names its interpreter: it runs without an import of it
}

// Role is what a code file is.
type Role int

const (
	// Product is code the product runs.
	Product Role = iota + 1
	// Test is test code that defines at least one test.
	Test
	// TestInfrastructure is test code that defines none: fakes, helpers, fixtures, harness.
	TestInfrastructure
	// Other is code outside the product: scripts, examples, CI, documentation.
	Other
)

// IsTest says whether the role is test code: a file that defines tests or test infrastructure.
func (r Role) IsTest() bool { return r == Test || r == TestInfrastructure }

// String names the role as an answer prints it.
func (r Role) String() string {
	switch r {
	case Test:
		return "test code that defines a test"
	case TestInfrastructure:
		return "test infrastructure"
	case Other:
		return "other code"
	case Product:
		return "product code"
	}
	return ""
}

// Area is where a path of the history belongs, decided from the path alone.
type Area int

const (
	// AreaProduct is product code.
	AreaProduct Area = iota + 1
	// AreaTests is test code.
	AreaTests
	// AreaDocs is documentation.
	AreaDocs
	// AreaOther is everything else.
	AreaOther
	// AreaRecords are planning, review and measurement records: no churn row and no footprint line counts them, so
	// a story that adds or deletes records reads as neither documentation nor code.
	AreaRecords
)

// Extension counts the code files of one suffix that no language entry speaks for.
type Extension struct {
	Suffix string
	Files  int
	Lines  int
}

// Settings are the setting names of the settings template, in file order, a repeated name kept. Never a value.
type Settings struct {
	Path   string
	Names  []string // every name, a commented-out line included
	Active []string // the names of lines that are not commented out
}

// ComposeFile is a compose file's environment keys. Never a value.
type ComposeFile struct {
	Path   string
	Keys   []string // sorted, each once
	Unread int      // environment lines the reader could not read
}

// Manifest is a known manifest found with its runtime dependency names, sorted.
type Manifest struct {
	Path         string
	Dependencies []string
	Lockfiles    []string // the manifest's lockfiles that are tracked; nil when none is
	Unlocked     []string // dependencies whose name no tracked lockfile holds; nil when no lockfile is tracked
	ByText       []string // its lockfiles in a layout plimsoll does not read, whose names were matched by text
}

// Lines counts lines added and removed.
type Lines struct {
	Added   int
	Removed int
}

// Footprint is the change since the base, by area.
type Footprint struct {
	Commits        int
	Files          int
	Product        Lines
	Test           Lines
	Docs           Lines
	HoldsTestCode  int      // changed product files that hold test code and whose lines could not be compared; their split is by growth
	TestPerProduct *float64 // test lines added per product line added; nil when no product line was added
}

// History is the whole non-merge history with how much of it a history detector can use.
type History struct {
	Commits []Commit
	Read    int
	Usable  int
}

// Churn is the lines added and removed per area over some commits.
type Churn struct {
	Commits int
	Added   map[Area]int
	Removed map[Area]int
}

// Total is the lines added and removed in an area.
func (c Churn) Total(area Area) int { return c.Added[area] + c.Removed[area] }

// ChurnOf sums the lines added and removed per area over the commits.
func ChurnOf(commits []Commit) Churn {
	churn := Churn{Commits: len(commits), Added: map[Area]int{}, Removed: map[Area]int{}}
	for _, commit := range commits {
		for _, file := range commit.Files {
			churn.Added[file.Area] += file.Added
			churn.Removed[file.Area] += file.Removed
		}
	}
	return churn
}

// SinceBase are the commits of the history that came after the base.
func (h History) SinceBase() []Commit {
	var since []Commit
	for _, commit := range h.Commits {
		if commit.Since {
			since = append(since, commit)
		}
	}
	return since
}

// Touches counts the usable commits that list one path: all of them, and those that are not since the base.
type Touches struct{ All, AtBase int }

// Touches counts, per path, the usable commits that list it, by the name the file has at the head: the changes a
// renamed file had under its old name count for it.
func (h History) Touches() map[string]Touches {
	found := map[string]Touches{}
	for _, commit := range h.Commits {
		if !commit.Usable {
			continue
		}
		counted := map[string]bool{} // two paths of one commit can have one name at the head
		for _, file := range commit.Files {
			if counted[file.Name] {
				continue
			}
			counted[file.Name] = true
			t := found[file.Name]
			t.All++
			if !commit.Since {
				t.AtBase++
			}
			found[file.Name] = t
		}
	}
	return found
}

// BasePath is the path a file had at the base: its old name when a change renamed it, else the path itself.
func (s Snapshot) BasePath(path string) string {
	if s.renamedFrom != nil {
		if from, renamed := s.renamedFrom[path]; renamed {
			return from
		}
		return path
	}
	for _, change := range s.Changes { // a snapshot made without Build has no index
		if change.Path == path && change.From != "" {
			return change.From
		}
	}
	return path
}

// LineRange is a range of lines, from 1, both ends included.
type LineRange struct{ Start, End int }

// FunctionChange is a function of a changed product file that crossed a function rule: names and numbers, no text.
type FunctionChange struct {
	Path, Name         string
	Occurrence         int // 1 for the first function of the name in its file
	Start, End         int // its lines now
	New                bool
	BasePath           string // "" when New
	BaseStart, BaseEnd int
	ByBody             bool // matched to its base function by a like body, not by its name
	Complexity         int
	ComplexityBefore   int
	Nesting            int
	NestingBefore      int
	NestingLine        int
	Repeated           []LineRange // two ranges of a repeated block the change introduced; nil without one
	AddedLines         int         // lines of the function the change added
	MovedShare         float64     // the share of its tokens found in lines the change removed
	CopyFiles          int         // base files that hold its name compared for a copy, the nearest first
	CopyHolders        int         // base files that hold its name; more than CopyFiles when only the nearest were compared
	CopyOwnBase        bool        // its own base file, without its old body, was compared too
	ClosestFile        string      // the compared file that held most of its tokens
	ClosestShare       float64
	AddedWhole         bool // its file is new in the change
}

// LeftOutReason says why a function that crossed a limit is not listed.
type LeftOutReason int

// The reasons a function is left out, in the order they are tried.
const (
	FromAnotherProject LeftOutReason = iota + 1 // its file came from another project
	Extracted                                   // split out of code that existed: fewer than half its lines are new
	Moved                                       // its code is code the change removed elsewhere
	Copied                                      // its code is in a file at the base
)

func (r LeftOutReason) String() string {
	switch r {
	case FromAnotherProject:
		return "from another project"
	case Extracted:
		return "extracted"
	case Moved:
		return "moved"
	case Copied:
		return "copied"
	}
	return "unknown"
}

// LeftOutFunction is a function that crossed a limit and is left out as code that existed before.
type LeftOutFunction struct {
	Path, Name string
	Occurrence int // its place among the functions of that name in the file, from 1
	Reason     LeftOutReason
	Source     string // for Copied, the file at the base that holds it
}

// Functions is what the function rules found in the changed product files.
type Functions struct {
	Files, Measured               int // changed product files measured, and their functions now
	Complex, Deeper               []FunctionChange
	ComplexCrossed, DeeperCrossed int // functions that crossed each rule and were not left out, the listed ones included
	LeftOut                       []LeftOutFunction
	Uncompared, Broken            int
	BrokenIn                      []FileCount // the files of the Broken functions, the most first
	Unread, Minified              []string
	Checks, Run                   int // the rules' numbers an answer prints; Run is the tokens of one compared run
	MinifiedLineBytes             int
	HeaderLines                   int // the lines of a measured file that are read for another project's header
	MovedShare, CopyShare         float64
}

// FileCount is how many of something one file holds.
type FileCount struct {
	Path  string
	Count int
}

// Acknowledged is the table of now's own file that acknowledges standing items: Table is its name, IDs the
// identifiers of the entries that apply, in file order, each once, and Problems its phrases, complete in themselves:
// counted lines and identifiers first, then named ones in file order. A reason is never kept.
type Acknowledged struct {
	Table    string
	IDs      []string
	Widened  []string // identifiers in the widened form, applied only to an item of exactly that identifier; never printed
	Problems []string
}

// SyntaxErrors are changed files that met a syntax error and the note their language entry gives on them: a construct
// its pinned grammar cannot read, which they may use; "" for none.
type SyntaxErrors struct {
	Note  string
	Files []string // sorted
}
