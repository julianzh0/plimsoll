package shape

import (
	"fmt"
	"strings"

	"github.com/julianzh0/plimsoll/internal/answer"
	"github.com/julianzh0/plimsoll/internal/snapshot"
)

const ruleFolderGrowth = "growth"

// sinceUnit is the unit of a growth mark before the day growth is measured from: its sentence is made from the mark
// alone.
const sinceUnit = "code lines since "

// folderGrowthMarks are the folders over the folder limit that gained enough lines and enough of their size since the
// commit growth is measured from. A base that is no newer than that commit had gained nothing.
func folderGrowthMarks(s snapshot.Snapshot) []answer.Mark {
	lines, share := s.Limits.GrowthLines, s.Limits.GrowthShare
	var marks []answer.Mark
	for _, f := range s.Folders {
		if f.Now.Unknown || f.Base.Unknown || f.Earlier.Unknown || f.Now.Lines == 0 || f.Earlier.Lines == 0 {
			continue
		}
		then := float64(f.Earlier.Lines)
		grew := func(size int) answer.Reading {
			gain := float64(size) - then
			return answer.Reading{Holds: float64(size) > s.Limits.FolderLines.Value && gain >= lines.Value && 100*gain >= share.Value*then}
		}
		base := grew(f.Base.Lines)
		base.Holds = base.Holds && !s.GrowthStart.HoldsBase
		change, found := answer.Compare(base, grew(f.Now.Lines), 1) // readings without a value: never grown
		if !found {
			continue
		}
		total := float64(f.Now.Lines)
		marks = append(marks, answer.Mark{
			ID:         answer.ID(name, ruleFolderGrowth, f.Name),
			Change:     change,
			Subject:    answer.Subject{Kind: "folder", Paths: []string{f.Name}},
			Confidence: answer.Exact,
			Measured:   answer.Measured{Value: total - then, Limit: &lines.Value, LimitSource: lines.Source, Total: &total, Unit: sinceUnit + s.GrowthStart.Day},
			Hint:       "count the code lines of the folder's own files on that day and now.",
		})
	}
	return marks
}

// growthNotMeasured says for what growth was not measured, and why.
func growthNotMeasured(s snapshot.Snapshot) []string {
	days := answer.Plural(int(s.Limits.GrowthDays.Value), "day")
	switch {
	case s.GrowthStart.Unread:
		return []string{"folder growth was not measured: git could not read the commit from " + days + " before HEAD"}
	case s.GrowthStart.Day == "":
		return []string{"folder growth was not measured: no commit in this clone's history is " + days + " older than HEAD"}
	}
	n := 0
	for _, f := range s.Folders {
		if f.Earlier.Unknown && !f.Now.Unknown {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return []string{"growth was not measured for " + answer.Plural(n, "folder") + ": this clone lacks the content some of " + answer.Its(n) + " files had on " + s.GrowthStart.Day}
}

func folderGrowthSentence(change answer.Change, folder string, measured answer.Measured) string {
	now, gain := *measured.Total, measured.Value
	then := now - gain
	sizes := fmt.Sprintf("%s code lines on %s, %s now (%+d, %+.0f %%)",
		answer.Count(then), strings.TrimPrefix(measured.Unit, sinceUnit), answer.Count(now), int(gain), 100*gain/then)
	if change == answer.New {
		return fmt.Sprintf("`%s` is over the folder limit and still growing: %s. Limit: a gain of %s (%s).", folder, sizes, answer.Count(*measured.Limit), measured.LimitSource)
	}
	if change == answer.Resolved {
		return fmt.Sprintf("`%s` is no longer a big folder still growing: %s.", folder, sizes)
	}
	return fmt.Sprintf("`%s` is over the folder limit and still growing, as at the base: %s.", folder, sizes)
}

// folderGrowthEvidence is what a folder's growth was measured from: its three sizes, the limits and its files now.
func folderGrowthEvidence(s snapshot.Snapshot, m answer.Mark) []string {
	f, found := folderNamed(s, m.Subject.Paths[0])
	if !found {
		return nil
	}
	l, day := s.Limits, s.GrowthStart.Day
	lines := []string{"code lines now: " + answer.Count(float64(f.Now.Lines)), olderSizeLine("at the base", f, f.Base), olderSizeLine("on "+day, f, f.Earlier)}
	if s.GrowthStart.HoldsBase {
		lines = append(lines, "the base is no newer than that commit, so the growth counts as new")
	}
	lines = append(lines,
		fmt.Sprintf("%s: the day (UTC) of the first commit back from HEAD, along first parents, that is at least %s older than HEAD (%s)",
			day, answer.Plural(int(l.GrowthDays.Value), "day"), l.GrowthDays.Source),
		fmt.Sprintf("limits: over %s code lines now (%s), a gain of at least %s (%s) and of at least %s %% (%s)",
			answer.Count(l.FolderLines.Value), l.FolderLines.Source, answer.Count(l.GrowthLines.Value), l.GrowthLines.Source, answer.Count(l.GrowthShare.Value), l.GrowthShare.Source))
	return append(lines, countedFiles(s, f.Name)...)
}
