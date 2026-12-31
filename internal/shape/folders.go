package shape

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/julianzh0/plimsoll/internal/answer"
	"github.com/julianzh0/plimsoll/internal/snapshot"
)

const ruleFolderSize = "folder-size"

// folderSizeMarks compares the code lines of the files directly in each folder with the folder limit. A folder with a
// file that could not be read on a side has no size there, so it gives no item.
func folderSizeMarks(s snapshot.Snapshot) []answer.Mark {
	limit := s.Limits.FolderLines
	var marks []answer.Mark
	for _, f := range s.Folders {
		if f.Now.Unknown || f.Base.Unknown {
			continue
		}
		now, before := float64(f.Now.Lines), float64(f.Base.Lines)
		change, found := answer.Compare(answer.Reading{Holds: before > limit.Value, Value: before}, answer.Reading{Holds: now > limit.Value, Value: now}, limit.Step)
		if !found {
			continue
		}
		m := answer.Mark{
			ID:         answer.ID(name, ruleFolderSize, f.Name),
			Change:     change,
			Subject:    answer.Subject{Kind: "folder", Paths: []string{f.Name}},
			Confidence: answer.Exact,
			Measured:   answer.Measured{Value: now, Limit: &limit.Value, LimitSource: limit.Source, Unit: "code lines"},
			Hint:       "count the lines of the product files directly in it that are neither blank nor comment, without test code, generated files and declaration files, at the base and now.",
		}
		if before > 0 {
			m.Measured.Before = &before
		}
		marks = append(marks, m)
	}
	return marks
}

// foldersNotCompared says how many folders have no size at the base because the clone lacks content there.
func foldersNotCompared(folders []snapshot.Folder) []string {
	n := 0
	for _, f := range folders {
		if f.Base.Unknown && !f.Now.Unknown {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return []string{answer.Agree(n, "folder was", "folders were") + " not compared with the base: this clone lacks the content some of " + answer.Its(n) + " files had there"}
}

// folderRows show each folder that is over the limit with its subfolders, less those that have a row themselves, so a
// folder split into subfolders on paper stays visible; the largest first.
func folderRows(s snapshot.Snapshot) []answer.Statistic {
	rest := make([]int, len(s.Folders)) // the lines no row below shows
	subfolders := make([][]snapshot.Folder, len(s.Folders))
	var shown []int
	for i := len(s.Folders) - 1; i >= 0; i-- { // from the deepest up: a folder's parent stands before it
		f := s.Folders[i]
		rest[i] += f.Now.Lines
		if float64(rest[i]) > s.Limits.FolderLines.Value {
			shown = append(shown, i)
			rest[i] = 0
		}
		if f.Parent >= 0 {
			rest[f.Parent] += rest[i]
			if f.Together > 0 {
				subfolders[f.Parent] = append(subfolders[f.Parent], f)
			}
		}
	}
	largestFirst := func(a, b snapshot.Folder) int {
		return cmp.Or(cmp.Compare(b.Together, a.Together), strings.Compare(a.Name, b.Name))
	}
	slices.SortFunc(shown, func(a, b int) int { return largestFirst(s.Folders[a], s.Folders[b]) })
	var rows []answer.Statistic
	for _, i := range shown {
		f := s.Folders[i]
		note := answer.Plural(f.Now.Lines, "code line") + " in this folder; "
		if len(subfolders[i]) == 0 {
			note += "none in subfolders"
		} else {
			slices.SortFunc(subfolders[i], largestFirst)
			var names []string
			for _, sub := range subfolders[i] {
				names = append(names, path.Base(sub.Name))
			}
			note += fmt.Sprintf("%s in its subfolders (%s); %s together",
				answer.Count(float64(f.Together-f.Now.Lines)), answer.Named(names), answer.Count(float64(f.Together)))
		}
		rows = append(rows, answer.Statistic{Name: "folder", Subject: f.Name, Note: note})
	}
	return rows
}

func folderSizeSentence(change answer.Change, folder string, measured answer.Measured) string {
	limit := fmt.Sprintf("the limit of %s (%s)", answer.Count(*measured.Limit), measured.LimitSource)
	source := "Limit: " + measured.LimitSource + "."
	switch {
	case change == answer.New && measured.Before == nil:
		return fmt.Sprintf("`%s` had no code of its own at the base and has %s code lines now, over the limit of %s. %s",
			folder, answer.Count(measured.Value), answer.Count(*measured.Limit), source)
	case change == answer.New:
		return fmt.Sprintf("`%s` crossed the limit of %s code lines in one folder in this change: %s. %s",
			folder, answer.Count(*measured.Limit), growth(*measured.Before, measured.Value), source)
	case change == answer.Grown:
		return fmt.Sprintf("`%s` grew in this change: %s code lines in its own files, already over the limit of %s at the base. %s",
			folder, growth(*measured.Before, measured.Value), answer.Count(*measured.Limit), source)
	case change == answer.Resolved && measured.Value == 0:
		return fmt.Sprintf("`%s` holds no code any more; it had %s code lines at the base, over %s.", folder, answer.Count(*measured.Before), limit)
	}
	over := "over"
	if change == answer.Resolved {
		over = "no longer over"
	}
	return fmt.Sprintf("`%s` has %s code lines in its own files, %s %s; it had %s at the base.",
		folder, answer.Count(measured.Value), over, limit, answer.Count(*measured.Before))
}

// folderSizeEvidence is what a folder's size was counted from: both sizes and its largest files now.
func folderSizeEvidence(s snapshot.Snapshot, m answer.Mark) []string {
	f, found := folderNamed(s, m.Subject.Paths[0])
	if !found {
		return nil
	}
	limit := fmt.Sprintf("limit: %s code lines (%s)", answer.Count(*m.Measured.Limit), m.Measured.LimitSource)
	if m.Change == answer.Grown {
		limit += "; a folder already over it counts as grown from a rise of " + answer.Count(s.Limits.FolderLines.Step)
	}
	return append([]string{"code lines now: " + answer.Count(float64(f.Now.Lines)), olderSizeLine("at the base", f, f.Base), limit},
		countedFiles(s, f, f.Base, s.Before.Files, "at the base")...)
}

func folderNamed(s snapshot.Snapshot, folder string) (snapshot.Folder, bool) {
	i := slices.IndexFunc(s.Folders, func(f snapshot.Folder) bool { return f.Name == folder })
	if i < 0 {
		return snapshot.Folder{}, false
	}
	return s.Folders[i], true
}

// olderSizeLine is a folder's size on an older side, with the folder it was moved from since.
func olderSizeLine(when string, f snapshot.Folder, size snapshot.FolderSize) string {
	line := "code lines " + when + ": " + answer.Count(float64(size.Lines))
	switch size.Name {
	case f.Name:
	case "":
		line = "no code " + when
	default:
		line += fmt.Sprintf(", as `%s`: more than half of its code lines were moved here, as far as git sees the renames", size.Name)
	}
	return line
}

// countedFiles says what counts toward a folder's size and lists its files now, the largest first, each with its size on
// the older side, whose files are given, when the folder held code there too.
func countedFiles(s snapshot.Snapshot, folder snapshot.Folder, older snapshot.FolderSize, olderFiles []snapshot.File, when string) []string {
	lines := []string{"counted: the lines of the product files directly in it that are neither blank nor comment, without test code, generated files and declaration files"}
	var files []snapshot.File
	for _, file := range s.Now.Files {
		if file.CodeLines > 0 && snapshot.FolderOf(file.Path) == folder.Name {
			files = append(files, file)
		}
	}
	slices.SortStableFunc(files, func(a, b snapshot.File) int { return cmp.Compare(b.CodeLines, a.CodeLines) })
	then := map[string]int{}
	for _, file := range olderFiles {
		then[file.Path] = file.CodeLines
	}
	for _, file := range files {
		line := fmt.Sprintf("`%s`: %s", file.Path, answer.Plural(file.CodeLines, "code line"))
		if older.Name == folder.Name && !older.Unknown {
			if before := then[file.Path]; before > 0 {
				line += ", " + answer.Count(float64(before)) + " " + when
			} else {
				line += ", not there " + when + " under this name"
			}
		}
		lines = append(lines, line)
	}
	return lines
}
