//go:build e2e

package main

import (
	"errors"
	"os/exec"
	"testing"
)

// program is the built binary as one test runs it.
type program struct {
	*exec.Cmd
}

// runCommand returns the built program with the given arguments. The test's end kills it if it still runs, and its
// cleanup waits for it, so no program outlives its test; a test binary that Go's deadline ends closes the program's
// input, which ends it (G-6).
func runCommand(t *testing.T, args ...string) program {
	t.Helper()
	command := exec.CommandContext(t.Context(), builtBinary(t), args...)
	t.Cleanup(func() {
		if command.Process != nil && command.ProcessState == nil {
			_ = command.Wait()
		}
	})
	return program{command}
}

// exitCode is the program's exit code, from the error its Run or Wait returned.
func (p program) exitCode(t *testing.T, err error) int {
	t.Helper()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode()
	}
	if err != nil {
		t.Fatalf("running plimsoll: %v", err)
	}
	return 0
}
