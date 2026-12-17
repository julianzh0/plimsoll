package snapshot_test

import (
	"slices"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

func TestASysPathRootFromTheFileResolvesItsImports(t *testing.T) {
	tree := map[string]string{
		"product/lib/bff.py": "def f():\n    pass\n",
		// infra's form (product/hooks/*, product/bin/lifecycle)
		"product/hooks/provision": "#!/usr/bin/env python3\nimport sys\nfrom pathlib import Path\n\n" +
			"sys.path.insert(0, str(Path(__file__).resolve().parents[1] / \"lib\"))\nfrom bff import f\n",
		"product/hooks/restore.py": "import sys\nimport pathlib\nsys.path.insert(0, str(pathlib.Path(__file__).parent.parent / 'lib'))\nimport bff\n",
		"product/bin/lifecycle.py": "import os, sys\nsys.path.append(os.path.join(os.path.dirname(os.path.abspath(__file__)), \"..\", \"lib\"))\nimport bff\n",
		// forms that name no folder plimsoll can tell: a variable, an environment value, a root outside the repository,
		// and a call inside a function, which runs only when the function does
		"product/tools/variable.py":    "import sys\nROOT = '../lib'\nsys.path.insert(0, ROOT)\nimport bff\n",
		"product/tools/environment.py": "import os, sys\nsys.path.insert(0, os.environ['LIB'])\nimport bff\n",
		"product/tools/outside.py":     "import sys\nfrom pathlib import Path\nsys.path.insert(0, str(Path(__file__).parents[5] / 'lib'))\nimport bff\n",
		"product/tools/nested.py":      "import sys\nfrom pathlib import Path\n\ndef run():\n    sys.path.insert(0, str(Path(__file__).parents[1] / 'lib'))\n\nimport bff\n",
	}
	s := snapshot.Build(snapshottest.Files(nil, tree), conventions.Default(), snapshottest.Readings(t))
	var importers []string
	for _, link := range s.Now.Links.List {
		if slices.Contains(link.Files, "product/lib/bff.py") {
			importers = append(importers, link.From)
		}
	}
	slices.Sort(importers)
	if want := []string{"product/bin/lifecycle.py", "product/hooks/provision", "product/hooks/restore.py"}; !slices.Equal(importers, want) {
		t.Errorf("importers of product/lib/bff.py = %q, want %q", importers, want)
	}
}
