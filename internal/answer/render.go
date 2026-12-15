package answer

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

// groupLevels is how many folders deep paths are counted together: two keep a tree of records per story as one count.
const groupLevels = 2

// commitShown is how many characters of a commit name the text shows; git's own abbreviation depends on the
// object count and could differ between two clones.
const commitShown = 10

// Render writes the text of an answer from the answer alone and the detectors' phrases.
func Render(a Answer, w Wording) string {
	var text strings.Builder
	header(&text, a)
	if len(a.Narrowed) > 0 {
		fmt.Fprintf(&text, "Narrowed to %s%s: of the marks, blast-radius files and file rows, only those that lie there are listed, and what a list leaves out is counted there; the lines above, the history and the rows that name no file are the whole change's, but for a count that says \"in the places asked\".\n", QuotedList(a.Narrowed), inline(a.Left.Narrowed))
	}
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

// ProgramChanged is the note an answer and a refusal carry once the program file the server was started from changed or
// is gone: the server still runs version, and a restart runs what is installed now.
func ProgramChanged(version string) string {
	return fmt.Sprintf("The plimsoll program file this server started from has changed or is gone since it started; this server "+
		"still runs %s, and restarting this session's plimsoll MCP server runs what is installed now.", version)
}

// standingHeading names the marks already over their limit at the base.
const standingHeading = "Standing (already at the base, not counted as grown)"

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
	if a.ProgramChanged != "" {
		fmt.Fprintln(text, a.ProgramChanged)
	}
	headlineBlock(text, a.Headline, a.Radius)
	if a.Question != Explain {
		counts := fmt.Sprintf("%d new, %d grown, %d resolved", a.Counts.New, a.Counts.Grown, a.Counts.Resolved)
		if len(a.ReportOnly) > 0 {
			counts += fmt.Sprintf("; %d more in `report` only", len(a.ReportOnly)+Items(a.Left.ReportOnly))
			if len(a.Narrowed) > 0 {
				counts += " in the places asked"
			}
		}
		text.WriteString(counts + "\n")
	}
	if f := a.Footprint; f != nil {
		ratio := "no product line added"
		if f.TestPerProduct != nil {
			ratio = Decimal(*f.TestPerProduct) + " test lines added per product line added"
		}
		// files changed without a counted line: other files' lines, and those of a file whose content a partial clone
		// lacks, are not counted, and the snapshot records no cause
		if f.Files > 0 && f.Product == (Lines{}) && f.Test == (Lines{}) && f.Docs == (Lines{}) {
			ratio = "no counted line of product, test or documentation code added or removed"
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
	if a.Left.Marks > 0 {
		text.WriteString("- " + leftOutPhrase(a.Left.Marks) + reach(a.Left.Marks, a.Left.MarksIn) + ".\n")
	}
	text.WriteString("\n")
}

func status(text *strings.Builder, a Answer, w Wording) {
	if len(a.Resolved) > 0 {
		ids := make([]string, 0, len(a.Resolved))
		for _, m := range a.Resolved {
			ids = append(ids, m.ID)
		}
		fmt.Fprintf(text, "Resolved: %s%s.\n", strings.Join(ids, "; "), reachableInline(a.Left.Resolved))
	}
	c := counted(a, w)
	if c.ReportOnly != "" {
		fmt.Fprintf(text, "In `report` only (not counted here): %s.\n", c.ReportOnly)
	}
	if c.Touched != "" {
		fmt.Fprintf(text, "Touched but not created by this change (`report` lists them): %s.\n", c.Touched)
	}
	for _, summary := range a.Summaries {
		text.WriteString(summary + "\n")
	}
	fmt.Fprintf(text, "%s: %s.\n", standingHeading, c.Standing)
	if len(a.Acknowledged) > 0 {
		acknowledged := len(a.Acknowledged) + Items(a.Left.Acknowledged)
		fmt.Fprintf(text, "%s acknowledged in `%s`; `report` lists %s.\n", Plural(acknowledged, "standing item"), a.AcknowledgedIn, Them(acknowledged))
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
	fmt.Fprintf(text, "Not analysed: %s%s.\n", strings.Join(whats, "; "), inline(a.Left.NotAnalysed))
}

func report(text *strings.Builder, a Answer, w Wording) {
	if len(a.Resolved) == 0 {
		text.WriteString("Resolved: none.\n")
	} else {
		text.WriteString("Resolved:\n")
		list(text, a.Resolved, a.Left.Resolved, w, true)
	}
	if len(a.ReportOnly) > 0 {
		text.WriteString("In `report` only (not counted in `status`):\n")
		list(text, a.ReportOnly, a.Left.ReportOnly, w, true)
	}
	if len(a.Touched) == 0 {
		text.WriteString("Touched but not created by this change: none.\n")
	} else {
		text.WriteString("Touched but not created by this change:\n")
		list(text, a.Touched, a.Left.Touched, w, true)
	}
	text.WriteString("\n")
	for _, section := range a.Sections {
		text.WriteString(section.Detector + "\n")
		for _, s := range section.Statistics {
			text.WriteString(statistic(s) + "\n")
			if s.Name == RadiusRow && a.Radius != nil && len(a.Radius.Paths) > 0 {
				text.WriteString(radiusFiles(*a.Radius, len(a.Narrowed) > 0) + "\n")
			}
		}
		for _, note := range section.Notes {
			text.WriteString("  " + note + "\n")
		}
		if section.Omitted > 0 {
			text.WriteString("  " + leftOutPhrase(section.Omitted) + reach(section.Omitted, section.OmittedIn) + "\n")
		}
		text.WriteString("\n")
	}
	if len(a.Standing) == 0 {
		text.WriteString(standingHeading + ": none.\n")
	} else {
		text.WriteString(standingHeading + ":\n")
		list(text, a.Standing, a.Left.Standing, w, false)
	}
	if len(a.Acknowledged) > 0 {
		fmt.Fprintf(text, "Acknowledged in `%s` (standing, not listed above):\n", a.AcknowledgedIn)
		list(text, a.Acknowledged, a.Left.Acknowledged, w, false)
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
	text.WriteString(leftOut(a.Left.NotAnalysed))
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
	// a detector whose same-named area is not analysed ran, but measured nothing there: the line says the area's state
	detectors := slices.Clone(a.Detectors)
	if a.Headline != nil {
		for i, detector := range detectors {
			if slices.ContainsFunc(a.Headline.Areas, func(area HeadlineArea) bool { return area.Name == detector && area.State == AreaNotAnalysed }) {
				detectors[i] += " (its area not analysed)"
			}
		}
	}
	fmt.Fprintf(text, "Detectors run: %s.\n", strings.Join(detectors, ", "))
}

// counted is the status lines that count whole lists: those fit wrote before it shortened them, else written now.
func counted(a Answer, w Wording) Counted {
	if a.Counted != nil {
		return *a.Counted
	}
	c := Counted{ReportOnly: byDetector(a.ReportOnly, a, w, "; "), Touched: byDetector(a.Touched, a, w, "; "), Standing: byDetector(a.Standing, a, w, "; ")}
	if c.Standing == "" {
		c.Standing = "none"
	}
	return c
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

// list writes one line per mark, with how to verify it when verify is set, and after a rule's last mark the marks of
// that rule left out, by folder.
func list(text *strings.Builder, marks []Mark, left []Group, w Wording, verify bool) {
	last := map[string]int{}
	for i, m := range marks {
		last[ruleKey(m)] = i
	}
	for i, m := range marks {
		if verify {
			fmt.Fprintf(text, "- %s\n  verify: %s id: %s\n", sentence(w, m), m.Hint, m.ID)
		} else {
			fmt.Fprintf(text, "- %s id: %s\n", sentence(w, m), m.ID)
		}
		for _, g := range left {
			if g.Rule == ruleKey(m) && last[g.Rule] == i {
				fmt.Fprintf(text, "- %s%s\n", Plural(g.Items, "more `"+g.Rule+"` item"), reach(g.Items, g.Folders))
			}
		}
	}
}

// placesText is ", in " and the places of items left out; "" when there are none.
func placesText(places []FolderCount) string {
	if len(places) == 0 {
		return ""
	}
	return ", in " + FoldersText(places, 0)
}

// radiusFiles is the report row of the radius files the answer keeps, and how many more of each part it leaves out:
// the paths are product files first, then tests, then the rest, so those left out are the last parts' first. Narrowed
// paths are no longer the whole change's parts: only their number is said.
func radiusFiles(r Radius, narrowed bool) string {
	listed := QuotedList(r.Paths)
	if r.Omitted > 0 && narrowed {
		listed += fmt.Sprintf(" and %s more%s", Count(float64(r.Omitted)), reach(r.Omitted, r.OmittedIn))
	} else if r.Omitted > 0 {
		other := min(r.Omitted, r.Other)
		tests := min(r.Omitted-other, r.Tests)
		listed += fmt.Sprintf(" and %s more (%s)%s", Count(float64(r.Omitted)), RoleSplit(r.Omitted-other-tests, tests, other), reach(r.Omitted, r.OmittedIn))
	}
	return "  " + RadiusRow + " files: " + listed
}

// leftOutPhrase counts the items a list leaves out to keep the answer within its size.
func leftOutPhrase(n int) string {
	return fmt.Sprintf("%d more left out to keep the answer within the size an agent's client shows", n)
}

// leftOut is the line of leftOutPhrase after a list; "" when nothing is left out.
func leftOut(n int) string {
	if n == 0 {
		return ""
	}
	return "- " + leftOutPhrase(n) + ".\n"
}

// reachableInline counts the marks of groups at the end of a one-line list, with their places and how to reach them;
// "" when nothing is left out.
func reachableInline(groups []Group) string {
	if len(groups) == 0 {
		return ""
	}
	var places []FolderCount
	for _, g := range groups {
		places = append(places, g.Folders...)
	}
	return ", and " + leftOutPhrase(Items(groups)) + reach(Items(groups), places)
}

// reach says where n items a list leaves out lie and how to reach them: the places named, and the items no place holds
// (those without a path), which are only counted.
func reach(n int, places []FolderCount) string {
	counted := n
	for _, place := range places {
		counted -= place.Files
	}
	switch {
	case counted == n && n == 1:
		return "; it has no place to narrow to and is only counted"
	case counted == n:
		return "; they have no place to narrow to and are only counted"
	case counted > 0:
		return placesText(places) + "; " + narrowHint + "; " + Agree(counted, "of them has no place to narrow to and is", "of them have no place to narrow to and are") + " only counted"
	default:
		return placesText(places) + "; " + narrowHint
	}
}

// inline is leftOutPhrase at the end of a one-line list; "" when nothing is left out.
func inline(n int) string {
	if n == 0 {
		return ""
	}
	return ", and " + leftOutPhrase(n)
}

// Folders counts paths by their first two folders ("" for the root), the largest first. Two levels keep a tree of
// records per story as one count.
func Folders(paths []string) []FolderCount {
	subjects := make([][]string, 0, len(paths))
	for _, p := range paths {
		subjects = append(subjects, []string{p})
	}
	return Places(subjects, nil)
}

// Places counts items by the place a reader narrows to next to reach them, the largest first, an item given by its
// paths. Without places, the first path's first two folders ("" for the root). Within places (an answer narrowed to
// them), a path outside them as a whole file (the other file of a pair), else the first path one level below the
// place that holds it: a folder ending in "/", or the file itself. Each narrowing to a place named so goes a level
// deeper, down to files.
func Places(subjects [][]string, places []string) []FolderCount {
	counts := map[string]int{}
	for _, paths := range subjects {
		if len(paths) > 0 {
			counts[placeOf(paths, places)]++
		}
	}
	keys := slices.Collect(maps.Keys(counts))
	named := make([]FolderCount, 0, len(keys))
	for _, key := range keys {
		named = append(named, FolderCount{Folder: key, Files: counts[key]})
	}
	sortPlaces(named)
	return named
}

// sortPlaces orders places the largest first, then by name.
func sortPlaces(named []FolderCount) {
	slices.SortFunc(named, func(a, b FolderCount) int {
		return cmp.Or(cmp.Compare(b.Files, a.Files), strings.Compare(a.Folder, b.Folder))
	})
}

func placeOf(paths, places []string) string {
	if len(places) == 0 {
		folders := strings.Split(path.Dir(paths[0]), "/")
		folder := strings.Join(folders[:min(len(folders), groupLevels)], "/") + "/"
		if folder == "./" {
			return ""
		}
		return folder
	}
	if outside := slices.IndexFunc(paths, func(p string) bool { return !within(p, places) }); outside >= 0 {
		return paths[outside]
	}
	p, depth := paths[0], 0
	for _, place := range places {
		if place == p {
			return p
		}
		if prefix, ok := strings.CutSuffix(place, "*"); ok && strings.HasPrefix(p, prefix) {
			depth = max(depth, strings.Count(place, "/"))
		} else if place != "." && strings.HasPrefix(p, place+"/") {
			depth = max(depth, strings.Count(place, "/")+1)
		}
	}
	parts := strings.Split(p, "/")
	if depth+1 >= len(parts) {
		return p
	}
	return strings.Join(parts[:depth+1], "/") + "/"
}

// within says whether p lies in one of places, folders or files relative to the top folder ("." for all).
func within(p string, places []string) bool {
	return slices.ContainsFunc(places, func(place string) bool {
		prefix, isPrefix := strings.CutSuffix(place, "*")
		inFolder := len(p) > len(place) && p[len(place)] == '/' && strings.HasPrefix(p, place)
		return place == "." || p == place || inFolder || isPrefix && strings.HasPrefix(p, prefix)
	})
}

// parentPlace is the folder that holds a place: "a/" for "a/b/", "a/b.go" and "a/b*", "" (the root) for "a/".
func parentPlace(place string) string {
	trimmed := strings.TrimSuffix(strings.TrimSuffix(place, "/"), "*")
	if i := strings.LastIndex(trimmed, "/"); i >= 0 {
		return trimmed[:i+1]
	}
	return ""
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

// headlineBlock writes the areas and the blast radius right after the first line and the program note (R-30): the areas that got worse
// with their number of marks (the numbered marks below carry the identifiers), those better and those not analysed.
func headlineBlock(text *strings.Builder, h *Headline, r *Radius) {
	if h != nil {
		var worse, better, notAnalysed []string
		for _, area := range h.Areas {
			switch {
			case area.State == AreaFail:
				worse = append(worse, fmt.Sprintf("%s %d", area.Name, area.Marks))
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
