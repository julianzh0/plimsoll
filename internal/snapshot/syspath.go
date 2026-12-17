package snapshot

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

// fileRoots are the folders of the repository each file adds to its import path at run time, by file: the readings'
// root expressions that are built from the file's own path and literal parts alone (rootOf). Any other expression
// adds nothing.
func fileRoots(readings map[string]reading, tracked map[string]bool) map[string][]string {
	roots := map[string][]string{}
	for file, r := range readings {
		for _, expression := range r.roots {
			if root, known := rootOf(file, expression); known && holdsTracked(tracked, root) {
				roots[file] = append(roots[file], root)
			}
		}
	}
	return roots
}

// holdsTracked says whether a folder holds a tracked path.
func holdsTracked(tracked map[string]bool, folder string) bool {
	if folder == "." {
		return true
	}
	for p := range tracked {
		if strings.HasPrefix(p, folder+"/") {
			return true
		}
	}
	return false
}

// rootToken is one token of a root expression: a dotted name, a quoted string, a number or one other character.
var rootToken = regexp.MustCompile(`^\s*(?:([A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*)|("[^"\\]*"|'[^'\\]*')|([0-9]+)|(\S))`)

// rootOf evaluates the expression of a folder a Python file adds to its import path, from the file's path: `__file__`;
// `Path(__file__)` with `.resolve()`, `.absolute()`, `.parent`, `.parents[n]` and `/ "part"`; `str()`; and
// `os.path.dirname`, `abspath`, `realpath` and `join` of such parts and literal strings. known is false for anything
// else, and for a folder outside the repository.
func rootOf(file, expression string) (folder string, known bool) {
	p := rootParser{text: expression}
	value, fromFile := p.expression(file)
	folder = path.Clean(value)
	if !fromFile || p.failed || strings.TrimSpace(p.text) != "" || leaves(folder) || path.IsAbs(folder) {
		return "", false
	}
	return folder, true
}

// rootParser reads a root expression token by token; failed says it met a form it does not know.
type rootParser struct {
	text   string
	failed bool
}

func (p *rootParser) next() (name, quoted, number, other string) {
	m := rootToken.FindStringSubmatch(p.text)
	if m == nil {
		return "", "", "", ""
	}
	p.text = p.text[len(m[0]):]
	return m[1], m[2], m[3], m[4]
}

func (p *rootParser) peek() string {
	_, _, _, other := (&rootParser{text: p.text}).next()
	return other
}

func (p *rootParser) expect(other string) {
	if _, _, _, got := p.next(); got != other {
		p.failed = true
	}
}

// expression reads a term and the parts joined to it by `/`. fromFile says the value is built from `__file__`.
func (p *rootParser) expression(file string) (value string, fromFile bool) {
	value, fromFile = p.term(file)
	for !p.failed && p.peek() == "/" {
		p.next()
		_, quoted, _, _ := p.next()
		if quoted == "" {
			p.failed = true
			return "", false
		}
		value = path.Join(value, quoted[1:len(quoted)-1])
	}
	return value, fromFile
}

// term reads one value and the attributes and calls after it.
func (p *rootParser) term(file string) (value string, fromFile bool) {
	name, quoted, _, _ := p.next()
	switch name {
	case "":
		if quoted == "" {
			p.failed = true
		}
		return strings.Trim(quoted, `"'`), false
	case "__file__":
		value, fromFile = file, true
	case "str", "Path", "pathlib.Path", "os.path.abspath", "os.path.realpath":
		p.expect("(")
		value, fromFile = p.expression(file)
		p.expect(")")
	case "os.path.dirname":
		p.expect("(")
		value, fromFile = p.expression(file)
		value = path.Dir(value)
		p.expect(")")
	case "os.path.join":
		p.expect("(")
		value, fromFile = p.expression(file)
		for !p.failed && p.peek() == "," {
			p.next()
			part, _ := p.expression(file)
			value = path.Join(value, part)
		}
		p.expect(")")
	default:
		p.failed = true
		return "", false
	}
	return p.attributes(value), fromFile
}

// attributes applies `.resolve()`, `.absolute()`, `.parent` and `.parents[n]` after a value.
func (p *rootParser) attributes(value string) string {
	for !p.failed && p.peek() == "." {
		p.next()
		name, _, _, _ := p.next()
		for strings.HasPrefix(name, "parent.") { // one token holds attributes written one after another
			value, name = path.Dir(value), strings.TrimPrefix(name, "parent.")
		}
		switch name {
		case "resolve", "absolute":
			p.expect("(")
			p.expect(")")
		case "parent":
			value = path.Dir(value)
		case "parents":
			p.expect("[")
			_, _, number, _ := p.next()
			n, err := strconv.Atoi(number)
			p.expect("]")
			if err != nil {
				p.failed = true
			}
			for range n + 1 {
				value = path.Dir(value)
			}
		default:
			p.failed = true
		}
	}
	return value
}
