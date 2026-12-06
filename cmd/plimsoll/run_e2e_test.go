//go:build e2e

package main

import (
	"context"
	"errors"
	"os/exec"
	"testing"
	"time"
)

// runBound ends a program an e2e test started: Go's own deadline ends the test binary, not the programs it started,
// which could otherwise keep running. derived: the slowest e2e test, several runs of the program built with the race
// detector, took 4.1 s on the Mac (2026-12-06); a program that has not ended after 15 s, over three times that, hangs.
const runBound = 15 * time.Second

// program is the built binary as one test runs it.
type program struct {
	*exec.Cmd
	ctx context.Context
}

// runCommand returns the built program with the given arguments, killed once runBound passes; the test's cleanup ends
// it if it still runs and waits for it, so no program outlives its test.
func runCommand(t *testing.T, args ...string) program {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), runBound)
	command := exec.CommandContext(ctx, builtBinary(t), args...)
	t.Cleanup(func() {
		cancel()
		if command.Process != nil && command.ProcessState == nil {
			_ = command.Wait()
		}
	})
	return program{command, ctx}
}

// exitCode is the program's exit code, from the error its Run or Wait returned; a program killed at runBound fails the
// test.
func (p program) exitCode(t *testing.T, err error) int {
	t.Helper()
	if p.ctx.Err() != nil {
		t.Fatalf("plimsoll had not ended after %v and was killed", runBound)
	}
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode()
	}
	if err != nil {
		t.Fatalf("running plimsoll: %v", err)
	}
	return 0
}
