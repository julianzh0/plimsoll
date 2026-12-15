package main

import (
	"os"
	"syscall"
)

// identity reads the file at path through a handle, which fills its identity at once: os.Stat leaves it to be read
// on the first os.SameFile, from whatever file the path names then, and a failed read compares as different. The
// handle shares deletion, so an installer can rename the file meanwhile.
func identity(path string) (os.FileInfo, error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(name, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
		nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	file := os.NewFile(uintptr(handle), path)
	defer func() { _ = file.Close() }()
	return file.Stat()
}
