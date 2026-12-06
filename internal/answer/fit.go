package answer

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// answerBytes is the most bytes an answer's JSON may take: Claude Code warns when one tool's output passes 10,000
// tokens (code.claude.com/docs/en/mcp, "MCP output limits and warnings"), and shows the agent the JSON. derived: the
// densest answers measured with Claude's tokenizer, status and report on this repository, took 2.33 to 2.38 bytes per
// token, so 10,000 tokens hold at least 23,300 bytes; 22,000 leaves about 5% for an answer denser than those.
const answerBytes = 22_000

// Left counts the items of each list an answer leaves out to stay within answerBytes: the lists of marks by rule,
// the numbered marks and the not-analysed entries by number; radius paths and evidence lines count theirs in
// Radius.Omitted and Evidence.Omitted.
type Left struct {
	Marks        int     `json:"marks,omitempty"`
	Resolved     []Group `json:"resolved,omitempty"`
	ReportOnly   []Group `json:"reportOnly,omitempty"`
	Touched      []Group `json:"touched,omitempty"`
	Standing     []Group `json:"standing,omitempty"`
	Acknowledged []Group `json:"acknowledged,omitempty"`
	NotAnalysed  int     `json:"notAnalysed,omitempty"`
}

// Group counts the marks of one rule a list leaves out, by the folders of their first paths.
type Group struct {
	Rule    string        `json:"rule"` // the identifiers' part before the colon, such as co-change.pair
	Items   int           `json:"items"`
	Folders []FolderCount `json:"folders"`
	Others  int           `json:"others,omitempty"` // the items in folders not named
}

// Items is how many marks groups count.
func Items(groups []Group) int {
	n := 0
	for _, g := range groups {
		n += g.Items
	}
	return n
}

// Fit shortens the answer's lists until its JSON takes at most answerBytes, the least important first: the radius
// paths, what the repository acknowledges, then what stood at the base, what the change touched, what only report
// counts, what was resolved, the evidence, the detectors' rows (the section with most rows first) and then their
// notes, what was not analysed (it changes what every count means), the paths and names of each mark left (a cycle of
// hundreds of files is one mark), and the numbered marks last. A list of marks loses items of the rule with most items
// left, keeping each rule's first, so every rule stays in view; the numbered marks, ordered by weight, and other lists
// keep their first item and lose their last; a mark keeps the paths and names a sentence names (a pair's two files,
// the first of a cycle). What it keeps is bounded by the rules, not by the repository: an answer that needs more than
// answerBytes for it is sent whole. a is an answer as Assemble gives it: the counts of an answer fitted before are
// not carried over.
// Status counts its report-only, touched and standing items in lines written first, in the detectors' words w.
func Fit(a Answer, w Wording) Answer {
	if a.Question == Status {
		c := counted(a, w)
		a.Counted = &c
	}
	// Fit shortens copies: the lists, the marks it shortens and the radius and evidence stay whole for the caller.
	a.Marks, a.Acknowledged, a.Standing = slices.Clone(a.Marks), slices.Clone(a.Acknowledged), slices.Clone(a.Standing)
	a.Touched, a.ReportOnly, a.Resolved = slices.Clone(a.Touched), slices.Clone(a.ReportOnly), slices.Clone(a.Resolved)
	a.Sections = slices.Clone(a.Sections)
	if a.Radius != nil {
		r := *a.Radius
		a.Radius = &r
	}
	if a.Evidence != nil {
		e := *a.Evidence
		a.Evidence = &e
	}
	lists := []struct {
		items *[]Mark
		left  *[]Group
		whole []Mark
	}{{&a.Acknowledged, &a.Left.Acknowledged, a.Acknowledged}, {&a.Standing, &a.Left.Standing, a.Standing},
		{&a.Touched, &a.Left.Touched, a.Touched}, {&a.ReportOnly, &a.Left.ReportOnly, a.ReportOnly},
		{&a.Resolved, &a.Left.Resolved, a.Resolved}}
	for over := size(a) - answerBytes; over > 0; {
		if a.Radius != nil {
			over = cut(&a.Radius.Paths, &a.Radius.Omitted, over, 1)
		}
		for _, l := range lists {
			over = cutByRule(l.items, over)
		}
		if a.Evidence != nil {
			over = cut(&a.Evidence.Lines, &a.Evidence.Omitted, over, 1)
		}
		over = cutRows(a.Sections, over)
		for i := range a.Sections {
			over = cut(&a.Sections[i].Notes, &a.Sections[i].Omitted, over, 1)
		}
		over = cut(&a.NotAnalysed, &a.Left.NotAnalysed, over, 1)
		for _, marks := range [][]Mark{a.Acknowledged, a.Standing, a.Touched, a.ReportOnly, a.Resolved, a.Marks} {
			for i := len(marks) - 1; i >= 0; i-- {
				s := &marks[i].Subject
				over = cut(&s.Paths, &s.PathsLeft, over, snapshot.NamesShown)
				over = cut(&s.Names, &s.NamesLeft, over, snapshot.NamesShown)
			}
		}
		over = cut(&a.Marks, &a.Left.Marks, over, 1)
		for _, l := range lists {
			*l.left = groups(l.whole, *l.items)
		}
		if over > 0 {
			return a // every list is down to what it keeps: nothing more to shorten
		}
		over = size(a) - answerBytes // the counts just set take bytes of their own
	}
	return a
}

// ruleKey is the part of a mark's identifier that names its rule: co-change.pair in co-change.pair:a|b.
func ruleKey(m Mark) string {
	key, _, _ := strings.Cut(m.ID, ":")
	return key
}

// cutByRule drops marks until about over bytes are gone, each the last of the rule with the most marks kept (of
// equal ones, the rule whose last kept mark comes later), keeping one of each rule, and says how many bytes are still
// over.
func cutByRule(items *[]Mark, over int) int {
	byRule := map[string][]int{} // the places of each rule's kept marks
	for i, m := range *items {
		byRule[ruleKey(m)] = append(byRule[ruleKey(m)], i)
	}
	dropped := map[int]bool{}
	for over > 0 {
		rule, at := "", []int(nil)
		for key, places := range byRule {
			if len(places) > 1 && (len(places) > len(at) || len(places) == len(at) && places[len(places)-1] > at[len(at)-1]) {
				rule, at = key, places
			}
		}
		if at == nil {
			break
		}
		last := at[len(at)-1]
		over -= size((*items)[last]) + len(",")
		dropped[last] = true
		byRule[rule] = at[:len(at)-1]
	}
	if len(dropped) > 0 {
		kept := make([]Mark, 0, len(*items)-len(dropped))
		for i, m := range *items {
			if !dropped[i] {
				kept = append(kept, m)
			}
		}
		*items = kept
	}
	return over
}

// cutRows drops rows until about over bytes are gone, each the last of the section with the most rows kept (of equal
// ones, the later section), keeping each section's first, and says how many bytes are still over.
func cutRows(sections []Section, over int) int {
	for over > 0 {
		most := -1
		for i, s := range sections {
			if len(s.Statistics) > 1 && (most < 0 || len(s.Statistics) >= len(sections[most].Statistics)) {
				most = i
			}
		}
		if most < 0 {
			break
		}
		s := &sections[most]
		over = cut(&s.Statistics, &s.Omitted, over, len(s.Statistics)-1)
	}
	return over
}

// groups counts the marks of whole that kept leaves out, by rule in the order rules first appear in whole. kept holds
// the first marks of each rule of whole.
func groups(whole, kept []Mark) []Group {
	shown := map[string]int{}
	for _, m := range kept {
		shown[ruleKey(m)]++
	}
	var order []string
	paths := map[string][]string{}
	items := map[string]int{}
	for _, m := range whole {
		key := ruleKey(m)
		if shown[key] > 0 {
			shown[key]--
			continue
		}
		if items[key] == 0 {
			order = append(order, key)
		}
		items[key]++
		if len(m.Subject.Paths) > 0 {
			paths[key] = append(paths[key], m.Subject.Paths[0])
		}
	}
	var left []Group
	for _, key := range order {
		named, others := Folders(paths[key])
		left = append(left, Group{Rule: key, Items: items[key], Folders: named, Others: others})
	}
	return left
}

// cut drops the last items of a list, all but its first keep, until about over bytes are gone, counting them in left,
// and says how many bytes are still over.
func cut[T any](items *[]T, left *int, over, keep int) int {
	for over > 0 && len(*items) > keep {
		last := len(*items) - 1
		over -= size((*items)[last]) + len(",")
		*items = (*items)[:last]
		*left++
	}
	return over
}

func size(v any) int {
	encoded, err := json.Marshal(v)
	if err != nil {
		return 0 // nothing to shorten: the server meets the same error when it encodes the answer, and returns it
	}
	return len(encoded)
}
