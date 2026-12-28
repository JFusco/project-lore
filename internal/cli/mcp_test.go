package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/cli"
	"github.com/JFusco/project-lore/internal/journal"
)

const initMCP = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
`

type mcpAnswer struct {
	ID     int
	Result struct {
		ProtocolVersion   string
		IsError           bool
		Content           []struct{ Text string }
		StructuredContent json.RawMessage
	}
	Error json.RawMessage
}

func TestMCPRecallTracksApprovalsAndRevocation(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "mcp", "serve", "--help")
	invoke(t, 2, nil, "mcp", "serve", "--project", "DEMO_SECRET")
	invoke(t, 1, strings.NewReader(initMCP), "mcp", "serve")
	invoke(t, 0, nil, "project", "approve")
	session, _ := watch(t, codexTask)
	d := propose(t, session, "Current price.")

	// Keep the connection open across changes made by the operator.
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	in, requests := io.Pipe()
	responses, out := io.Pipe()
	defer requests.Close()
	defer responses.Close()
	var diag bytes.Buffer
	done := make(chan int, 1)
	go func() {
		code := cli.Run(ctx, []string{"mcp", "serve"}, in, out, &diag)
		in.Close()
		out.Close()
		done <- code
	}()
	stop := context.AfterFunc(ctx, func() { requests.Close(); responses.Close() })
	defer stop()
	dec := json.NewDecoder(responses)
	exchange := func(input string, id int) mcpAnswer {
		t.Helper()
		if _, err := io.WriteString(requests, input); err != nil {
			t.Fatal(err)
		}
		var a mcpAnswer
		if err := dec.Decode(&a); err != nil || a.ID != id || a.Error != nil {
			t.Fatalf("answer %d: %v %s", id, err, a.Error)
		}
		return a
	}
	if exchange(initMCP, 1).Result.ProtocolVersion != "2025-11-25" {
		t.Fatal("initialize")
	}
	seq := 1
	call := func(name, args string, want []journal.Lesson) {
		t.Helper()
		seq++
		msg := fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":%q,"arguments":%s}}`+"\n", seq, name, args)
		result := exchange(msg, seq).Result
		if want == nil {
			if !result.IsError || result.StructuredContent != nil || len(result.Content) != 1 || result.Content[0].Text != "Lesson unavailable." {
				t.Fatal(result)
			}
			return
		}
		var v struct {
			Version int
			Lessons []journal.Lesson
		}
		if result.IsError || len(result.Content) != 1 || result.Content[0].Text != string(result.StructuredContent) || json.Unmarshal(result.StructuredContent, &v) != nil || v.Version != 1 || !reflect.DeepEqual(v.Lessons, want) {
			t.Fatal(result, want)
		}
	}
	const query = `{"query":"price"}`
	call("search_memory", query, []journal.Lesson{})
	approved := lessons(t, reviewBody(d, "Keep integer amounts."), "draft", "approve", "--id", number(d.ID))[0]
	id := number(approved.ID)
	lookup := `{"id":` + id + `}`
	call("get_memory", lookup, lessons(t, "", "lesson", "show", "--id", id))
	for _, title := range []string{"Historic", "Converted", "Foreign"} {
		next := propose(t, session, title+" price.")
		lessons(t, reviewBody(next, "Keep integer amounts."), "draft", "approve", "--id", number(next.ID))
	}
	want := lessons(t, pricing, "lesson", "search")
	if len(want) != 3 {
		t.Fatal(want)
	}
	call("search_memory", query, want)
	call("get_memory_context", `{"task":"price","limit":1}`, want[:1])
	if len(usageOf(t, id).Receipts) != 0 {
		t.Fatal("read credited as use")
	}
	linked := filepath.Join(t.TempDir(), "linked")
	gitStep(t, "worktree", "add", "--detach", linked, "HEAD")
	t.Run("another checkout", func(t *testing.T) {
		t.Chdir(linked)
		invoke(t, 0, nil, "project", "approve")
		input := initMCP + `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"get_memory","arguments":` + lookup + `}}
`
		other := invoke(t, 0, strings.NewReader(input), "mcp", "serve")
		if !strings.Contains(other, `"isError":true`) || strings.Contains(other, "structuredContent") || strings.Contains(other, approved.Advice) {
			t.Fatal(other)
		}
	})
	invoke(t, 0, nil, "lesson", "suspend", "--id", id)
	call("get_memory", lookup, nil)
	invoke(t, 0, nil, "project", "forget", "--confirm")
	call("search_memory", query, nil)
	invoke(t, 0, nil, "project", "approve")
	call("get_memory_context", `{"task":"price"}`, nil)
	requests.Close()
	if code := <-done; code != 0 || diag.Len() != 0 {
		t.Fatal(code, diag.String())
	}
}
