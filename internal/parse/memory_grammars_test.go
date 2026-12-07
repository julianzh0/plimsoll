//go:build grammars

package parse

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// fetched is where make grammars-check puts each row's file, named by its SHA-256 and checked against it.
const fetched = "../../bin/_grammars/table"

// wasmPages is the most memory a 32-bit WebAssembly module can have: 4 GiB in 64 KiB pages.
const wasmPages = 65536

func TestEachGrammarNeedsWhatTheMemoryTableRecords(t *testing.T) {
	files, err := os.OpenRoot(fetched)
	if err != nil {
		t.Fatalf("%v (make grammars-check fetches the files)", err)
	}
	t.Cleanup(func() { _ = files.Close() })
	rules := conventions.Default()
	for _, row := range memoryTable(t) {
		content, err := files.ReadFile(row.sha256)
		if err != nil {
			t.Fatalf("%s: %v (make grammars-check fetches it)", row.file, err)
		}
		language, _ := rules.LanguageOf(row.file)
		if grammar := language.GrammarOf(row.file); grammar != row.grammar {
			t.Fatalf("%s is read by %q, want %q", row.file, grammar, row.grammar)
		}
		// as a question reads a changed file: every query of its entry, with snapshot's syntax-error pattern, then the walk
		query := language.Query + language.Declarations + language.Units + "\n(ERROR) @error\n(MISSING) @error\n"
		// readErr is nil when the file reads at capPages
		readErr := func(capPages uint32) error {
			parser, err := newParser(context.Background(), capPages)
			if err != nil {
				t.Fatal(err)
			}
			defer parser.Close()
			if _, err := parser.Read(row.grammar, query, content); err != nil {
				return err
			}
			_, err = parser.Nodes(row.grammar, content)
			return err
		}
		readsAt := func(capPages uint32) bool { return readErr(capPages) == nil }
		// with all the memory a WebAssembly module can have, every row reads: a refusal is the cap's alone
		if err := readErr(wasmPages); err != nil {
			t.Errorf("%s %s is not read at %d pages: %v", row.grammar, row.file, wasmPages, err)
			continue
		}
		if row.pages == refused {
			if readsAt(MemoryCapPages) {
				t.Errorf("%s %s reads at the cap of %d pages, want it refused", row.grammar, row.file, MemoryCapPages)
			}
			continue
		}
		var pages uint32
		if _, err := fmt.Sscan(row.pages, &pages); err != nil {
			t.Fatalf("%s: pages %q: %v", row.file, row.pages, err)
		}
		if readsAt(pages) && !readsAt(pages-1) {
			t.Logf("%s %s needs %d pages, as recorded", row.grammar, row.file, pages)
			continue
		}
		// the smallest cap that reads it
		low, high := uint32(0), uint32(wasmPages)
		for high-low > 1 {
			if middle := (low + high) / 2; readsAt(middle) {
				high = middle
			} else {
				low = middle
			}
		}
		t.Errorf("%s %s needs %d pages, recorded %d", row.grammar, row.file, high, pages)
	}
}
