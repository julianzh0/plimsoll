package main

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
)

// programCheck captures the program file this server was started from and returns what gives every answer the note
// once that file changed or is gone. It runs before serving, so a replacement after the start is seen.
func programCheck(note string) (func() string, error) {
	path, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return programCheckAt(path, note)
}

// programCheckAt gives note while the file at path is no longer the one there now, and "" while it is or cannot be
// read for another reason than being gone. It keeps no state, so the note stops once the original is back.
func programCheckAt(path, note string) (func() string, error) {
	start, err := identity(path)
	if err != nil {
		return nil, err
	}
	return func() string {
		now, err := identity(path)
		if err != nil && gone(err) || err == nil && !os.SameFile(start, now) {
			return note
		}
		return ""
	}, nil
}

// gone says whether an error reading the program file means it is no longer there: not there, or a folder on its
// path is no longer a folder (ENOTDIR, which Unix does not count as not existing).
func gone(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}
