package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

// The note appears once the program file is replaced or gone (also when a folder on its path became a file), and
// stops when the original is back; checks from several questions at once share nothing but the start identity.
func TestAProgramFileReplacedOrGoneIsNoted(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "bin")
	program, other := filepath.Join(folder, "plimsoll"), filepath.Join(t.TempDir(), "kept")
	write := func(path string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	move := func(from, to string) {
		if err := os.Rename(from, to); err != nil {
			t.Fatal(err)
		}
	}
	write(program)
	check, err := programCheckAt(program, "changed")
	if err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		name string
		do   func()
		want string
	}{
		{"unchanged", func() {}, ""},
		{"renamed away", func() { move(program, other) }, "changed"},
		{"a new file in its place", func() { write(program) }, "changed"},
		{"the original back", func() { move(other, program) }, ""},
		{"its folder a file", func() { move(folder, folder+".old"); write(folder) }, "changed"},
	}
	for _, step := range steps {
		step.do()
		var wg sync.WaitGroup
		got := make([]string, 4)
		for i := range got {
			wg.Go(func() { got[i] = check() })
		}
		wg.Wait()
		for _, g := range got {
			if g != step.want {
				t.Errorf("check() after %s = %q, want %q", step.name, g, step.want)
			}
		}
	}
	if _, err := programCheckAt(filepath.Join(folder, "missing"), "changed"); err == nil {
		t.Errorf("programCheckAt(a missing file) = nil error, want the capture to fail")
	}
}

// A file that cannot be read for another reason than being gone is taken as unchanged.
func TestOnlyAGoneProgramFileCountsAsChanged(t *testing.T) {
	for _, c := range []struct {
		err  error
		want bool
	}{
		{fs.ErrNotExist, true},
		{&fs.PathError{Op: "stat", Path: "p", Err: syscall.ENOTDIR}, true},
		{fs.ErrPermission, false},
		{errors.New("input/output error"), false},
	} {
		if got := gone(c.err); got != c.want {
			t.Errorf("gone(%v) = %t, want %t", c.err, got, c.want)
		}
	}
}
