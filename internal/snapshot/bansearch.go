package snapshot

import (
	"regexp/syntax"
	"slices"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// required is a set of texts one of which every match of a parsed pattern holds, or nil: of the sets its parts give,
// the one whose shortest text is longest. A text is cut to its longest piece without a space or a zero byte, the bytes
// a view puts where it blanks, so that a text a match holds in a view is in the file's content at the same place, and
// without U+FFFD, which a pattern matches on any byte that is no UTF-8.
func required(re *syntax.Regexp) []string {
	switch re.Op {
	case syntax.OpLiteral:
		if re.Flags&syntax.FoldCase != 0 {
			return nil
		}
		if piece := longestPiece(string(re.Rune)); piece != "" {
			return []string{piece}
		}
	case syntax.OpCapture, syntax.OpPlus:
		return required(re.Sub[0])
	case syntax.OpRepeat:
		if re.Min > 0 {
			return required(re.Sub[0])
		}
	case syntax.OpAlternate:
		var set []string
		for _, sub := range re.Sub {
			texts := required(sub)
			if texts == nil {
				return nil
			}
			set = append(set, texts...)
		}
		return set
	case syntax.OpConcat:
		return requiredInConcat(re.Sub)
	case syntax.OpNoMatch, syntax.OpEmptyMatch, syntax.OpCharClass, syntax.OpAnyCharNotNL, syntax.OpAnyChar,
		syntax.OpBeginLine, syntax.OpEndLine, syntax.OpBeginText, syntax.OpEndText, syntax.OpWordBoundary,
		syntax.OpNoWordBoundary, syntax.OpStar, syntax.OpQuest:
	}
	return nil // a class, any character, an empty-width assertion, or what may match nothing: no text is required
}

// requiredInConcat is the set of one part of a concatenation whose shortest text is longest, adjacent texts joined.
func requiredInConcat(subs []*syntax.Regexp) []string {
	var best []string
	run := ""
	for _, sub := range subs {
		var candidate []string
		if sub.Op == syntax.OpLiteral && sub.Flags&syntax.FoldCase == 0 {
			run += string(sub.Rune)
			if piece := longestPiece(run); piece != "" {
				candidate = []string{piece}
			}
		} else {
			run = ""
			candidate = required(sub)
		}
		if shortest(candidate) > shortest(best) {
			best = candidate
		}
	}
	return best
}

// spaced says whether a parsed pattern may match empty text, and whether it may match text of spaces alone, taking
// every empty-width assertion as met: a match of a pattern that cannot holds a byte other than a space.
func spaced(re *syntax.Regexp) (empty, spaces bool) {
	switch re.Op {
	case syntax.OpLiteral:
		return len(re.Rune) == 0, len(re.Rune) > 0 && !slices.ContainsFunc(re.Rune, func(r rune) bool { return r != ' ' })
	case syntax.OpCharClass:
		for i := 0; i+1 < len(re.Rune); i += 2 {
			if re.Rune[i] <= ' ' && ' ' <= re.Rune[i+1] {
				return false, true
			}
		}
		return false, false
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		return false, true
	case syntax.OpCapture, syntax.OpPlus:
		return spaced(re.Sub[0])
	case syntax.OpStar, syntax.OpQuest:
		_, spaces = spaced(re.Sub[0])
		return true, spaces
	case syntax.OpRepeat:
		if re.Max == 0 {
			return true, false
		}
		empty, spaces = spaced(re.Sub[0])
		return empty || re.Min == 0, spaces
	case syntax.OpConcat:
		empty, all := true, true
		for _, sub := range re.Sub {
			e, s := spaced(sub)
			empty, all, spaces = empty && e, all && (e || s), spaces || s
		}
		return empty, all && spaces
	case syntax.OpAlternate:
		for _, sub := range re.Sub {
			e, s := spaced(sub)
			empty, spaces = empty || e, spaces || s
		}
		return empty, spaces
	case syntax.OpNoMatch:
		return false, false
	case syntax.OpEmptyMatch, syntax.OpBeginLine, syntax.OpEndLine, syntax.OpBeginText, syntax.OpEndText,
		syntax.OpWordBoundary, syntax.OpNoWordBoundary:
	}
	return true, false
}

func longestPiece(text string) string {
	best := ""
	for _, piece := range strings.FieldsFunc(text, func(r rune) bool { return r == ' ' || r == 0 || r == utf8.RuneError }) {
		if len(piece) > len(best) {
			best = piece
		}
	}
	return best
}

func shortest(set []string) int {
	if len(set) == 0 {
		return 0
	}
	n := len(set[0])
	for _, text := range set[1:] {
		n = min(n, len(text))
	}
	return n
}

// banSearch finds, in one pass over a file, the lines that hold a required text of each entry (Aho-Corasick over all
// the entries' texts): only those lines can hold a match. An entry without required texts is tried on every line.
type banSearch struct {
	bans  []Ban
	on    []bool                    // per entry: it is admitted (every entry until the budget decides)
	bare  [2][]int                  // the admitted entries without required texts: of code files, and of other files
	live  [2][]bool                 // per state, whether a text ending there belongs to a candidate: of code files, and of other files
	root  [256]int                  // the first state's transitions, whole
	edges [][]edge                  // every other state's transitions, read one by one
	fail  []int                     // per state, the state of its longest proper suffix that is a state
	out   [][]int                   // per state, the entries whose text ends there
	dict  []int                     // per state, the nearest state through failure links with entries, or -1
	paths []conventions.PathPattern // the table's distinct path patterns
	reach [][2][]int                // per entry, its files and its allowed patterns among paths
}

type edge struct {
	b  byte
	to int
}

func newBanSearch(bans []Ban) *banSearch {
	s := &banSearch{bans: bans, on: make([]bool, len(bans)), edges: [][]edge{nil}, out: [][]int{nil}}
	distinct := map[string]int{}
	index := func(patterns []conventions.PathPattern) []int {
		var at []int
		for _, p := range patterns {
			i, seen := distinct[p.Text()]
			if !seen {
				i = len(s.paths)
				distinct[p.Text()] = i
				s.paths = append(s.paths, p)
			}
			if !slices.Contains(at, i) { // an entry's copies of one pattern are tried once: at holds at most the table's distinct ones
				at = append(at, i)
			}
		}
		return at
	}
	for i, ban := range bans {
		s.on[i] = true
		for _, text := range ban.texts {
			state := s.add(text)
			s.out[state] = append(s.out[state], i)
		}
		s.reach = append(s.reach, [2][]int{index(ban.Files), index(ban.Allowed)})
	}
	s.admit(s.on)
	s.link()
	return s
}

// add puts a text into the tree of texts and gives the state it ends in.
func (s *banSearch) add(text string) int {
	state := 0
	for _, b := range []byte(text) {
		next := s.step(state, b)
		if next <= 0 {
			s.edges = append(s.edges, nil)
			s.out = append(s.out, nil)
			next = len(s.edges) - 1
			if state == 0 {
				s.root[b] = next
			} else {
				s.edges[state] = append(s.edges[state], edge{b, next})
			}
		}
		state = next
	}
	return state
}

// link sets each state's failure link and its nearest state with entries, breadth first from the root.
func (s *banSearch) link() {
	s.fail, s.dict = make([]int, len(s.edges)), make([]int, len(s.edges))
	s.dict[0] = -1
	var queue []int
	for _, next := range s.root {
		if next > 0 {
			queue = append(queue, next)
			s.dict[next] = -1
		}
	}
	for len(queue) > 0 {
		state := queue[0]
		queue = queue[1:]
		for _, e := range s.edges[state] {
			f := s.fail[state]
			for f > 0 && s.step(f, e.b) < 0 {
				f = s.fail[f]
			}
			f = max(s.step(f, e.b), 0)
			s.fail[e.to] = f
			if s.dict[e.to] = s.dict[f]; len(s.out[f]) > 0 {
				s.dict[e.to] = f
			}
			queue = append(queue, e.to)
		}
	}
}

// admit keeps only the entries marked on.
// visitsOf is what looking at an entry for one file counts, in visits of visitSlots path patterns each.
func (s *banSearch) visitsOf(entry int) int64 {
	return 1 + int64(max(len(s.reach[entry][0])+len(s.reach[entry][1])-1, 0)/visitSlots)
}

func (s *banSearch) admit(on []bool) {
	s.on, s.bare = on, [2][]int{}
	for plain := range 2 {
		s.live[plain] = make([]bool, len(s.out))
		for state, entries := range s.out {
			s.live[plain][state] = slices.ContainsFunc(entries, func(entry int) bool { return s.candidate(entry, plain == 0) })
		}
	}
	for i, ban := range s.bans {
		if !on[i] || ban.texts != nil {
			continue
		}
		for plain := range 2 {
			if s.candidate(i, plain == 0) {
				s.bare[plain] = append(s.bare[plain], i)
			}
		}
	}
}

// candidate says whether an admitted entry is tried on a code file, or on another file: there only an entry with files
// and no kinds. Its paths, kinds and allowed paths decide apart whether it reaches the file (see banReach.of).
func (s *banSearch) candidate(entry int, code bool) bool {
	ban := s.bans[entry]
	return s.on[entry] && (code || ban.Files != nil && ban.Kinds == nil)
}

// bareFor are the admitted entries without required texts tried on a code file, or on another file.
func (s *banSearch) bareFor(code bool) []int {
	if code {
		return s.bare[0]
	}
	return s.bare[1]
}

// step is a state's transition on a byte without failure links: the next state, 0 from the first state when none
// leads on, or -1 from another state when none leads on.
func (s *banSearch) step(state int, b byte) int {
	if state == 0 {
		return s.root[b]
	}
	for _, e := range s.edges[state] {
		if e.b == b {
			return e.to
		}
	}
	return -1
}

// workShared is how often a search counts its work in the total shared with the searches beside it, in units: each
// may pass the total's limit by at most this, a few microseconds of search, while counting stays rare against each
// unit's own work.
const workShared = 1 << 12

// banHit is a text's lines, by index from 0: the text of the entries that end in one state, shared by all of them.
type banHit struct {
	state int
	lines []int
}

// hits are the texts of a file's candidates that its content holds, each with its lines, the work spent finding them
// (a byte read, an edge read or a link followed is one unit), and whether the search ended. Its work is counted in spent as well,
// shared with the searches beside it, while it runs: past limit it stops, with no hits. A nil spent sets no limit.
func (s *banSearch) hits(content []byte, code bool, spent *atomic.Int64, limit int64) (hits []banHit, work int64, whole bool) {
	var counted int64 // the work counted in spent
	if spent != nil {
		defer func() { spent.Add(work - counted) }()
	}
	live := s.live[1]
	if code {
		live = s.live[0]
	}
	at := map[int]int{} // a state's place in hits
	state, line := 0, 0
	for _, b := range content {
		if work++; spent != nil && work-counted >= workShared {
			total := spent.Add(work - counted)
			if counted = work; total > limit {
				return nil, work, false
			}
		}
		if b == '\n' {
			line++
		}
		work += int64(len(s.edges[state])) // a step reads a state's edges one by one, the first state's none
		next := s.step(state, b)
		for state > 0 && next < 0 {
			state = s.fail[state]
			work += 1 + int64(len(s.edges[state]))
			next = s.step(state, b)
		}
		state = max(next, 0)
		for found := state; found > 0; found = s.dict[found] { // the state, then each shorter text ending here
			work++
			if !live[found] {
				continue
			}
			i, seen := at[found]
			if !seen {
				i = len(hits)
				at[found] = i
				hits = append(hits, banHit{state: found})
			}
			if h := &hits[i]; len(h.lines) == 0 || h.lines[len(h.lines)-1] != line {
				h.lines = append(h.lines, line)
			}
		}
	}
	return hits, work, true
}

// byEntry are, for each candidate whose texts a file holds, the lines of each of those texts.
func (s *banSearch) byEntry(hits []banHit, code bool) map[int][][]int {
	lists := map[int][][]int{}
	for _, h := range hits {
		for _, entry := range s.out[h.state] {
			if s.candidate(entry, code) {
				lists[entry] = append(lists[entry], h.lines)
			}
		}
	}
	return lists
}

// cost is what trying an entry on lines of the bytes given, each with one, would spend: twice for an entry that may
// match spaces alone (see fileMatches.of).
func (s *banSearch) cost(entry int, searched int64) int64 {
	if s.bans[entry].spaces {
		searched *= 2
	}
	return searched * s.bans[entry].program // a program holds at most BanMemory / instructionBytes: no file overflows it
}

// endsLine says whether every match of a parsed pattern holds a line feed or a carriage return, which a line matched
// without its end never does.
func endsLine(re *syntax.Regexp) bool {
	switch re.Op {
	case syntax.OpLiteral:
		return slices.ContainsFunc(re.Rune, func(r rune) bool { return r == '\n' || r == '\r' })
	case syntax.OpCharClass:
		for i := 0; i+1 < len(re.Rune); i += 2 {
			for r := re.Rune[i]; r <= re.Rune[i+1]; r++ { // ends at the first rune of neither kind
				if r != '\n' && r != '\r' {
					return false
				}
			}
		}
		return len(re.Rune) > 0
	case syntax.OpCapture, syntax.OpPlus:
		return endsLine(re.Sub[0])
	case syntax.OpRepeat:
		return re.Min > 0 && endsLine(re.Sub[0])
	case syntax.OpConcat:
		return slices.ContainsFunc(re.Sub, endsLine)
	case syntax.OpAlternate:
		return !slices.ContainsFunc(re.Sub, func(sub *syntax.Regexp) bool { return !endsLine(sub) })
	case syntax.OpNoMatch, syntax.OpEmptyMatch, syntax.OpAnyCharNotNL, syntax.OpAnyChar, syntax.OpBeginLine,
		syntax.OpEndLine, syntax.OpBeginText, syntax.OpEndText, syntax.OpWordBoundary, syntax.OpNoWordBoundary,
		syntax.OpStar, syntax.OpQuest:
	}
	return false // what may match without either
}
