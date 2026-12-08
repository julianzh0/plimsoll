package snapshot

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// BanFile is one entry's occurrences in one file on each side and how many of them are new, with the first
// rules.Banned.Lines of the new ones, or of the head's when none is new. Path is the head's path, or the base's for a
// file that is gone.
type BanFile struct {
	Name, Path       string
	Now, Before, New int
	NewLines         []int
	Lines            []int
}

// occurrence is one line on which an entry matches: its number and its text in the view, spaces brought to one.
type occurrence struct {
	line int
	text string
}

// banSide is one side's file an entry may reach, and what that side holds at its path.
type banSide struct {
	file  File
	code  bool // a code file of one of the languages
	entry Entry
	base  int // 1 for the base's side of a file compared, else 0
}

// bansChecked is what matching the admitted entries found, and what it could not say.
type bansChecked struct {
	files       []BanFile
	unchecked   []string // the entries the budget did not admit, or not checked in a file they reach
	nothing     []string // the applied entries that reach no file on either side
	notCompared []string // the files an admitted entry reaches whose content on a side is unknown
}

// bannedFiles are the occurrences of the entries the budget admits in the files they reach, file by file, and the
// names of the entries it does not. An unchanged file is read once for both sides and its lines are kept by content;
// a changed file is compared line by line. A side whose content is unknown (unreadable now, or lacking in a partial
// clone) gives no mark; the file is named when an admitted entry reaches it.
func bannedFiles(rules conventions.Rules, bans []Ban, changes []Change, renamedFrom map[string]string, now, before Tree,
	nowEntries, beforeEntries []Entry, missing []string, readings *Readings, question uint64, budget int64) bansChecked {
	if len(bans) == 0 {
		return bansChecked{}
	}
	nowAt, beforeAt := entriesByPath(nowEntries), entriesByPath(beforeEntries)
	selecting := slices.ContainsFunc(bans, func(b Ban) bool { return b.Files != nil })
	lacks := map[string]bool{} // the base's changed files a partial clone lacks
	for _, path := range lackingAtBase(beforeEntries, missing) {
		lacks[path] = true
	}
	heads, bases := banTargets(now, nowEntries, selecting, nil), banTargets(before, beforeEntries, selecting, lacks)
	target := make(map[string]bool, len(heads))
	for _, path := range heads {
		target[path] = true
	}
	changed, renamedAway, renamedTo := map[string]bool{}, map[string]bool{}, map[string]string{} // away: to a path the head's entries reach
	for _, c := range changes {
		changed[c.Path] = true
		renamedAway[c.From] = target[c.Path]
		if c.From != "" {
			renamedTo[c.From] = c.Path
		}
	}
	var charged []banSide // each content once: the head's, and the base's where it differs
	for _, path := range heads {
		if side, found := banSideOf(rules, now, nowAt, path, nil); found {
			charged = append(charged, side)
		}
	}
	for _, path := range bases {
		if _, at := nowAt[path]; !at || changed[path] {
			if side, found := banSideOf(rules, before, beforeAt, path, lacks); found {
				charged = append(charged, side)
			}
		}
	}
	search := newBanSearch(bans)
	unchecked, nothing := withinBudget(rules, search, charged, budget, readings, question)
	if len(unchecked)+len(nothing) == len(bans) {
		return bansChecked{unchecked: unchecked, nothing: nothing}
	}
	admitted := tableDigest(search, "admitted")
	var noting sync.Mutex
	stopped := map[string]bool{} // the entries not checked in a file they reach (see fileMatches.of)
	var notCompared []string
	stop := func(entry int) {
		noting.Lock()
		defer noting.Unlock()
		stopped[search.bans[entry].Name] = true
	}
	unknown := func(path string, side banSide) bool { // a side's content is unknown: named when an admitted entry reaches it
		if !search.reachOn(rules, side).some() {
			return false
		}
		noting.Lock()
		notCompared = append(notCompared, path)
		noting.Unlock()
		return true
	}
	limit := rules.Banned.Lines
	// compared are a file's marks, one entry at a time: its occurrences on each side it reaches are made, counted and
	// dropped before the next entry's, so what is held grows with the file, never with its entries times its lines.
	compared := func(path string, head, base banSide, added func() []LineRange) []BanFile {
		var at []*fileMatches
		var reach []*banReach
		for _, side := range []banSide{head, base} {
			if side.entry.Content != nil {
				r := search.reachOn(rules, side)
				at, reach = append(at, matchesOf(rules, search, side, r)), append(reach, r)
			}
		}
		var tried []int
		for _, m := range at {
			tried = append(tried, m.entries()...)
		}
		slices.Sort(tried)
		var found []BanFile
		for _, entry := range slices.Compact(tried) {
			ban, checked := search.bans[entry], true
			var sides [2][]occurrence
			for k, m := range at {
				if reach[k].of(entry) {
					var ok bool
					if sides[m.side.base], ok = m.of(entry); !ok {
						checked = false
					}
				}
			}
			now, before := sides[0], sides[1]
			switch {
			case !checked:
				stop(entry)
			case len(now)+len(before) > 0:
				var fresh []int
				if len(before) == 0 {
					fresh = newLines(now, nil, nil) // every line is new, wherever the change added it
				} else {
					fresh = newLines(now, before, added())
				}
				f := BanFile{Name: ban.Name, Path: path, Now: len(now), Before: len(before), New: len(fresh),
					NewLines: slices.Clone(fresh[:min(len(fresh), limit)])}
				if len(fresh) == 0 { // the lines explain lists: the new ones, else the head's
					for _, o := range now[:min(len(now), limit)] {
						f.Lines = append(f.Lines, o.line)
					}
				}
				found = append(found, f)
			}
		}
		return found
	}
	atHead := func(path string) []BanFile {
		head, found := banSideOf(rules, now, nowAt, path, nil)
		switch {
		case !found:
			return nil
		case !known(head.entry):
			unknown(path, head)
			return nil
		}
		if !changed[path] {
			var marks []BanFile
			for entry, kept := range readings.banLines(rules, search, admitted, head, question) {
				switch ban := search.bans[entry]; {
				case !kept.checked:
					stop(entry)
				case kept.count > 0:
					marks = append(marks, BanFile{Name: ban.Name, Path: path, Now: kept.count, Before: kept.count, Lines: kept.lines})
				}
			}
			slices.SortFunc(marks, func(a, b BanFile) int { return cmp.Compare(a.Name, b.Name) })
			return marks
		}
		from := cmp.Or(renamedFrom[path], path)
		base, found := banSideOf(rules, before, beforeAt, from, lacks)
		found = found && (base.code || selecting) // a plain file no entry selects was not charged, and no entry reaches it
		if found && !known(base.entry) {          // the base a clone lacks: named where an entry reaches it, else no base
			if unknown(from, base) {
				return nil
			}
			found = false
		}
		base.base = 1
		if !found {
			base = banSide{base: 1}
		}
		return compared(path, head, base, sync.OnceValue(func() []LineRange { return compareLines(base.entry.Content, head.entry.Content).added }))
	}
	gone := func(path string) []BanFile {
		if target[path] || renamedAway[path] { // compared at the head; a file now binary, generated or out of reach is not
			return nil
		}
		base, found := banSideOf(rules, before, beforeAt, path, lacks)
		switch {
		case !found:
			return nil
		case !known(base.entry):
			unknown(path, base)
			return nil
		}
		base.base = 1
		return compared(cmp.Or(renamedTo[path], path), banSide{}, base, func() []LineRange { return nil }) // a paired rename keeps the new path
	}
	perPath := make([][]BanFile, len(heads)+len(bases))
	parallel(len(perPath), func(i int) {
		if i < len(heads) {
			perPath[i] = atHead(heads[i])
		} else {
			perPath[i] = gone(bases[i-len(heads)])
		}
	})
	slices.Sort(notCompared)
	off := map[string]bool{} // an applied entry's name is its own
	for _, name := range unchecked {
		off[name] = true
	}
	unchecked = nil
	for _, ban := range search.bans {
		if off[ban.Name] || stopped[ban.Name] {
			unchecked = append(unchecked, ban.Name)
		}
	}
	return bansChecked{slices.DeleteFunc(slices.Concat(perPath...), func(f BanFile) bool { return stopped[f.Name] }), unchecked, nothing, notCompared}
}

// withinBudget admits, in table order, the entries a question's budget holds, each charged the work its matching would
// spend before any is matched, and gives the names of the others. An entry is charged, on every file it reaches, each
// line it would be tried on (those that hold one of its texts, or all of them when it has none) at its bytes and one,
// times its compiled instructions. Finding those lines, and looking at each entry for each file, is charged twice, for
// the charge and for the match, each unit at searchUnits; when that alone passes the budget, no entry is admitted, and
// the searches, counting their work together as they run, stop once it would. What is admitted does not depend on the
// order the files are charged in. Nor does what its marks hold: each mark, and each line it would keep (those of its
// texts, at most rules.Banned.Lines), is charged its bytes against the table's memory, of which its patterns took their
// part.
func withinBudget(rules conventions.Rules, search *banSearch, sides []banSide, budget int64, readings *Readings, question uint64) (unchecked, nothing []string) {
	digest := tableDigest(search, "all")
	costs, held := make([]atomic.Int64, len(search.bans)), make([]atomic.Int64, len(search.bans))
	reached := make([]atomic.Bool, len(search.bans)) // an entry reaches a file on either side
	var found atomic.Int64                           // the searches' work, counted as they run
	parallel(len(sides), func(i int) {
		content := sides[i].entry.Content
		if 2*searchUnits*found.Load() > budget {
			return
		}
		reach, lines := search.reachOn(rules, sides[i]), map[int]int64{} // per entry tried here, the lines it would be tried on
		looks, visits := 0, int64(0)                                     // entries looked at here, and the visits they count, each charged as it is
		over := func(entry int) bool {
			looks, visits = looks+1, visits+search.visitsOf(entry)
			return looks%1024 == 0 && 2*searchUnits*(found.Load()+visits*visitUnits) > budget
		}
		defer func() { found.Add(visits * visitUnits) }()
		reaching := false
		for entry := range search.bans { // every entry on every side, so the work counted is the same in any order
			if over(entry) {
				return
			}
			if reach.of(entry) {
				if !reached[entry].Load() { // a flag set once: no processor writes it again
					reached[entry].Store(true)
				}
				reaching = true
			}
		}
		if content == nil || !reaching { // a file no entry reaches is not searched
			return
		}
		charge, searched := readings.banCharge(search, digest, sides[i], question, &found, budget/(2*searchUnits))
		if !searched { // a search counts its own work as it goes; a kept charge counts as the search it saves
			found.Add(charge.work)
		}
		for _, text := range charge.texts { // the entries of a text are charged its lines each
			for _, entry := range search.out[text.state] {
				if over(entry) {
					return
				}
				if search.candidate(entry, sides[i].code) && reach.of(entry) {
					costs[entry].Add(min(search.cost(entry, text.searched), budget+1))
					lines[entry] += text.lines
				}
			}
		}
		var all int64 // the content's lines, counted once for every entry that has no text to find them by
		for _, entry := range search.bareFor(sides[i].code) {
			if over(entry) {
				return
			}
			if reach.of(entry) {
				if all == 0 {
					all = int64(bytes.Count(content, []byte{'\n'})) + 1
				}
				costs[entry].Add(min(search.cost(entry, int64(len(content))+1), budget+1)) // every line, its bytes and one each
				lines[entry] = all
			}
		}
		for entry, n := range lines {
			held[entry].Add(markBytes + lineBytes*min(n, int64(rules.Banned.Lines)))
		}
	})
	memory := int64(rules.Banned.Memory)
	for _, ban := range search.bans {
		memory -= int64(ban.memory)
	}
	on := make([]bool, len(search.bans))
	spent := 2 * searchUnits * found.Load()
	for i, ban := range search.bans {
		switch cost, holds := costs[i].Load(), held[i].Load(); {
		case spent > budget || cost > budget-spent || holds > memory:
			unchecked = append(unchecked, ban.Name)
		case !reached[i].Load():
			nothing = append(nothing, ban.Name)
		default:
			spent, memory = spent+cost, memory-holds
			on[i] = true
		}
	}
	search.admit(on)
	return unchecked, nothing
}

// banCharge is what finding a content's lines costs, and the bytes of the lines each text is on, each with one: what
// trying an entry on them costs follows from its own size (see banSearch.cost).
type banCharge struct {
	work  int64
	texts []textCharge
}

type textCharge struct {
	state           int
	searched, lines int64
}

// banCharge is a content's charge for the entries of a table, kept by the content, the table and the kind of file. A
// search that stops past the work given is not kept: its charge is the work alone.
func (rs *Readings) banCharge(search *banSearch, digest string, side banSide, question uint64, spent *atomic.Int64, limit int64) (charge banCharge, searched bool) {
	content := side.entry.Content
	charge = keptOrMade(rs, &rs.banCharges, contentKey("bancharge\x00"+digest+strconv.FormatBool(side.code), content), question, func() (banCharge, bool) {
		searched = true
		hits, work, whole := search.hits(content, side.code, spent, limit)
		charge := banCharge{work: work}
		if len(hits) == 0 {
			return charge, whole
		}
		newlines := linesOf(content)
		for _, h := range hits {
			var searched int64
			for _, line := range h.lines {
				searched += int64(len(lineText(content, newlines, LineRange{Start: line + 1, End: line + 1}))) + 1
			}
			charge.texts = append(charge.texts, textCharge{state: h.state, searched: searched, lines: int64(len(h.lines))})
		}
		return charge, whole
	})
	return charge, searched
}

// tableDigest names the entries of a search that are on, by what decides their matching, so that two tables that
// match alike share what is kept.
func tableDigest(search *banSearch, purpose string) string {
	h := sha256.New()
	_, _ = h.Write([]byte(purpose)) // a hash's Write never fails
	for i, ban := range search.bans {
		if search.on[i] { // each part after its length, so that no two tables give one digest
			parts := []string{strconv.Itoa(i), ban.Name, ban.text, strconv.FormatBool(ban.Comments), strconv.Itoa(len(ban.Files)), strconv.Itoa(len(ban.Allowed)), strconv.Itoa(len(ban.Kinds))}
			for _, part := range slices.Concat(parts, texts(slices.Concat(ban.Files, ban.Allowed)), ban.Kinds) {
				_, _ = h.Write(strconv.AppendInt(nil, int64(len(part)), 10))
				_, _ = h.Write([]byte(":" + part))
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// keptLines are what an unchanged file keeps of one entry's occurrences: how many, and the first lines of them; an
// entry not checked there keeps nothing.
type keptLines struct {
	checked bool
	count   int
	lines   []int
}

// banLines are an unchanged file's occurrences per admitted entry that reaches it, the entries with none left out,
// kept by the admitted table, its path, which decides its language, the entries that reach it, and its content.
func (rs *Readings) banLines(rules conventions.Rules, search *banSearch, digest string, side banSide, question uint64) map[int]keptLines {
	// what decides which entries reach the file: the digest names their path patterns and kinds, the rest is the file's
	language, _ := rules.LanguageOf(side.file.Path)                                                                                                      // a shared suffix's language follows the repository's other files
	key := fmt.Sprintf("bans\x00%s\x00%s\x00%s\x00%v\x00%t\x00%s\x00", digest, side.file.Path, side.file.Kind, side.file.Role, side.code, language.Name) // a git path holds no NUL
	return keptOrMade(rs, &rs.bans, contentKey(key, side.entry.Content), question, func() (map[int]keptLines, bool) {
		reach := search.reachOn(rules, side)
		m, kept := matchesOf(rules, search, side, reach), map[int]keptLines{}
		for _, entry := range m.entries() {
			if !reach.of(entry) {
				continue
			}
			if found, checked := m.of(entry); !checked || len(found) > 0 {
				k := keptLines{checked: checked, count: len(found)}
				for _, o := range found[:min(len(found), rules.Banned.Lines)] {
					k.lines = append(k.lines, o.line)
				}
				kept[entry] = k
			}
		}
		return kept, true
	})
}

// known says whether a side's content of a file is known: read, or binary, which holds no occurrence.
func known(e Entry) bool { return e.Content != nil || e.Binary }

func entriesByPath(entries []Entry) map[string]Entry {
	at := make(map[string]Entry, len(entries))
	for _, e := range entries {
		at[e.Path] = e
	}
	return at
}

// banTargets are the paths a side's entries may reach: its code files, those a partial clone lacks, and, when an entry
// selects files, every other tracked file too.
func banTargets(t Tree, entries []Entry, selecting bool, lacks map[string]bool) []string {
	paths := make([]string, 0, len(t.Files))
	for _, f := range t.Files {
		paths = append(paths, f.Path)
	}
	for _, e := range entries {
		if _, code := fileAt(t, e.Path); !code && (selecting || lacks[e.Path]) {
			paths = append(paths, e.Path)
		}
	}
	return paths
}

// banSideOf is a side's file at a path: its code file, a code file as far as its path tells when its content is one a
// partial clone lacks, or a plain one outside the own file, [ignore] and the skipped folders; found is false for any
// other path.
func banSideOf(rules conventions.Rules, t Tree, at map[string]Entry, path string, lacks map[string]bool) (banSide, bool) {
	if f, inventory := fileAt(t, path); inventory {
		_, language := rules.LanguageOf(path) // a file of the inventory in none of the languages, such as a script, is plain
		return banSide{file: f, code: language, entry: at[path]}, true
	}
	entry, tracked := at[path]
	if !tracked || path == rules.OwnFile || leftOut(rules, path) {
		return banSide{}, false
	}
	if _, language := rules.LanguageOf(path); lacks[path] && language && !excluded(rules, path) && !onPaths(rules, path, rules.GeneratedNames) {
		file := File{Path: path, Role: role(rules, path, nil)}
		if file.Role.IsTest() {
			file.Kind = conventions.KindOf(rules.TestKinds, path)
		}
		return banSide{file: file, code: true, entry: entry}, true
	}
	return banSide{file: File{Path: path}, entry: entry}, true
}

// selectedBy is the paths the own file's entries select by files, outside the own file, its [ignore] and the skipped
// folders; nil when no applied entry has files. Build decides again with the full layout: this is only what to read.
func selectedBy(rules conventions.Rules, own []byte, tracked []string) func(string) bool {
	contents := map[string][]byte{rules.OwnFile: bytes.TrimPrefix(own, []byte(byteOrderMark))}
	o := readOwnFile(rules, contents, tracked, true)
	var patterns []conventions.PathPattern // each distinct pattern once, however many entries name it
	for _, ban := range o.bans.applied {
		for _, p := range ban.Files {
			if !slices.ContainsFunc(patterns, func(q conventions.PathPattern) bool { return q.Text() == p.Text() }) {
				patterns = append(patterns, p)
			}
		}
	}
	if patterns == nil {
		return nil
	}
	rules = withLayout(rules, ownLayout(declaredLayout(rules, contents, nil, tracked), rules, o, tracked))
	return func(path string) bool {
		return path != rules.OwnFile && !leftOut(rules, path) &&
			slices.ContainsFunc(patterns, func(p conventions.PathPattern) bool { return p.Match(path) })
	}
}

// fileAt is the code file of a tree at a path.
func fileAt(t Tree, path string) (File, bool) {
	at, found := slices.BinarySearchFunc(t.Files, path, func(f File, p string) int { return strings.Compare(f.Path, p) })
	if !found {
		return File{}, false
	}
	return t.Files[at], true
}

// banReach tells which entries reach one side's file, by its path and, for a code file, its role (an entry without
// files reaches only code files, an entry with kinds no other file), each of the table's distinct path patterns tried
// on it at most once, however many entries name it.
type banReach struct {
	rules  conventions.Rules
	search *banSearch
	side   banSide
	tried  []int8 // per distinct path pattern: 0 not yet tried, 1 it matches the path, 2 it does not
}

func (s *banSearch) reachOn(rules conventions.Rules, side banSide) *banReach {
	return &banReach{rules: rules, search: s, side: side, tried: make([]int8, len(s.paths))}
}

// some says whether an admitted entry reaches the file.
func (r *banReach) some() bool {
	for entry, on := range r.search.on {
		if on && r.of(entry) {
			return true
		}
	}
	return false
}

func (r *banReach) of(entry int) bool {
	ban, side := r.search.bans[entry], r.side
	matches := func(patterns []int) bool {
		return slices.ContainsFunc(patterns, func(p int) bool {
			if r.tried[p] == 0 {
				r.tried[p] = 2
				if r.search.paths[p].Match(side.file.Path) {
					r.tried[p] = 1
				}
			}
			return r.tried[p] == 1
		})
	}
	of := r.search.reach[entry]
	if !side.code && (ban.Files == nil || ban.Kinds != nil) || ban.Files != nil && !matches(of[0]) || matches(of[1]) {
		return false
	}
	return ban.Kinds == nil || slices.ContainsFunc(ban.Kinds, func(kind string) bool {
		switch kind {
		case r.rules.Banned.Product:
			return side.file.Role == Product
		case r.rules.Banned.Test:
			return side.file.Role == Test || side.file.Role == TestInfrastructure
		}
		return side.file.Kind == kind
	})
}

// fileMatches is one side's file made ready for its entries: the lines that hold each entry's texts, found in one
// search, and the views, built when first needed. An entry's occurrences are made when it is tried, one at a time.
type fileMatches struct {
	side     banSide
	search   *banSearch
	language conventions.Language
	known    bool
	lists    map[int][][]int // per entry, the lines of each of its texts the search found
	bare     []int           // the entries with no text, tried on every line
	newlines []int           // a view keeps the content's line ends where they are
	every    []int
	views    [2]*banView
}

// matchesOf searches a side's file only when an admitted entry reaches it: one that reaches none was not charged.
func matchesOf(rules conventions.Rules, search *banSearch, side banSide, reach *banReach) *fileMatches {
	m := &fileMatches{side: side, search: search}
	if side.entry.Content == nil || !reach.some() {
		return m
	}
	hits, _, _ := search.hits(side.entry.Content, side.code, nil, 0) // its work is charged before
	m.lists, m.bare = search.byEntry(hits, side.code), search.bareFor(side.code)
	if len(m.lists) > 0 || len(m.bare) > 0 {
		m.language, m.known = rules.LanguageOf(side.file.Path)
		m.newlines = linesOf(side.entry.Content)
	}
	return m
}

// entries are the entries tried on the file, in table order.
func (m *fileMatches) entries() []int {
	return slices.Sorted(slices.Values(slices.Concat(slices.Collect(maps.Keys(m.lists)), m.bare)))
}

// of are the lines on which an entry matches, in its view: the code with comments and strings blanked, or the comments
// alone; a file of no language is its plain lines, and has no comments. A match counts where it covers a byte the
// view kept. An entry that may match spaces alone is searched on past a match over blanked text alone while its
// charge here lasts; past it, the entry is not checked here (false).
func (m *fileMatches) of(entry int) ([]occurrence, bool) {
	content := m.side.entry.Content
	var lines []int
	switch of := m.lists[entry]; {
	case len(of) == 1:
		lines = of[0]
	case len(of) > 1:
		lines = slices.Compact(slices.Sorted(slices.Values(slices.Concat(of...))))
	default:
		if m.every == nil {
			m.every = make([]int, len(m.newlines)+1)
			for line := range m.every {
				m.every[line] = line
			}
		}
		lines = m.every
	}
	ban, which := m.search.bans[entry], 0
	if ban.Comments {
		which = 1
	}
	if m.views[which] == nil {
		m.views[which] = viewOf(m.language.Tokens, m.known, content, ban.Comments)
	}
	v, newlines := m.views[which], m.newlines
	var found []occurrence
	textOf := func(line int) []byte {
		return bytes.TrimSuffix(bytes.TrimSuffix(lineText(v.text, newlines, LineRange{Start: line + 1, End: line + 1}), []byte("\n")), []byte("\r"))
	}
	occurs := func(line int, text []byte) occurrence { // spaces collapsed: a line's occurrence is compared by its text
		return occurrence{line: line + 1, text: strings.Join(strings.Fields(string(text)), " ")}
	}
	spare := 0 // the entry was charged two searches a line: the first each line gets, and these for any line
	for _, line := range lines {
		spare += len(textOf(line)) + 1
	}
	for _, line := range lines {
		start, text := lineOffset(newlines, len(content), line+1), textOf(line)
		kept := v.kept[start : start+len(text)]
		if !slices.Contains(kept, true) {
			continue
		}
		if !ban.spaces { // a view blanks to spaces: a match of a pattern that cannot match spaces alone covers a kept byte
			if ban.Pattern.Match(text) {
				found = append(found, occurs(line, text))
			}
			continue
		}
		each := len(text) + 1
		switch first := ban.Pattern.FindIndex(text); { // the first search of a line, which mostly settles it
		case first == nil:
			continue
		case slices.Contains(kept[first[0]:first[1]], true):
			found = append(found, occurs(line, text))
			continue
		}
		// the first match covers blanked text alone: the later ones within what is left, Go finding the first again
		affordable := spare / each
		if affordable < 2 {
			return nil, false
		}
		matches := ban.Pattern.FindAllIndex(text, affordable)[1:]
		spare -= each * min(len(matches)+2, affordable) // the first again, the later ones, and the one finding no more
		switch {
		case slices.ContainsFunc(matches, func(match []int) bool { return slices.Contains(kept[match[0]:match[1]], true) }):
			found = append(found, occurs(line, text))
		case len(matches)+1 == affordable: // matches over blanked text alone past its charge: the entry is not checked here
			return nil, false
		}
	}
	return found, true
}

// banView is a file's text as one view shows it, line ends kept, and which of its bytes the view kept.
type banView struct {
	text []byte
	kept []bool
}

// viewOf is the code view of a content, comments and strings blanked, or its comments view, all else blanked; of a
// file in no language, its code view is all of it and its comments view nothing.
func viewOf(tokens conventions.Tokens, language bool, content []byte, comments bool) *banView {
	v := &banView{text: slices.Clone(content), kept: make([]bool, len(content))}
	for i := range v.kept {
		v.kept[i] = !comments
	}
	if !language {
		if comments {
			clear(v.text)
		}
		return v
	}
	for t := range eachPart(tokens, content, 1, true) {
		switch {
		case comments && t.comment:
			for i := t.start; i < t.end; i++ {
				v.kept[i] = true
			}
		case !comments && (t.comment || t.word && !t.identifier):
			for i := t.start; i < t.end; i++ {
				v.kept[i] = false
			}
		}
	}
	for i, kept := range v.kept {
		if !kept && v.text[i] != '\n' && (v.text[i] != '\r' || i+1 >= len(v.text) || v.text[i+1] != '\n') {
			v.text[i] = ' ' // a line's end, CRLF too, stays where a comment runs to it
		}
	}
	return v
}

// newLines are the head's lines of the new occurrences: for each text, as many as the head has more of it than the
// base, taken first from the lines the change added, then in line order.
func newLines(head, base []occurrence, added []LineRange) []int {
	surplus := map[string]int{}
	for _, o := range head {
		surplus[o.text]++
	}
	for _, o := range base {
		surplus[o.text]--
	}
	isAdded := func(line int) bool { // the ranges are in line order and apart
		i, _ := slices.BinarySearchFunc(added, line, func(r LineRange, line int) int { return cmp.Compare(r.End, line) })
		return i < len(added) && added[i].Start <= line
	}
	var lines []int
	for _, inAdded := range []bool{true, false} {
		for _, o := range head {
			if surplus[o.text] > 0 && isAdded(o.line) == inAdded {
				surplus[o.text]--
				lines = append(lines, o.line)
			}
		}
	}
	slices.Sort(lines)
	return lines
}
