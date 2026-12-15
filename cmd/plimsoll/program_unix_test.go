//go:build unix

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A program file that cannot be read for another reason than being gone (here a symlink loop, which holds for root
// too) gives no note.
func TestAProgramFileThatCannotBeReadIsNotNoted(t *testing.T) {
	folder := t.TempDir()
	program, target := filepath.Join(folder, "plimsoll"), filepath.Join(folder, "target")
	if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, program); err != nil {
		t.Fatal(err)
	}
	check, err := programCheckAt(program, "changed")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(program); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(program, program); err != nil {
		t.Fatal(err)
	}
	if got := check(); got != "" {
		t.Errorf("check() with a symlink loop at the program's path = %q, want no note", got)
	}
}
