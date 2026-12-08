package snapshot

import (
	"bytes"
	"math/rand/v2"
	"regexp"
	"regexp/syntax"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// Every line on which a pattern matches, in the content or in a view of it, is one the search gives it, and a pattern
// taken as unable to match spaces alone never does, for every pattern of a grammar of literals, classes, choices and
// repeats, over texts of the same letters and a byte that is no UTF-8, which a pattern reads as U+FFFD.
func TestTheSearchGivesEveryLineAMatchIsOn(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4)) // a fixed seed: a failing case repeats
	atoms := []string{"ab", "b", "a b", "(?i)ab", "[ab]", ".", `\b`, "aba", "ba", "c", `a\x{FFFD}`, " ", `\s`}
	var pattern func(depth int) string
	pattern = func(depth int) string {
		if depth == 0 {
			return atoms[random.IntN(len(atoms))]
		}
		a, b := pattern(depth-1), pattern(depth-1)
		switch random.IntN(6) {
		case 0:
			return "(?:" + a + "|" + b + ")"
		case 1:
			return "(?:" + a + ")*"
		case 2:
			return "(?:" + a + "){2,3}"
		case 3:
			return "(?:" + a + ")?" + b
		case 4:
			return "(?:" + a + "){0,2}"
		}
		return a + b
	}
	text := func() string {
		var b strings.Builder
		for range random.IntN(40) {
			b.WriteByte("ab c\n\xe9"[random.IntN(6)])
		}
		return b.String()
	}
	for range 3000 {
		var bans []Ban
		for i := range 1 + random.IntN(6) { // enough texts that a miss falls back more than one step
			re := regexp.MustCompile(pattern(random.IntN(4)))
			parsed, _ := syntax.Parse(re.String(), syntax.Perl)
			_, spaces := spaced(parsed)
			bans = append(bans, Ban{Name: strconv.Itoa(i), Pattern: re, texts: required(parsed), spaces: spaces})
		}
		content := []byte(text())
		view := bytes.ReplaceAll(content, []byte("c"), []byte(" ")) // a view blanks to spaces
		search := newBanSearch(bans)
		hits, _, _ := search.hits(content, true, nil, 0)
		hit := search.byEntry(hits, true)
		on := func(entry, line int) bool {
			return slices.ContainsFunc(hit[entry], func(lines []int) bool { return slices.Contains(lines, line) })
		}
		for i, ban := range bans {
			for _, m := range ban.Pattern.FindAllIndex(view, -1) {
				if !ban.spaces && m[1] > m[0] && len(bytes.Trim(view[m[0]:m[1]], " ")) == 0 {
					t.Fatalf("%q in %q matches %q, spaces alone, but is taken as unable to", ban.Pattern, view, view[m[0]:m[1]])
				}
			}
			if ban.texts == nil {
				continue // tried on every line
			}
			for _, shown := range [][]byte{content, view} {
				for line, l := range bytes.Split(shown, []byte("\n")) {
					if ban.Pattern.Match(l) && !on(i, line) {
						t.Fatalf("%q in %q: line %d matches, search gives %v (texts %q)", ban.Pattern, shown, line, hit[i], ban.texts)
					}
				}
			}
		}
	}
}

// Searches running at once on a question's files stop soon after the work they were given together, so that its
// charge cannot spend past its budget, however many files are searched beside each other: for texts that end inside
// one another, where each byte reads them all, and for a state of many edges, each read as it is passed.
func TestTheSearchesStopSoonAfterTheirWork(t *testing.T) {
	nested, edges := []Ban{}, []Ban{{texts: []string{"ba"}}}
	for n := range 200 {
		nested = append(nested, Ban{texts: []string{strings.Repeat("a", n+1)}})
	}
	for b := byte(0x21); b < 0x7f; b++ {
		if b != 'a' && b != 'b' {
			edges = append(edges, Ban{texts: []string{"a" + string(b)}})
		}
	}
	for name, c := range map[string]struct {
		bans    []Ban
		content []byte
	}{"nested": {nested, bytes.Repeat([]byte("a"), 100_000)}, "many edges": {edges, bytes.Repeat([]byte("ba"), 100_000)}} {
		search := newBanSearch(c.bans)
		const given, files = 100_000, 8
		var spent atomic.Int64
		var stopped atomic.Int32
		var started sync.WaitGroup
		for range files {
			started.Go(func() {
				if _, _, whole := search.hits(c.content, true, &spent, given); !whole {
					stopped.Add(1)
				}
			})
		}
		started.Wait()
		if spent.Load() > 2*given || stopped.Load() == 0 {
			t.Errorf("%s: %d searches given %d together spent %d, %d of them stopped; want about what they were given, and some stopped", name, files, given, spent.Load(), stopped.Load())
		}
	}
}
