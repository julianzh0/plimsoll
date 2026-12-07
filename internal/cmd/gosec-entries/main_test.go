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
		{"a rule that names no linters fails", enabled + goodRule + "      - path: _test\\.go$\n        text: G404\n", goodSource, ".golangci.yml:11: linters.exclusions holds only rules"},
		{"a rule with an empty linter list fails", enabled + goodRule + "      - linters:\n        path: x\n", goodSource, ".golangci.yml:11: a rule lists its linters"},
		{"a rule indented otherwise fails", enabled + "     - linters:\n         - gosec\n", goodSource, ".golangci.yml:6: linters.exclusions holds only rules"},
		{"an exclusions key with a comment fails", strings.Replace(enabled, "  exclusions:", "  exclusions: # x", 1) + "    paths:\n      - .*\n", goodSource, ".golangci.yml:4: linters holds only"},
		{"settings in flow style fail", enabled + "  settings: {gosec: {excludes: [G204]}}\n", goodSource, ".golangci.yml:6: linters holds only"},
		{"gosec beside another linter in a rule fails", enabled + "      - linters:\n          - errcheck\n          - gosec\n        path: x\n", goodSource, ".golangci.yml:8: gosec is excepted only as the first linter of its own rule"},
		{"a rule for another linter needs no entry", enabled + goodRule + "      - linters:\n          - errcheck\n        path: x\n", goodSource, ""},
		{"gosec in another spelling inside a rule fails", enabled + strings.Replace(goodRule, "          - gosec", `          - "gosec"`, 1), goodSource, ".golangci.yml:7: a rule lists its linters"},
		{"an unindented linter list fails", enabled + strings.Replace(goodRule, "          - gosec", "        - gosec", 1), goodSource, ".golangci.yml:7: a rule lists its linters"},
		{"an exclusion by path fails", enabled + goodRule + "    paths:\n      - ^internal/gitrepo/git\\.go$\n", goodSource, ".golangci.yml:11: linters.exclusions holds only rules"},
		{"gosec not enabled fails", strings.Replace(enabled, "    - gosec\n", "    - govet\n", 1) + goodRule, goodSource, "gosec is enabled once"},
		{"a nolint naming gosec in another spelling fails", enabled + goodRule, strings.Replace(goodSource, "//nolint:gosec", "//nolint:errcheck, gosec", 1), "p.go:4: a nolint comment names its linters"},
		{"a nolint naming gosec in capitals fails", enabled + goodRule, strings.Replace(goodSource, "//nolint:gosec", "//nolint:Gosec", 1), "p.go:4: a nolint comment names its linters"},
		{"a nolint naming no linter fails", enabled + goodRule, strings.Replace(goodSource, "//nolint:gosec", "//nolint", 1), "p.go:4: a nolint comment names its linters"},
		{"a nolint naming all fails", enabled + goodRule, strings.Replace(goodSource, "//nolint:gosec", "//nolint:all", 1), "p.go:4: a nolint comment names its linters"},
		{"a nolint naming ALL fails", enabled + goodRule, strings.Replace(goodSource, "//nolint:gosec", "//nolint:ALL", 1), "p.go:4: a nolint comment names its linters"},
		{"a nolint naming gosec and all fails", enabled + goodRule, strings.Replace(goodSource, "//nolint:gosec", "//nolint:gosec,all", 1), "p.go:4: a nolint comment names its linters"},
		{"a gosec:disable directive fails", enabled + goodRule, goodSource + "\nfunc h() {\n\tg() //gosec:disable G204 -- seed\n}\n", "gosec:disable and gosec:enable silence gosec"},
		{"a gosec:enable directive in capitals fails", enabled + goodRule, goodSource + "\n/* GOSEC:ENABLE */\n", "gosec:disable and gosec:enable silence gosec"},
		{"a generated marker before package fails", enabled + goodRule, "// Code generated by hand. DO NOT EDIT.\n\n" + goodSource, "a comment before package marking the file generated"},
		{"a lax generated marker before package fails", enabled + goodRule, "/* autogenerated file */\n" + goodSource, "a comment before package marking the file generated"},
		{"a generated marker on the package line fails", enabled + goodRule, strings.Replace(goodSource, "package p\n", "package p // do not edit\n", 1), "a comment before package marking the file generated"},
		{"a generated marker after package passes", enabled + goodRule, goodSource + "\n// The parser skips files whose header says DO NOT EDIT.\n", ""},
		{"a nosec in capitals fails", enabled + goodRule, goodSource + "\n// #NOSEC G204\n", "#nosec silences gosec"},
		{"prose about nolintlint passes", enabled + goodRule, goodSource + "\n// nolintlint keeps every nolint comment naming its linter.\n", ""},
		{"gosec as a later item written over two lines fails", enabled + "      - linters:\n          - errcheck\n          -\n            gosec\n        path: x\n", goodSource, ".golangci.yml:8: after its linters a rule holds only its keys"},
		{"a rule excepting all fails", enabled + "      - linters:\n          - all\n        path: x\n", goodSource, ".golangci.yml:7: gosec is excepted only as the first linter of its own rule, and no rule excepts all"},
		{"a blank line inside a rule passes", enabled + strings.Replace(goodRule, "        path:", "\n        path:", 1), goodSource, ""},
		{"a nolint for another linter needs no entry", enabled + goodRule, strings.Replace(goodSource, "//nolint:gosec // GS-2", "//nolint:errcheck // G204", 1), ""},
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
			entries, err := check(dir, ".golangci.yml", []string{dir}, "2026-12-07")
			got := strings.Join(entries.problems, "\n")
			if err != nil || (c.want == "" && got != "") || !strings.Contains(got, c.want) {
				t.Errorf("check(%s) = %q, error %v; want %q", c.name, got, err, c.want)
			}
		})
	}
	// A package folder without Go files, or a configuration that cannot be read, fails rather than passing unread.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(enabled), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, files := range [][]string{{".golangci.yml", "."}, {"absent.yml", "."}} {
		if _, err := check(dir, files[0], files[1:], "2026-12-07"); err == nil {
			t.Errorf("check(%v) = nil error, want the missing file's error", files)
		}
	}
}
