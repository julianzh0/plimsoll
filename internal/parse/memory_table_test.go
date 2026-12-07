package parse

import (
	"bufio"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// refused is the pages of a table row whose file must stay unread under the cap.
const refused = "refused"

// tableRow is a row of grammars/memory.txt: the file comes last, so a blank in its path survives, and its path holds
// only what build.sh's fetch carries into a URL (it encodes a blank, nothing else).
var tableRow = regexp.MustCompile(`^(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+(\S+)\s+([\w./@+-]+(?: [\w./@+-]+)*)$`)

// need is one row of grammars/memory.txt.
type need struct {
	grammar, pages, sha256, repository, commit, file string
}

// memoryTable reads grammars/memory.txt.
func memoryTable(t *testing.T) []need {
	t.Helper()
	table, err := os.Open("grammars/memory.txt")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = table.Close() })
	var rows []need
	lines := bufio.NewScanner(table)
	for lines.Scan() {
		if strings.HasPrefix(lines.Text(), "#") {
			continue
		}
		fields := tableRow.FindStringSubmatch(lines.Text())
		if fields == nil {
			t.Fatalf("grammars/memory.txt: %q, want five fields and a path of letters, digits, ._/@+- and single blanks", lines.Text())
		}
		rows = append(rows, need{fields[1], fields[2], fields[3], fields[4], fields[5], fields[6]})
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestTheCapIsTheLargestNeedOfTheMemoryTable(t *testing.T) {
	var measured []string
	var largest uint64
	refusals := 0
	for _, row := range memoryTable(t) {
		if row.pages == refused {
			refusals++
			continue
		}
		pages, err := strconv.ParseUint(row.pages, 10, 32)
		if err != nil {
			t.Fatalf("grammars/memory.txt: %s's pages %q, want a number or %q", row.grammar, row.pages, refused)
		}
		measured = append(measured, row.grammar)
		largest = max(largest, pages)
	}
	slices.Sort(measured)
	if grammars := Grammars(); !slices.Equal(measured, grammars) {
		t.Errorf("grammars/memory.txt measures %v, want one row for each grammar: %v", measured, grammars)
	}
	if refusals != 1 {
		t.Errorf("grammars/memory.txt has %d rows of a file the cap refuses, want 1", refusals)
	}
	if largest != MemoryCapPages {
		t.Errorf("MemoryCapPages = %d, want the largest need of grammars/memory.txt, %d", MemoryCapPages, largest)
	}
}
