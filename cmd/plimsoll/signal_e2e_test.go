//go:build e2e && !windows

// Windows has no SIGTERM to send, so this test runs everywhere else.
package main

import (
	"syscall"
	"testing"

	"github.com/julianzh0/plimsoll/internal/gitrepo/gitrepotest"
)

func TestE2EProgramAnswersAndEndsOnASignal(t *testing.T) {
	repo := gitrepotest.New(t, gitrepotest.Commit{Message: "base", Files: map[string]string{"src/a.ts": "a\n"}})
	session := startSession(t, builtBinary(t))
	answer := session.ask(t, "tools/call", map[string]any{"name": "status", "arguments": map[string]any{"repository": repo.Dir, "base": "HEAD"},
		"_meta": modernMeta(t)})
	if answer.StructuredContent["question"] != "status" {
		t.Fatalf("the program's first answer = %+v, want the status result", answer)
	}
	if err := session.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if code := session.exitCode(t, session.Wait()); code != 0 {
		t.Errorf("the program ended with exit code %d after SIGTERM, want 0", code)
	}
}
