//go:build unix

package main

import "os"

// identity reads the file at path without opening it, as a program may be executable and not readable.
func identity(path string) (os.FileInfo, error) {
	return os.Stat(path)
}
