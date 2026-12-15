//go:build e2e

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/julianzh0/plimsoll/internal/answer"
	"github.com/julianzh0/plimsoll/internal/gitrepo/gitrepotest"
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
	return runProgram(t, t.Context(), builtBinary(t), args...)
}

// runProgram is runCommand for the program file at binary, ended when ctx ends.
func runProgram(t *testing.T, ctx context.Context, binary string, args ...string) program {
	t.Helper()
	command := exec.CommandContext(ctx, binary, args...)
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

// session is a running program that is asked one request at a time.
type session struct {
	program
	in      io.WriteCloser
	answers *bufio.Reader
}

// startSession starts the program file at binary. Go's test deadline bounds a read that waits: it ends the test
// binary, which closes the program's input and so ends the program (G-6).
func startSession(t *testing.T, binary string) session {
	t.Helper()
	p := runProgram(t, t.Context(), binary)
	in, err := p.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := p.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = in.Close() })
	return session{p, in, bufio.NewReader(out)}
}

type toolResult struct {
	Content           []struct{ Text string } `json:"content"`
	StructuredContent map[string]any          `json:"structuredContent"`
	IsError           bool                    `json:"isError"`
}

// ask sends one request and reads its answer line.
func (s session) ask(t *testing.T, method string, params any) toolResult {
	t.Helper()
	request, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.in.Write(append(request, '\n')); err != nil {
		t.Fatal(err)
	}
	line, err := s.answers.ReadString('\n')
	var reply struct{ Result toolResult }
	if err != nil || json.Unmarshal([]byte(line), &reply) != nil || reply.Result.Content == nil && method == "tools/call" {
		t.Fatalf("%s %v = %q, %v; want one answer line", method, params, line, err)
	}
	return reply.Result
}

// end closes the input and expects the program to end with exit code 0.
func (s session) end(t *testing.T) {
	t.Helper()
	_ = s.in.Close()
	if code := s.exitCode(t, s.Wait()); code != 0 {
		t.Errorf("the program ended with exit code %d after its input closed, want 0", code)
	}
}

// A running server whose program file is renamed away, then replaced, says so in every answer and refusal from then
// on, while one whose file stays says nothing. The first comparison of identities happens only once the file was
// replaced, which a start identity read lazily (Windows) would get wrong.
func TestE2EAServerSaysWhenItsProgramFileChanged(t *testing.T) {
	repo := gitrepotest.New(t, gitrepotest.Commit{Message: "base", Files: map[string]string{"src/a.ts": "a\n"}})
	meta := map[string]any{"io.modelcontextprotocol/protocolVersion": "2026-07-28", "io.modelcontextprotocol/clientCapabilities": map[string]any{}}
	status := map[string]any{"name": "status", "arguments": map[string]any{"repository": repo.Dir, "base": "HEAD"}, "_meta": meta}
	note := answer.ProgramChanged(version)

	unchanged := startSession(t, builtBinary(t))
	plain := unchanged.ask(t, "tools/call", status)
	unchanged.end(t)
	if _, ok := plain.StructuredContent["programChanged"]; ok || strings.Contains(plain.Content[0].Text, note) {
		t.Errorf("status of an unchanged program = %q, want no note", plain.Content[0].Text)
	}

	folder := t.TempDir() // made before the program starts, so it is removed after the program ended (Windows)
	binary := filepath.Join(folder, filepath.Base(builtBinary(t)))
	content, err := os.ReadFile(builtBinary(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(binary, content, 0o700); err != nil { //nolint:gosec // the copy must be executable
		t.Fatal(err)
	}
	changed := startSession(t, binary)
	changed.ask(t, "tools/list", map[string]any{"_meta": meta}) // answered once serving, so the start capture is done
	if err := os.Rename(binary, binary+".old"); err != nil {
		t.Fatal(err)
	}
	gone := changed.ask(t, "tools/call", status)
	if err := os.WriteFile(binary, []byte("another program"), 0o600); err != nil {
		t.Fatal(err)
	}
	replaced := changed.ask(t, "tools/call", status)
	refused := changed.ask(t, "tools/call", map[string]any{"name": "status", "arguments": map[string]any{"repository": repo.Dir, "colour": "red"}, "_meta": meta})
	changed.end(t)
	for name, got := range map[string]toolResult{"gone": gone, "replaced": replaced} {
		member := got.StructuredContent["programChanged"]
		delete(got.StructuredContent, "programChanged")
		want, _ := json.Marshal(plain.StructuredContent)
		have, _ := json.Marshal(got.StructuredContent)
		if member != note || strings.Replace(got.Content[0].Text, note+"\n", "", 1) != plain.Content[0].Text || string(have) != string(want) {
			t.Errorf("status with the program file %s = member %q, text %q; want the note in both and the answer otherwise unchanged", name, member, got.Content[0].Text)
		}
	}
	if !refused.IsError || refused.StructuredContent != nil || !strings.HasSuffix(refused.Content[0].Text, ". "+note) {
		t.Errorf("a refused status with the program file replaced = %+v, want the refusal's sentence, then the note", refused)
	}
}
