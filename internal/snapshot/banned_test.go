package snapshot_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"regexp"
	"runtime"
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

// bannedFiles are a snapshot's banned occurrences as "entry path now/before new-lines".
func bannedFiles(s snapshot.Snapshot) []string {
	var out []string
	for _, f := range s.Banned {
		out = append(out, fmt.Sprintf("%s %s %d/%d %v", f.Name, f.Path, f.Now, f.Before, f.NewLines))
	}
	return out
}

func TestBuildCountsBannedOccurrencesOnBothSides(t *testing.T) {
	const own = "[[banned]]\nname = \"p\"\npattern = 'print\\('\n[[banned]]\nname = \"todo\"\npattern = 'TODO'\nmatches = \"comments\"\n"
	cases := []struct {
		name, before, now string
		want              []string
	}{
		{"an added line", "x = 1\n", "x = 1\nprint(x)\n", []string{"p src/a.py 1/0 [2]"}},
		{"in a string or a comment, not in code", "x = 1\n", "s = 'print(x)'  # print(y)\n", nil},
		{"a comments entry reads the comments alone", "x = 1\n", "# TODO later\nTODO = 1\n", []string{"todo src/a.py 1/0 [1]"}},
		{"re-indented", "print(x)\n", "if a:\n    print(x)\n", []string{"p src/a.py 1/1 []"}},
		{"moved inside the file", "print(x)\na = 1\n", "a = 1\nprint(x)\n", []string{"p src/a.py 1/1 []"}},
		{"another text in its place", "print(x)\n", "print(y)\n", []string{"p src/a.py 1/1 [1]"}},
		{"of two equal lines, the added one", "a = 1\nb = 2\nprint(x)\n", "print(x)\na = 1\nb = 2\nprint(x)\n", []string{"p src/a.py 2/1 [1]"}},
		{"of two equal lines, the one added after", "print(x)\na = 1\n", "print(x)\na = 1\nprint(x)\n", []string{"p src/a.py 2/1 [3]"}},
		{"a comment ending the file without a line end", "x = 1\n", "print(x)  # TODO", []string{"p src/a.py 1/0 [1]", "todo src/a.py 1/0 [1]"}},
		{"a comment ending the file in a carriage return", "x = 1\n", "print(x)  # TODO\r", []string{"p src/a.py 1/0 [1]", "todo src/a.py 1/0 [1]"}},
		{"two matches on one line", "x = 1\n", "print(x); print(y)\n", []string{"p src/a.py 1/0 [1]"}},
		{"a first match inside a string, a later one in code", "x = 1\n", "s = 'print(' + print(x)\n", []string{"p src/a.py 1/0 [1]"}},
		{"the last one removed", "print(x)\n", "x = 1\n", []string{"p src/a.py 0/1 []"}},
		{"the file turned binary", "print(x)\n", "\x00\x01print(x)\n", []string{"p src/a.py 0/1 []"}},
		{"a tab added beside a tab", "print(x)\t\n", "print(x)\t\t\n", []string{"p src/a.py 1/1 []"}},
		{"binary at the base", "\x00\x01print(x)\n", "print(x)\n", []string{"p src/a.py 1/0 [1]"}},
	}
	for _, tc := range cases {
		s := snapshot.Build(snapshottest.Files(
			map[string]string{".plimsoll.toml": own, "src/a.py": tc.before, "src/b.py": "y = 2\n"},
			map[string]string{".plimsoll.toml": own, "src/a.py": tc.now, "src/b.py": "y = 2\n"}), conventions.Default(), snapshottest.Readings(t))
		if got := bannedFiles(s); !slices.Equal(got, tc.want) {
			t.Errorf("%s: banned %q, want %q", tc.name, got, tc.want)
		}
	}
	spaces := "[[banned]]\nname = \"gap\"\npattern = ' {5}'\n"
	blankFirst := snapshot.Build(snapshottest.Files(nil, map[string]string{".plimsoll.toml": spaces,
		"src/a.py": "s='abcdef'\nt='abcdef';u =     1\nv = 1 + 2 + 3 + 4 + 5 + 6 + 7 + 8 + 9 + 10\n"}), conventions.Default(), snapshottest.Readings(t))
	if got := bannedFiles(blankFirst); !slices.Equal(got, []string{"gap src/a.py 1/0 [2]"}) {
		t.Errorf("matches over blanked text only, then one over kept text: banned %q, want line 2 alone", got)
	}
	overCharge := snapshot.Build(snapshottest.Files(nil, map[string]string{".plimsoll.toml": spaces, // Go finds the first match again
		"src/a.py": "s='abcdef'\nt='abcdef';u =     1\n"}), conventions.Default(), snapshottest.Readings(t))
	if got := bannedFiles(overCharge); len(got) > 0 || !slices.Equal(overCharge.BansUnchecked, []string{"gap"}) {
		t.Errorf("matches over blanked text past the charge: banned %q, not checked %q, want it not checked", got, overCharge.BansUnchecked)
	}
	for name, files := range map[string]map[string]string{ // matches over blanked text whose search passes the charge
		"one in code among them": {".plimsoll.toml": spaces, "src/a.py": "s='ab'\nt='          ';u =     1\nv = 1 + 2 + 3 + 4 + 5 + 6 + 7\n"},
		"a large file it does not reach": {".plimsoll.toml": spaces + "allowed = [\"big/**\"]\n",
			"src/a.py": strings.Repeat("s='"+strings.Repeat(" ", 30)+"'\n", 100), "big/c.py": strings.Repeat("x = 1\n", 4000)},
	} {
		if s := snapshot.Build(snapshottest.Files(nil, files), conventions.Default(), snapshottest.Readings(t)); len(s.Banned) > 0 || !slices.Equal(s.BansUnchecked, []string{"gap"}) {
			t.Errorf("matches over blanked text past the charge, %s: banned %q, not checked %q, want it not checked", name, bannedFiles(s), s.BansUnchecked)
		}
	}
	unchangedOver := map[string]string{".plimsoll.toml": spaces, "src/a.py": "s='abcdef'\nt='abcdef';u =     1\n"}
	if s := snapshot.Build(snapshottest.Files(unchangedOver, unchangedOver), conventions.Default(), snapshottest.Readings(t)); !slices.Equal(s.BansUnchecked, []string{"gap"}) {
		t.Errorf("matches over blanked text past the charge in an unchanged file: not checked %q, want it not checked", s.BansUnchecked)
	}
	twoSpaces := snapshot.Build(snapshottest.Files(nil, map[string]string{".plimsoll.toml": "[[banned]]\nname = \"gap\"\npattern = ' ;|  '\n",
		"src/a.py": "    x = 1\ny = 2\n"}), conventions.Default(), snapshottest.Readings(t))
	elsewhere := snapshot.Build(snapshottest.Files(nil, map[string]string{".plimsoll.toml": "[[banned]]\nname = \"typo\"\npattern = 'x'\nfiles = [\"scr/**\"]\n",
		"src/a.py": "x = 1\n"}), conventions.Default(), snapshottest.Readings(t))
	if !slices.Equal(elsewhere.BansReachingNothing, []string{"typo"}) || len(elsewhere.BansUnchecked) > 0 {
		t.Errorf("an entry whose files select none: reaching nothing %q, not checked %q, want it reaching nothing", elsewhere.BansReachingNothing, elsewhere.BansUnchecked)
	}
	added := snapshot.Build(snapshottest.Files(map[string]string{".plimsoll.toml": "[tests]\nunit = [\"tests/**\"]\n", "src/a.py": "print(x)\n"},
		map[string]string{".plimsoll.toml": own, "src/a.py": "print(x)\n"}), conventions.Default(), snapshottest.Readings(t))
	if got := bannedFiles(added); !slices.Equal(got, []string{"p src/a.py 1/1 []"}) { // the head's entries on both sides
		t.Errorf("an entry added now, over an unchanged occurrence: banned %q, want it standing", got)
	}
	const scoped = "[[banned]]\nname = \"p\"\npattern = 'print\\('\nallowed = [\"legacy/**\"]\n"
	for _, r := range []struct{ name, from, to, want string }{
		{"renamed, content unchanged", "src/old.py", "src/a.py", "p src/a.py 1/1 []"},
		{"renamed out of allowed", "legacy/a.py", "src/a.py", "p src/a.py 1/0 [1]"},
		{"renamed into allowed", "src/a.py", "legacy/a.py", "p legacy/a.py 0/1 []"}, // a paired rename keeps the new path
		{"renamed out of the kinds reached", "src/a.py", "notes.txt", "p notes.txt 0/1 []"},
	} {
		source := snapshottest.Files(map[string]string{".plimsoll.toml": scoped, r.from: "print(x)\n"}, map[string]string{".plimsoll.toml": scoped, r.to: "print(x)\n"})
		source.Changes = []snapshot.Change{{Path: r.to, From: r.from}} // as git pairs the rename
		if got := bannedFiles(snapshot.Build(source, conventions.Default(), snapshottest.Readings(t))); !slices.Equal(got, []string{r.want}) {
			t.Errorf("%s: banned %q, want %q", r.name, got, r.want)
		}
	}
	table := "[[banned]]\nname = \"x\"\npattern = 'x'\n"
	outside := "[[banned]]\nname = \"x\"\npattern = 'x'\nallowed = [\"legacy/**\"]\n"
	for _, c := range []struct { // a base a partial clone lacks: named when an entry reaches it there, else the head compared alone
		name, table, from, to string
		banned, notCompared   []string
	}{
		{"at the same path", table, "src/a.py", "src/a.py", nil, []string{"src/a.py"}},
		{"renamed", table, "src/old.py", "src/a.py", nil, []string{"src/old.py"}},
		{"renamed into allowed", outside, "src/a.py", "legacy/a.py", nil, []string{"src/a.py"}},
		{"renamed out of allowed", outside, "legacy/a.py", "src/a.py", []string{"x src/a.py 1/0 [1]"}, nil},
		{"renamed from a plain file", table, "notes.txt", "src/a.py", []string{"x src/a.py 1/0 [1]"}, nil},
		{"deleted", table, "src/a.py", "", nil, []string{"src/a.py"}},
		{"in allowed", outside, "legacy/a.py", "legacy/a.py", nil, nil},
		{"a plain file no entry reaches", table + "[[banned]]\nname = \"sh\"\npattern = 'rm'\nfiles = [\"**/*.sh\"]\n", "notes.md", "notes.md", nil, nil},
	} {
		head := map[string]string{".plimsoll.toml": c.table}
		if c.to != "" {
			head[c.to] = "x = 1\n"
		}
		source := snapshottest.Lacking(snapshottest.Files(map[string]string{".plimsoll.toml": c.table, c.from: "y = 1\n"}, head), []string{c.from}, nil)
		if c.to != "" && c.from != c.to {
			source.Changes = []snapshot.Change{{Path: c.to, From: c.from}} // as git pairs the rename
		}
		lacking := snapshot.Build(source, conventions.Default(), snapshottest.Readings(t))
		if got := bannedFiles(lacking); !slices.Equal(got, c.banned) || !slices.Equal(lacking.BansNotCompared, c.notCompared) {
			t.Errorf("a base a partial clone lacks, %s: banned %q, not compared %q, want %q and %q", c.name, got, lacking.BansNotCompared, c.banned, c.notCompared)
		}
	}
	if got := bannedFiles(twoSpaces); !slices.Equal(got, []string{"gap src/a.py 1/0 [1]"}) || len(twoSpaces.BansUnchecked) > 0 {
		t.Errorf("a first match in code, then a line without one: banned %q, not checked %q, want line 1 alone", got, twoSpaces.BansUnchecked)
	}
	kinds := "[tests]\ne2e = [\"e2e/**\"]\n" + // each entry reaches the kinds it names alone
		"[[banned]]\nname = \"prod\"\npattern = 'print\\('\nkinds = [\"product\"]\n" +
		"[[banned]]\nname = \"tst\"\npattern = 'print\\('\nkinds = [\"test\"]\n" +
		"[[banned]]\nname = \"e\"\npattern = 'print\\('\nkinds = [\"e2e\"]\n"
	byKind := snapshot.Build(snapshottest.Files(nil, map[string]string{".plimsoll.toml": kinds, "src/a.py": "print(x)\n",
		"tests/test_a.py": "def test_a():\n    print(x)\n", "e2e/test_b.py": "def test_b():\n    print(y)\n"}), conventions.Default(), snapshottest.Readings(t))
	if got := bannedFiles(byKind); !slices.Equal(got, []string{"tst e2e/test_b.py 1/0 [2]", "e e2e/test_b.py 1/0 [2]", "prod src/a.py 1/0 [1]", "tst tests/test_a.py 1/0 [2]"}) {
		t.Errorf("entries by kind: banned %q, want each in the files of its kind", got)
	}
	lineEnd := "[[banned]]\nname = \"end\"\npattern = '1 {4}$'\n"
	for _, end := range []string{"\n", "\r\n"} {
		s := snapshot.Build(snapshottest.Files(nil, map[string]string{".plimsoll.toml": lineEnd, "src/a.py": "x = 1  #c" + end}),
			conventions.Default(), snapshottest.Readings(t))
		if got := bannedFiles(s); !slices.Equal(got, []string{"end src/a.py 1/0 [1]"}) {
			t.Errorf("a comment ending the line before %q: banned %q, want the line matched up to its end", end, got)
		}
	}
	standing := snapshot.Build(snapshottest.Files(
		map[string]string{".plimsoll.toml": own, "src/a.py": "print(x)\n"},
		map[string]string{".plimsoll.toml": own, "src/a.py": "print(x)\n", "src/c.py": "x\n"}), conventions.Default(), snapshottest.Readings(t))
	if got := bannedFiles(standing); !slices.Equal(got, []string{"p src/a.py 1/1 []"}) {
		t.Errorf("an unchanged file: banned %q, want its occurrence standing", got)
	}
	changedStanding := snapshot.Build(snapshottest.Files(
		map[string]string{".plimsoll.toml": own, "src/a.py": "print(x)\n"},
		map[string]string{".plimsoll.toml": own, "src/a.py": "print(x)\nx = 1\n"}), conventions.Default(), snapshottest.Readings(t))
	if len(changedStanding.Banned) != 1 || !slices.Equal(changedStanding.Banned[0].Lines, []int{1}) {
		t.Errorf("a standing occurrence in a changed file: banned %+v, want its line 1 kept", changedStanding.Banned)
	}
}

// The reader reads a file for an entry only when the entry's files select it outside the own file, [ignore] and the
// skipped folders; without such an entry it reads what it reads without bans.
func TestWantsSelectOnlyTheFilesAnEntrySelects(t *testing.T) {
	wants := snapshot.WantsOf(conventions.Default())
	tracked := []string{".plimsoll.toml", "scripts/a.sh", "gen/b.sh", "node_modules/c.sh", "src/d.go", "docs/e.md"}
	if selected := wants.Select([]byte("[[banned]]\nname = \"p\"\npattern = 'x'\n"), tracked); selected != nil {
		t.Errorf("Select(an entry without files) is a predicate, want nil")
	}
	own := "[ignore]\nfolders = [\"gen\"]\n[[banned]]\nname = \"p\"\npattern = 'x'\nfiles = [\"**/*.sh\", \"*.toml\"]\n" +
		"[[banned]]\nname = \"q\"\npattern = 'y'\nfiles = [\"**/*.sh\", \"docs/*.md\"]\n"
	selected := wants.Select([]byte(own), tracked)
	var got []string
	for _, path := range tracked {
		if selected != nil && selected(path) {
			got = append(got, path)
		}
	}
	if !slices.Equal(got, []string{"scripts/a.sh", "docs/e.md"}) {
		t.Errorf("Select(files **/*.sh and *.toml, then **/*.sh and docs/*.md, gen ignored) selects %q, want scripts/a.sh and docs/e.md", got)
	}
}

// An entry with files reaches the plain files it selects, outside [ignore], as their plain lines; an entry with kinds
// or one on comments reads nothing in them. A file whose content is unknown on a side gives no occurrence, and an
// unreadable head file is never one whose lines were removed.
func TestBannedReachesSelectedPlainFilesAndSkipsUnknownContent(t *testing.T) {
	own := "[ignore]\nfolders = [\"kept\"]\n" +
		"[[banned]]\nname = \"rm\"\npattern = 'rm -rf'\nfiles = [\"**/*.sh\"]\n" +
		"[[banned]]\nname = \"rm-product\"\npattern = 'rm -rf'\nfiles = [\"**/*.sh\"]\nkinds = [\"product\"]\n" +
		"[[banned]]\nname = \"rm-note\"\npattern = 'rm'\nfiles = [\"**/*.sh\"]\nmatches = \"comments\"\n"
	source := snapshottest.Lacking(snapshottest.Files(
		map[string]string{".plimsoll.toml": own, "run.sh": "echo\n", "lost.sh": "rm -rf a\n", "part.sh": "echo\n"},
		map[string]string{".plimsoll.toml": own, "run.sh": "# rm\nrm -rf /\n", "kept/a.sh": "rm -rf /\n", "lost.sh": "x\n", "part.sh": "rm -rf b\n"}),
		[]string{"part.sh"}, nil)
	for i, entry := range source.Now {
		if entry.Path == "lost.sh" {
			source.Now[i].Content = nil
			source.Unreadable = []string{"lost.sh"}
		}
	}
	s := snapshot.Build(source, conventions.Default(), snapshottest.Readings(t))
	if got := bannedFiles(s); !slices.Equal(got, []string{"rm run.sh 1/0 [2]"}) {
		t.Errorf("Build(plain files, an ignored one, an unreadable one, a lacking one) banned %q, want run.sh's line 2 alone", got)
	}
}

// A table naming more distinct path patterns than one question tries is named as refused, and none of it applies.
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

// The lines that hold a text are found once for all the entries that share it: what a question allocates for a file
// full of such lines does not grow with the number of entries.
func TestEntriesSharingATextShareItsLines(t *testing.T) {
	grown := func(entries int) uint64 { // what a file of many lines holding the text adds over one of few
		var own strings.Builder
		for i := range entries { // too costly to match on many lines: there only finding their lines is done
			fmt.Fprintf(&own, "[[banned]]\nname = \"b%d\"\npattern = 'xq(?:[\\pL\\pN\\s]?){100}'\n", i)
		}
		allocated := func(lines int) uint64 {
			source := snapshottest.Files(nil, map[string]string{".plimsoll.toml": own.String(), "src/a.py": strings.Repeat("xq = 1\n", lines)})
			_, allocated := snapshot.HeapUsedBy(func() any { return snapshot.Build(source, conventions.Default(), snapshottest.Readings(t)) })
			return allocated
		}
		many, few := allocated(20_000), allocated(20)
		return many - min(few, many)
	}
	if one, many := grown(1), grown(500); many > 2*one {
		t.Errorf("a file of many lines holding a text adds %d bytes with 500 entries sharing it, %d with one; want about the same", many, one)
	}
}

// Whether a question's entries fit its budget does not depend on the order its files are looked at in, as processors
// may take them in any: here the one file that reaches every entry comes first, then last, of 51, and visiting every
// entry on every file passes the budget.
func TestTheBudgetDecidesTheSameInAnyOrderOfFiles(t *testing.T) {
	var own strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&own, "[[banned]]\nname = \"b%d\"\npattern = 'zq'\nfiles = [\"**/r.py\"]\n", i)
	}
	decided := func(reaching string) []string {
		files := map[string]string{".plimsoll.toml": own.String(), reaching: "x = 1\n"}
		for f := range 50 {
			files[fmt.Sprintf("m/f%d.py", f)] = "y = 2\n"
		}
		defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1)) // the files in path order
		rules := conventions.Default()
		rules.Banned.Budget = 10
		return snapshot.Build(snapshottest.Files(nil, files), rules, snapshottest.Readings(t)).BansUnchecked
	}
	if first, last := decided("a/r.py"), decided("z/r.py"); len(first) != 2000 || !slices.Equal(first, last) { // past the visits
		t.Errorf("Build left %d entries unchecked with the file they reach first and %d with it last; want all in both", len(first), len(last))
	}
}

// Files no entry reaches are neither searched nor charged: an entry narrowed to one folder is checked however much
// code lies outside it.
func TestFilesNoEntryReachesAreNotCharged(t *testing.T) {
	files := map[string]string{
		".plimsoll.toml": "[[banned]]\nname = \"narrow\"\npattern = 'zq'\nfiles = [\"cmd/**\"]\n",
		"cmd/a.py":       "zq = 1\n",
	}
	for f := range 20 {
		files[fmt.Sprintf("src/f%d.py", f)] = strings.Repeat("zq = 2\n", 2000)
	}
	rules := conventions.Default()
	rules.Banned.Budget = 5 // below what searching every file would be charged (2 x searchUnits a byte)
	s := snapshot.Build(snapshottest.Files(nil, files), rules, snapshottest.Readings(t))
	if len(s.BansUnchecked) > 0 || !slices.Equal(bannedFiles(s), []string{"narrow cmd/a.py 1/0 [1]"}) {
		t.Errorf("Build left %q unchecked and marked %q; want the narrow entry checked on cmd/a.py alone", s.BansUnchecked, bannedFiles(s))
	}
}

// Looking at an entry whose files and allowed name a table's path patterns twice costs about twice what looking at one
// naming one costs, and is charged so: at a budget between, the table of such entries is not checked, the other is.
func TestAnEntryNamingMorePathPatternsIsChargedMoreVisits(t *testing.T) {
	var none []string
	for i := range 99 {
		none = append(none, strconv.Quote(fmt.Sprintf("none%d/**", i)))
	}
	list := strings.Join(none, ", ")
	tables := map[string]string{"one": "", "two": "", "199": ""}
	for i := range 1000 {
		entry := fmt.Sprintf("[[banned]]\nname = \"x%d\"\npattern = 'zq'\n", i)
		tables["one"] += entry + "files = [\"src/**\"]\n"
		tables["two"] += entry + "files = [\"src/**\"]\nallowed = [\"none/**\"]\n"
		tables["199"] += entry + "files = [" + list + ", \"src/**\"]\nallowed = [" + list + "]\n"
	}
	for _, shape := range []string{"one", "two"} { // the same bytes, so the same budget
		tables[shape] += "#" + strings.Repeat("-", len(tables["199"])-len(tables[shape])-2) + "\n"
	}
	rules := conventions.Default()
	rules.Banned.Budget = 7 // between what 500 files' visits of the one and of the other are charged
	for shape, want := range map[string]int{"one": 0, "two": 0, "199": 1000} {
		files := map[string]string{".plimsoll.toml": tables[shape]}
		for f := range 500 {
			files[fmt.Sprintf("src/f%d.py", f)] = "x = 1\n"
		}
		if s := snapshot.Build(snapshottest.Files(nil, files), rules, snapshottest.Readings(t)); len(s.BansUnchecked) != want {
			t.Errorf("1,000 entries naming %s path patterns each: %d not checked, want %d", shape, len(s.BansUnchecked), want)
		}
	}
}

// An entry whose matching would cost more than the question's budget is not matched and is named, whatever its place
// in the table, and so is one whose matches over blanked text alone pass what it was charged; a cheaper entry after
// them is still matched, and a second question with the same readings decides the same.
func TestAnEntryTooCostlyForTheQuestionIsNamedNotMatched(t *testing.T) {
	const hostile = `(?:[\pL\pN\s]?){100}`
	own := "[[banned]]\nname = \"bare\"\npattern = '" + hostile + `[\pL]` + "'\n" +
		"[[banned]]\nname = \"tail\"\npattern = ' (?:.*Q)?'\n" + // each match over the string alone searches on to the line's end
		"[[banned]]\nname = \"p\"\npattern = 'print\\('\n" +
		"[[banned]]\nname = \"spaced\"\npattern = '" + hostile + " '\n" +
		"[[banned]]\nname = \"narrow\"\npattern = '" + hostile + `[\pL]` + "'\nfiles = [\"cfg/*.toml\"]\n" // charged where it reaches alone
	code := strings.Repeat("x = some value here\n", 200) + "print(x)\n" + `"` + strings.Repeat("a ", 10_000) + `".strip()` + "\n"
	source := snapshottest.Files(nil, map[string]string{".plimsoll.toml": own, "src/a.py": code, "cfg/a.toml": "x = 1\n"})
	readings := snapshottest.Readings(t)
	for _, run := range []string{"cold", "warm"} {
		s := snapshot.Build(source, conventions.Default(), readings)
		if !slices.Equal(s.BansUnchecked, []string{"bare", "tail", "spaced"}) {
			t.Errorf("%s: unchecked %q, want the three costly entries", run, s.BansUnchecked)
		}
		if got := bannedFiles(s); !slices.Equal(got, []string{"p src/a.py 1/0 [201]", "narrow cfg/a.toml 1/0 [1]"}) {
			t.Errorf("%s: banned %q, want only the cheap entry's and the narrow one's occurrences", run, got)
		}
	}
	low := conventions.Default()
	low.Banned.Budget = 10
	cheap := snapshottest.Files(nil, map[string]string{".plimsoll.toml": "[[banned]]\nname = \"p\"\npattern = 'print\\('\n",
		"src/a.py": strings.Repeat("x = 1\n", 1000) + "print(x)\n"})
	lowReadings := snapshottest.Readings(t)
	for _, run := range []string{"cold", "warm"} { // the search's work counted once, whether it runs or its charge is kept
		if got := bannedFiles(snapshot.Build(cheap, low, lowReadings)); !slices.Equal(got, []string{"p src/a.py 1/0 [1001]"}) {
			t.Errorf("%s, a cheap entry at a low budget: banned %q, want it matched", run, got)
		}
	}
	const costly = `print\((?:[\pL\pN\s]?){100}`
	shared := snapshot.Build(snapshottest.Files(nil, map[string]string{ // two entries share one budget, not one each
		".plimsoll.toml": "[[banned]]\nname = \"a\"\npattern = '" + costly + "'\n[[banned]]\nname = \"b\"\npattern = '" + costly + "'\n",
		"src/a.py":       strings.Repeat("print(x)\n", 10) + strings.Repeat("x = 1\n", 400)}), conventions.Default(), snapshottest.Readings(t))
	if !slices.Equal(shared.BansUnchecked, []string{"b"}) {
		t.Errorf("two costly entries: unchecked %q, want the second alone", shared.BansUnchecked)
	}
	elsewhere := snapshot.Build(snapshottest.Files(nil, map[string]string{ // its text in a file it does not reach costs it nothing, even where another entry's search finds it
		".plimsoll.toml": "[[banned]]\nname = \"cfg\"\npattern = 'some(?:[\\pL\\pN\\s]?){100}'\nfiles = [\"cfg/*.toml\"]\n" +
			"[[banned]]\nname = \"code\"\npattern = 'some'\n",
		"src/a.py": strings.Repeat("x = some value here\n", 200), "cfg/a.toml": "x = 1\n"}), conventions.Default(), snapshottest.Readings(t))
	if len(elsewhere.BansUnchecked) > 0 {
		t.Errorf("an entry whose text lies in a file it does not reach: unchecked %q, want it checked", elsewhere.BansUnchecked)
	}
	for _, c := range []struct {
		name, entry, last string
		files             int
	}{
		{"looked at in every file", "pattern = 'x'\nallowed = [\"src/**\"]\n", "", 200}, // each costs nothing where it reaches
		{"passed over in every file for one that reaches none", "pattern = 'zq'\n", "[[banned]]\nname = \"typo\"\npattern = 'x'\nfiles = [\"none/**\"]\n", 2000},
	} {
		var many strings.Builder
		for i := range 20_000 {
			fmt.Fprintf(&many, "[[banned]]\nname = \"x%d\"\n%s", i, c.entry)
		}
		files := map[string]string{".plimsoll.toml": many.String() + c.last}
		for i := range c.files {
			files[fmt.Sprintf("src/f%d.py", i)] = "x = 1\n"
		}
		if s := snapshot.Build(snapshottest.Files(nil, files), conventions.Default(), readings); len(s.BansUnchecked) < 20_000 {
			t.Errorf("20,000 entries %s of %d: %d not checked, want all", c.name, c.files, len(s.BansUnchecked))
		}
	}
}

// A table whose patterns together, compiled and searched for, would take more than one question may hold is not
// applied, and the question neither keeps nor builds them: each pattern alone is one Go accepts.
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

// What a question holds of its marks grows with the lines an answer can list, never with its entries times their
// lines: every entry here matches each of 20,000 lines, in a file the change leaves alone and one it adds.
// What an unchanged file keeps between questions serves only a file of the same path and content read with a table
// that reaches it alike.
func TestAKeptFileServesOnlyItsPathAndTheTableThatReachesIt(t *testing.T) {
	const todo = "[[banned]]\nname = \"todo\"\npattern = 'TODO'\n"
	const start = "[[banned]]\nname = \"todo\"\npattern = '^TODO'\nfiles = [\"src/*\"]\n"
	const header = "const char *s = R\"(\nforbidden(x)\n)\";\n"
	for _, c := range []struct {
		name          string
		first, second map[string]string
		want          []string
	}{
		{"allowed removed",
			map[string]string{".plimsoll.toml": todo + "allowed = [\"legacy/**\"]\n", "legacy/a.go": "var TODO = 1\n"},
			map[string]string{".plimsoll.toml": todo, "legacy/a.go": "var TODO = 1\n"}, []string{"todo legacy/a.go"}},
		{"allowed added",
			map[string]string{".plimsoll.toml": todo, "legacy/a.go": "var TODO = 1\n"},
			map[string]string{".plimsoll.toml": todo + "allowed = [\"legacy/**\"]\n", "legacy/a.go": "var TODO = 1\n"}, nil},
		{"the pattern narrowed",
			map[string]string{".plimsoll.toml": todo, "legacy/a.go": "var TODO = 1\n"},
			map[string]string{".plimsoll.toml": "[[banned]]\nname = \"todo\"\npattern = 'TODO:'\n", "legacy/a.go": "var TODO = 1\n"}, nil},
		{"files moved away",
			map[string]string{".plimsoll.toml": todo + "files = [\"legacy/**\"]\n", "legacy/a.go": "var TODO = 1\n"},
			map[string]string{".plimsoll.toml": todo + "files = [\"other/**\"]\n", "legacy/a.go": "var TODO = 1\n"}, nil},
		{"a path and content read as another's", // the first path is the second's and the first byte of its content
			map[string]string{".plimsoll.toml": start, "src/notes1": "TODO\n"},
			map[string]string{".plimsoll.toml": start, "src/notes": "1TODO\n"}, nil},
		{"a header read as C, then as C++", // C has no raw string: the text is code there, and inside a string in C++
			map[string]string{".plimsoll.toml": "[[banned]]\nname = \"f\"\npattern = 'forbidden'\n", "a.c": "int a;\n", "b.c": "int b;\n", "x.h": header},
			map[string]string{".plimsoll.toml": "[[banned]]\nname = \"f\"\npattern = 'forbidden'\n", "a.cpp": "int a;\n", "b.cpp": "int b;\n", "x.h": header}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			readings := snapshottest.Readings(t)
			snapshot.Build(snapshottest.Files(c.first, c.first), conventions.Default(), readings)
			s := snapshot.Build(snapshottest.Files(c.second, c.second), conventions.Default(), readings)
			var got []string
			for _, b := range s.Banned {
				got = append(got, b.Name+" "+b.Path)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("Build after another question = marks %q, want %q", got, c.want)
			}
		})
	}
}

func TestWhatMarksHoldStaysWithinTheTablesMemory(t *testing.T) {
	const memory = 8 << 20
	for _, c := range []struct {
		name         string
		files, lines int
	}{
		{"one file of many lines", 1, 100_000},
		{"many files of fewer lines than a mark keeps", 200, 1_000},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := strings.Repeat("\t\n", c.lines)
			held := func(entries int) uint64 {
				var own strings.Builder
				for i := range entries {
					fmt.Fprintf(&own, "[[banned]]\nname = \"tab%d\"\npattern = '\\t'\nfiles = [\"*.txt\"]\n", i)
				}
				base := map[string]string{".plimsoll.toml": own.String(), "same.txt": data}
				head := map[string]string{".plimsoll.toml": own.String(), "same.txt": data}
				for f := range c.files {
					head[fmt.Sprintf("added%d.txt", f)] = data
				}
				rules := conventions.Default()
				rules.Banned.Memory = memory
				rules.Banned.Budget = 1000 // the work admits every entry, so memory alone decides
				readings := snapshottest.Readings(t)
				var s snapshot.Snapshot
				held, _ := snapshot.HeapUsedBy(func() any {
					s = snapshot.Build(snapshottest.Files(base, head), rules, readings)
					return []any{s, readings}
				})
				if len(s.Banned) == 0 {
					t.Fatalf("Build(%d entries) = no marks, %q not checked; want the first entry's", entries, s.BansUnchecked)
				}
				return held
			}
			if one, many := held(1), held(8); many-min(one, many) > memory {
				t.Errorf("Build held %d bytes for 1 entry and %d for 8; want it to grow by at most the table's memory (%d)", one, many, memory)
			}
		})
	}
	t.Run("questions over other contents in turn", func(t *testing.T) {
		own := "[[banned]]\nname = \"tab\"\npattern = '\\t'\nfiles = [\"*.txt\"]\n"
		rules := conventions.Default()
		rules.Banned.Memory = memory
		held := func(questions int) uint64 {
			readings := snapshottest.Readings(t)
			held, _ := snapshot.HeapUsedBy(func() any {
				for q := range questions { // each question's files unchanged, their contents another question's than before
					files := map[string]string{".plimsoll.toml": own}
					for f := range 200 {
						files[fmt.Sprintf("f%d.txt", f)] = strings.Repeat("\t\n", 1_000) + strconv.Itoa(q)
					}
					snapshot.Build(snapshottest.Files(files, files), rules, readings)
				}
				return readings
			})
			return held
		}
		one, many := held(1), held(6)
		if one == 0 {
			t.Fatalf("readings held no bytes after a question; want the heap reading to see them")
		}
		if many-min(one, many) > memory {
			t.Errorf("readings held %d bytes after 1 question and %d after 6; want them to grow by at most the table's memory (%d)", one, many, memory)
		}
	})
}

// A banned table of any content ends, every entry it applies has a plain name written in the file and a built pattern,
// and every occurrence it finds belongs to an applied entry and lies on a line of a tracked file: nothing is matched
// outside what the table and the files say.
func FuzzBuildReadsAnyBannedTable(f *testing.F) {
	for _, seed := range []string{
		"[tests]\nslow = [\"slow/**\"]\n[[banned]]\nname = \"no-print\"\npattern = 'fmt\\.Print'\nmatches = \"comments\"\nfiles = [\"src/**\"]\nkinds = [\"product\", \"slow\"]\nallowed = [\"src/log/**\"]\nreason = \"x\"\n",
		"banned = [{name = \"b\", pattern = \"Print\"}, {name = \"a\", pattern = \"(\", matches = \"code\"}]\n",
		"[[banned]]\nname = \"a.b\"\npattern = \"x\"\n[[banned]]\nname = \"p\"\npattern = '\\bf\\('\nkinds = [\"other\"]\n",
	} {
		f.Add(seed)
	}
	source := map[string]string{"src/a.go": "package a\n\nfunc f() { fmt.Print(1) } // fmt.Print\n", "slow/a_test.go": "package a\n// fmt.Print\n"}
	rules, readings := conventions.Default(), snapshottest.Readings(f)
	f.Fuzz(func(t *testing.T, own string) {
		files := map[string]string{".plimsoll.toml": own}
		maps.Copy(files, source)
		s := snapshot.Build(snapshottest.Files(nil, files), rules, readings)
		var applied []string
		for _, b := range s.Bans {
			if !conventions.KindName(b.Name) || !strings.Contains(own, b.Name) || b.Pattern == nil {
				t.Fatalf("Build(own %q) applies the entry %q, unnamed in the file or without its pattern", own, b.Name)
			}
			applied = append(applied, b.Name)
		}
		for _, found := range s.Banned {
			lines := snapshottest.LineCount(source[found.Path])
			if !slices.Contains(applied, found.Name) || lines == 0 || slices.ContainsFunc(found.Lines, func(l int) bool { return l < 1 || l > lines }) {
				t.Fatalf("Build(own %q) finds %+v, outside the applied entries %q or the lines of a tracked file", own, found, applied)
			}
		}
	})
}
