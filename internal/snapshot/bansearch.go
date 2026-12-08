package snapshot

import (
	"regexp/syntax"
	"slices"
	"strings"
	"unicode/utf8"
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
