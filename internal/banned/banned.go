// Package banned marks the text a repository bans in its own file: each entry's occurrences, file by file.
package banned

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/julianzh0/plimsoll/internal/answer"
	"github.com/julianzh0/plimsoll/internal/snapshot"
)

const (
	name           = "banned"
	ruleOccurrence = "occurrence"
)

// Detector marks, per applied entry and file, the occurrences the change added and those it found or removed.
type Detector struct{}

// Name is the prefix of the detector's identifiers.
func (Detector) Name() string { return name }

// Detect turns the snapshot's occurrences into marks: new where the base had none, grown where the head has lines of
// a text the base had fewer of, standing where none is new, resolved where none is left. It ran when an entry applies;
// an entry the question's budget did not admit is named as not analysed.
func (Detector) Detect(s snapshot.Snapshot) answer.Findings {
	var f answer.Findings
	if len(s.Bans) > 0 {
		f.Ran(answer.Kind(name, ruleOccurrence))
	}
	for _, entry := range s.BansUnchecked {
		f.NotAnalysed = append(f.NotAnalysed, fmt.Sprintf("banned entry `%s` of `%s` not checked: too costly here", entry, s.OwnFile))
	}
	if len(s.BansNotCompared) > 0 {
		f.NotAnalysed = append(f.NotAnalysed, fmt.Sprintf("banned entries of `%s` not compared in %s without content in this partial clone: %s",
			s.OwnFile, answer.Plural(len(s.BansNotCompared), "file"), answer.Named(s.BansNotCompared)))
	}
	for _, entry := range s.BansReachingNothing {
		f.NotAnalysed = append(f.NotAnalysed, fmt.Sprintf("banned entry `%s` of `%s` checks nothing: it reaches no tracked file", entry, s.OwnFile))
	}
	for _, b := range s.Banned {
		before := float64(b.Before)
		f.Marks = append(f.Marks, answer.Mark{
			ID:         answer.ID(name, ruleOccurrence, b.Name+":"+b.Path),
			Change:     change(b),
			Subject:    answer.Subject{Kind: "ban", Paths: []string{b.Path}, Names: []string{b.Name}},
			Confidence: answer.Candidate,
			Measured:   answer.Measured{Value: float64(b.Now), Before: &before, LimitSource: fmt.Sprintf("the `[[banned]]` table of `%s`", s.OwnFile), Unit: "lines"},
			Hint:       hint(b, s.OwnFile),
		})
	}
	return f
}

func change(b snapshot.BanFile) answer.Change {
	switch {
	case b.New > 0 && b.Before == 0:
		return answer.New
	case b.New > 0:
		return answer.Grown
	case b.Now > 0:
		return answer.Standing
	}
	return answer.Resolved
}

// hint names the new lines, the first snapshot.NamesShown of them, and where the entry gives its reason.
func hint(b snapshot.BanFile, ownFile string) string {
	where := fmt.Sprintf("the entry `%s` of `%s` gives its reason; `explain` lists the lines.", b.Name, ownFile)
	if b.New == 0 {
		return where
	}
	shown := make([]string, 0, snapshot.NamesShown)
	for _, line := range b.NewLines[:min(len(b.NewLines), snapshot.NamesShown)] {
		shown = append(shown, strconv.Itoa(line))
	}
	lines := strings.Join(shown, ", ")
	if left := b.New - len(shown); left > 0 {
		lines += fmt.Sprintf(" and %d more", left)
	}
	return fmt.Sprintf("new at %s %s; %s", map[bool]string{true: "line", false: "lines"}[b.New == 1], lines, where)
}

// Wording is the sentence of one mark.
func (Detector) Wording(m answer.Mark) string {
	entry, path := m.Subject.Names[0], m.Subject.Paths[0]
	now, before := answer.Plural(int(m.Measured.Value), "line"), int(*m.Measured.Before)
	switch m.Change {
	case answer.New, answer.Grown:
		return fmt.Sprintf("This change added text that the banned `%s` matches to `%s`: %s now, %d at the base.", entry, path, now, before)
	case answer.Resolved:
		return fmt.Sprintf("This change removed every line that the banned `%s` matches from `%s`; %d at the base.", entry, path, before)
	case answer.Standing, answer.Touched:
	}
	return fmt.Sprintf("`%s` holds %s that the banned `%s` matches, as at the base.", path, now, entry)
}

// Standing is the detector's part of the standing line.
func (Detector) Standing(items []answer.Mark) string {
	files := map[string]bool{}
	for _, m := range items {
		files[m.Subject.Paths[0]] = true
	}
	return answer.Plural(len(files), "file") + " with text a `[[banned]]` entry bans"
}

// Explain lists the lines of a mark: the new ones of a new or grown mark, every line of a standing one, the counts of
// a resolved one.
func (Detector) Explain(s snapshot.Snapshot, m answer.Mark) []string {
	for _, b := range s.Banned {
		if answer.ID(name, ruleOccurrence, b.Name+":"+b.Path) != m.ID {
			continue
		}
		lines := []string{fmt.Sprintf("now: %s; at the base: %s", answer.Plural(b.Now, "line"), answer.Plural(b.Before, "line"))}
		shown, what, all := b.NewLines, "new", b.New
		if len(shown) == 0 {
			shown, what, all = b.Lines, "standing", b.Now
		}
		for _, line := range shown {
			lines = append(lines, fmt.Sprintf("%s: line %d", what, line))
		}
		if rest := all - len(shown); rest > 0 { // past the lines a mark keeps
			lines = append(lines, "and "+answer.Plural(rest, "more "+what+" line")+", not kept")
		}
		return lines
	}
	return nil
}
