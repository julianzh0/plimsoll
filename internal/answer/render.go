package answer

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// Caps of the status text. choice: the owner's requirement N-04, status in at most 40 lines; three resolved marks
// and five lines of what was not analysed fit beside the five marks.
const (
	statusResolved    = 3
	statusNotAnalysed = 5
)

// Caps of the report's standing list: items of one rule listed before the rest are counted (folders named in that
// count: snapshot.NamesShown). A rule can stand for hundreds of files (664 planning records on one repository),
// which would bury the other items. choice: reportStanding, plimsoll's design of 2026-11, as many as status shows marks.
const (
	reportStanding = 5
	groupLevels    = 2
)

// commitShown is how many characters of a commit name the text shows; git's own abbreviation depends on the
// object count and could differ between two clones.
const commitShown = 10

// Render writes the text of an answer from the answer alone and the detectors' phrases.
func Render(a Answer, w Wording) string {
	var text strings.Builder
	header(&text, a)
	text.WriteString("\n")
	if a.Question == Explain {
		explain(&text, a, w)
		return text.String()
	}
	marks(&text, a, w)
	if a.Question == Report {
		report(&text, a, w)
	} else {
		status(&text, a, w)
	}
	return text.String()
}

func header(text *strings.Builder, a Answer) {
	var about []string
	if a.Base.DeclaredIn != "" {
		about = append(about, fmt.Sprintf("declared in `%s`", a.Base.DeclaredIn))
	}
	if a.Base.MergeBase {
		about = append(about, "merge base with the head")
	}
	base := fmt.Sprintf("base `%s` %s", a.Base.Asked, Short(a.Base.Commit))
	if len(about) > 0 {
		base = fmt.Sprintf("base `%s` (%s) %s", a.Base.Asked, strings.Join(about, "; "), Short(a.Base.Commit))
	}
	modified := ""
	if a.Head.Modified {
		modified = " (working tree modified)"
	}
	fmt.Fprintf(text, "plimsoll %s %s: %s, head %s%s\n", a.Version, a.Question, base, Short(a.Head.Commit), modified)
	headlineBlock(text, a.Headline, a.Radius)
	if a.Question != Explain {
		counts := fmt.Sprintf("%d new, %d grown, %d resolved", a.Counts.New, a.Counts.Grown, a.Counts.Resolved)
		if len(a.ReportOnly) > 0 {
			counts += fmt.Sprintf("; %d more in `report` only", len(a.ReportOnly))
		}
		text.WriteString(counts + "\n")
	}
	if f := a.Footprint; f != nil {
		ratio := "no product line added"
		if f.TestPerProduct != nil {
			ratio = Decimal(*f.TestPerProduct) + " test lines added per product line added"
		}
		fmt.Fprintf(text, "Footprint of the change since the base: %s, %s; product %s, test %s, documentation %s; %s.\n",
			Plural(f.Commits, "commit"), Plural(f.Files, "file"), lines(f.Product), lines(f.Test), lines(f.Docs), ratio)
	}
}

func marks(text *strings.Builder, a Answer, w Wording) {
	if len(a.Marks) == 0 {
		commits, files := 0, 0
		if a.Footprint != nil {
			commits, files = a.Footprint.Commits, a.Footprint.Files
		}
		if a.Question == Status && len(a.ReportOnly)+len(a.Touched)+len(a.Summaries) > 0 {
			fmt.Fprintf(text, "No new or grown mark to list since `%s` (%s, %s compared); the lines below count what else the change did, and `report` lists it.\n",
				a.Base.Asked, Plural(commits, "commit"), Plural(files, "file"))
		} else {
			fmt.Fprintf(text, "No new or grown marks since `%s` (%s, %s compared).\n", a.Base.Asked, Plural(commits, "commit"), Plural(files, "file"))
		}
		if a.Question == Report {
			text.WriteString("\n")
		}
		return
	}
	for i, m := range a.Marks {
		fmt.Fprintf(text, "%d. [%s, %s] %s\n   verify: %s id: %s\n", i+1, m.Change, m.Confidence, sentence(w, m), m.Hint, m.ID)
	}
	if a.More > 0 {
		fmt.Fprintf(text, "%d more: `report` lists them.\n", a.More)
	}
	text.WriteString("\n")
}

func status(text *strings.Builder, a Answer, w Wording) {
	if len(a.Resolved) > 0 {
		ids := make([]string, 0, len(a.Resolved))
		for _, m := range a.Resolved {
			ids = append(ids, m.ID)
		}
		fmt.Fprintf(text, "Resolved: %s.\n", capped(ids, statusResolved))
	}
	if len(a.ReportOnly) > 0 {
		fmt.Fprintf(text, "In `report` only (not counted here): %s.\n", byDetector(a.ReportOnly, a, w, "; "))
	}
	if len(a.Touched) > 0 {
		fmt.Fprintf(text, "Touched but not created by this change (`report` lists them): %s.\n", byDetector(a.Touched, a, w, "; "))
	}
	for _, summary := range a.Summaries {
		text.WriteString(summary + "\n")
	}
	fmt.Fprintf(text, "Standing (already at the base, not grown): %s.\n", standingLine(a, w))
	if len(a.Acknowledged) > 0 {
		fmt.Fprintf(text, "%s acknowledged in `%s`; `report` lists them.\n", Plural(len(a.Acknowledged), "standing item"), a.AcknowledgedIn)
	}
	trailer(text, a)
	whats := make([]string, 0, len(a.NotAnalysed))
	for _, entry := range a.NotAnalysed {
		whats = append(whats, entry.What)
	}
	if len(whats) == 0 {
		text.WriteString("Not analysed: none.\n")
		return
	}
	fmt.Fprintf(text, "Not analysed: %s.\n", capped(whats, statusNotAnalysed))
}

func report(text *strings.Builder, a Answer, w Wording) {
	if len(a.Resolved) == 0 {
		text.WriteString("Resolved: none.\n")
	} else {
		text.WriteString("Resolved:\n")
		for _, m := range a.Resolved {
			fmt.Fprintf(text, "- %s\n  verify: %s id: %s\n", sentence(w, m), m.Hint, m.ID)
		}
	}
	if len(a.ReportOnly) > 0 {
		text.WriteString("In `report` only (not counted in `status`):\n")
		for _, m := range a.ReportOnly {
			fmt.Fprintf(text, "- %s\n  verify: %s id: %s\n", sentence(w, m), m.Hint, m.ID)
		}
	}
	if len(a.Touched) == 0 {
		text.WriteString("Touched but not created by this change: none.\n")
	} else {
		text.WriteString("Touched but not created by this change:\n")
		for _, m := range a.Touched {
			fmt.Fprintf(text, "- %s\n  verify: %s id: %s\n", sentence(w, m), m.Hint, m.ID)
		}
	}
	text.WriteString("\n")
	for _, section := range a.Sections {
		text.WriteString(section.Detector + "\n")
		for _, s := range section.Statistics {
			text.WriteString(statistic(s) + "\n")
		}
		for _, note := range section.Notes {
			text.WriteString("  " + note + "\n")
		}
		text.WriteString("\n")
	}
	if len(a.Standing) == 0 {
		text.WriteString("Standing (already at the base, not grown): none.\n")
	} else {
		text.WriteString("Standing (already at the base, not grown):\n")
		standingList(text, a.Standing, w)
	}
	if len(a.Acknowledged) > 0 {
		// listed in full: the repository's own file bounds the list
		fmt.Fprintf(text, "Acknowledged in `%s` (standing, not listed above):\n", a.AcknowledgedIn)
		for _, m := range a.Acknowledged {
			fmt.Fprintf(text, "- %s id: %s\n", sentence(w, m), m.ID)
		}
	}
	trailer(text, a)
	if len(a.NotAnalysed) == 0 {
		text.WriteString("Not analysed: none.\n")
		return
	}
	text.WriteString("Not analysed:\n")
	for _, entry := range a.NotAnalysed {
		fmt.Fprintf(text, "- %s: %s\n", entry.Detector, entry.What)
	}
}

func explain(text *strings.Builder, a Answer, w Wording) {
	others := slices.Concat(a.Marks, a.ReportOnly, a.Resolved, a.Touched, a.Standing)
	for i, m := range append(others, a.Acknowledged...) {
		fmt.Fprintf(text, "[%s, %s] %s\n   verify: %s id: %s\n", m.Change, m.Confidence, sentence(w, m), m.Hint, m.ID)
		if i >= len(others) {
			fmt.Fprintf(text, "   acknowledged in `%s`: `report` lists it under \"Acknowledged\", not under \"Standing\".\n", a.AcknowledgedIn)
		}
	}
	if a.Evidence == nil {
		return
	}
	text.WriteString("\nEvidence:\n")
	for _, line := range a.Evidence.Lines {
		text.WriteString("- " + line + "\n")
	}
	if a.Evidence.Omitted > 0 {
		fmt.Fprintf(text, "... %d more evidence lines not shown.\n", a.Evidence.Omitted)
	}
}

func trailer(text *strings.Builder, a Answer) {
	fmt.Fprintf(text, "History: %s read, %s usable.\n", Plural(a.History.Read, "commit"), Count(float64(a.History.Usable)))
	fmt.Fprintf(text, "Detectors run: %s.\n", strings.Join(a.Detectors, ", "))
}

func standingLine(a Answer, w Wording) string {
	if line := byDetector(a.Standing, a, w, "; "); line != "" {
		return line
	}
	return "none"
}

// byDetector sums items up in each detector's own words, in the detectors' order, or is "" when there are none.
func byDetector(items []Mark, a Answer, w Wording, separator string) string {
	var fragments []string
	for _, detector := range a.Detectors {
		var own []Mark
		for _, m := range items {
			if DetectorOf(m.ID) == detector {
				own = append(own, m)
			}
		}
		if phrases, found := w[detector]; found && len(own) > 0 {
			fragments = append(fragments, phrases.Standing(own))
		}
	}
	return strings.Join(fragments, separator)
}

func statistic(s Statistic) string {
	label := "  " + s.Name
	if s.Subject != "" {
		label += " `" + s.Subject + "`"
	}
	if s.Value == nil {
		return label + ": " + s.Note
	}
	value, difference := number(s.Unit, *s.Value), "not at the base"
	if s.Unit != "" && s.Unit != ratioUnit {
		unit := s.Unit
		if *s.Value == 1 {
			unit = strings.TrimSuffix(unit, "s")
		}
		value += " " + unit
	}
	if s.Before != nil {
		difference = signed(number(s.Unit, *s.Value-*s.Before), *s.Value-*s.Before)
		if s.Unit != ratioUnit { // a ratio is no sum of what was added and removed
			difference = "net " + difference
		}
	}
	text := fmt.Sprintf("%s: %s (%s)", label, value, difference)
	if s.Note != "" {
		text += "; " + s.Note
	}
	return text
}

// ratioUnit marks a statistic that prints with one decimal and without its unit.
const ratioUnit = "ratio"

func number(unit string, value float64) string {
	if unit == ratioUnit {
		return Decimal(value)
	}
	return Count(value)
}

func signed(printed string, value float64) string {
	if value < 0 {
		return printed
	}
	return "+" + printed
}

func sentence(w Wording, m Mark) string {
	if phrases, found := w[DetectorOf(m.ID)]; found {
		return phrases.Mark(m)
	}
	return m.ID
}

func lines(l Lines) string {
	return fmt.Sprintf("+%s -%s", Count(float64(l.Added)), Count(float64(l.Removed)))
}

// Short is a commit name as the text shows it.
func Short(commit string) string {
	return commit[:min(len(commit), commitShown)]
}

// capped joins at most limit items and names the rest.
func capped(items []string, limit int) string {
	if len(items) <= limit {
		return strings.Join(items, "; ")
	}
	return fmt.Sprintf("%s and %d more in `report`", strings.Join(items[:limit], "; "), len(items)-limit)
}

// standingList writes the standing items, up to reportStanding of one rule; the rest of that rule become one line,
// counted by folder, after its last listed item. The answer itself keeps every mark.
func standingList(text *strings.Builder, standing []Mark, w Wording) {
	ruleOf := func(m Mark) string { prefix, _, _ := strings.Cut(m.ID, ":"); return prefix }
	listed, rest := map[string]int{}, map[string][]Mark{}
	for _, m := range standing {
		if rule := ruleOf(m); listed[rule] < reportStanding {
			listed[rule]++
		} else {
			rest[rule] = append(rest[rule], m)
		}
	}
	written := map[string]int{}
	for _, m := range standing {
		rule := ruleOf(m)
		if written[rule] == reportStanding {
			continue
		}
		written[rule]++
		fmt.Fprintf(text, "- %s id: %s\n", sentence(w, m), m.ID)
		if written[rule] == reportStanding && len(rest[rule]) > 0 {
			fmt.Fprintf(text, "- %d more `%s` items%s\n", len(rest[rule]), rule, inFolders(rest[rule]))
		}
	}
}

// inFolders counts items by the first two folders of their first path, the largest first: ", in `src/` 3,
// `docs/plans/` 1"; "" when they have no path.
func inFolders(items []Mark) string {
	var paths []string
	for _, m := range items {
		if len(m.Subject.Paths) > 0 {
			paths = append(paths, m.Subject.Paths[0])
		}
	}
	if len(paths) == 0 {
		return ""
	}
	return ", in " + InFolders(paths)
}

// Folders counts paths by their first two folders ("" for the root), the largest first: the first three, and how many
// lie in other folders. Two levels keep a tree of records per story as one count.
func Folders(paths []string) (named []FolderCount, others int) {
	counts := map[string]int{}
	for _, p := range paths {
		folders := strings.Split(path.Dir(p), "/")
		folder := strings.Join(folders[:min(len(folders), groupLevels)], "/") + "/"
		if folder == "./" {
			folder = ""
		}
		counts[folder]++
	}
	folders := slices.SortedFunc(maps.Keys(counts), func(a, b string) int { return cmp.Or(cmp.Compare(counts[b], counts[a]), strings.Compare(a, b)) })
	named = []FolderCount{}
	for i, folder := range folders {
		if i < snapshot.NamesShown {
			named = append(named, FolderCount{Folder: folder, Files: counts[folder]})
		} else {
			others += counts[folder]
		}
	}
	return named, others
}

// FoldersText says folder counts: "`src/` 3, `docs/plans/` 1, 2 in other folders".
func FoldersText(named []FolderCount, others int) string {
	parts := make([]string, 0, len(named)+1)
	for _, f := range named {
		folder := "`" + f.Folder + "`"
		if f.Folder == "" {
			folder = "the root"
		}
		parts = append(parts, fmt.Sprintf("%s %d", folder, f.Files))
	}
	if others > 0 {
		parts = append(parts, fmt.Sprintf("%d in other folders", others))
	}
	return strings.Join(parts, ", ")
}

// InFolders counts paths by their first two folders, the largest first, the first three named and the rest counted.
func InFolders(paths []string) string {
	return FoldersText(Folders(paths))
}

// headlineBlock writes the areas and the blast radius right after the first line (R-30): the areas that got worse
// with their number of marks (the numbered marks below carry the identifiers), those better and those not analysed.
func headlineBlock(text *strings.Builder, h *Headline, r *Radius) {
	if h != nil {
		var worse, better, notAnalysed []string
		for _, area := range h.Areas {
			switch {
			case area.State == AreaFail:
				worse = append(worse, fmt.Sprintf("%s %d", area.Name, len(area.Marks)))
			case area.State == AreaNotAnalysed:
				notAnalysed = append(notAnalysed, area.Name)
			case area.Better():
				better = append(better, area.Name)
			}
		}
		line := "Areas: none worse"
		if h.Worse > 0 {
			line = fmt.Sprintf("Areas: %d worse (%s)", h.Worse, strings.Join(worse, ", "))
		}
		if h.Better > 0 {
			line += fmt.Sprintf("; %d better (%s)", h.Better, strings.Join(better, ", "))
		}
		if len(notAnalysed) > 0 {
			line += "; not analysed: " + strings.Join(notAnalysed, ", ")
		}
		text.WriteString(line + "\n")
	}
	if r != nil {
		text.WriteString("Blast radius: " + radiusLine(*r) + "\n")
	}
}

// radiusLine says the blast radius in one line: a number with its parts, a lower bound, or why there is none.
func radiusLine(r Radius) string {
	const use = " outside the change use or import what it altered or removed"
	switch {
	case r.State == RadiusNotAnalysed:
		return "not analysed (see Not analysed)"
	case r.Files == 0 && r.State == RadiusAtLeast:
		return "an incomplete count: no file outside the change found that uses or imports what it altered or removed (see Not analysed)"
	case r.Files == 0:
		return "0 files" + use
	}
	files := Plural(r.Files, "file")
	if r.State == RadiusAtLeast {
		files = "at least " + files
	}
	verb := use
	if r.Files == 1 {
		verb = " outside the change uses or imports what it altered or removed"
	}
	return files + verb + " (" + r.Split() + ")"
}

// Split is the radius's parts by role.
func (r Radius) Split() string { return RoleSplit(r.Product, r.Tests, r.Other) }

// Split is the importers' parts by role.
func (i Importers) Split() string { return RoleSplit(i.Product, i.Tests, i.Other) }

// RoleSplit says how many files are product, test and other code: "<n> product, <n> test", and ", <n> other" when
// there are others.
func RoleSplit(product, tests, other int) string {
	split := Count(float64(product)) + " product, " + Count(float64(tests)) + " test"
	if other > 0 {
		split += ", " + Count(float64(other)) + " other"
	}
	return split
}
