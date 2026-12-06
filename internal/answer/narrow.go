package answer

import (
	"slices"
	"strings"
)

// narrowHint says how to reach what a list of marks, radius paths or rows leaves out.
const narrowHint = "`report` with `paths` set to their folder or file (both files of a pair) lists them"

// narrow keeps the marks, radius paths and subject rows of a report that lie in one of paths (folders or files,
// relative to the top folder): an answer too long for its size is asked again for less. A mark lies there when one
// of its paths does, and a mark with more of its paths there comes first, so a pair whose two files are named is kept
// before the other pairs of either file; a row without a subject stays. The headline and counts stay those of the
// whole change.
func narrow(a Answer, paths []string) Answer {
	if len(paths) == 0 {
		return a
	}
	in := func(p string) bool {
		return slices.ContainsFunc(paths, func(place string) bool {
			return place == "." || p == place || strings.HasPrefix(p, place+"/")
		})
	}
	inside := func(m Mark) int {
		n := 0
		for _, p := range m.Subject.Paths {
			if in(p) {
				n++
			}
		}
		return n
	}
	marks := func(list []Mark) []Mark {
		kept := slices.DeleteFunc(slices.Clone(list), func(m Mark) bool { return inside(m) == 0 })
		slices.SortStableFunc(kept, func(x, y Mark) int { return inside(y) - inside(x) })
		return kept
	}
	a.Marks, a.Resolved, a.Touched = marks(a.Marks), marks(a.Resolved), marks(a.Touched)
	a.ReportOnly, a.Standing, a.Acknowledged = marks(a.ReportOnly), marks(a.Standing), marks(a.Acknowledged)
	if a.Radius != nil {
		r := *a.Radius
		r.Paths = slices.DeleteFunc(slices.Clone(r.Paths), func(p string) bool { return !in(p) })
		a.Radius = &r
	}
	a.Sections = slices.Clone(a.Sections)
	for i, s := range a.Sections {
		a.Sections[i].Statistics = slices.DeleteFunc(slices.Clone(s.Statistics), func(row Statistic) bool {
			return row.Subject != "" && !slices.ContainsFunc(strings.Split(row.Subject, " + "), in)
		})
	}
	a.Narrowed = paths
	return a
}

// rowsHint says which rows a section left out can be reached: those with a subject; the notes cannot.
const rowsHint = "`report` with `paths` set to a folder or file lists the rows of files there; notes left out are only counted"
