package snapshot

import "regexp/syntax"

// searchUnits is what one unit of the search for texts costs in units of matching, the margin being in
// conventions.BanBudget.
const searchUnits = 3

// visitUnits is what looking at one entry for one file costs, in search units. A question whose entries reach files
// passes them twice, to charge and to match, which withinBudget counts.
const visitUnits = 4

// visitSlots is the path patterns one visit covers: an entry whose files and allowed name more, each of a table's
// patterns up to twice, counts a visit for each visitSlots of them (see banSearch.visitsOf).
const visitSlots = 100

// What an entry takes in memory, per part: a compiled instruction and a rune, each twice for its slice's growth; a
// compiled pattern's fixed part; the search's states per byte of text; what a mark holds; and an int for each line it
// keeps, twice for its slice's growth.
const (
	instructionBytes = 2 * 5 * 8
	runeBytes        = 2 * 4
	patternBytes     = 850
	searchBytes      = 110
	markBytes        = 680
	lineBytes        = 2 * 8
)

// memoryOf is the bytes an entry's pattern takes compiled, with its runes kept once for each node however often it is
// repeated and its text as compiled (a Regexp keeps it), and the bytes the search for its texts takes, at most.
func memoryOf(parsed *syntax.Regexp, ban Ban) int {
	var runes func(re *syntax.Regexp) int
	runes = func(re *syntax.Regexp) int {
		n := len(re.Rune)
		for _, sub := range re.Sub {
			n += runes(sub)
		}
		return n
	}
	texts := 0
	for _, text := range ban.texts {
		texts += len(text)
	}
	return patternBytes + len(withCapture(ban.text)) + int(ban.program)*instructionBytes + runes(parsed)*runeBytes + texts*searchBytes
}

// compiledSize is at least the number of instructions Go's regexp package builds for a parsed pattern, counted on the
// parsed form before anything is simplified or built, so that a pattern too large is refused without building it.
// The count saturates: once it passes limit, it is limit+1.
func compiledSize(re *syntax.Regexp, limit int) int {
	return min(5+instructions(re, limit), limit+1) // the program's first instruction fails, its last matches; the empty capture compiledBans puts in front is three
}

func instructions(re *syntax.Regexp, limit int) int {
	sum := func(subs []*syntax.Regexp, extra int) int {
		n := extra
		for _, sub := range subs {
			if n += instructions(sub, limit); n > limit {
				return limit + 1
			}
		}
		return max(n, 1)
	}
	switch re.Op {
	case syntax.OpLiteral:
		return max(len(re.Rune), 1)
	case syntax.OpCapture:
		return sum(re.Sub, 2)
	case syntax.OpStar, syntax.OpPlus, syntax.OpQuest:
		return sum(re.Sub, 2) // a loop or a choice, and a second one for a star over what can match empty text
	case syntax.OpConcat:
		return sum(re.Sub, 0)
	case syntax.OpAlternate:
		return sum(re.Sub, len(re.Sub)-1)
	case syntax.OpRepeat:
		copies := re.Max // simplifying writes the repeated part out once per copy, each behind a choice
		if copies < 0 {
			copies = re.Min + 1
		}
		each := sum(re.Sub, 2)
		if each > limit || copies > limit/each {
			return limit + 1
		}
		return max(copies*each, 1)
	case syntax.OpNoMatch, syntax.OpEmptyMatch, syntax.OpCharClass, syntax.OpAnyCharNotNL, syntax.OpAnyChar,
		syntax.OpBeginLine, syntax.OpEndLine, syntax.OpBeginText, syntax.OpEndText, syntax.OpWordBoundary,
		syntax.OpNoWordBoundary:
	}
	return 1 // a class, any character, an empty-width assertion, no match or an empty match: one instruction
}
