//go:build grammars

package parse

import (
	"context"
	"errors"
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
		// as a question reads a changed file: every query of its entry with the syntax-error pattern, then the walk
		query := language.Query + language.Declarations + language.Units + SyntaxErrorPattern
		// readErr is nil when the file reads at capPages
		readErr := func(capPages uint32) error {
			parser, err := newParser(context.Background(), capPages)
			if err != nil {
				t.Fatal(err)
			}
			defer parser.Close()
			if _, err = parser.Read(row.grammar, query, content); err == nil {
				_, err = parser.Nodes(row.grammar, content)
			}
			// a mapping the system refused says nothing of the file's need
			if errors.Is(err, ErrUnavailable) {
				t.Fatalf("%s %s at %d pages: %v", row.grammar, row.file, capPages, err)
			}
			return err
		}
		// with all the memory a WebAssembly module can have, every row reads: a refusal is the cap's alone
		if err := readErr(wasmPages); err != nil {
			t.Errorf("%s %s is not read at %d pages: %v", row.grammar, row.file, wasmPages, err)
			continue
		}
		if row.pages == 0 {
			if readErr(MemoryCapPages) == nil {
				t.Errorf("%s %s reads at the cap of %d pages, want it refused", row.grammar, row.file, MemoryCapPages)
			}
			continue
		}
		pages := row.pages
		// the product reads with the cap: with more room than the need the allocator takes slack
		if err := readErr(MemoryCapPages); err != nil {
			t.Errorf("%s %s is not read at the cap of %d pages: %v", row.grammar, row.file, MemoryCapPages, err)
			continue
		}
		if readErr(pages) == nil && readErr(pages-1) != nil {
			t.Logf("%s %s needs %d pages, as recorded", row.grammar, row.file, pages)
			continue
		}
		// the smallest cap that reads it
		low, high := uint32(0), uint32(wasmPages)
		for high-low > 1 {
			if middle := (low + high) / 2; readErr(middle) == nil {
				high = middle
			} else {
				low = middle
			}
		}
		t.Errorf("%s %s needs %d pages, recorded %d", row.grammar, row.file, high, pages)
	}
}
