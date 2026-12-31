package answer

import (
	"cmp"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/julianzh0/plimsoll/internal/snapshot"
)

// answerBytes is the most bytes an answer's JSON may take (see conventions.AnswerBytes).
const answerBytes = snapshot.AnswerBytes

// rowsFirst is how many rows of one name an answer over its size keeps before it shortens a list of marks.
const rowsFirst = 20

// Left counts the items of each list an answer leaves out to stay within answerBytes: the lists of marks by rule,
// the numbered marks and the not-analysed entries by number; radius paths and evidence lines count theirs in
// Radius.Omitted and Evidence.Omitted.
type Left struct {
	Marks        int           `json:"marks,omitempty"`
	MarksIn      []FolderCount `json:"marksIn,omitempty"` // where the numbered marks left out lie, the places to narrow to
	Resolved     []Group       `json:"resolved,omitempty"`
	ReportOnly   []Group       `json:"reportOnly,omitempty"`
	Touched      []Group       `json:"touched,omitempty"`
	Standing     []Group       `json:"standing,omitempty"`
	Acknowledged []Group       `json:"acknowledged,omitempty"`
	NotAnalysed  int           `json:"notAnalysed,omitempty"`
	Narrowed     int           `json:"narrowed,omitempty"`
}

// Group counts the marks of one rule a list leaves out, by the places to narrow to (Places).
type Group struct {
	Rule    string        `json:"rule"` // the identifiers' part before the colon, such as co-change.pair
	Items   int           `json:"items"`
	Folders []FolderCount `json:"folders"`
}

// Items is how many marks groups count.
func Items(groups []Group) int {
	n := 0
	for _, g := range groups {
		n += g.Items
	}
	return n
}

// Fit shortens the answer's lists until its JSON takes at most answerBytes, the least important first: a run of more
// than rowsFirst rows of one name down to that many, the radius paths, what the repository acknowledges, then what
// stood at the base, what the change touched, what only report counts, what was resolved, the evidence, the detectors'
// rows (the longest run of rows of one name first) and then their notes, what was not analysed (it changes what every
// count means), the paths and names of each mark left (a cycle of hundreds of files is one mark), and the numbered
// marks last. A list of marks loses items of the rule with most items left, keeping each rule's first, so every rule
// stays in view; the numbered marks, ordered by weight, and other lists keep their first item and lose their last; a
// mark keeps the paths and names a sentence names (a pair's two files, the first of a cycle). What it keeps is bounded
// by the rules, not by the repository: an answer that needs more than answerBytes for it is sent whole. a is an answer
// as Assemble gives it: the counts of an answer fitted before are not carried over. Status counts its report-only,
// touched and standing items in lines written first, in the detectors' words w.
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
	places := a.Narrowed // Fit may cut the list it shows; what is left out is placed by all of it
	wholeRows := make([][]Statistic, len(a.Sections))
	for i, s := range a.Sections {
		wholeRows[i] = s.Statistics
	}
	wholeMarks := a.Marks
	var wholeRadius []string
	if a.Radius != nil {
		wholeRadius = a.Radius.Paths
	}
	lists := []struct {
		items *[]Mark
		left  *[]Group
		whole []Mark
	}{{&a.Acknowledged, &a.Left.Acknowledged, a.Acknowledged}, {&a.Standing, &a.Left.Standing, a.Standing},
		{&a.Touched, &a.Left.Touched, a.Touched}, {&a.ReportOnly, &a.Left.ReportOnly, a.ReportOnly},
		{&a.Resolved, &a.Left.Resolved, a.Resolved}}
	for over := size(a) - answerBytes; over > 0; {
		over = cutRows(a.Sections, a.Narrowed, over, rowsFirst)
		if a.Radius != nil {
			over = cut(&a.Radius.Paths, &a.Radius.Omitted, over, 1)
		}
		for _, l := range lists {
			over = cutByRule(l.items, over)
		}
		if a.Evidence != nil {
			over = cut(&a.Evidence.Lines, &a.Evidence.Omitted, over, 1)
		}
		over = cutRows(a.Sections, a.Narrowed, over, 1)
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
		// the places of what was left out are set last and cut only at the floor: an item left out is reached through
		// its place, a place left out would hide every item there
		var named []*[]FolderCount
		for _, l := range lists {
			*l.left = groups(l.whole, *l.items, places)
			for i := range *l.left {
				named = append(named, &(*l.left)[i].Folders)
			}
		}
		a.Left.MarksIn = nil
		if left := wholeMarks[len(a.Marks):]; len(left) > 0 {
			var paths [][]string
			for _, m := range left {
				paths = append(paths, m.Subject.Paths)
			}
			a.Left.MarksIn = Places(paths, places)
			named = append(named, &a.Left.MarksIn)
		}
		if a.Radius != nil {
			a.Radius.OmittedIn = nil
			if left := wholeRadius[len(a.Radius.Paths):]; len(left) > 0 {
				a.Radius.OmittedIn = Places(subjects(left), places)
				named = append(named, &a.Radius.OmittedIn)
			}
		}
		for i := range a.Sections {
			a.Sections[i].OmittedIn = nil
			if left := rowsLeft(wholeRows[i], a.Sections[i].Statistics); len(left) > 0 {
				a.Sections[i].OmittedIn = Places(left, places)
				named = append(named, &a.Sections[i].OmittedIn)
			}
		}
		over = size(a) - answerBytes // the places just set take bytes of their own
		if floor {
			coarsen(named, over)
			return a
		}
	}
	return a
}

// subjects gives each path as the one path of an item.
func subjects(paths []string) [][]string {
	all := make([][]string, 0, len(paths))
	for _, p := range paths {
		all = append(all, []string{p})
	}
	return all
}

// rowsLeft gives the paths of each row of whole that kept leaves out, a pair's two files from its subject.
func rowsLeft(whole, kept []Statistic) [][]string {
	shown := map[string]int{}
	for _, row := range kept {
		shown[row.Name+"\x00"+row.Subject]++
	}
	var left [][]string
	for _, row := range whole {
		if key := row.Name + "\x00" + row.Subject; shown[key] > 0 {
			shown[key]--
		} else if row.Subject != "" {
			left = append(left, strings.Split(row.Subject, " + "))
		}
	}
	return left
}

// coarsen joins places, from the longest list, until about over bytes are gone or every list names one place: the one
// whose join names the most specific place (joinedInto) first, the smallest on a tie, so the starts of names shared
// most closely join before a folder takes in what it holds. A folder or start of a name still reaches all it holds, and
// the places that stay named are the largest.
func coarsen(lists []*[]FolderCount, over int) {
	byName := func(x, y FolderCount) int { return strings.Compare(x.Folder, y.Folder) }
	for _, list := range lists {
		slices.SortFunc(*list, byName) // a place's closest sibling is beside it
	}
	for over > 0 {
		longest := slices.MaxFunc(append([]*[]FolderCount{{}}, lists...), func(x, y *[]FolderCount) int { return cmp.Compare(len(*x), len(*y)) })
		places := *longest
		if len(places) <= 1 {
			break
		}
		at, into := -1, ""
		for i, p := range places {
			target := joinedInto(places, i)
			if target == p.Folder { // the top: a join into itself would change nothing
				continue
			}
			if at < 0 || cmp.Or(cmp.Compare(len(target), len(into)), cmp.Compare(places[at].Files, p.Files)) > 0 {
				at, into = i, target
			}
		}
		joined := places[at]
		places = slices.Delete(places, at, at+1)
		over -= size(joined) + len(",")
		if i, found := slices.BinarySearchFunc(places, FolderCount{Folder: into}, byName); found {
			over += len(strconv.Itoa(places[i].Files+joined.Files)) - len(strconv.Itoa(places[i].Files))
			places[i].Files += joined.Files
		} else {
			places = slices.Insert(places, i, FolderCount{Folder: into, Files: joined.Files})
			over += size(places[i]) + len(",")
		}
		*longest = places
	}
	for _, list := range lists {
		sortPlaces(*list)
	}
}

// joinedInto is the place that places[i] joins: the longest start of its name it shares with a place of its folder
// beside it in name order ("a/ab*" for "a/abc.go" beside "a/abd.go"), so a folder of more files than an answer names is
// reached part by part, and otherwise its folder.
func joinedInto(places []FolderCount, i int) string {
	place := places[i].Folder
	folder := parentPlace(place)
	name := func(p string) string {
		return strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(p, folder), "/"), "*")
	}
	own, shared := name(place), 0
	for _, j := range []int{i - 1, i + 1} {
		if j < 0 || j >= len(places) || parentPlace(places[j].Folder) != folder {
			continue
		}
		n := name(places[j].Folder)
		common := 0
		for common < min(len(own), len(n)) && own[common] == n[common] {
			common++
		}
		shared = max(shared, common)
	}
	if shared = min(shared, len(own)-1); shared <= 0 {
		return folder
	}
	return folder + own[:shared] + "*"
}

// ruleKey is the part of a mark's identifier that names its rule: co-change.pair in co-change.pair:a|b.
func ruleKey(m Mark) string {
	key, _, _ := strings.Cut(m.ID, ":")
	return key
}

// cutByRule drops marks until about over bytes are gone, keeping one of each rule, and says how many bytes are still
// over.
func cutByRule(items *[]Mark, over int) int {
	return cutByKey(items, ruleKey, over, 1)
}

// cutByKey drops items until about over bytes are gone, each the last of the key with the most items kept (of equal
// ones, the key whose last kept item comes later), keeping the first keep of each key, and says how many bytes are still
// over.
func cutByKey[T any](items *[]T, key func(T) string, over, keep int) int {
	byKey := map[string][]int{} // the places of each key's kept items
	for i, item := range *items {
		byKey[key(item)] = append(byKey[key(item)], i)
	}
	dropped := map[int]bool{}
	for over > 0 {
		chosen, at := "", []int(nil)
		for k, places := range byKey {
			if len(places) > keep && (len(places) > len(at) || len(places) == len(at) && places[len(places)-1] > at[len(at)-1]) {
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
// largest code files) that has most rows kept, keeping the first keep of each name in each section and the row of a folder
// asked for by its path, and says how many bytes are still over.
func cutRows(sections []Section, asked []string, over, keep int) int {
	var rows []sectionRow
	for i, s := range sections {
		for _, st := range s.Statistics {
			rows = append(rows, sectionRow{i, st})
		}
	}
	over = cutByKey(&rows, func(r sectionRow) string {
		return strconv.Itoa(r.section) + "\x00" + r.Name + "\x00" + strconv.FormatBool(isAsked(asked, r.Subject))
	}, over, keep)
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
func groups(whole, kept []Mark, places []string) []Group {
	shown := map[string]int{}
	for _, m := range kept {
		shown[ruleKey(m)]++
	}
	var order []string
	paths := map[string][][]string{}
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
			paths[key] = append(paths[key], m.Subject.Paths)
		}
	}
	var left []Group
	for _, key := range order {
		left = append(left, Group{Rule: key, Items: items[key], Folders: Places(paths[key], places)})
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
