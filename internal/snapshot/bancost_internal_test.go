package snapshot

import (
	"math"
	"math/rand/v2"
	"regexp/syntax"
	"strconv"
	"strings"
	"testing"
)

// The estimate is never below the program Go builds, for every pattern of a grammar that nests each operator.
func TestCompiledSizeIsNeverBelowTheBuiltProgram(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2)) // a fixed seed: a failing case repeats
	atoms := []string{"a", "(?i)k", "é", `\pL`, `[^\p{Greek}\d]`, ".", "(?s:.)", "^", `\b`, "()", "[a-z0-9_]", "日本"}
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
		program, err := syntax.Compile(parsed.Simplify())
		if err != nil {
			continue
		}
		if got := compiledSize(parsed, math.MaxInt/4); got < len(program.Inst) {
			t.Errorf("compiledSize(%q) = %d, want at least the built program's %d instructions", text, got, len(program.Inst))
		}
	}
}
