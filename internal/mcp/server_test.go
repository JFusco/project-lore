package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/mcp"
)

const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"other","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}
`
const initialized = `{"jsonrpc":"2.0","method":"notifications/initialized"}
`
const list = `{"jsonrpc":"2.0","id":2,"method":"tools/list"}
`

func TestHandshakeAndPrivateProtocolFailures(t *testing.T) {
	requests := list + initialize + list + initialized + list + `DEMO_SECRET
{"jsonrpc":"2.0","id":3,"method":"DEMO_SECRET"}
{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"search_memory","arguments":{"query":"DEMO_SECRET","qu\u0065ry":"safe"}}}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_memory","arguments":{"id":1,"project":"DEMO_SECRET"}}}
{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"search_memory","arguments":{"query":{"DEMO_SECRET":1}}}}
{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"get_memory_context","arguments":{"task":"safe","limit":null}}}
{"jsonrpc":"2.0","id":8,"method":"tools/call","params":{"name":"save_memory","arguments":{}}}
{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"get_memory","arguments":{"id":9007199254740992}}}
{"jsonrpc":"2.0","id":10,"method":"tools/call","params":{"name":"get_memory_context","arguments":{"task":"safe","limit":4}}}
{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"get_memory","arguments":{"id":1},"checkout":"DEMO_SECRET"}}
{"jsonrpc":"2.0","id":12,"method":"ping"}
`
	var out bytes.Buffer
	if err := mcp.Serve(t.Context(), strings.NewReader(requests), &out, journal.Checkout{}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "DEMO_SECRET") {
		t.Fatal("reflected input")
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	codes := []int{-32600, 0, -32600, 0, -32700, -32601, -32602, -32602, -32602, -32602, -32602, -32602, -32602, -32602, 0}
	if len(lines) != len(codes) {
		t.Fatal(out.String())
	}
	for i, line := range lines {
		var msg struct {
			ID     *int
			Result struct {
				ProtocolVersion string
				Tools           []struct {
					Name        string
					Annotations struct{ ReadOnlyHint bool }
					InputSchema struct{ AdditionalProperties *bool }
				}
			}
			Error struct{ Code int }
		}
		if json.Unmarshal([]byte(line), &msg) != nil || msg.Error.Code != codes[i] || i == 4 && msg.ID != nil || i > 4 && (msg.ID == nil || *msg.ID != i-2) {
			t.Fatal(line)
		}
		if i == 1 && msg.Result.ProtocolVersion != "2025-11-25" {
			t.Fatal(line)
		}
		if i == 3 {
			tools := msg.Result.Tools
			if len(tools) != 4 {
				t.Fatal(line)
			}
			for i, name := range []string{"search_memory", "get_memory", "get_memory_context", "handoff_get"} {
				tool := tools[i]
				if tool.Name != name || !tool.Annotations.ReadOnlyHint || tool.InputSchema.AdditionalProperties == nil || *tool.InputSchema.AdditionalProperties {
					t.Fatal(line)
				}
			}
		}
	}
}

func TestLongProtocolStrings(t *testing.T) {
	long := "DEMO_SECRET" + strings.Repeat("x", 118)
	quoted := fmt.Sprintf("%q", long)
	init := strings.NewReplacer(`"other"`, quoted, `"test"`, quoted, `"1"`, quoted).Replace(initialize)
	unknown := fmt.Sprintf(`{"jsonrpc":"2.0","id":7,"method":%s}`+"\n", quoted)
	var out bytes.Buffer
	if err := mcp.Serve(t.Context(), strings.NewReader(init+initialized+unknown), &out, journal.Checkout{}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "DEMO_SECRET") {
		t.Fatal("reflected input")
	}
	dec := json.NewDecoder(&out)
	var initReply struct {
		ID     int
		Result struct{ ProtocolVersion string }
	}
	if err := dec.Decode(&initReply); err != nil || initReply.ID != 1 || initReply.Result.ProtocolVersion != "2025-11-25" {
		t.Fatalf("initialize reply: %+v, %v", initReply, err)
	}
	var unknownReply struct {
		ID    int
		Error struct {
			Code    int
			Message string
		}
	}
	if err := dec.Decode(&unknownReply); err != nil || unknownReply.ID != 7 || unknownReply.Error.Code != -32601 || unknownReply.Error.Message != "Method not found" {
		t.Fatalf("unknown method reply: %+v, %v", unknownReply, err)
	}
}

func TestRequiredProtocolStrings(t *testing.T) {
	for _, tc := range []struct {
		name, field, replacement string
		code                     int
	}{
		{"missing method", `"method":"initialize",`, "", -32600},
		{"empty method", `"method":"initialize"`, `"method":""`, -32600},
		{"non-string method", `"method":"initialize"`, `"method":1`, -32600},
		{"missing client name", `"name":"test",`, "", -32602},
		{"empty protocol version", `"protocolVersion":"other"`, `"protocolVersion":""`, -32602},
		{"non-string client version", `"version":"1"`, `"version":null`, -32602},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			request := strings.Replace(initialize, tc.field, tc.replacement, 1)
			if err := mcp.Serve(t.Context(), strings.NewReader(request), &out, journal.Checkout{}); err != nil {
				t.Fatal(err)
			}
			var reply struct{ Error struct{ Code int } }
			if err := json.Unmarshal(out.Bytes(), &reply); err != nil || reply.Error.Code != tc.code {
				t.Fatalf("reply %q, want error %d: %v", out.String(), tc.code, err)
			}
		})
	}
}

func wideMetadata() string {
	var meta strings.Builder
	meta.WriteString(`{"checkout":"DEMO_SECRET"`)
	for i := range 64 {
		fmt.Fprintf(&meta, `,"k%d":[{"value":%d}]`, i, i)
	}
	meta.WriteByte('}')
	return meta.String()
}

func TestPingMetadata(t *testing.T) {
	for _, tc := range []struct {
		name, meta string
		code       int
	}{
		{"opaque object", wideMetadata(), 0},
		{"non-object", `null`, -32602},
		{"duplicate nested key", `{"nested":{"key":"DEMO_SECRET","k\u0065y":0}}`, -32602},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := fmt.Sprintf(`{"jsonrpc":"2.0","id":13,"method":"ping","params":{"_meta":%s}}`+"\n", tc.meta)
			var out bytes.Buffer
			if err := mcp.Serve(t.Context(), strings.NewReader(request), &out, journal.Checkout{}); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), "DEMO_SECRET") {
				t.Fatal("reflected metadata")
			}
			var reply struct {
				ID     int
				Result json.RawMessage
				Error  struct{ Code int }
			}
			if err := json.Unmarshal(out.Bytes(), &reply); err != nil || reply.ID != 13 || reply.Error.Code != tc.code || tc.code == 0 && string(reply.Result) != "{}" {
				t.Fatalf("ping reply %q: %v", out.String(), err)
			}
		})
	}
}

// Hold the journal reads open until the client cancels them.
type stalled struct{ mcp.Reader }

func (stalled) Search(ctx context.Context, _ string) ([]journal.Lesson, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestCancelOutstandingReadsAndContinue(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	var input, out bytes.Buffer
	input.WriteString(initialize + initialized)
	for i := 0; i < 5; i++ {
		fmt.Fprintf(&input, `{"jsonrpc":"2.0","id":"q%d","method":"tools/call","params":{"name":"search_memory","arguments":{"query":"price"}}}`+"\n", i)
	}
	meta := wideMetadata()
	for i := 0; i < 4; i++ {
		fmt.Fprintf(&input, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"q%d","reason":"DEMO_SECRET","_meta":%s}}`+"\n", i, meta)
	}
	input.WriteString(`{"jsonrpc":"2.0","method":"ping","id":"still-here"}` + "\n")
	if err := mcp.Serve(ctx, &input, &out, stalled{}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "DEMO_SECRET") {
		t.Fatal("reflected notification input")
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[1], `"id":"q4"`) || !strings.Contains(lines[1], `"code":-32000`) || !strings.Contains(lines[2], `"id":"still-here"`) || !strings.Contains(lines[2], `"result":{}`) {
		t.Fatal(out.String())
	}
}

func TestIncompleteOrOversizedFramesNeverDispatch(t *testing.T) {
	for _, line := range []string{strings.TrimSpace(initialize), strings.Repeat(" ", 64<<10) + initialize} {
		var out bytes.Buffer
		if err := mcp.Serve(t.Context(), strings.NewReader(line), &out, journal.Checkout{}); err == nil || out.Len() != 0 {
			t.Fatal(err, out.String())
		}
	}
	in, write := io.Pipe()
	defer in.Close()
	write.Close()
	if err := mcp.Serve(t.Context(), strings.NewReader(initialize), write, journal.Checkout{}); err == nil {
		t.Fatal("ignored failed response")
	}
}
