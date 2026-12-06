package answer

import (
	"slices"
	"strings"
)

// narrowHint says how to reach what a list of marks, radius paths or rows leaves out.
const narrowHint = "`report` with `paths` set to their folder or file (both files of a pair) lists them"

// narrow keeps the marks, radius paths and subject rows of a report that lie in one of paths (folders or files,
// relative to the top folder): an answer too long for its size is asked again for less. A mark or row lies there when
// one of its paths does, and those with fewer paths elsewhere come first, so a pair whose two files are named is kept
// before the other pairs of either file; a mark or row without a path stays. The headline and counts stay those of the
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
	// outside is how many of ps lie elsewhere, or -1 when none lies in paths.
	outside := func(ps []string) int {
		if len(ps) > 0 && !slices.ContainsFunc(ps, in) {
			return -1
		}
		return len(ps) - len(slices.DeleteFunc(slices.Clone(ps), func(p string) bool { return !in(p) }))
	}
	marks := func(list []Mark) []Mark {
		kept := slices.DeleteFunc(slices.Clone(list), func(m Mark) bool { return outside(m.Subject.Paths) < 0 })
		slices.SortStableFunc(kept, func(x, y Mark) int { return outside(x.Subject.Paths) - outside(y.Subject.Paths) })
		return kept
	}
	a.Marks, a.Resolved, a.Touched = marks(a.Marks), marks(a.Resolved), marks(a.Touched)
	a.ReportOnly, a.Standing, a.Acknowledged = marks(a.ReportOnly), marks(a.Standing), marks(a.Acknowledged)
	if a.Radius != nil {
		r := *a.Radius
		r.Paths = slices.DeleteFunc(slices.Clone(r.Paths), func(p string) bool { return !in(p) })
		a.Radius = &r
	}
	subject := func(row Statistic) []string {
		if row.Subject == "" {
			return nil
		}
		return strings.Split(row.Subject, " + ")
	}
	a.Sections = slices.Clone(a.Sections)
	for i, s := range a.Sections {
		rows := slices.DeleteFunc(slices.Clone(s.Statistics), func(row Statistic) bool { return outside(subject(row)) < 0 })
		slices.SortStableFunc(rows, func(x, y Statistic) int { return outside(subject(x)) - outside(subject(y)) })
		a.Sections[i].Statistics = rows
	}
	a.Narrowed = paths
	return a
}

// rowsHint says which rows a section left out can be reached: those with a subject; the notes cannot.
const rowsHint = "`report` with `paths` set to a folder or file lists the rows of files there; notes left out are only counted"
