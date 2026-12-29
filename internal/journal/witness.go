package journal

import (
	"bufio"
	"bytes"
	"encoding/json"
	"path/filepath"

	"github.com/JFusco/project-lore/internal/claude"
	"github.com/JFusco/project-lore/internal/stream"
)

// Accept one complete turn and a single qualified native edit. A shell,
// generic exec wrapper, exit code or assistant assertion is never a write.
func (proof *NativeEdit) witness(client string, raw []byte, root, target string, accepts func(string) bool) bool {
	if len(raw) > 4<<20 {
		return false
	}
	matches := func(name string) bool { return name == target || name == filepath.Join(root, target) }
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	scanner.Buffer(nil, 1<<20)
	if !scanner.Scan() {
		return false
	}
	header := stream.Object(scanner.Bytes())
	if client == "claude-code" {
		var a claude.Adapter
		if id, _ := a.Header(header); id == "" || !accepts(id) {
			return false
		}
		calls := map[string]bool{}
		var wrote, done bool
		for scanner.Scan() {
			f := stream.Object(scanner.Bytes())
			if done || f == nil || f["isReplay"] != nil && string(f["isReplay"]) != "false" {
				return false
			}
			rows, err := a.Next(f)
			if err != nil {
				return false
			}
			for _, r := range rows {
				item := r.Ref.Item
				if r.Ref.Agent != "" {
					return false
				}
				switch r.Kind {
				case "hook.started", "hook.returned":
					// Hook receipts describe context, with no evidence of an edit.
				case "call.started":
					_, dup := calls[item]
					if dup || !matches(r.Ref.Target) || (r.Op != "read" && r.Op != "write") || (r.Op == "write" && wrote) {
						return false
					}
					calls[item] = false
					proof.operations = append(proof.operations, r.Op)
					wrote = wrote || r.Op == "write"
				case "call.returned":
					if closed, found := calls[item]; !found || closed || r.Result != "ok" {
						return false
					}
					calls[item] = true
				case "turn.completed":
					done = true
				default:
					return false
				}
			}
		}
		for _, closed := range calls {
			if !closed {
				return false
			}
		}
		return wrote && done && scanner.Err() == nil
	}
	if client != "codex-cli" || header.Text("type") != "thread.started" || header.Text("thread_id") == "" || !accepts(header.Text("thread_id")) {
		return false
	}
	if !scanner.Scan() || stream.Object(scanner.Bytes()).Text("type") != "turn.started" {
		return false
	}
	items := make(map[string]string)
	var wrapper, edit string
	var returned, wrote bool
	for scanner.Scan() {
		f := stream.Object(scanner.Bytes())
		kind := f.Text("type")
		switch kind {
		case "turn.completed":
			return wrote && (wrapper == "" || returned) && !scanner.Scan() && scanner.Err() == nil
		case "item.started", "item.completed":
			item := stream.Object(f["item"])
			id := item.Text("id")
			typ := item.Text("type")
			if prior, seen := items[id]; id == "" || seen && prior != typ {
				return false
			}
			items[id] = typ
			switch typ {
			case "agent_message", "reasoning", "plan":
			case "tool_call":
				if item.Text("tool") != "exec" || returned {
					return false
				}
				if kind == "item.started" {
					if wrapper != "" || edit != "" {
						return false
					}
					wrapper = id
				} else {
					if wrapper != id || !wrote {
						return false
					}
					returned = true
				}
			case "file_change":
				var files []json.RawMessage
				if wrote || json.Unmarshal(item["changes"], &files) != nil || len(files) != 1 {
					return false
				}
				file := stream.Object(files[0])
				if !matches(file.Bounded("path", 4096)) || file.Text("kind") != "update" {
					return false
				}
				if kind == "item.started" {
					if edit != "" || item.Text("status") != "in_progress" {
						return false
					}
					edit = id
				} else {
					if edit != id || item.Text("status") != "completed" {
						return false
					}
					proof.operations = append(proof.operations, "write")
					wrote = true
				}
			default:
				return false
			}
		default:
			return false
		}
	}
	return false
}
