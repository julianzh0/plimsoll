package snapshot

import (
	"bytes"
	"cmp"
	"slices"
	"strings"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/parse"
)

// TestCopies are the tests a change added that are nearly the same as at least two other tests of the test files it
// touched, with what was not compared.
type TestCopies struct {
	Copies []CopiedTest
	// FilesOver are the touched files with test code past the bound on files read, not compared; CandidatesOver the
	// added tests past the bound on comparisons; NoBase the touched files whose base content could not be read.
	FilesOver, CandidatesOver int
	NoBase                    []string
	// Unlisted are the copied tests past the bound on those listed per file, in the files UnlistedIn.
	Unlisted   int
	UnlistedIn []string
	// The rule's numbers, for the answer to say how tests are compared.
	Window, Others, Files, PerFile int
	Alike                          [2]int
	Source                         string // where the rule's limit comes from
}

// CopiedTest is an added test and the other tests alike: the one it is named a copy of first, the rest by path and line.
type CopiedTest struct {
	TestAt
	Others []TestAt
}

// TestAt is a test by its file, its name (a declared test's name, or the call that holds a test's closure) with its
// place among the tests of that name in the file (1 for the first), and its lines.
type TestAt struct {
	Path, Name         string
	Nth, Line, EndLine int
}

// testsRead are the test functions of a content, and whether the parser read it.
type testsRead struct {
	tests []testFunc
	ok    bool
}

// testFunc is one test function of a file's content: a declared function whose head defines a test, or the closure a
// test call takes.
type testFunc struct {
	name, key                 string
	at                        int // where the test code holding it is looked for: the function, or the closure
	start, end                int
	line, endLine             int
	bodyStart, bodyEnd, stmts int
	broken                    bool
}

// testsOf gives the test functions of a content, wherever they stand (role and test spans are the question's), made
// once per content, entry and grammar; false when the parser could not read it, which is not kept.
func (rs *Readings) testsOf(rules conventions.Rules, language conventions.Language, grammar string, content []byte, question uint64) ([]testFunc, bool) {
	r := keptOrMade(rs, &rs.tests, contentKey("tests\x00"+language.Name+"\x00"+grammar, content), question, func() (testsRead, bool) {
		tree, err := rs.parser.Nodes(grammar, content)
		if err != nil {
			return testsRead{}, false
		}
		return testsRead{testFunctions(rules, language, tree, content), true}, true
	})
	return r.tests, r.ok
}

// testFunctions walks a tree for its tests as the rule was measured: declared functions whose head matches the test
// definition, then the outermost closures of test calls, each with its body and statements.
func testFunctions(rules conventions.Rules, language conventions.Language, tree parse.Tree, content []byte) []testFunc {
	copied := rules.CopiedTestRules
	sh := shapeOf(tree.Nodes)
	t := tableOf(language.Functions, tree)
	lines := linesOf(content)
	nodeAt := map[int]int{} // a declared function's first byte: the first node there, whose body is the test's
	for i, n := range tree.Nodes {
		if _, seen := nodeAt[int(n.Start)]; n.Named && t.declared.has(n) && !seen {
			nodeAt[int(n.Start)] = i
		}
	}
	var found []testFunc
	for i, n := range tree.Nodes {
		if !n.Named || !t.declared.has(n) || sh.parentIn(i, t.misreadIn) {
			continue
		}
		to, ok := t.functionEnd(sh, i)
		if !ok || !testHead(rules, content, int(n.Start)) {
			continue
		}
		b := bodyOf(sh, t, nodeAt[int(n.Start)])
		if b < 0 {
			continue
		}
		start, end := int(n.Start), t.extent(sh, i, to)
		name := functionName(tree, sh, t, i, content)
		body := int(sh.nodes[b].Start)
		found = append(found, testFunc{name: name, key: testKey(language, name+"\x00"+string(content[start:body])),
			at: start, start: start, end: end, line: lines.line(start), endLine: lines.line(max(start, end-1)),
			bodyStart: body, bodyEnd: int(sh.nodes[b].End), stmts: statements(sh, tree, b),
			broken: sh.errorsBefore[to] > sh.errorsBefore[i]})
	}
	for i, n := range tree.Nodes {
		if !n.Named || !t.closures.has(n) {
			continue
		}
		call := testCall(sh, t, copied, content, i)
		if call < 0 || enclosedByTestCall(sh, t, copied, content, call) {
			continue
		}
		b := bodyOf(sh, t, i)
		if b < 0 {
			b = i
		}
		c := sh.nodes[call]
		head := string(content[c.Start:min(n.Start, c.End)])
		found = append(found, testFunc{name: callWord(copied, head), key: testKey(language, "call:"+head),
			at: int(n.Start), start: int(c.Start), end: int(c.End), line: lines.line(int(c.Start)), endLine: lines.line(max(int(c.Start), int(c.End)-1)),
			bodyStart: int(sh.nodes[b].Start), bodyEnd: int(sh.nodes[b].End), stmts: statements(sh, tree, b),
			broken: sh.errorsBefore[sh.endOf(i)] > sh.errorsBefore[i]})
	}
	return found
}

// testCall is the test call that takes the closure at i as an argument, looked for a few nodes up, or -1.
func testCall(sh shape, t table, copied conventions.CopiedTestRules, content []byte, i int) int {
	end := sh.nodes[i].End
	for a, depth := sh.parentOf(i), 0; a >= 0 && depth < copied.CallDepth; a, depth = sh.parentOf(a), depth+1 {
		if t.closures.has(sh.nodes[a]) || t.declared.has(sh.nodes[a]) {
			return -1
		}
		if sh.nodes[a].End >= end && copied.Call.Match(content[sh.nodes[a].Start:]) {
			return a
		}
	}
	return -1
}

// enclosedByTestCall says whether a test call stands inside another test call's closure: a test inside a test.
func enclosedByTestCall(sh shape, t table, copied conventions.CopiedTestRules, content []byte, call int) bool {
	for a := sh.parentOf(call); a >= 0; a = sh.parentOf(a) {
		if !t.closures.has(sh.nodes[a]) {
			continue
		}
		for c, depth := sh.parentOf(a), 0; c >= 0 && depth < copied.CallDepth; c, depth = sh.parentOf(c), depth+1 {
			if copied.Call.Match(content[sh.nodes[c].Start:]) {
				return true
			}
		}
	}
	return false
}

// callWord is the word of a test call that names its test (it, test, testWidgets): the call pattern's word group.
func callWord(copied conventions.CopiedTestRules, head string) string {
	return copied.Call.FindStringSubmatch(head)[copied.Call.SubexpIndex("word")]
}

// testKey is what pairs a test with its base version: its name and head, spaces collapsed, without the cases a
// parametrized test lists there. It is never printed.
func testKey(language conventions.Language, key string) string {
	key = strings.Join(strings.Fields(key), " ")
	for _, opener := range language.CaseLists {
		key = withoutCases(key, opener)
	}
	return strings.Join(strings.Fields(key), " ")
}

// withoutCases removes each occurrence of opener and the cases it opens: the group that follows it, or, after a label,
// the text up to the next comma or the end of the group around it. An opener holding "[" goes with its whole bracket.
func withoutCases(s, opener string) string {
	for from := 0; ; {
		i := strings.Index(s[from:], opener)
		if i < 0 {
			return s
		}
		i += from
		j := i + len(opener)
		for j < len(s) && s[j] == ' ' {
			j++
		}
		var end int
		switch k := strings.IndexByte(opener, '['); {
		case k >= 0:
			end = groupEnd(s, i+k)
		case j < len(s) && strings.IndexByte("([{`", s[j]) >= 0:
			end = groupEnd(s, j)
		default:
			end = labelEnd(s, j)
		}
		s, from = s[:i]+s[end:], i
	}
}

// groupEnd is where the group opened at s[at] closes, just after it, or the end of s when it does not close there.
func groupEnd(s string, at int) int {
	if s[at] == '`' {
		if k := strings.IndexByte(s[at+1:], '`'); k >= 0 {
			return at + k + 2
		}
		return len(s)
	}
	open, shut := s[at], map[byte]byte{'(': ')', '[': ']', '{': '}'}[s[at]]
	depth := 0
	for k := at; k < len(s); k++ {
		switch s[k] {
		case open:
			depth++
		case shut:
			if depth--; depth == 0 {
				return k + 1
			}
		}
	}
	return len(s)
}

// labelEnd is where a labelled value that starts at j ends: at the next comma outside brackets, or the bracket that
// closes the group around it.
func labelEnd(s string, j int) int {
	depth := 0
	for k := j; k < len(s); k++ {
		switch c := s[k]; {
		case c == ',' && depth == 0:
			return k
		case c == '(' || c == '[' || c == '{':
			depth++
		case c == ')' || c == ']' || c == '}':
			if depth == 0 {
				return k
			}
			depth--
		}
	}
	return len(s)
}

// testHead says whether a declared function's first line, one of its first lines (annotations inside the function, as
// in Java, C# and Kotlin), or an attribute or annotation line right above it defines a test.
func testHead(rules conventions.Rules, content []byte, start int) bool {
	def, copied := rules.TestDefinition, rules.CopiedTestRules
	lineStart := bytes.LastIndexByte(content[:start], '\n') + 1
	lineEnd := bytes.IndexByte(content[lineStart:], '\n')
	if lineEnd < 0 {
		lineEnd = len(content) - lineStart - 1
	}
	if def.Match(content[lineStart : lineStart+lineEnd+1]) {
		return true
	}
	for at, n := start, 0; n < copied.HeadLines && at < len(content); n++ {
		end := bytes.IndexByte(content[at:], '\n')
		if end < 0 {
			break
		}
		if def.Match(content[at : at+end+1]) {
			return true
		}
		at += end + 1
	}
	above := lineStart
	for n := 0; n < copied.AttributeLines && above > 0; n++ {
		prev := bytes.LastIndexByte(content[:above-1], '\n') + 1
		text := bytes.TrimSpace(content[prev:above])
		if !slices.ContainsFunc(copied.AttributeOpeners, func(o string) bool { return bytes.HasPrefix(text, []byte(o)) }) {
			break
		}
		if def.Match(content[prev:above]) {
			return true
		}
		above = prev
	}
	return false
}

// bodyOf is the first node of a body kind inside the function or closure at i, -1 for none.
func bodyOf(sh shape, t table, i int) int {
	for k := i + 1; k < sh.endOf(i); k++ {
		if sh.nodes[k].Named && t.bodies.has(sh.nodes[k]) {
			return k
		}
	}
	return -1
}

// statements counts the named children of a body that are no comments, through lone statement lists and blocks.
func statements(sh shape, tree parse.Tree, b int) int {
	for {
		var kids []int
		for c := b + 1; c < sh.endOf(b); c = sh.endOf(c) {
			if sh.nodes[c].Named && !strings.Contains(tree.Kinds[sh.nodes[c].Kind], "comment") {
				kids = append(kids, c)
			}
		}
		if len(kids) == 1 {
			kind := tree.Kinds[sh.nodes[kids[0]].Kind]
			if strings.HasSuffix(kind, "_list") || kind == "statements" || kind == "block" || strings.HasSuffix(kind, "_body") {
				b = kids[0]
				continue
			}
		}
		return max(len(kids), 1)
	}
}

// testWindows are the sorted distinct hashes of a test body's windows of tokens, values replaced by one placeholder (a
// sign before a number is part of it), with the count of its tokens.
func testWindows(language conventions.Language, size int, text []byte) ([]uint64, int) {
	type tok struct {
		text    string
		literal bool
	}
	var toks []tok
	for t := range eachToken(language.Tokens, text, 0) {
		s := string(text[t.start:t.end])
		toks = append(toks, tok{s, t.word && !t.identifier || len(s) > 0 && (s[0] >= '0' && s[0] <= '9' || s[0] == '.' && len(s) > 1 && s[1] >= '0' && s[1] <= '9')})
	}
	var ids []string // a value is "", any other token its text
	for i, t := range toks {
		if (t.text == "-" || t.text == "+") && i+1 < len(toks) && toks[i+1].literal && numeric(toks[i+1].text) &&
			(i == 0 || !operand(toks[i-1].text, toks[i-1].literal)) {
			continue
		}
		if t.literal || slices.Contains(language.LiteralWords, t.text) {
			ids = append(ids, "")
			continue
		}
		ids = append(ids, t.text)
	}
	var out []uint64
	for i := 0; i == 0 || i+size <= len(ids); i++ {
		out = append(out, windowHash(ids[i:min(i+size, len(ids))]))
	}
	slices.Sort(out)
	return slices.Compact(out), len(ids)
}

// windowHash is the 64-bit FNV-1a hash of a window's tokens, each written as 0x02 for a value or 0x00 and its text,
// then 0xff.
func windowHash(ids []string) uint64 {
	const offset, prime = 14695981039346656037, 1099511628211
	h := uint64(offset)
	write := func(b byte) { h = (h ^ uint64(b)) * prime }
	for _, id := range ids {
		if id == "" {
			write(0x02)
		} else {
			write(0x00)
			for k := range len(id) {
				write(id[k])
			}
		}
		write(0xff)
	}
	return h
}

func numeric(s string) bool { return s != "" && (s[0] >= '0' && s[0] <= '9' || s[0] == '.') }

// operand says whether a token ends an operand: a name, a value or a closing bracket.
func operand(text string, literal bool) bool {
	if literal || text == ")" || text == "]" || text == "}" {
		return true
	}
	c := text[0]
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80
}

// sharesWindows says whether two sorted window sets share at least the rule's share of their union.
func sharesWindows(a, b []uint64, share [2]int) bool {
	if min(len(a), len(b))*share[1] < max(len(a), len(b))*share[0] {
		return false // both is at most the smaller set, the union at least the larger
	}
	both, i, j := 0, 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			both, i, j = both+1, i+1, j+1
		case a[i] < b[j]:
			i++
		default:
			j++
		}
	}
	union := len(a) + len(b) - both
	return union > 0 && both*share[1] >= union*share[0]
}

// aTest is a test of the question: where it is, what it holds, and whether the change added it.
type aTest struct {
	TestAt
	language   string
	start, end int
	body       []byte // the body's content, read for windows only when the change added a test
	stmts      int
	windows    []uint64
	// counts says whether the test is long enough to compare: the floors on tokens and statements.
	counts, added bool
}

func nests(a, b *aTest) bool {
	return a.Path == b.Path && (a.start <= b.start && b.end <= a.end || b.start <= a.start && a.end <= b.end)
}

func testOrder(a, b *aTest) int {
	return cmp.Or(strings.Compare(a.Path, b.Path), a.start-b.start) // a test's line follows its start
}

// copiedTests finds the tests a change added that are nearly the same as at least two other tests of the test files it
// touched (US-100, rule R4): files in path order up to the bound, each added test compared with every test of the same
// language entry there, until the bound on comparisons.
func copiedTests(rules conventions.Rules, readings *Readings, question uint64, changes []Change, missing []string,
	nowContent, beforeContent map[string][]byte, nowFiles map[string]File, nowReadings map[string]reading) TestCopies {
	copied := rules.CopiedTestRules
	out := TestCopies{Window: copied.Window, Others: copied.Others, Files: copied.Files, PerFile: copied.PerFile, Alike: copied.Alike, Source: copied.Source}
	from := map[string]string{}
	var paths []string
	for _, c := range changes {
		if _, ok := nowContent[c.Path]; ok {
			paths, from[c.Path] = append(paths, c.Path), c.From
		}
	}
	slices.Sort(paths)
	var all []*aTest
	read, languages := 0, map[string]conventions.Language{}
	for _, path := range paths {
		file, ok := nowFiles[path]
		if !ok || file.Role != Test && len(nowReadings[path].testSpans) == 0 {
			continue
		}
		if read == copied.Files {
			out.FilesOver++
			continue
		}
		language, _ := rules.LanguageOf(path)
		grammar := language.GrammarOf(path)
		if grammar == "" {
			continue
		}
		now, ok := testsIn(rules, readings, question, language, grammar, nowContent[path], file.Role == Test, nowReadings[path].testSpans)
		if !ok {
			continue
		}
		read++
		languages[language.Name] = language
		basePath := cmp.Or(from[path], path)
		atBase := map[string]bool{} // the keys of the base's readable tests
		if content, found := beforeContent[basePath]; found {
			ok = content != nil && !slices.Contains(missing, basePath)
			var base []testFunc
			if ok {
				base, ok = baseTests(rules, readings, question, basePath, content)
			}
			if !ok {
				out.NoBase = append(out.NoBase, path)
				continue
			}
			for _, b := range base {
				atBase[b.key] = atBase[b.key] || !b.broken
			}
		}
		named := map[string]int{}
		for _, f := range now {
			named[f.name]++
			if !f.broken {
				all = append(all, &aTest{Path: path, Name: f.name, Nth: named[f.name], Line: f.line, EndLine: f.endLine,
					language: language.Name, start: f.start, end: f.end, body: nowContent[path][f.bodyStart:f.bodyEnd], stmts: f.stmts,
					added: f.endLine-f.line+1 >= copied.Lines && !atBase[f.key]})
			}
		}
	}
	if !slices.ContainsFunc(all, func(t *aTest) bool { return t.added }) {
		return out // no test was added: nothing is compared, and no window is made
	}
	for _, t := range all {
		var tokens int
		t.windows, tokens = testWindows(languages[t.language], copied.Window, t.body)
		t.counts = tokens >= copied.Tokens && t.stmts >= copied.Statements
	}
	slices.SortStableFunc(all, testOrder)
	compared, listed := 0, map[string]int{}
	for _, c := range all {
		if !c.added || !c.counts {
			continue
		}
		if compared+len(all) > copied.Comparisons {
			out.CandidatesOver++
			continue
		}
		compared += len(all)
		var group []*aTest
		for _, t := range all {
			if t != c && t.language == c.language && t.counts && !nests(t, c) && sharesWindows(c.windows, t.windows, copied.Alike) {
				group = append(group, t)
			}
		}
		if len(group) < copied.Others {
			continue
		}
		other := slices.IndexFunc(group, func(t *aTest) bool { return !t.added })
		if other < 0 { // every match was added too: the earliest is not marked, the others name it
			if testOrder(c, group[0]) < 0 {
				continue
			}
			other = 0
		}
		others := []TestAt{group[other].TestAt}
		for k, t := range group {
			if k != other {
				others = append(others, t.TestAt)
			}
		}
		if listed[c.Path] == copied.PerFile {
			out.Unlisted++
			if !slices.Contains(out.UnlistedIn, c.Path) {
				out.UnlistedIn = append(out.UnlistedIn, c.Path)
			}
			continue
		}
		listed[c.Path]++
		out.Copies = append(out.Copies, CopiedTest{TestAt: c.TestAt, Others: others})
	}
	return out
}

// testsIn are the test functions within a file's test code: the whole file when its role is Test, else its test spans.
func testsIn(rules conventions.Rules, readings *Readings, question uint64, language conventions.Language, grammar string,
	content []byte, whole bool, spans []span) ([]testFunc, bool) {
	all, ok := readings.testsOf(rules, language, grammar, content, question)
	if !ok || whole {
		return all, ok
	}
	return slices.DeleteFunc(slices.Clone(all), func(f testFunc) bool { return !inSpans(spans, f.at) }), true
}

// baseTests are the tests in a file's test code at the base; none when it was no code file there.
func baseTests(rules conventions.Rules, readings *Readings, question uint64, path string, content []byte) ([]testFunc, bool) {
	file, isCode := codeFile(rules, Entry{Path: path, Content: content})
	language, known := rules.LanguageOf(path)
	grammar := language.GrammarOf(path)
	if !isCode || !known || grammar == "" {
		return nil, true
	}
	r := readings.of(language, grammar, content, question, wanted{})
	if r.unread {
		return nil, false
	}
	if file.Role != Test && len(r.testSpans) == 0 {
		return nil, true
	}
	return testsIn(rules, readings, question, language, grammar, content, file.Role == Test, r.testSpans)
}
