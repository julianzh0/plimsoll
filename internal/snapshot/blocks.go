package snapshot

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/parse"
)

// masked returns the content with its comments as spaces and its strings that span a line end as quotes, line ends
// (CR and LF) kept, so offsets and line numbers stay those of the file: a line inside a comment is no directive, nor is a line a
// string runs into, which starts with string text. A string on one line stays as written, so a quoted include stays.
func masked(language conventions.Language, content []byte) []byte {
	out := slices.Clone(content)
	for t := range eachPart(language.Tokens, content, 1, true) {
		fill := byte(' ')
		switch {
		case t.word && !t.identifier && bytes.IndexByte(content[t.start:t.end], '\n') >= 0:
			fill = '"'
		case !t.comment:
			continue
		}
		for i := t.start; i < t.end; i++ {
			if out[i] != '\n' && out[i] != '\r' {
				out[i] = fill
			}
		}
	}
	return out
}

// withPartsBlanked returns a copy of the content with the parts its scanner reads that blank picks as spaces, line ends
// kept.
func withPartsBlanked(tokens conventions.Tokens, content []byte, blank func(token) bool) []byte {
	var picked []parse.Capture
	for t := range eachPart(tokens, content, 1, true) {
		if blank(t) {
			picked = append(picked, parse.Capture{Start: t.start, End: t.end})
		}
	}
	return blanked(content, 0, picked)
}

// span is a stretch of a file's text, both ends included, and the name of the block that opens it, if it has one.
type span struct {
	start, end int
	name       string
	place      string // a module's: the name it gives the place inside it, its path attribute (Rust) or its name
}

// closing is the offset of the bracket that closes the one at open, a parenthesis or a brace, or the text's length
// when none does: text[open+1:closing] is what the brackets hold, to the text's end when they stay open.
func closing(text []byte, open int) int {
	opener := text[open]
	closer := map[byte]byte{'(': ')', '{': '}'}[opener]
	depth := 0
	for i := open; i < len(text); i++ {
		switch text[i] {
		case opener:
			depth++
		case closer:
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(text)
}

// withoutComments is a text with every match of a pattern of strings and comments that is a comment blanked: a
// match that starts with a quote is a string and stays, so a comment marker inside one is no comment.
func withoutComments(stringsAndComments *regexp.Regexp, text string) string {
	return stringsAndComments.ReplaceAllStringFunc(text, func(match string) string {
		if match[0] == '"' {
			return match
		}
		return strings.Repeat(" ", len(match))
	})
}
