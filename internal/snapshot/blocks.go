package snapshot

import (
	"regexp"
	"slices"
	"strings"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// masked returns the content with its comments, and the strings its language's scanner reads (C++'s raw strings), as
// spaces, line ends kept, so offsets and line numbers stay those of the file: a line inside either is no directive. The
// strings the token pattern reads stay as written, so a quoted include stays.
func masked(language conventions.Language, content []byte) []byte {
	return withPartsBlanked(language.Tokens, content, func(t token) bool { return t.comment || t.scanned })
}

// withPartsBlanked returns the content with the parts its scanner reads that blank picks as spaces, line ends kept; the content
// itself when it picks none.
func withPartsBlanked(tokens conventions.Tokens, content []byte, blank func(token) bool) []byte {
	out, cloned := content, false
	for t := range eachPart(tokens, content, 1, true) {
		if !blank(t) {
			continue
		}
		if !cloned {
			out, cloned = slices.Clone(content), true
		}
		blankKeepingLines(out[t.start:t.end])
	}
	return out
}

// span is a stretch of a file's text, both ends included, and the name of the block that opens it, if it has one.
type span struct {
	start, end int
	name       string
	place      string // a module's: the name it gives the place inside it, its path attribute (Rust) or its name
}

// closing is the offset of the bracket that closes the one at open, a parenthesis or a brace, or the text's last
// offset when none does.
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
	return len(text) - 1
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
