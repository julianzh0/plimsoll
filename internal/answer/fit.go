package answer

import (
	"cmp"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// answerBytes is the most bytes an answer's JSON may take: Claude Code warns when one tool's output exceeds 10,000
// tokens (code.claude.com/docs/en/mcp, "MCP output limits and warnings"), and shows the agent the JSON. derived: the
// densest answer measured took 2.33 bytes per token (status and report of this repository, 2.33 to 2.46 bytes per token
// counted on Claude Opus 5.5, Sonnet 5.5 and Haiku 5.5, which gave the same counts), so 23,300 bytes take at most
// 10,000 tokens and raise no warning.
const answerBytes = 23_300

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
	Narrowed     int     `json:"narrowed,omitempty"`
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
// counts, what was resolved, the evidence, the detectors' rows (the longest run of rows of one name first) and then their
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
		over = cut(&a.Narrowed, &a.Left.Narrowed, over, 1)
		floor := over > 0 // every list is down to what it keeps: nothing more to shorten
		for _, l := range lists {
			*l.left = groups(l.whole, *l.items)
		}
		over = cutFolders(a.Left, size(a)-answerBytes) // the counts just set take bytes of their own
		if floor {
			return a
		}
	}
	return a
}

// cutFolders drops the last folders of the groups that count what the lists left out, the group with most folders
// first and keeping each group's first, counting their items in Others, and says how many bytes are still over.
func cutFolders(left Left, over int) int {
	var all []*Group
	for _, groups := range [][]Group{left.Acknowledged, left.Standing, left.Touched, left.ReportOnly, left.Resolved} {
		for i := range groups {
			all = append(all, &groups[i])
		}
	}
	for over > 0 {
		g := slices.MaxFunc(append([]*Group{{}}, all...), func(x, y *Group) int { return cmp.Compare(len(x.Folders), len(y.Folders)) })
		if len(g.Folders) <= 1 {
			return over
		}
		last := g.Folders[len(g.Folders)-1]
		over -= size(last) + len(",")
		if g.Others == 0 {
			over += len(`,"others":`) - len("0")
		}
		over += len(strconv.Itoa(g.Others+last.Files)) - len(strconv.Itoa(g.Others))
		g.Folders, g.Others = g.Folders[:len(g.Folders)-1], g.Others+last.Files
	}
	return over
}

// ruleKey is the part of a mark's identifier that names its rule: co-change.pair in co-change.pair:a|b.
func ruleKey(m Mark) string {
	key, _, _ := strings.Cut(m.ID, ":")
	return key
}

// cutByRule drops marks until about over bytes are gone, keeping one of each rule, and says how many bytes are still
// over.
func cutByRule(items *[]Mark, over int) int {
	return cutByKey(items, ruleKey, over)
}

// cutByKey drops items until about over bytes are gone, each the last of the key with the most items kept (of equal
// ones, the key whose last kept item comes later), keeping one of each key, and says how many bytes are still over.
func cutByKey[T any](items *[]T, key func(T) string, over int) int {
	byKey := map[string][]int{} // the places of each key's kept items
	for i, item := range *items {
		byKey[key(item)] = append(byKey[key(item)], i)
	}
	dropped := map[int]bool{}
	for over > 0 {
		chosen, at := "", []int(nil)
		for k, places := range byKey {
			if len(places) > 1 && (len(places) > len(at) || len(places) == len(at) && places[len(places)-1] > at[len(at)-1]) {
				chosen, at = k, places
			}
		}
		if at == nil {
			break
		}
		last := at[len(at)-1]
		over -= size((*items)[last]) + len(",")
		dropped[last] = true
		byKey[chosen] = at[:len(at)-1]
	}
	if len(dropped) > 0 {
		kept := make([]T, 0, len(*items)-len(dropped))
		for i, item := range *items {
			if !dropped[i] {
				kept = append(kept, item)
			}
		}
		*items = kept
	}
	return over
}

// sectionRow is a detector's row with the section it belongs to; only the row is encoded, so it weighs what the row does.
type sectionRow struct {
	section int
	Statistic
}

// cutRows drops rows until about over bytes are gone, each the last of the run of rows with one name (such as the
// largest code files) that has most rows kept, keeping the first of each name in each section, and says how many bytes
// are still over.
func cutRows(sections []Section, over int) int {
	var rows []sectionRow
	for i, s := range sections {
		for _, st := range s.Statistics {
			rows = append(rows, sectionRow{i, st})
		}
	}
	over = cutByKey(&rows, func(r sectionRow) string { return strconv.Itoa(r.section) + "\x00" + r.Name }, over)
	kept := make([][]Statistic, len(sections))
	for _, r := range rows {
		kept[r.section] = append(kept[r.section], r.Statistic)
	}
	for i := range sections {
		sections[i].Omitted += len(sections[i].Statistics) - len(kept[i])
		sections[i].Statistics = nonNil(kept[i])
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
		left = append(left, Group{Rule: key, Items: items[key], Folders: Folders(paths[key])})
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
