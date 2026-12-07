//go:build e2e && !windows

// Windows has no SIGTERM to send, so this test runs everywhere else.
package main

import (
	"bufio"
	"io"
	"strings"
	"syscall"
	"testing"

	"github.com/julianzh0/plimsoll/internal/gitrepo/gitrepotest"
)

func TestE2EProgramAnswersAndEndsOnASignal(t *testing.T) {
	repo := gitrepotest.New(t, gitrepotest.Commit{Message: "base", Files: map[string]string{"src/a.ts": "a\n"}})
	command := runCommand(t)
	stdin, err := command.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdoutPipe, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stdin.Close() })
	request := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"status","arguments":{"repository":"` + repo.Dir +
		`","base":"HEAD"},"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}}` + "\n"
	if _, err := io.WriteString(stdin, request); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(stdoutPipe).ReadString('\n')
	if err != nil || !strings.Contains(line, `"question":"status"`) || !strings.HasPrefix(line, `{"jsonrpc":"2.0","id":1,"result":`) {
		t.Fatalf("the program's first line = %q, %v; want the status result", line, err)
	}
	if err := command.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if code := command.exitCode(t, command.Wait()); code != 0 {
		t.Errorf("the program ended with exit code %d after SIGTERM, want 0", code)
	}
}
