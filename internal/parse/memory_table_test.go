package parse

import (
	"bufio"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// refused is the pages of a table row whose file must stay unread under the cap.
const refused = "refused"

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
		// the file comes last, so a blank in its path survives
		fields := strings.SplitN(strings.Join(strings.Fields(lines.Text()), " "), " ", 6)
		if len(fields) != 6 {
			t.Fatalf("grammars/memory.txt: %q has %d fields, want 6", lines.Text(), len(fields))
		}
		rows = append(rows, need{fields[0], fields[1], fields[2], fields[3], fields[4], fields[5]})
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestTheCapIsTheLargestNeedOfTheMemoryTable(t *testing.T) {
	var measured []string
	var largest uint64
	for _, row := range memoryTable(t) {
		if row.pages == refused {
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
	if largest != MemoryCapPages {
		t.Errorf("MemoryCapPages = %d, want the largest need of grammars/memory.txt, %d", MemoryCapPages, largest)
	}
}
