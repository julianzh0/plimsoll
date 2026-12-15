package snapshot_test

import (
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

func TestKeptReadingsEqualFreshOnes(t *testing.T) {
	rules := conventions.Default()
	samples, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, sample := range samples {
		switch sample.Name() {
		case "fuzz": // the fuzz targets' inputs, no sample repository
		case "copiedtests": // a folder of samples, one per planted change
			planted, err := os.ReadDir("testdata/copiedtests")
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range planted {
				names = append(names, "copiedtests/"+p.Name())
			}
		default:
			names = append(names, sample.Name())
		}
	}
	for _, name := range names {
		source := snapshottest.Load(t, "testdata/"+name)
		fresh := snapshot.Build(source, rules, snapshottest.Readings(t))
		shared := snapshottest.Readings(t)
		first, second := snapshot.Build(source, rules, shared), snapshot.Build(source, rules, shared)
		together := snapshottest.Readings(t)
		var left, right snapshot.Snapshot
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); left = snapshot.Build(source, rules, together) }()
		go func() { defer wg.Done(); right = snapshot.Build(source, rules, together) }()
		wg.Wait()
		for run, got := range map[string]snapshot.Snapshot{"first": first, "second": second, "left": left, "right": right} {
			if snapshottest.Encoded(t, got) != snapshottest.Encoded(t, fresh) {
				t.Errorf("Build(%s) on kept readings, %s = %+v, want the build on fresh ones %+v", name, run, got.Now.Links, fresh.Now.Links)
			}
		}
	}
	files := map[string]string{}
	for i := range snapshot.KeptReadings + 1 {
		files[fmt.Sprintf("f%d.go", i)] = fmt.Sprintf("package a\n// %d\n", i)
	}
	source := snapshottest.Files(nil, files)
	fresh := snapshot.Build(source, rules, snapshottest.Readings(t))
	shared := snapshottest.Readings(t)
	snapshot.Build(source, rules, shared)
	if got := snapshot.Build(source, rules, shared); snapshottest.Encoded(t, got) != snapshottest.Encoded(t, fresh) {
		t.Errorf("Build(%d files) twice on one readings differs from the build on fresh ones", snapshot.KeptReadings+1)
	}
}
