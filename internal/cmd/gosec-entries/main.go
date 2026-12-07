// Command gosec-entries checks gosec's allow list: every exception to gosec, whether an exclusion rule of .golangci.yml
// or a nolint comment, carries an entry "GS-<n>: <reason>; expires=YYYY-MM-DD" with an ID no other entry has, and no
// other form silences gosec. An entry is expired from 00:00 UTC on its date. It prints one line per problem and fails, or
// prints one summary. It reads every Go file of the package folders on its standard input, one a line (go list's, so the
// files golangci-lint reads, whatever git ignores or the build constraints select).
//
//	go list -f '{{.Dir}}' ./... | gosec-entries <.golangci.yml>
package main

import (
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	entryForm  = regexp.MustCompile(`^GS-([1-9][0-9]*): (\S.*); expires=([0-9]{4}-[0-9]{2}-[0-9]{2})$`)
	linterKey  = regexp.MustCompile(`^  (default: [a-z]+|enable:|settings:|exclusions:)$`)
	enableItem = regexp.MustCompile(`^    - [a-z0-9]+$`)
	ruleLinter = regexp.MustCompile(`^          - [a-z0-9]+$`)
	// The comment above a rule: its entry.
	ruleEntry = regexp.MustCompile(`^      # (.*)$`)
	ruleKey   = regexp.MustCompile(`^        [a-z-]+:`)
	// The canonical nolint directive: lower-case linter names, then the explanation.
	nolint = regexp.MustCompile(`^//nolint:([a-z0-9]+(?:,[a-z0-9]+)*)\s*(?://\s*(.*))?$`)
	// Any comment golangci-lint may read as a nolint directive.
	anyNolint = regexp.MustCompile(`(?i)^(//|/\*)\s*nolint\b`)
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go list -f '{{.Dir}}' ./... | gosec-entries <.golangci.yml>")
		os.Exit(2)
	}
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	today := time.Now().UTC().Format(time.DateOnly)
	folders := slices.DeleteFunc(strings.Split(string(input), "\n"), func(line string) bool { return line == "" })
	entries, err := check(".", os.Args[1], folders, today)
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

// check reads the configuration and the Go files of the package folders, each a path inside the folder dir, absolute
// (as go list gives it) or relative.
func check(dir, config string, packages []string, today string) (ledger, error) {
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
	base, err := filepath.Abs(dir)
	if err != nil {
		return entries, err
	}
	for _, folder := range packages {
		if filepath.IsAbs(folder) {
			if folder, err = filepath.Rel(base, folder); err != nil {
				return entries, err
			}
		}
		files, err := fs.ReadDir(root.FS(), filepath.ToSlash(folder))
		if err != nil {
			return entries, err
		}
		read := 0
		for _, file := range files {
			if file.IsDir() || !strings.HasSuffix(file.Name(), ".go") {
				continue
			}
			name := filepath.Join(folder, file.Name())
			text, err := root.ReadFile(name)
			if err != nil {
				return entries, err
			}
			entries.goFile(name, text)
			read++
		}
		if read == 0 {
			return entries, fmt.Errorf("%s: no Go files", folder)
		}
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

// config reads the linters section of .golangci.yml in one closed layout, line by line: its keys are default, enable,
// settings and exclusions; enable lists one linter a line and holds gosec once; exclusions holds only rules, each
// naming its linters first, one a line; a rule whose first linter is gosec carries its entry in the comment line above
// it. Any other line under linters.exclusions, any other key, and any other mention of gosec is a form this check does
// not know, and fails: it could silence gosec without naming it.
func (l *ledger) config(name, text string) {
	lines := strings.Split(text, "\n")
	section, key, enabled := "", "", 0
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		place := fmt.Sprintf("%s:%d", name, i+1)
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		if !strings.HasPrefix(line, " ") {
			section, key = line, ""
			continue
		}
		if section != "linters:" {
			continue
		}
		switch {
		case linterKey.MatchString(line):
			key = strings.TrimSpace(line)
			continue
		case !strings.HasPrefix(line, "   "):
			l.problem(place, "linters holds only default, enable, settings and exclusions, written as \"  <key>:\"")
			continue
		case key == "enable:" && line == "    - gosec":
			enabled++
			continue
		case key == "enable:" && !enableItem.MatchString(line):
			l.problem(place, "linters.enable lists one linter a line, written \"    - <linter>\"")
			continue
		case key == "exclusions:" && line == "    rules:":
			continue
		case key == "exclusions:" && line == "      - linters:":
			end := ruleEnd(lines, i)
			l.rule(name, i+1, lines[i-1], lines[i:end])
			i = end - 1
			continue
		case key == "exclusions:":
			l.problem(place, "linters.exclusions holds only rules, each starting \"      - linters:\"; another exclusion silences gosec without an entry")
			continue
		}
		if strings.Contains(strings.ToLower(line), "gosec") {
			l.problem(place, "gosec is configured here in a form this check does not know")
		}
	}
	if enabled != 1 {
		l.problem(name, "gosec is enabled once, as the item \"    - gosec\" of linters.enable")
	}
}

// ruleEnd returns the index after the last line of the rule that starts at lines[start]: the lines indented deeper than
// the rule's item, with blank lines between them.
func ruleEnd(lines []string, start int) int {
	end := start + 1
	for next := end; next < len(lines) && (strings.TrimSpace(lines[next]) == "" || strings.HasPrefix(lines[next], "        ")); next++ {
		if strings.TrimSpace(lines[next]) != "" {
			end = next + 1
		}
	}
	return end
}

// rule checks one exclusion rule, which starts at line start, with the line above it: its linters come first, one a
// line, then its other keys.
func (l *ledger) rule(name string, start int, above string, rule []string) {
	linters := 0
	for linters+1 < len(rule) && ruleLinter.MatchString(rule[linters+1]) {
		linters++
	}
	if linters == 0 {
		l.problem(fmt.Sprintf("%s:%d", name, start), "a rule lists its linters, one a line as \"          - <linter>\"; without them it silences gosec too")
		return
	}
	if rule[1] == "          - gosec" {
		comment := ""
		if match := ruleEntry.FindStringSubmatch(above); match != nil {
			comment = match[1]
		}
		l.entry(fmt.Sprintf("%s:%d", name, start), comment)
	}
	for j, line := range rule[1 : linters+1] {
		if item := strings.TrimSpace(line); item == "- all" || (j > 0 && item == "- gosec") {
			l.problem(fmt.Sprintf("%s:%d", name, start+j+1), "gosec is excepted only as the first linter of its own rule, and no rule excepts all")
		}
	}
	for j, line := range rule[linters+1:] {
		if item := strings.TrimSpace(line); item != "" && !strings.HasPrefix(item, "#") && !ruleKey.MatchString(line) {
			l.problem(fmt.Sprintf("%s:%d", name, start+linters+j+1), "after its linters a rule holds only its keys, written \"        <key>: …\"")
		}
	}
}

// goFile reads the comments of a Go file: a nolint comment naming gosec carries its entry as its explanation; one in
// another spelling, and one that names no linter or all, which silence gosec too, fail; gosec's own directives (its
// nosec tag and its disable and enable directives) and a generated-file marker up to the package line, which makes lint
// skip the file, are refused.
func (l *ledger) goFile(name string, text []byte) {
	files := token.NewFileSet()
	var scan scanner.Scanner
	scan.Init(files.AddFile(name, -1, len(text)), text, nil, scanner.ScanComments)
	// golangci-lint's markers of a generated file (exclusion_generated_file_matcher.go, v2.15.0, mode lax, the
	// default): lint reports nothing in a file whose comments up to its package clause hold one, in any case.
	generatedMarkers := []string{"code generated", "do not edit", "autogenerated file", "* generated by: swagger codegen "}
	packageLine := 0
	for {
		pos, tok, literal := scan.Scan()
		line := files.Position(pos).Line
		if tok == token.EOF {
			return
		}
		if tok == token.PACKAGE && packageLine == 0 {
			packageLine = line
		}
		if tok != token.COMMENT {
			continue
		}
		place := fmt.Sprintf("%s:%d", name, line)
		lower := strings.ToLower(literal)
		if strings.Contains(lower, "#nosec") {
			l.problem(place, "#nosec silences gosec without an entry; use a nolint comment with one")
		}
		if strings.Contains(lower, "gosec:disable") || strings.Contains(lower, "gosec:enable") {
			l.problem(place, "gosec:disable and gosec:enable silence gosec without an entry; use a nolint comment with one")
		}
		if (packageLine == 0 || line == packageLine) && slices.ContainsFunc(generatedMarkers, func(marker string) bool { return strings.Contains(lower, marker) }) {
			l.problem(place, "a comment before package marking the file generated makes lint skip the whole file; remove the marker")
		}
		if !anyNolint.MatchString(literal) {
			continue
		}
		match := nolint.FindStringSubmatch(literal)
		switch {
		case match == nil || slices.Contains(strings.Split(match[1], ","), "all"):
			l.problem(place, "a nolint comment names its linters, and one naming gosec is written //nolint:gosec // GS-<n>: <reason>; expires=YYYY-MM-DD")
		case slices.Contains(strings.Split(match[1], ","), "gosec"):
			l.entry(place, match[2])
		}
	}
}
