package answer

import (
	"path"
	"slices"
	"strings"
)

// narrowHint says how to reach what a list of marks, radius paths or rows leaves out.
const narrowHint = "`report` with `paths` set to a place named here lists them"

// narrow keeps the marks, radius paths and subject rows of a report that lie in one of paths (folders, files or starts
// of names ending in "*", relative to the top folder): an answer too long for its size is asked again for less. A mark
// or row lies there when one of its paths does, and those with fewer paths elsewhere come first, so a pair whose two
// files are named is kept before the other pairs of either file; one whose subject is a named folder itself comes
// before all others, as naming that folder again could not reach it past what lies below it. A mark without a path lies
// in no place, so it goes; a row without one is a section's summary (the blast radius row, a total) and stays. The
// headline and the new, grown and resolved counts stay those of the whole change.
func narrow(a Answer, paths []string) Answer {
	if len(paths) == 0 {
		return a
	}
	in := func(p string) bool { return within(p, paths) }
	// outside is how many of ps lie elsewhere, or -1 when none lies in paths.
	outside := func(ps []string) int {
		if len(ps) > 0 && !slices.ContainsFunc(ps, in) {
			return -1
		}
		return len(ps) - len(slices.DeleteFunc(slices.Clone(ps), func(p string) bool { return !in(p) }))
	}
	order := func(ps []string) int {
		if len(ps) == 1 && isAsked(paths, ps[0]) {
			return -1
		}
		return outside(ps)
	}
	marks := func(list []Mark) []Mark {
		kept := slices.DeleteFunc(slices.Clone(list), func(m Mark) bool { return len(m.Subject.Paths) == 0 || outside(m.Subject.Paths) < 0 })
		slices.SortStableFunc(kept, func(x, y Mark) int { return order(x.Subject.Paths) - order(y.Subject.Paths) })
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
		slices.SortStableFunc(rows, func(x, y Statistic) int { return order(subject(x)) - order(subject(y)) })
		a.Sections[i].Statistics = rows
	}
	a.Narrowed = paths
	return a
}

// isAsked says whether a subject is a folder that paths names itself.
func isAsked(paths []string, subject string) bool {
	return strings.HasSuffix(subject, "/") && slices.Contains(paths, path.Clean(subject))
}
