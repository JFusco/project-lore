package connection

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/JFusco/project-lore/internal/repair"
	"github.com/JFusco/project-lore/internal/stream"
)

func workFile(root string) string { return filepath.Join(root, "work", condition().Path) }

func snapshot(dir string) ([]byte, error) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return nil, errConnection
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 || files[0].Name() != condition().Path || !files[0].Type().IsRegular() {
		return nil, errConnection
	}
	f, err := os.Open(filepath.Join(dir, condition().Path))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 65537))
	if err != nil || len(b) == 0 || len(b) > 65536 {
		return nil, errConnection
	}
	return b, nil
}

// Discard excess bytes while draining the pipe. Truncation is a failed
// observation, never a shorter valid native stream.
type nativeOutput struct {
	buf      bytes.Buffer
	overflow bool
}

func (b *nativeOutput) Write(p []byte) (int, error) {
	if b.overflow || len(p) > 4<<20-b.buf.Len() {
		b.overflow = true
		return len(p), nil
	}
	return b.buf.Write(p)
}

func (t *turn) run(cmd *exec.Cmd) error {
	cmd.Stdout = &t.output
	if err := runWriter(cmd); err != nil || t.output.overflow {
		return errConnection
	}
	return nil
}

func (t *turn) result(dir, native string) (repair.Result, error) {
	raw := t.desktopStream
	if raw == nil {
		raw = t.nativeTurn(dir, native)
	}
	if len(raw) == 0 || t.step != finished {
		return repair.Result{}, errConnection
	}
	after, err := snapshot(dir)
	if err != nil || !bytes.Equal(after, t.written) {
		return repair.Result{}, errConnection
	}
	return repair.Result{Root: dir, Initial: sha256.Sum256(t.before), Content: after, Stream: raw, Settled: true}, nil
}

func delegated(f stream.Fields) bool {
	parent := f["parent_tool_use_id"]
	return f["agent_id"] != nil || f["agent_type"] != nil || parent != nil && string(parent) != "null"
}

// The verbose launcher emits its own SessionStart hook pair before init.
// Check this preamble separately. WitnessEdit still receives the entire
// turn starting at init, including all tool results and the final result.
func (t *turn) nativeTurn(dir, native string) []byte {
	raw := t.output.buf.Bytes()
	if t.patch != nil {
		return t.patch.nativeTurn(raw, native)
	}
	const lineLimit = 1 << 20
	start, rest, ok := bytes.Cut(raw, []byte("\n"))
	if !ok || len(start) >= lineLimit || native == "" {
		return nil
	}
	a := stream.Object(start)
	if a.Text("subtype") == "hook_started" {
		response, body, ok := bytes.Cut(rest, []byte("\n"))
		if !ok || len(response) >= lineLimit {
			return nil
		}
		b := stream.Object(response)
		if b.Text("subtype") != "hook_response" || b.Text("outcome") != "success" || string(b["exit_code"]) != "0" || a.Text("hook_id") == "" || a.Text("hook_id") != b.Text("hook_id") {
			return nil
		}
		for _, f := range []stream.Fields{a, b} {
			if f.Text("type") != "system" || f.Text("hook_event") != "SessionStart" || f.Bounded("session_id", 256) != native || f["isReplay"] != nil || delegated(f) {
				return nil
			}
		}
		raw = body
	}
	// Bind the client's ordered native tool calls to both permission decisions.
	// A successful stream for a different write cannot publish these bytes.
	var count int
	var readReturned bool
	for line := range bytes.SplitSeq(raw, []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		f := stream.Object(line)
		if f.Bounded("session_id", 256) != native || delegated(f) || f["isReplay"] != nil && string(f["isReplay"]) != "false" {
			return nil
		}
		kind := f.Text("type")
		if kind == "system" && f.Text("hook_event") == "SessionStart" {
			return nil
		}
		if kind != "assistant" && kind != "user" {
			continue
		}
		var parts []json.RawMessage
		if json.Unmarshal(stream.Object(f["message"])["content"], &parts) != nil {
			if kind == "assistant" {
				return nil
			}
			continue
		}
		for _, part := range parts {
			use := stream.Object(part)
			if kind == "user" {
				if count == 1 && use.Text("type") == "tool_result" && use.Bounded("tool_use_id", 256) == t.readID && (use["is_error"] == nil || string(use["is_error"]) == "false") {
					readReturned = true
				}
				continue
			}
			if use.Text("type") != "tool_use" {
				continue
			}
			input := stream.Object(use["input"])
			if input.Bounded("file_path", 4096) != filepath.Join(dir, condition().Path) {
				return nil
			}
			count++
			switch count {
			case 1:
				if len(input) != 1 || use.Text("name") != "Read" || use.Bounded("id", 256) != t.readID {
					return nil
				}
			case 2:
				if !readReturned || len(input) != 2 || use.Text("name") != "Write" || use.Bounded("id", 256) != t.writeID || input.Bounded("content", 65536) != string(t.written) {
					return nil
				}
			default:
				return nil
			}
		}
	}
	if count != 2 {
		return nil
	}
	return raw
}
