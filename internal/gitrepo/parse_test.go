package gitrepo

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// pathsOf are the paths a fuzz input stands for: its lines, without NUL, which git never prints inside a path.
func pathsOf(input string) []string {
	return slices.DeleteFunc(strings.Split(strings.ReplaceAll(input, "\x00", ""), "\n"), func(p string) bool { return p == "" })
}

// object is the name of the i-th object: 40 hexadecimal digits, as git prints it.
func object(i int) string { return fmt.Sprintf("%040x", i) }

// Entries printed as `ls-files -s -z` and as `ls-tree -r -z` read back as printed, each path once, and any output gives
// each path once.
func FuzzParseTracked(f *testing.F) {
	for _, seed := range []string{"a.ts\nsrc/b c.go\nsrc/b c.go\n", "x\ty\n160000\n", "100644 o 0\tp\x00"} {
		f.Add(seed)
	}
	modes := []string{modeFile, modeExecutable, modeSubmodule, "120000"}
	f.Fuzz(func(t *testing.T, input string) {
		var lsFiles, lsTree strings.Builder
		var want []trackedEntry
		for i, p := range pathsOf(input) {
			mode := modes[i%len(modes)]
			fmt.Fprintf(&lsFiles, "%s %s %d\t%s\x00", mode, object(i), i%3, p)
			fmt.Fprintf(&lsTree, "%s blob %s\t%s\x00", mode, object(i), p)
			if !slices.ContainsFunc(want, func(e trackedEntry) bool { return e.path == p }) {
				want = append(want, trackedEntry{mode: mode, object: object(i), path: p})
			}
		}
		for _, printed := range []struct {
			output string
			field  int
		}{{lsFiles.String(), 1}, {lsTree.String(), 2}} {
			if got := parseTracked([]byte(printed.output), printed.field); !slices.Equal(got, want) {
				t.Fatalf("parseTracked(%q) = %+v, want %+v", printed.output, got, want)
			}
		}
		seen := map[string]bool{}
		for _, e := range parseTracked([]byte(input), 1) {
			if seen[e.path] {
				t.Fatalf("parseTracked(%q) gives %q twice", input, e.path)
			}
			seen[e.path] = true
		}
	})
}

// Records printed as `status --porcelain=v2 -z` read back as printed: a rename's old path, whatever it holds, is no
// record of its own.
func FuzzParseStatus(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4}, "a.ts\n? b\n1 c\n")
	f.Add([]byte{2, 2}, "2 x\n? y\n")
	f.Fuzz(func(t *testing.T, kinds []byte, names string) {
		paths := append(pathsOf(names), "p")
		var output strings.Builder
		wantModified, wantUntracked := false, 0
		for i, kind := range kinds {
			p := paths[i%len(paths)]
			switch kind % 5 {
			case 0:
				fmt.Fprintf(&output, "1 .M N... 100644 100644 100644 %s %s %s\x00", object(i), object(i), p)
				wantModified = true
			case 1:
				fmt.Fprintf(&output, "u UU N... 100644 100644 100644 100644 %s %s %s %s\x00", object(i), object(i), object(i), p)
				wantModified = true
			case 2:
				fmt.Fprintf(&output, "2 R. N... 100644 100644 100644 %s %s R100 %s\x00%s\x00", object(i), object(i), p, paths[(i+1)%len(paths)])
				wantModified = true
			case 3:
				fmt.Fprintf(&output, "? %s\x00", p)
				wantUntracked++
			default:
				fmt.Fprintf(&output, "! %s\x00", p)
			}
		}
		if modified, untracked := parseStatus([]byte(output.String())); modified != wantModified || untracked != wantUntracked {
			t.Fatalf("parseStatus(%q) = %v, %d; want %v, %d", output.String(), modified, untracked, wantModified, wantUntracked)
		}
	})
}

// Objects printed as `cat-file --batch` read back as printed, a missing one without content; any output either fails or
// gives contents that lie in it.
func FuzzParseBatch(f *testing.F) {
	f.Add("a\nline\n\nlast", []byte{0, 1})
	f.Add("x", []byte{})
	f.Fuzz(func(t *testing.T, contents string, missing []byte) {
		var output bytes.Buffer
		want := map[string][]byte{}
		for i, content := range strings.Split(contents, "\x00") {
			if i < len(missing) && missing[i]%2 == 1 {
				fmt.Fprintf(&output, "%s missing\n", object(i))
				continue
			}
			fmt.Fprintf(&output, "%s blob %d\n%s\n", object(i), len(content), content)
			want[object(i)] = []byte(content)
		}
		got, err := parseBatch(output.Bytes())
		if err != nil || !maps.EqualFunc(got, want, bytes.Equal) {
			t.Fatalf("parseBatch(%q) = %q, %v; want %q", output.Bytes(), got, err, want)
		}
		raw := []byte(contents)
		got, err = parseBatch(raw)
		total := 0
		for _, content := range got {
			total += len(content)
			if !bytes.Contains(raw, content) {
				t.Fatalf("parseBatch(%q) gives %q, which it does not hold", raw, content)
			}
		}
		if err != nil && got != nil || total > len(raw) {
			t.Fatalf("parseBatch(%q) = %d bytes of content and %v, from %d bytes", raw, total, err, len(raw))
		}
	})
}

// Changes printed as `log --raw --no-abbrev -z` give, sorted and each once, the paths at which an asked object stands
// on either side, whatever a path holds.
func FuzzPathsOfObjects(f *testing.F) {
	f.Add("a.ts\nsrc/b.go\n:x\n", []byte{0, 1, 2, 3})
	f.Add("p\n", []byte{3, 3})
	f.Fuzz(func(t *testing.T, names string, changes []byte) {
		paths := append(pathsOf(names), "p")
		var raw strings.Builder
		var want []string
		asked := map[string]bool{}
		for i, change := range changes {
			old, now := object(2*i), object(2*i+1)
			switch change % 4 {
			case 1:
				asked[old] = true
			case 2:
				asked[now] = true
			}
			if change%4 == 1 || change%4 == 2 {
				want = append(want, paths[i%len(paths)])
			}
			if change%3 == 0 {
				fmt.Fprintf(&raw, "\x01%s\x00\n", object(1000+i))
			}
			fmt.Fprintf(&raw, ":100644 100644 %s %s M\x00%s\x00", old, now, paths[i%len(paths)])
		}
		slices.Sort(want)
		if got := pathsOfObjects([]byte(raw.String()), asked); !slices.Equal(got, slices.Compact(want)) {
			t.Fatalf("pathsOfObjects(%q) = %q, want %q", raw.String(), got, slices.Compact(want))
		}
	})
}
