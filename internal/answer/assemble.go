package answer

import (
	"fmt"
	"slices"
	"strings"

	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// NewEvidence is the evidence of a mark; the answer's size bound shortens it (fit).
func NewEvidence(mark string, lines []string) Evidence {
	return Evidence{Mark: mark, Lines: nonNil(lines)}
}

// repositoryEntry names what no detector owns under "not analysed".
const repositoryEntry = "repository"

// Assemble builds the answer to status or report from the detectors' findings, in the detectors' order.
func Assemble(q Question, version string, s snapshot.Snapshot, results []Result) Answer {
	a := Answer{
		Question:    q,
		Version:     version,
		Base:        Base{Asked: s.AskedBase, Commit: s.Base, MergeBase: s.MergeBase, DeclaredIn: declaredIn(s)},
		Head:        Head{Commit: s.Head, Modified: s.Modified},
		Footprint:   footprint(s.Footprint),
		Marks:       []Mark{},
		Resolved:    []Mark{},
		Touched:     []Mark{},
		Summaries:   []string{},
		ReportOnly:  []Mark{},
		Standing:    []Mark{},
		History:     History{Read: s.History.Read, Usable: s.History.Usable},
		Detectors:   []string{},
		NotAnalysed: []NotAnalysed{},
	}
	var standing []Mark
	var first []NotAnalysed
	var ran []string                  // the kinds of the rules that ran, of every detector
	acknowledged := map[string]bool{} // the table's identifiers; true once a detector returned an item with it
	for _, id := range slices.Concat(s.Acknowledged.IDs, s.Acknowledged.Widened) {
		acknowledged[id] = false
	}
	for _, result := range results {
		a.Detectors = append(a.Detectors, result.Detector)
		for _, m := range result.Findings.Marks {
			if _, listed := acknowledged[m.ID]; listed {
				acknowledged[m.ID] = true
			}
			if (m.Change == New || m.Change == Grown) && reportOnly(s.ReportOnly, m) {
				a.ReportOnly = append(a.ReportOnly, m)
				continue
			}
			switch m.Change {
			case New:
				a.Counts.New++
				a.Marks = append(a.Marks, m)
			case Grown:
				a.Counts.Grown++
				a.Marks = append(a.Marks, m)
			case Resolved:
				a.Resolved = append(a.Resolved, m)
			case Touched:
				a.Touched = append(a.Touched, m)
			case Standing:
				standing = append(standing, m)
			}
		}
		a.Summaries = append(a.Summaries, result.Findings.Summaries...)
		ran = append(ran, result.Findings.RanRules...)
		if result.Findings.Radius != nil {
			a.Radius = result.Findings.Radius
		}
		for _, what := range result.Findings.NotAnalysedFirst {
			first = append(first, NotAnalysed{Detector: result.Detector, What: what})
		}
		for _, what := range result.Findings.NotAnalysed {
			a.NotAnalysed = append(a.NotAnalysed, NotAnalysed{Detector: result.Detector, What: what})
		}
		if q == Report {
			a.Sections = append(a.Sections, Section{
				Detector:   result.Detector,
				Statistics: nonNil(result.Findings.Statistics),
				Notes:      nonNil(result.Findings.Notes),
			})
		}
	}
	for _, m := range standing {
		_, listed := acknowledged[m.ID]
		switch {
		case shownAsMark(a.Marks, m.Subject):
		case listed:
			a.Acknowledged = append(a.Acknowledged, m)
		default:
			a.Standing = append(a.Standing, m)
		}
	}
	if len(a.Acknowledged) > 0 {
		a.AcknowledgedIn = s.OwnFile
	}
	a.NotAnalysed = append(a.NotAnalysed, acknowledgedNotAnalysed(s, acknowledged)...)
	a.Counts.Resolved = len(a.Resolved)
	a.Marks = Order(a.Marks)
	a.Headline = headline(s, a.Marks, a.Resolved, ran)
	a.NotAnalysed = nonNil(slices.Concat(first, a.NotAnalysed, repositoryNotAnalysed(s)))
	if len(s.SkippedChanges) > 0 {
		// First: it says what the footprint above leaves out.
		skipped := NotAnalysed{Detector: repositoryEntry, What: "changed files in folders plimsoll skips (generated, vendored or built), not counted: " +
			strings.Join(s.SkippedChanges, ", ")}
		a.NotAnalysed = append([]NotAnalysed{skipped}, a.NotAnalysed...)
	}
	return a
}

// headline builds the areas' states from every new and grown mark, the resolved items and the rules that ran.
func headline(s snapshot.Snapshot, marks, resolved []Mark, ran []string) *Headline {
	h := &Headline{Areas: []HeadlineArea{}}
	for _, area := range s.Areas {
		deciding := func(kind string) bool {
			return slices.Contains(area.Kinds, kind) && !slices.Contains(s.ReportOnly, kind)
		}
		count := func(items []Mark) int {
			return len(slices.DeleteFunc(slices.Clone(items), func(m Mark) bool { return !deciding(RuleKindOf(m.ID)) }))
		}
		ha := HeadlineArea{Name: area.Name, State: AreaPass, Marks: count(marks), Resolved: count(resolved)}
		switch {
		case ha.Marks > 0:
			ha.State = AreaFail
			h.Worse++
		case !slices.ContainsFunc(ran, deciding):
			ha.State = AreaNotAnalysed
		case ha.Better():
			h.Better++
		}
		h.Areas = append(h.Areas, ha)
	}
	return h
}

// reportOnly says whether a mark is of a kind status only counts: its detector and rule.
func reportOnly(kinds []string, m Mark) bool {
	return slices.Contains(kinds, RuleKindOf(m.ID))
}

func footprint(f snapshot.Footprint) *Footprint {
	return &Footprint{
		Commits: f.Commits, Files: f.Files,
		Product: Lines(f.Product), Test: Lines(f.Test), Docs: Lines(f.Docs),
		TestPerProduct: f.TestPerProduct,
	}
}

// equal says whether two subjects are the same, a list left out apart from an empty one. The conversion stops compiling
// when Subject gains a field this does not compare.
func (s Subject) equal(o Subject) bool {
	_ = struct {
		Kind                          string
		Paths, Names                  []string
		Unnamed, PathsLeft, NamesLeft int
	}(s)
	sameList := func(a, b []string) bool { return (a == nil) == (b == nil) && slices.Equal(a, b) }
	return s.Kind == o.Kind && s.Unnamed == o.Unnamed && s.PathsLeft == o.PathsLeft && s.NamesLeft == o.NamesLeft && sameList(s.Paths, o.Paths) && sameList(s.Names, o.Names)
}

func shownAsMark(marks []Mark, subject Subject) bool {
	for _, m := range marks {
		if m.Subject.equal(subject) {
			return true
		}
	}
	return false
}

// repositoryNotAnalysed is what the reading itself could not see.
func repositoryNotAnalysed(s snapshot.Snapshot) []NotAnalysed {
	var entries []NotAnalysed
	add := func(what string) { entries = append(entries, NotAnalysed{Detector: repositoryEntry, What: what}) }
	if len(s.Unverified) > 0 {
		extensions := make([]string, 0, len(s.Unverified))
		for _, extension := range s.Unverified {
			extensions = append(extensions, fmt.Sprintf("`%s` (%s in %s)", extension.Suffix, Plural(extension.Lines, "line"), Plural(extension.Files, "file")))
		}
		add("not verified for " + strings.Join(extensions, ", "))
	}
	if s.Untracked > 0 {
		add(Plural(s.Untracked, "untracked file"))
	}
	for _, path := range s.Submodules {
		add(fmt.Sprintf("submodule `%s`", path))
	}
	for _, path := range s.Unreadable {
		add(fmt.Sprintf("`%s` could not be read", path))
	}
	if len(s.Missing) > 0 {
		add(fmt.Sprintf("the content of %s not in this partial clone, so %s lines, history, links and blast radius are not counted: %s",
			Agree(len(s.Missing), "file is", "files are"), Its(len(s.Missing)), Named(s.Missing)))
	}
	if len(s.Unparsed) > 0 {
		add(fmt.Sprintf("the parser could not read %s, so %s imports, test code and settings reads are not counted "+
			"(a file may need at most %.1f MiB to parse): %s", Plural(len(s.Unparsed), "file"), Its(len(s.Unparsed)), snapshot.ParserCapMiB,
			Named(s.Unparsed)))
	}
	syntaxError := func(files []string, note string) {
		verb := "hold"
		if len(files) == 1 {
			verb = "holds"
		}
		text := fmt.Sprintf("%s %s a syntax error now or at the base, so an import after the error may be missed",
			Plural(len(files), "changed file"), verb)
		if note != "" {
			text += " (" + note + ")"
		}
		add(text + ": " + Named(files))
	}
	if len(s.SyntaxErrors) > 0 {
		syntaxError(s.SyntaxErrors, "")
	}
	for _, n := range s.SyntaxNotes {
		syntaxError(n.Files, n.Note)
	}
	return entries
}

func nonNil[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}

// Quoted puts each name in backticks, as an answer prints names and paths.
func Quoted(names []string) []string {
	quoted := make([]string, 0, len(names))
	for _, n := range names {
		quoted = append(quoted, "`"+n+"`")
	}
	return quoted
}

// QuotedList is names each in backticks, joined by commas: "`a`, `b`".
func QuotedList(names []string) string { return strings.Join(Quoted(names), ", ") }

// Named lists the first snapshot.NamesShown names in backticks and counts the rest: "`a`, `b`, `c`, `d`, `e` and 2 more".
func Named(names []string) string {
	text := QuotedList(names[:min(len(names), snapshot.NamesShown)])
	if more := len(names) - min(len(names), snapshot.NamesShown); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

// Added are the values now that before does not hold, each once, in the order of now: what a change added.
func Added(before, now []string) []string {
	seen := make(map[string]bool, len(before)+len(now))
	for _, value := range before {
		seen[value] = true
	}
	var added []string
	for _, value := range now {
		if !seen[value] {
			seen[value] = true
			added = append(added, value)
		}
	}
	return added
}

// Agree puts a count before the singular or the plural phrase: "1 file is", "3 files are".
func Agree(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return Count(float64(n)) + " " + many
}

// Its is the possessive of n things: "its" for one, else "their".
func Its(n int) string {
	if n == 1 {
		return "its"
	}
	return "their"
}

// Plural prints a count with its noun: "1 file", "3 files".
func Plural(n int, noun string) string {
	if n == 1 {
		return Count(float64(n)) + " " + noun
	}
	return Count(float64(n)) + " " + noun + "s"
}

// declaredIn is the file that declares the base of a question that named none, or "".
func declaredIn(s snapshot.Snapshot) string {
	if s.BaseDeclared {
		return s.OwnFile
	}
	return ""
}

// acknowledgedNotAnalysed are the "not analysed" entries of the acknowledged table: its problems, then each entry
// whose identifier no detector returned for this question (stale against this base), in file order.
func acknowledgedNotAnalysed(s snapshot.Snapshot, returned map[string]bool) []NotAnalysed {
	prefix := fmt.Sprintf("`%s` `[%s]`: ", s.OwnFile, s.Acknowledged.Table)
	var entries []NotAnalysed
	for _, problem := range s.Acknowledged.Problems {
		entries = append(entries, NotAnalysed{Detector: repositoryEntry, What: prefix + problem})
	}
	for _, id := range s.Acknowledged.IDs {
		if !returned[id] {
			entries = append(entries, NotAnalysed{Detector: repositoryEntry, What: prefix + fmt.Sprintf("`%s` matches no item of this answer; it acknowledges nothing", id)})
		}
	}
	// An identifier in the widened form is counted, never printed: it is no path an answer printed.
	if stale := len(slices.DeleteFunc(slices.Clone(s.Acknowledged.Widened), func(id string) bool { return returned[id] })); stale > 0 {
		entries = append(entries, NotAnalysed{Detector: repositoryEntry, What: prefix + Agree(stale,
			"entry that is no plain identifier matches no item of this answer; it acknowledges nothing",
			"entries that are no plain identifiers match no item of this answer; they acknowledge nothing")})
	}
	return entries
}
