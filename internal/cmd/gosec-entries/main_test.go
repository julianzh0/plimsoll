package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const enabled = `linters:
  enable:
    - gosec
  exclusions:
    rules:
`

const goodRule = `      # GS-1: Windows' address becomes the grammar's memory; expires=2027-12-07
      - linters:
          - gosec
        path: ^memory_windows\.go$
        text: G103
`

const goodSource = "package p\n\nfunc f() {\n\tg() //nolint:gosec // GS-2: running git is this package's purpose; expires=2027-12-07\n}\n"

func TestEveryGosecExceptionCarriesAnIDAReasonAndAnExpiry(t *testing.T) {
	cases := []struct {
		name, config, source, want string
	}{
		{"entries in both forms pass", enabled + goodRule, goodSource, ""},
		{"an expired entry fails from its date", enabled + goodRule, strings.Replace(goodSource, "2027-12-07", "2026-12-07", 1), "GS-2: expired on 2026-12-07"},
		{"a rule without its entry fails", enabled + strings.Replace(goodRule, "# GS-1: Windows' address becomes the grammar's memory; expires=2027-12-07", "# Windows' address", 1), goodSource, `.golangci.yml:7: a gosec exception needs the entry`},
		{"a nolint without its entry fails", enabled + goodRule, strings.Replace(goodSource, "GS-2: running git is this package's purpose; expires=2027-12-07", "G204: running git", 1), `needs the entry "GS-<n>`},
		{"a repeated ID fails", enabled + goodRule, strings.Replace(goodSource, "GS-2", "GS-1", 1), "GS-1 is already the ID at"},
		{"a date that is no day fails", enabled + goodRule, strings.Replace(goodSource, "2027-12-07", "2027-02-30", 1), "GS-2: malformed date 2027-02-30"},
		{"a nosec comment fails", enabled + goodRule, goodSource + "\n// #nosec G204\n", "#nosec silences gosec"},
		{"a rule that names no linters fails", enabled + goodRule + "      - path: _test\\.go$\n        text: G404\n", goodSource, "starts with its linters"},
		{"gosec beside another linter in a rule fails", enabled + "      - linters:\n          - errcheck\n          - gosec\n        path: x\n", goodSource, ".golangci.yml:8: gosec is excepted only as the first linter"},
		{"a rule for another linter needs no entry", enabled + goodRule + "      - linters:\n          - errcheck\n        path: x\n", goodSource, ""},
		{"gosec in another spelling inside a rule fails", enabled + strings.Replace(goodRule, "          - gosec", `          - "gosec"`, 1), goodSource, ".golangci.yml:8: gosec is excepted only as the first linter"},
		{"an unindented linter list fails", enabled + strings.Replace(goodRule, "          - gosec", "        - gosec", 1), goodSource, ".golangci.yml:8: gosec is excepted only as the first linter"},
		{"an exclusion by path fails", enabled + goodRule + "    paths:\n      - ^internal/gitrepo/git\\.go$\n", goodSource, ".golangci.yml:11: an exclusion other than a rule"},
		{"an exception for nolintlint fails", enabled + goodRule + "      - linters:\n          - nolintlint\n        path: x\n", goodSource, ".golangci.yml:12: nolintlint takes no exception"},
		{"gosec not enabled fails", strings.Replace(enabled, "    - gosec\n", "    - govet\n", 1) + goodRule, goodSource, "gosec is enabled once"},
		{"a nolint naming gosec in another spelling fails", enabled + goodRule, strings.Replace(goodSource, "//nolint:gosec", "//nolint:errcheck, gosec", 1), "p.go:4: a nolint comment naming gosec is written"},
		{"gosec in a form the check does not know fails", enabled + goodRule + "  settings:\n    gosec:\n      excludes: [G204]\n", goodSource, ".golangci.yml:12: gosec is configured here in a form"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(c.config), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(c.source), 0o600); err != nil {
				t.Fatal(err)
			}
			entries, err := check(dir, ".golangci.yml", []string{"p.go"}, "2026-12-07")
			got := strings.Join(entries.problems, "\n")
			if err != nil || (c.want == "" && got != "") || !strings.Contains(got, c.want) {
				t.Errorf("check(%s) = %q, error %v; want %q", c.name, got, err, c.want)
			}
		})
	}
	// A file named but unreadable, such as one deleted but still listed by git, fails rather than passing unread.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(enabled), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, files := range [][]string{{".golangci.yml", "p.go"}, {"absent.yml"}} {
		if _, err := check(dir, files[0], files[1:], "2026-12-07"); err == nil {
			t.Errorf("check(%v) = nil error, want the missing file's error", files)
		}
	}
}
