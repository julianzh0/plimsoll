package snapshot

import (
	"fmt"
	"maps"
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// Ban is one applied entry of the own file's banned table: text that may not occur in the files it reaches.
type Ban struct {
	Name     string
	Pattern  *regexp.Regexp            // built for the head's table only (see compiledBans)
	at       int                       // its place in the table, from 1
	text     string                    // the pattern as written
	texts    []string                  // one of which every match holds (see required), or nil
	program  int64                     // its compiled instructions, at most: matching one byte costs about as many units
	spaces   bool                      // it may match spaces alone (see spaced)
	memory   int                       // the bytes it takes compiled, with the search for its texts (see memoryOf)
	Comments bool                      // matched in the comments rather than the code
	Files    []conventions.PathPattern // the tracked files it reaches; nil for the code files
	Kinds    []string                  // the roles of the code files it reaches; nil for every role
	Allowed  []conventions.PathPattern // the paths it does not reach
}

// bannedTable is what one side's banned table says. Its entries are compared as declarations by name, every entry
// with a usable name counted, whether it applies or not; no pattern is parsed for that.
type bannedTable struct {
	unread   bool                        // the table has another shape than a list of tables
	applied  []Ban                       // in file order
	declared map[string][]string         // per usable name: the canonical texts of its entries
	entries  map[string][]map[string]any // per usable name: its entries as read, for what a change loosens
	problems []string
}

// readBanned reads the banned table's value. An entry with a fault, and every entry that shares its name with
// another, is named by its position and not applied; the others apply. A table read for the comparison alone (the
// base's) gives its declarations and nothing applies: none of its patterns is parsed.
func readBanned(b conventions.Bans, value any, declaredKinds []string, applying bool) bannedTable {
	t := bannedTable{declared: map[string][]string{}, entries: map[string][]map[string]any{}}
	items, isList := value.([]any)
	if !isList {
		t.unread = true
		t.problems = []string{fmt.Sprintf("`%s` is not a list of tables, so none of its entries is applied", b.Table)}
		return t
	}
	var entries []readEntry
	positions := map[string][]string{}
	for i, item := range items {
		at := i + 1
		entry, isTable := item.(map[string]any)
		if !isTable {
			t.problems = append(t.problems, fmt.Sprintf("`[[%s]]` entry %d is not a table, so it is not applied", b.Table, at))
			continue
		}
		ban, fault := readBan(b, entry, declaredKinds)
		if name := ban.Name; name != "" {
			t.declared[name] = append(t.declared[name], canonical(entry, "reason"))
			t.entries[name] = append(t.entries[name], entry)
			positions[name] = append(positions[name], fmt.Sprint(at))
		}
		ban.at = at
		entries = append(entries, readEntry{ban: ban, fault: fault})
	}
	if applying {
		t.admit(b, entries, positions)
	}
	return t
}

// readEntry is one entry of the table as read: its ban, which holds its position, and the fault that refuses it, if any.
type readEntry struct {
	ban   Ban
	fault string
}

// admit applies the entries in file order, each charged before it is compiled, a refused one too; an entry sharing its
// name with another is refused. Past the table's bounds nothing applies.
func (t *bannedTable) admit(b conventions.Bans, entries []readEntry, positions map[string][]string) {
	size, paths, listed := 0, map[string]bool{}, len(t.problems)
	for _, e := range entries {
		if len(positions[e.ban.Name]) > 1 {
			continue
		}
		if e.fault == "" {
			e.ban, e.fault = charged(e.ban, (b.Memory-size)/instructionBytes)
			size += e.ban.memory
			if e.fault == "" { // a refused entry's path patterns are never tried
				for _, p := range slices.Concat(e.ban.Files, e.ban.Allowed) {
					paths[p.Text()] = true
				}
			}
			if size > b.Memory || len(paths) > b.PathPatterns {
				t.applied = nil // one line for the whole table, whatever entries came before: their order changes nothing
				t.problems = append(t.problems[:listed], fmt.Sprintf("`[[%s]]` holds more than one question may compile and try (at most %d MiB "+
					"for its patterns compiled and searched for, and %d distinct path patterns), so none of its entries is applied",
					b.Table, b.Memory>>20, b.PathPatterns))
				break
			}
		}
		if e.fault != "" {
			t.problems = append(t.problems, fmt.Sprintf("`[[%s]]` entry %d: %s, so the entry is not applied", b.Table, e.ban.at, e.fault))
			continue
		}
		t.applied = append(t.applied, e.ban)
	}
	for name, at := range positions {
		if len(at) > 1 {
			t.problems = append(t.problems, fmt.Sprintf("`[[%s]]` entries %s and %s share the name `%s`, so none of them is applied",
				b.Table, strings.Join(at[:len(at)-1], ", "), at[len(at)-1], name))
		}
	}
}

// charged is an entry made ready to be charged and matched: its compiled size, counted to at most limit instructions,
// its texts and, with them, the bytes it takes (its memory); or the fault that refuses it.
func charged(ban Ban, limit int) (Ban, string) {
	parsed, err := syntax.Parse(ban.text, syntax.Perl)
	if err != nil {
		return ban, noExpression
	}
	ban.program = int64(compiledSize(parsed, limit))
	ban.texts = required(parsed)
	var empty bool
	empty, ban.spaces = spaced(parsed)
	ban.memory = memoryOf(parsed, ban)
	switch {
	case empty:
		return ban, "`pattern` matches empty text"
	case endsLine(parsed):
		return ban, "`pattern` needs a line's end, and lines are matched without theirs"
	}
	return ban, ""
}

const noExpression = "`pattern` is no regular expression"

// withCapture is a pattern with an empty capture in front of all of it, a top-level alternation included.
func withCapture(text string) string {
	if quoting(text) { // Go ends a quote left open at the expression's end, which here is before the group's end
		text += `\E`
	}
	return "()(?:" + text + ")"
}

// quoting tells whether a pattern ends inside a `\Q` quote, read as Go's parser reads it: outside a quote a backslash
// escapes the byte after it, and a quote runs to the next `\E`.
func quoting(text string) bool {
	for i := 0; i < len(text)-1; i++ {
		switch {
		case text[i] != '\\':
		case text[i+1] != 'Q':
			i++
		default:
			end := strings.Index(text[i+2:], `\E`)
			if end < 0 {
				return true
			}
			i += 2 + end + 1
		}
	}
	return false
}

// compiledBans are a table's applied entries built, each once a question for the head alone (a table may compile to
// as much as one pattern Go accepts).
func compiledBans(b conventions.Bans, bans []Ban) (built []Ban, problems []string) {
	for _, ban := range bans {
		// Go's regexp builds a program that starts at the beginning of the text a second time, one-pass, with
		// each class's runes copied for every instruction ('^\pL{900}' holds 170 times its program, go1.27.4), and no
		// caller can skip it, while a program that starts with a capture, as the empty one in front makes each one, matches
		// the same text and is never built twice; golang/go#83884 tracks it; remove when a Go release compiles
		// '^\pL{900}' within twice its program.
		pattern, err := regexp.Compile(withCapture(ban.text)) // parsed already, within the bound: it builds
		if err != nil {
			problems = append(problems, fmt.Sprintf("`[[%s]]` entry %d: %s, so the entry is not applied", b.Table, ban.at, noExpression))
			continue
		}
		ban.Pattern = pattern
		built = append(built, ban)
	}
	return built, problems
}

// readBan reads one entry, its keys in a fixed order: the first fault found, or "".
func readBan(b conventions.Bans, entry map[string]any, declaredKinds []string) (Ban, string) {
	var ban Ban
	name, isText := entry["name"].(string)
	switch _, set := entry["name"]; {
	case !set:
		return ban, "`name` is missing"
	case !isText || !conventions.KindName(name):
		return ban, "`name` is not a plain name"
	}
	ban.Name = name // usable for comparing the sides, whatever fault follows
	text, isText := entry["pattern"].(string)
	if _, set := entry["pattern"]; !set {
		return ban, "`pattern` is missing"
	}
	if !isText {
		return ban, noExpression
	}
	ban.text = text
	if matches, set := entry["matches"]; set {
		if matches != b.Code && matches != b.Comments {
			return ban, fmt.Sprintf("`matches` is neither `%s` nor `%s`", b.Code, b.Comments)
		}
		ban.Comments = matches == b.Comments
	}
	var usable bool
	if ban.Files, usable = pathPatterns(entry, "files"); !usable {
		return ban, "`files` is not a list of path patterns"
	}
	if kinds, set := entry["kinds"]; set {
		var isList bool
		ban.Kinds, isList = tomlTexts(kinds)
		known := func(kind string) bool {
			return kind == b.Product || kind == b.Test || slices.Contains(declaredKinds, kind)
		}
		if !isList || len(ban.Kinds) == 0 || slices.ContainsFunc(ban.Kinds, func(k string) bool { return !known(k) }) {
			return ban, fmt.Sprintf("`kinds` names a kind that is neither `%s`, `%s` nor one of `[tests]`", b.Product, b.Test)
		}
	}
	if ban.Allowed, usable = pathPatterns(entry, "allowed"); !usable {
		return ban, "`allowed` is not a list of path patterns"
	}
	if reason, set := entry["reason"]; set {
		if _, isText := reason.(string); !isText {
			return ban, "`reason` is not text"
		}
	}
	for _, key := range slices.Sorted(maps.Keys(entry)) {
		switch key {
		case "name", "pattern", "matches", "files", "kinds", "allowed", "reason":
		default:
			return ban, keyName(key) + " is no key of an entry"
		}
	}
	return ban, ""
}

// pathPatterns reads an entry's list of path patterns: nil when the key is not set; usable is false when it is set to
// anything but a non-empty list of path patterns.
func pathPatterns(entry map[string]any, key string) (patterns []conventions.PathPattern, usable bool) {
	value, set := entry[key]
	if !set {
		return nil, true
	}
	items, isList := tomlTexts(value)
	if !isList || len(items) == 0 {
		return nil, false
	}
	for _, item := range items {
		pattern, usable := conventions.NewPathPattern(item)
		if !usable {
			return nil, false
		}
		patterns = append(patterns, pattern)
	}
	return patterns, true
}

// canonical is a table's text as compared between the sides: every key but the one it leaves out, in sorted order,
// lists as sorted sets. An entry's is compared and never printed.
func canonical(table map[string]any, leftOut string) string {
	var b strings.Builder
	for _, key := range slices.Sorted(maps.Keys(table)) {
		if key != leftOut {
			fmt.Fprintf(&b, "%q=%s;", key, canonicalValue(table[key]))
		}
	}
	return b.String()
}

func canonicalValue(value any) string {
	switch v := value.(type) {
	case []any:
		items := make([]string, 0, len(v))
		for _, item := range v {
			items = append(items, canonicalValue(item))
		}
		slices.Sort(items)
		return "[" + strings.Join(slices.Compact(items), ",") + "]"
	case map[string]any:
		return "{" + canonical(v, "") + "}"
	default:
		return fmt.Sprintf("%#v", v)
	}
}

// changedEntries counts the names declared on both sides whose entries differ.
func changedEntries(now, before map[string][]string) []string {
	var changed []string
	for name, texts := range now {
		if old, found := before[name]; found && !slices.Equal(slices.Sorted(slices.Values(texts)), slices.Sorted(slices.Values(old))) {
			changed = append(changed, name)
		}
	}
	slices.Sort(changed)
	return changed
}
