package mcpserver

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/julianzh0/plimsoll/internal/answer"
	"github.com/julianzh0/plimsoll/internal/conventions"
	"github.com/julianzh0/plimsoll/internal/snapshot"
	"github.com/julianzh0/plimsoll/internal/snapshot/snapshottest"
)

func TestServeEndsWhenItsContextEnds(t *testing.T) {
	in, writer := io.Pipe()
	t.Cleanup(func() { _ = writer.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Server{Log: slog.New(slog.DiscardHandler)}.Serve(ctx, in, io.Discard) }()
	cancel()
	if err := <-done; err != nil {
		t.Errorf("Serve after cancel = %v, want nil", err)
	}
}

func TestAQuestionWaitsForAFreeAnswerSlot(t *testing.T) {
	taken := 0
	s := Server{Questions: answer.Questions{
		Take: func(context.Context, string, string) (snapshot.Snapshot, error) {
			taken++
			return snapshot.Build(snapshottest.Files(nil, map[string]string{"src/a.ts": "a\n"}), conventions.Default(), snapshottest.Readings(t)), nil
		},
		Version: "0.1.0",
	}}
	request := &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "status", Arguments: json.RawMessage(`{"repository":"` + aRepository() + `","base":"main"}`)}}
	slots := make(chan struct{}, concurrentAnswers)
	for range concurrentAnswers {
		slots <- struct{}{}
	}
	// Every slot is taken: a question whose client gives up while it waits is refused, and nothing is read.
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	result, err := s.handler(questions()[0], slots)(gone, request)
	if err != nil || !result.IsError || taken != 0 {
		t.Errorf("a question with every slot taken = %+v, %v, %d snapshots taken; want a refusal and none taken", result, err, taken)
	}
	// One slot frees up: the question is answered, and it gives its slot back.
	<-slots
	result, err = s.handler(questions()[0], slots)(context.Background(), request)
	if err != nil || result.IsError || taken != 1 || len(slots) != concurrentAnswers-1 {
		t.Errorf("a question with a free slot = %+v, %v, %d taken, %d slots in use; want an answer, 1 taken, %d in use", result, err, taken, len(slots), concurrentAnswers-1)
	}
	// Through Serve: many more questions than are answered at once, across tools, each held open once it starts.
	synctest.Test(t, func(t *testing.T) {
		const calls = 32
		var started atomic.Int32
		release := make(chan struct{})
		s := Server{Log: slog.New(slog.DiscardHandler), Questions: answer.Questions{
			Take: func(context.Context, string, string) (snapshot.Snapshot, error) {
				started.Add(1)
				<-release
				return snapshot.Snapshot{}, errors.New("released")
			},
		}}
		in, client := io.Pipe()
		answers, out := io.Pipe()
		done := make(chan error, 1)
		go func() { done <- s.Serve(t.Context(), in, out) }()
		lines := make(chan string)
		go func() {
			reader := bufio.NewReader(answers)
			for {
				line, err := reader.ReadString('\n')
				if err != nil {
					close(lines)
					return
				}
				lines <- line
			}
		}()
		ask := func(tool string, from int) {
			for i := from; i < from+calls; i++ {
				_, _ = fmt.Fprintf(client, `{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":{"repository":%q,"base":"main"}}}`+"\n", i, tool, aRepository())
			}
		}
		go func() {
			_, _ = io.WriteString(client, `{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`+"\n")
			_, _ = io.WriteString(client, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n")
			ask("status", 1)
		}()
		<-lines // the answer to initialize
		synctest.Wait()
		statuses := started.Load()
		if statuses == 0 || statuses >= calls {
			t.Errorf("Serve(%d status questions held open) started %d at once, want some but not all", calls, statuses)
		}
		// the slots are shared by every tool: questions of another tool start none while they are all taken
		go ask("report", calls+1)
		synctest.Wait()
		if n := started.Load(); n != statuses {
			t.Errorf("Serve(%d report questions after %d status questions took every slot) started %d more, want none", calls, statuses, n-statuses)
		}
		close(release)
		for range 2 * calls {
			if _, open := <-lines; !open {
				t.Fatal("Serve ended before every question was answered")
			}
		}
		_ = client.Close()
		if err := <-done; err != nil {
			t.Errorf("Serve after its input ended = %v, want nil", err)
		}
		_ = out.Close()
	})
}
