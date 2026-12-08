package snapshot

import (
	"regexp/syntax"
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
