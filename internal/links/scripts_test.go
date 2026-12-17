package links

import (
	"testing"

	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

func TestAShebangScriptRunsWithoutAnImporter(t *testing.T) {
	base := map[string]string{"src/app.py": "import os\n"}
	now := map[string]string{
		"src/app.py":      "import os\n",
		"bin/provision":   "#!/usr/bin/env python3\nimport os\n",
		"src/lonely.py":   "x = 1\n",
		"bin/notes":       "plain notes\n",
		"bin/shell-thing": "#!/bin/sh\necho x\n",
	}
	var subjects []string
	for _, s := range statisticsNamed(detect(t, snapshottest.Files(base, now)), "new product file without an importer") {
		subjects = append(subjects, s.Subject)
	}
	if len(subjects) != 1 || subjects[0] != "src/lonely.py" {
		t.Errorf("new product files without an importer = %q, want src/lonely.py alone (a script runs without one)", subjects)
	}
}
