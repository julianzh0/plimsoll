package snapshot_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

// A repository may be hostile: what it declares must not make a question take minutes. Each test only asserts that
// Build ends; sized so that the work without its bound passes twice Go's deadline (measured beside each input).

func TestBuildAnswersATestsTableOfManyPatternsThatMatchNothing(t *testing.T) {
	// measured 2026-12-06 on the Mac: about 0.9 s; every pattern tried on every path, 7.4 ms a pattern, about 1,500 s
	const paths, patterns = 20_000, 200_000
	files := map[string]string{"src/a.go": "package a\n"}
	deep := strings.Repeat("d/", 30)
	for i := range paths {
		files[fmt.Sprintf("%sf%d.txt", deep, i)] = "x\n"
	}
	var own strings.Builder
	own.WriteString("[tests]\nunit = [")
	for p := range patterns {
		fmt.Fprintf(&own, "\"d/**/p%d/**/q.zz\",", p)
	}
	own.WriteString("]\n")
	files[".plimsoll.toml"] = own.String()
	s := snapshot.Build(snapshottest.Files(nil, files), conventions.Default(), snapshottest.Readings(t))
	if len(s.TestKinds.Kinds) != 1 {
		t.Errorf("Build(a tests table of %d patterns).TestKinds = %d kinds, want 1", patterns, len(s.TestKinds.Kinds))
	}
}

func TestBuildAnswersAChangeOfManyCopiedFunctions(t *testing.T) {
	// Each copied function's name is held by the 19 shared files that sort before its copy, so a comparison reads all
	// 19. measured 2026-12-06 on the Mac under the race detector: about 23 s; every function compared, about 0.4 s
	// each, which grows with the square of the functions: about 1,300 s
	const functions, holderBytes = 3200, 120 << 10
	base, now := map[string]string{}, map[string]string{}
	var holder strings.Builder
	holder.WriteString("//")
	for i := range functions {
		name := fmt.Sprintf("copied%05d", i)
		function := snapshottest.Function(name, 7, 0)
		base[fmt.Sprintf("src/zz/c%05d.ts", i)] = function
		now[fmt.Sprintf("src/zz/c%05d.ts", i)] = function
		now[fmt.Sprintf("src/new/f%05d.ts", i)] = function
		fmt.Fprintf(&holder, " %s", name)
	}
	for holder.Len() < holderBytes {
		holder.WriteString(" shared")
	}
	holder.WriteString("\n")
	for h := range 19 {
		base[fmt.Sprintf("src/big/b%02d.ts", h)] = holder.String()
		now[fmt.Sprintf("src/big/b%02d.ts", h)] = holder.String()
	}
	s := snapshot.Build(snapshottest.Files(base, now), conventions.Default(), snapshottest.Readings(t))
	if len(s.Functions.Complex) != 0 {
		t.Errorf("Build(%d copied functions).Functions.Complex = %d functions, want none: each is a copy or not compared",
			functions, len(s.Functions.Complex))
	}
}
