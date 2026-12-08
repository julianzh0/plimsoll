package snapshot

import (
	"math"
	"math/rand/v2"
	"regexp/syntax"
	"strconv"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
)

// The estimate is never below the program Go builds, for every pattern of a grammar that nests each operator.
func TestCompiledSizeIsNeverBelowTheBuiltProgram(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2)) // a fixed seed: a failing case repeats
	atoms := []string{"a", "(?i)k", "é", `\pL`, `[^\p{Greek}\d]`, ".", "(?s:.)", "^", `\b`, "()", "[a-z0-9_]", "日本", `\Qk)`}
	var pattern func(depth int) string
	pattern = func(depth int) string {
		if depth == 0 {
			return atoms[random.IntN(len(atoms))]
		}
		sub := pattern(depth - 1)
		switch random.IntN(9) {
		case 0:
			return "(" + sub + ")"
		case 1:
			return "(?:" + sub + ")*"
		case 2:
			return "(?:" + sub + ")+?"
		case 3:
			return "(?:" + sub + ")?"
		case 4:
			return "(?:" + sub + "){" + strconv.Itoa(random.IntN(4)) + ",}"
		case 5:
			n := random.IntN(4)
			return "(?:" + sub + "){" + strconv.Itoa(n) + "," + strconv.Itoa(n+random.IntN(4)) + "}"
		case 6:
			return sub + "|" + pattern(depth-1) + "|" + pattern(depth-1)
		case 7:
			return "(?:" + sub + ")(?:" + pattern(depth-1) + ")"
		}
		return strings.Repeat(sub, 2)
	}
	for range 5000 {
		text := pattern(1 + random.IntN(4))
		parsed, err := syntax.Parse(text, syntax.Perl)
		if err != nil {
			continue
		}
		built, err := syntax.Parse(withCapture(text), syntax.Perl) // as the entry is compiled, with its capture in front
		if err != nil {
			t.Fatalf("withCapture(%q) = %q: %v; want it to parse as the entry does", text, withCapture(text), err)
		}
		program, err := syntax.Compile(built.Simplify())
		if err != nil {
			continue
		}
		if got := compiledSize(parsed, math.MaxInt/4); got < len(program.Inst) {
			t.Errorf("compiledSize(%q) = %d, want at least the built program's %d instructions", text, got, len(program.Inst))
		}
	}
}

// A table's patterns, built, hold no more memory than they were charged, also where Go would build an anchored program
// a second time with every class's runes copied once for each instruction.
func TestBuiltPatternsHoldNoMoreThanTheirCharge(t *testing.T) {
	bans := conventions.Default().Banned
	for _, text := range []string{`^\pL{900}0$`, `(?i)^` + strings.Repeat("k", 990) + `$`, `\pL{900}0`, `\pL`, `[\pL\pN]x`, "[" + strings.Repeat("a", 10_000) + "]"} {
		const entries = 64 // one pattern alone is too small to tell from the heap's noise
		value := make([]any, entries)
		for i := range value {
			value[i] = map[string]any{"name": "b" + strconv.Itoa(i), "pattern": text}
		}
		table := readBanned(bans, value, nil, true)
		charged := 0
		for _, ban := range table.applied {
			parsed, err := syntax.Parse(ban.text, syntax.Perl)
			if err != nil {
				t.Fatal(err)
			}
			charged += memoryOf(parsed, ban)
		}
		var built []Ban
		var problems []string
		held, _ := HeapUsedBy(func() any { built, problems = compiledBans(bans, table.applied); return built })
		if len(built) != entries || held > uint64(charged) {
			t.Errorf("compiledBans(%d x %.12q) built %d (problems %q) holding %d bytes; want %d built within the %d charged",
				entries, text, len(built), problems, held, entries, charged)
		}
	}
}
