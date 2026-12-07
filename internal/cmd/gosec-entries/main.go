// Command gosec-entries checks gosec's allow list: every exception to gosec, whether an exclusion rule of .golangci.yml
// or a nolint comment, carries an entry "GS-<n>: <reason>; expires=YYYY-MM-DD" with an ID no other entry has, and no
// other form silences gosec. An entry is expired from 00:00 UTC on its date. It prints one line per problem and fails, or
// prints one summary.
//
//	gosec-entries <.golangci.yml> <Go file>...
package main

import (
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	entryForm = regexp.MustCompile(`^GS-([1-9][0-9]*): (\S.*); expires=([0-9]{4}-[0-9]{2}-[0-9]{2})$`)
	// A rule of the exclusion list starts at an item of the list, six spaces in.
	ruleStart = regexp.MustCompile(`^      - [a-z-]+:`)
	// The comment above a rule: its entry.
	ruleEntry = regexp.MustCompile(`^      # (.*)$`)
	nolint    = regexp.MustCompile(`^//\s*nolint:([^\s/]+)\s*(?://\s*(.*))?$`)
	// Any comment golangci-lint may read as a nolint directive.
	anyNolint = regexp.MustCompile(`^(//|/\*)\s*nolint`)
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: gosec-entries <.golangci.yml> <Go file>...")
		os.Exit(2)
	}
	today := time.Now().UTC().Format(time.DateOnly)
	entries, err := check(".", os.Args[1], os.Args[2:], today)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, problem := range entries.problems {
		fmt.Fprintln(os.Stderr, problem)
	}
	if len(entries.problems) > 0 {
		fmt.Fprintln(os.Stderr, "gosec-entries: give each gosec exception an entry, or fix the finding")
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "gosec entries: %d, each with an ID, a reason and an expiry after %s\n", entries.count, today)
}

// check reads the configuration and the Go files, each a path inside the folder dir.
func check(dir, config string, goFiles []string, today string) (ledger, error) {
	entries := ledger{today: today, ids: map[string]string{}}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return entries, err
	}
	defer func() { _ = root.Close() }() // nothing was written through it
	text, err := root.ReadFile(config)
	if err != nil {
		return entries, err
	}
	entries.config(config, string(text))
	for _, name := range goFiles {
		text, err := root.ReadFile(name)
		if err != nil {
			return entries, err
		}
		entries.goFile(name, text)
	}
	return entries, nil
}

// ledger collects the entries seen and the problems found.
type ledger struct {
	today    string
	ids      map[string]string // ID to the place that holds it
	count    int
	problems []string
}

func (l *ledger) problem(place, text string) {
	l.problems = append(l.problems, place+": "+text)
}

// entry checks one entry's form, date and ID.
func (l *ledger) entry(place, text string) {
	match := entryForm.FindStringSubmatch(text)
	if match == nil {
		l.problem(place, `a gosec exception needs the entry "GS-<n>: <reason>; expires=YYYY-MM-DD"`)
		return
	}
	id, expires := "GS-"+match[1], match[3]
	l.count++
	if earlier, ok := l.ids[id]; ok {
		l.problem(place, id+" is already the ID at "+earlier)
	}
	l.ids[id] = place
	_, err := time.Parse(time.DateOnly, expires)
	switch {
	case err != nil:
		l.problem(place, id+": malformed date "+expires)
	case expires <= l.today:
		l.problem(place, id+": expired on "+expires)
	}
}

// config reads .golangci.yml in its canonical layout: gosec is enabled once in linters.enable, and the only exceptions
// are rules of linters.exclusions.rules, each naming its linters first; a rule whose first linter is gosec carries its
// entry in the comment line above it. Other exclusion keys (paths, presets) would silence gosec without naming it, and
// an exception for nolintlint would let a nolint comment drop its linter, so both fail. Any other mention of gosec is a
// form this check does not know, and fails.
func (l *ledger) config(name, text string) {
	lines := strings.Split(text, "\n")
	section, key, enabled := "", "", 0
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		place := fmt.Sprintf("%s:%d", name, i+1)
		switch {
		case strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#"):
			continue
		case !strings.HasPrefix(line, " "):
			section, key = line, ""
			continue
		case section == "linters:" && strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   "):
			key = strings.TrimSpace(line)
			continue
		}
		switch {
		case section != "linters:":
		case key == "enable:" && line == "    - gosec":
			enabled++
			continue
		case key == "exclusions:" && strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "     ") && line != "    rules:":
			l.problem(place, "an exclusion other than a rule silences gosec without an entry; write a rule")
		case key == "exclusions:" && ruleStart.MatchString(line):
			end := i + 1
			for end < len(lines) && strings.HasPrefix(lines[end], "        ") {
				end++
			}
			l.rule(name, i+1, lines[i-1], lines[i:end])
			i = end - 1
			continue
		}
		if strings.Contains(line, "gosec") {
			l.problem(place, "gosec is configured here in a form this check does not know")
		}
	}
	if enabled != 1 {
		l.problem(name, "gosec is enabled once, as the item \"    - gosec\" of linters.enable")
	}
}

// rule checks one exclusion rule, which starts at line start, with the line above it.
func (l *ledger) rule(name string, start int, above string, rule []string) {
	place := fmt.Sprintf("%s:%d", name, start)
	if rule[0] != "      - linters:" {
		l.problem(place, "an exclusion rule starts with its linters, or it silences gosec too")
		return
	}
	for j, line := range rule[1:] {
		item := strings.TrimSpace(line)
		switch {
		case j == 0 && line == "          - gosec":
			comment := ""
			if match := ruleEntry.FindStringSubmatch(above); match != nil {
				comment = match[1]
			}
			l.entry(place, comment)
		case strings.HasPrefix(item, "-") && strings.Contains(item, "gosec"):
			l.problem(fmt.Sprintf("%s:%d", name, start+j+1), "gosec is excepted only as the first linter of its own rule, written \"- gosec\"")
		case strings.HasPrefix(item, "-") && strings.Contains(item, "nolintlint"):
			l.problem(fmt.Sprintf("%s:%d", name, start+j+1), "nolintlint takes no exception: it keeps every nolint comment naming its linter")
		}
	}
}

// goFile reads the comments of a Go file: a nolint comment naming gosec carries its entry as its explanation, and one
// in another spelling fails (nolintlint refuses one naming no linter or all); a nosec comment, which gosec itself honours, is refused.
func (l *ledger) goFile(name string, text []byte) {
	files := token.NewFileSet()
	var scan scanner.Scanner
	scan.Init(files.AddFile(name, -1, len(text)), text, nil, scanner.ScanComments)
	for {
		pos, tok, literal := scan.Scan()
		if tok == token.EOF {
			return
		}
		if tok != token.COMMENT {
			continue
		}
		place := fmt.Sprintf("%s:%d", name, files.Position(pos).Line)
		if strings.Contains(literal, "#nosec") {
			l.problem(place, "#nosec silences gosec without an entry; use a nolint comment with one")
		}
		match := nolint.FindStringSubmatch(literal)
		switch {
		case match != nil && slices.Contains(strings.Split(match[1], ","), "gosec"):
			l.entry(place, match[2])
		case match == nil && anyNolint.MatchString(literal) && strings.Contains(literal, "gosec"):
			l.problem(place, "a nolint comment naming gosec is written //nolint:gosec // GS-<n>: <reason>; expires=YYYY-MM-DD")
		}
	}
}
