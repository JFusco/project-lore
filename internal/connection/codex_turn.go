package connection

import (
	"bytes"
	"encoding/json"

	"github.com/JFusco/project-lore/internal/stream"
)

const hookTrustWarning = "`--dangerously-bypass-hook-trust` is enabled. Enabled hooks may run without review for this invocation."

// Codex exec assigns file-change item IDs separately from provider call IDs.
// Bind the single native update by thread, absolute path, start/completion
// pair and final bytes. Keep all turn evidence for the journal witness.
func (p *codexPatch) nativeTurn(raw []byte, native string) []byte {
	if native == "" || p.output == "" || !bytes.HasSuffix(raw, []byte("\n")) {
		return nil
	}
	lines := bytes.SplitN(raw[:len(raw)-1], []byte("\n"), 9)
	if len(lines) < 6 || len(lines) > 8 {
		return nil
	}
	for _, line := range lines {
		if len(line) >= 1<<20 {
			return nil
		}
	}
	header := stream.Object(lines[0])
	if len(header) != 2 || header.Text("type") != "thread.started" || header.Bounded("thread_id", 256) != native {
		return nil
	}
	// The installed CLI reports the invocation-only hook trust warning before
	// turn.started. Admit only that literal preamble, never an in-turn error.
	ids := map[string]bool{}
	first := len(lines) - 5
	for _, line := range lines[1:first] {
		f := stream.Object(line)
		item := stream.Object(f["item"])
		id := item.Text("id")
		if len(f) != 2 || f.Text("type") != "item.completed" || len(item) != 4 || item.Text("type") != "error" ||
			item.Text("severity") != "warning" || item.Text("message") != hookTrustWarning || id == "" || ids[id] {
			return nil
		}
		ids[id] = true
	}
	start := stream.Object(lines[first])
	if len(start) != 1 || start.Text("type") != "turn.started" {
		return nil
	}
	var edit string
	for i, kind := range []string{"item.started", "item.completed"} {
		f := stream.Object(lines[first+1+i])
		item := stream.Object(f["item"])
		id := item.Text("id")
		var changes []json.RawMessage
		if len(f) != 2 || f.Text("type") != kind || len(item) != 4 || item.Text("type") != "file_change" || id == "" || ids[id] ||
			json.Unmarshal(item["changes"], &changes) != nil || len(changes) != 1 {
			return nil
		}
		file := stream.Object(changes[0])
		if len(file) != 2 || file.Text("kind") != "update" || file.Bounded("path", 4096) != p.path {
			return nil
		}
		if i == 0 {
			if item.Text("status") != "in_progress" {
				return nil
			}
			edit = id
		} else if item.Text("status") != "completed" || id != edit {
			return nil
		}
	}
	message := stream.Object(lines[first+3])
	item := stream.Object(message["item"])
	id := item.Text("id")
	end := stream.Object(lines[first+4])
	if len(message) != 2 || message.Text("type") != "item.completed" || len(item) != 3 || item.Text("type") != "agent_message" || id == "" || ids[id] || id == edit || item.Text("text") != "done" ||
		len(end) != 2 || end.Text("type") != "turn.completed" || stream.Object(end["usage"]) == nil {
		return nil
	}
	return bytes.Join(append([][]byte{lines[0]}, lines[first:]...), []byte("\n"))
}
