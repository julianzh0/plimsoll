package snapshot_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

// bans are a snapshot's applied entries as "name matches files kinds allowed".
func bans(s snapshot.Snapshot) []string {
	var out []string
	for _, b := range s.Bans {
		matches := "code"
		if b.Comments {
			matches = "comments"
		}
		out = append(out, fmt.Sprintf("%s %s %s %s %s", b.Name, matches, texts(b.Files), strings.Join(b.Kinds, ","), texts(b.Allowed)))
	}
	return out
}

func texts(patterns []conventions.PathPattern) string {
	var out []string
	for _, p := range patterns {
		out = append(out, p.Text())
	}
	return strings.Join(out, ",")
}

func TestBuildReadsTheBannedTableOfTheOwnFile(t *testing.T) {
	const valid = "[[banned]]\nname = \"no-print\"\npattern = 'fmt\\.Print'\n"
	cases := []struct {
		name, file string
		bans       []string
		problems   []string
	}{
		{"every key, in an array of tables",
			"[tests]\nslow = [\"slow/**\"]\n[[banned]]\nname = \"no-print\"\npattern = 'fmt\\.Print'\nmatches = \"comments\"\nfiles = [\"src/**\", \"cmd/**\"]\nkinds = [\"product\", \"slow\"]\nallowed = [\"src/log/**\"]\nreason = \"use the logger\"\n",
			[]string{"no-print comments src/**,cmd/** product,slow src/log/**"}, nil},
		{"an inline array reads alike, entries in file order",
			"banned = [{name = \"b\", pattern = \"x\"}, {name = \"a\", pattern = \"y\", matches = \"code\"}]\n",
			[]string{"b code   ", "a code   "}, nil},
		{"each refusal names the entry's position and the key at fault; the valid entry still applies",
			valid +
				"[[banned]]\npattern = \"x\"\n" +
				"[[banned]]\nname = \"a.b\"\npattern = \"x\"\n" +
				"[[banned]]\nname = \"" + strings.Repeat("n", conventions.OwnValueLength+1) + "\"\npattern = \"x\"\n" +
				"[[banned]]\nname = 1\npattern = \"x\"\n" +
				"[[banned]]\nname = \"p6\"\n" +
				"[[banned]]\nname = \"p7\"\npattern = \"(\"\n" +
				"[[banned]]\nname = \"p8\"\npattern = \"x*\"\n" +
				"[[banned]]\nname = \"p9\"\npattern = 'TODO|\\b'\n" +
				"[[banned]]\nname = \"p10\"\npattern = \"x\"\nmatches = \"strings\"\n" +
				"[[banned]]\nname = \"p11\"\npattern = \"x\"\nfiles = []\n" +
				"[[banned]]\nname = \"p12\"\npattern = \"x\"\nfiles = [\"src/**\", \"e2e/\"]\n" +
				"[[banned]]\nname = \"p13\"\npattern = \"x\"\nkinds = [\"slow\"]\n" +
				"[[banned]]\nname = \"p14\"\npattern = \"x\"\nallowed = \"src/**\"\n" +
				"[[banned]]\nname = \"p15\"\npattern = \"x\"\nreason = 1\n" +
				"[[banned]]\nname = \"p16\"\npattern = \"x\"\nseverity = \"high\"\n" +
				"[[banned]]\nname = \"p17\"\npattern = \"x\"\n\"a b\" = 1\n" +
				"[[banned]]\nname = \"p18\"\npattern = '(?:a|;)\\r?\\n\\s*b'\n" +
				"[[banned]]\nname = \"p19\"\npattern = '[\\r]$|\\r+\\z'\n" +
				"[[banned]]\nname = \"p20\"\npattern = '\\s+$'\n",
			[]string{"no-print code   ", "p20 code   "},
			[]string{
				"`[[banned]]` entry 10: `matches` is neither `code` nor `comments`, so the entry is not applied",
				"`[[banned]]` entry 11: `files` is not a list of path patterns, so the entry is not applied",
				"`[[banned]]` entry 12: `files` is not a list of path patterns, so the entry is not applied",
				"`[[banned]]` entry 13: `kinds` names a kind that is neither `product`, `test` nor one of `[tests]`, so the entry is not applied",
				"`[[banned]]` entry 14: `allowed` is not a list of path patterns, so the entry is not applied",
				"`[[banned]]` entry 15: `reason` is not text, so the entry is not applied",
				"`[[banned]]` entry 16: `severity` is no key of an entry, so the entry is not applied",
				"`[[banned]]` entry 17: a key with no plain name is no key of an entry, so the entry is not applied",
				"`[[banned]]` entry 18: `pattern` needs a line's end, and lines are matched without theirs, so the entry is not applied",
				"`[[banned]]` entry 19: `pattern` needs a line's end, and lines are matched without theirs, so the entry is not applied",
				"`[[banned]]` entry 2: `name` is missing, so the entry is not applied",
				"`[[banned]]` entry 3: `name` is not a plain name, so the entry is not applied",
				"`[[banned]]` entry 4: `name` is not a plain name, so the entry is not applied",
				"`[[banned]]` entry 5: `name` is not a plain name, so the entry is not applied",
				"`[[banned]]` entry 6: `pattern` is missing, so the entry is not applied",
				"`[[banned]]` entry 7: `pattern` is no regular expression, so the entry is not applied",
				"`[[banned]]` entry 8: `pattern` matches empty text, so the entry is not applied",
				"`[[banned]]` entry 9: `pattern` matches empty text, so the entry is not applied",
			}},
		{"entries sharing a name are all refused, whatever else is wrong with them",
			valid + "[[banned]]\nname = \"dup\"\npattern = \"x\"\n[[banned]]\nname = \"dup\"\npattern = \"(\"\n[[banned]]\nname = \"dup\"\npattern = \"y\"\n",
			[]string{"no-print code   "},
			[]string{"`[[banned]]` entries 2, 3 and 4 share the name `dup`, so none of them is applied"}},
		{"a pattern needing a line's end is refused, one ending without needing it applies; a closed quote reads as its text",
			"[[banned]]\nname = \"c\"\npattern = 'x[\\r\\n]'\n[[banned]]\nname = \"r\"\npattern = '\\n{2,}'\n" +
				"[[banned]]\nname = \"o\"\npattern = 'x\\n{0,2}'\n[[banned]]\nname = \"q\"\npattern = '\\Qprint(\\E'\n" +
				"[[banned]]\nname = \"k\"\npattern = '\\Qk)k)\\E'\n",
			[]string{"o code   ", "q code   ", "k code   "},
			[]string{"`[[banned]]` entry 1: `pattern` needs a line's end, and lines are matched without theirs, so the entry is not applied",
				"`[[banned]]` entry 2: `pattern` needs a line's end, and lines are matched without theirs, so the entry is not applied"}},
		{"a table refused as a whole", "[banned]\nname = \"a\"\npattern = \"x\"\n", nil,
			[]string{"`banned` is not a list of tables, so none of its entries is applied"}},
		{"a value refused as a whole", "banned = \"x\"\n", nil,
			[]string{"`banned` is not a list of tables, so none of its entries is applied"}},
		{"a list holding a value that is no table", "banned = [{name = \"a\", pattern = \"x\"}, 1]\n", []string{"a code   "},
			[]string{"`[[banned]]` entry 2 is not a table, so it is not applied"}},
		{"`product` and `test` are the built-in roles even where `[tests]` declares a kind of that name",
			"[tests]\ntest = [\"t/**\"]\n[[banned]]\nname = \"a\"\npattern = \"x\"\nkinds = [\"test\"]\n",
			[]string{"a code  test "}, nil},
	}
	for _, tc := range cases {
		s := snapshot.Build(snapshottest.Files(nil, map[string]string{"src/a.go": "package a\n", ".plimsoll.toml": tc.file}), conventions.Default(), snapshottest.Readings(t))
		if got := bans(s); !slices.Equal(got, tc.bans) || !slices.Equal(s.OwnFileProblems, tc.problems) {
			t.Errorf("%s: bans %q, problems %q; want %q, %q", tc.name, got, s.OwnFileProblems, tc.bans, tc.problems)
		}
	}
}

// The entries are compared as declarations by name: a name added or removed, and an entry whose keys other than its
// reason changed; the comparison parses no pattern, so an invalid entry counts too.
func TestTheBannedTableIsComparedByNameAndCanonicalText(t *testing.T) {
	const base = "[[banned]]\nname = \"a\"\npattern = \"x\"\nfiles = [\"src/**\", \"cmd/**\"]\nreason = \"old\"\n[[banned]]\nname = \"gone\"\npattern = \"(\"\n"
	cases := []struct {
		name, now string
		want      snapshot.DeclaredValues
	}{
		{"nothing changed but the reason and the order of keys, lists and entries",
			"[[banned]]\nname = \"gone\"\npattern = \"(\"\n[[banned]]\nfiles = [\"cmd/**\", \"src/**\"]\npattern = \"x\"\nname = \"a\"\nreason = \"new\"\n",
			snapshot.DeclaredValues{Now: []string{"a", "gone"}, Before: []string{"a", "gone"}}},
		{"one added, one removed, one changed in its pattern only",
			"[[banned]]\nname = \"a\"\npattern = \"y\"\nfiles = [\"src/**\", \"cmd/**\"]\n[[banned]]\nname = \"new\"\npattern = \"z\"\n",
			snapshot.DeclaredValues{Now: []string{"a", "new"}, Before: []string{"a", "gone"}, Changed: []string{"a"}}},
		{"a second entry of one name changes it",
			base + "[[banned]]\nname = \"a\"\npattern = \"x\"\nfiles = [\"src/**\", \"cmd/**\"]\n",
			snapshot.DeclaredValues{Now: []string{"a", "gone"}, Before: []string{"a", "gone"}, Changed: []string{"a"}}},
	}
	for _, tc := range cases {
		s := snapshot.Build(snapshottest.Files(map[string]string{".plimsoll.toml": base}, map[string]string{".plimsoll.toml": tc.now}), conventions.Default(), snapshottest.Readings(t))
		tc.want.Table, tc.want.Key, tc.want.Name, tc.want.Whole, tc.want.Entries, tc.want.Compared = "banned", "banned", "banned entries", true, true, true
		if fmt.Sprintf("%#v", s.Declarations) != fmt.Sprintf("%#v", []snapshot.DeclaredValues{tc.want}) {
			t.Errorf("%s: Declarations %+v, want %+v", tc.name, s.Declarations, tc.want)
		}
	}
	wrong := snapshot.Build(snapshottest.Files(map[string]string{".plimsoll.toml": "banned = 1\n"}, map[string]string{".plimsoll.toml": base}), conventions.Default(), snapshottest.Readings(t))
	if len(wrong.Declarations) != 1 || wrong.Declarations[0].Compared {
		t.Errorf("`banned` in a wrong shape at the base: Declarations %+v, want one not compared", wrong.Declarations)
	}
}

// A table whose patterns together, compiled and searched for, would take more than one question may hold is not
// applied, and the question neither keeps nor builds them: each pattern alone is one Go accepts.
func TestATableNamingTooManyPathPatternsIsNotApplied(t *testing.T) {
	rules := conventions.Default()
	var own strings.Builder
	for i := range rules.Banned.PathPatterns + 1 {
		fmt.Fprintf(&own, "[[banned]]\nname = \"b%d\"\npattern = 'x'\nfiles = [\"n%d/**\"]\n", i, i)
	}
	tracked := map[string]string{".plimsoll.toml": own.String(), "src/a.go": "package a\n"}
	s := snapshot.Build(snapshottest.Files(tracked, tracked), rules, snapshottest.Readings(t))
	if len(s.Bans) > 0 || !slices.ContainsFunc(s.OwnFileProblems, func(p string) bool { return strings.Contains(p, "so none of its entries is applied") }) {
		t.Errorf("applied %d entries, problems %q; want the table named as not applied", len(s.Bans), s.OwnFileProblems)
	}
}

func TestATableTooLargeToCompileIsNotApplied(t *testing.T) {
	drawn := 0
	text := func() string { // a long text that shares no prefix with another, so the search keeps all of it
		drawn++
		sum := sha256.Sum256([]byte(strconv.Itoa(drawn)))
		return strings.Repeat(hex.EncodeToString(sum[:]), 16)[:1000]
	}
	for _, c := range []struct {
		name    string
		pattern func() string
		entries int
	}{
		{"compiled", func() string { return "x{1000}" }, 2*conventions.Default().Banned.Memory/(3000*40) + 1}, // about 3,000 instructions of 40 B
		{"searched", text, 2000}, // within Go's instructions for one pattern, summed, but not with their search
	} {
		var own strings.Builder
		patterns := make([]string, c.entries)
		for i := range patterns {
			patterns[i] = c.pattern()
			fmt.Fprintf(&own, "[[banned]]\nname = \"b%d\"\npattern = '%s'\n", i, patterns[i])
		}
		source := snapshottest.Files(nil, map[string]string{".plimsoll.toml": own.String(), "src/a.go": "package a\n" + patterns[0]})
		const copies = 64 // one pattern alone is too small to tell from the heap's noise
		one, _ := snapshot.HeapUsedBy(func() any {
			kept := make([]*regexp.Regexp, copies)
			for i := range kept {
				kept[i] = regexp.MustCompile(patterns[i])
			}
			return kept
		})
		if one /= copies; one == 0 { // compiling frees nothing that was there before, so 0 is a reading of something else
			t.Fatalf("%s: %d compiled patterns held no bytes; want the heap reading to see them", c.name, copies)
		}
		var s snapshot.Snapshot
		held, total := snapshot.HeapUsedBy(func() any { s = snapshot.Build(source, conventions.Default(), snapshottest.Readings(t)); return s })
		if len(s.Bans) > 0 || !slices.ContainsFunc(s.OwnFileProblems, func(p string) bool { return strings.Contains(p, "so none of its entries is applied") }) {
			t.Errorf("%s: applied %d entries, problems %q; want the table named as not applied", c.name, len(s.Bans), s.OwnFileProblems)
		}
		if all := float64(c.entries) * float64(one); float64(held) > all/4 || float64(total) > all {
			t.Errorf("%s: the question held %d bytes and built %d, the entries compiled %.0f; want under a quarter and under all", c.name, held, total, all)
		}
		const faulty = "[[banned]]\npattern = 'x'\n" // an entry with no name, first or last
		var problems [2][]string
		for i, table := range []string{faulty + own.String(), own.String() + faulty} {
			problems[i] = snapshot.Build(snapshottest.Files(nil, map[string]string{".plimsoll.toml": table}), conventions.Default(), snapshottest.Readings(t)).OwnFileProblems
		}
		if !slices.Equal(problems[0], problems[1]) {
			t.Errorf("%s: problems %q with a faulty entry first, %q with it last; want the same", c.name, problems[0], problems[1])
		}
	}
}
