package snapshot_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

func TestBuildKeepsCommentedOutNamesApart(t *testing.T) {
	s := snapshot.Build(snapshottest.Files(nil, map[string]string{".env.example": "# LOG_LEVEL=debug\nLOG_LEVEL=info\nPORT=1\n"}), conventions.Default(), snapshottest.Readings(t))
	if got := s.Now.Settings; !slices.Equal(got.Names, []string{"LOG_LEVEL", "LOG_LEVEL", "PORT"}) || !slices.Equal(got.Active, []string{"LOG_LEVEL", "PORT"}) {
		t.Errorf("Build.Settings = %+v, want names with the commented one and active without it", got)
	}
}

func TestBuildReadsComposeEnvironmentKeys(t *testing.T) {
	compose := strings.ReplaceAll(`services:
  api:
    environment:
      - PORT=8080
      - "REDIS_URL=redis://cache:6379"
      - DEBUG
      - <<: *defaults
    env_file: .env
  db:
    environment:
      POSTGRES_DB: app
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_USER: "$DB_USER"
      LOG_LEVEL:
  cache:
    environment: {A: 1}
`, "\n", "\r\n")
	files := map[string]string{"docker-compose.yml": compose, "deploy/compose.prod.yaml": "x:\n  environment:\n    - OTHER=1\n",
		"node_modules/x/compose.yml": compose, "compose.txt": compose}
	s := snapshot.Build(snapshottest.Files(nil, files), conventions.Default(), snapshottest.Readings(t))
	want := []snapshot.ComposeFile{
		{Path: "deploy/compose.prod.yaml"},
		{Path: "docker-compose.yml", Keys: []string{"DEBUG", "LOG_LEVEL", "POSTGRES_PASSWORD", "POSTGRES_USER"}, Unread: 3},
	}
	if fmt.Sprintf("%#v", s.Now.Compose) != fmt.Sprintf("%#v", want) {
		t.Errorf("Build.Compose = %+v, want %+v", s.Now.Compose, want)
	}
	if printed := fmt.Sprintf("%+v", s); strings.Contains(printed, "8080") || strings.Contains(printed, "redis://") || strings.Contains(printed, "DB_PASSWORD") || strings.Contains(printed, "DB_USER") {
		t.Errorf("Build holds a compose value: %s", printed)
	}
}

// A settings template of any content ends, every name it yields is written in it as a setting line (`NAME=`) in the
// name's form, and the active names are the names in order, less the commented-out ones: no text becomes a name.
func FuzzBuildReadsAnySettingsTemplate(f *testing.F) {
	for _, seed := range []string{"PORT=8080\n# DEBUG=true\nlowercase=x\n\nPORT=9090\n", "#  A_1=\r\nB=x=y\n", "=\nA\nÄB=1\n"} {
		f.Add(seed)
	}
	name := regexp.MustCompile(`^[A-Z][A-Z0-9_]+$`)
	rules, readings := conventions.Default(), snapshottest.Readings(f)
	f.Fuzz(func(t *testing.T, template string) {
		s := snapshot.Build(snapshottest.Files(nil, map[string]string{".env.example": template}), rules, readings)
		active := 0
		for _, n := range s.Now.Settings.Names {
			if !name.MatchString(n) || !strings.Contains(template, n+"=") {
				t.Fatalf("Build(.env.example %q) yields the name %q, which it does not write as a setting", template, n)
			}
			if active < len(s.Now.Settings.Active) && s.Now.Settings.Active[active] == n {
				active++
			}
		}
		if active != len(s.Now.Settings.Active) {
			t.Fatalf("Build(.env.example %q) = active %q, not the names %q in order", template, s.Now.Settings.Active, s.Now.Settings.Names)
		}
	})
}

// A compose file of any content ends, its keys are sorted, each once, in the key form and written in it, and it never
// counts more unread environment lines than it has lines: no value becomes a key.
func FuzzBuildReadsAnyComposeFile(f *testing.F) {
	for _, seed := range []string{
		"services:\n  api:\n    environment:\n      - PORT=8080\n      - \"REDIS_URL=redis://x\"\n      - DEBUG\n      - <<: *defaults\n    env_file: .env\n",
		"x:\n  environment:\n    A: ${A}\n    B: \"$B\"\n    C:\n    D: fixed\n      continued\n  environment: {A: 1}\n", "environment:\n- A=\n\t- B\n",
	} {
		f.Add(seed)
	}
	key := regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	rules, readings := conventions.Default(), snapshottest.Readings(f)
	f.Fuzz(func(t *testing.T, compose string) {
		s := snapshot.Build(snapshottest.Files(nil, map[string]string{"compose.yaml": compose}), rules, readings)
		for _, file := range s.Now.Compose {
			if !slices.IsSorted(file.Keys) || len(slices.Compact(slices.Clone(file.Keys))) != len(file.Keys) {
				t.Fatalf("Build(compose %q) = keys %q, want sorted, each once", compose, file.Keys)
			}
			for _, k := range file.Keys {
				if !key.MatchString(k) || !strings.Contains(compose, k) {
					t.Fatalf("Build(compose %q) yields the key %q, outside its form or not written", compose, k)
				}
			}
			if lines := snapshottest.LineCount(compose); file.Unread > lines {
				t.Fatalf("Build(compose %q) counts %d unread lines of %d", compose, file.Unread, lines)
			}
		}
	})
}
