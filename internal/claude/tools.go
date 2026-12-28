package claude

import (
	"strings"

	"github.com/JFusco/project-lore/internal/stream"
)

// A target names the reported object locally. No input path is resolved,
// read from disk or accepted as an independently checked effect.
func operation(name string, input stream.Fields) (op, target string) {
	switch name {
	case "Read":
		return "read", input.Bounded("file_path", 4096)
	case "Write", "Edit", "MultiEdit":
		return "write", input.Bounded("file_path", 4096)
	case "Grep", "Glob":
		if input["path"] == nil {
			return "search", "."
		}
		return "search", input.Bounded("path", 4096)
	case "Bash":
		return "shell", ""
	case "Agent", "Task", "Skill":
		return "agent", ""
	}
	if parts := strings.SplitN(name, "__", 3); len(parts) == 3 && parts[0] == "mcp" && parts[1] != "" && parts[2] != "" {
		return "mcp", name
	}
	return "unsupported", ""
}

func (a *Adapter) start(b stream.Fields, parent string) stream.Projection {
	id, name := b.Text("id"), b.Text("name")
	if id == "" || name == "" {
		return stream.Mark("gap")
	}
	_, seen := a.uses[id]
	a.uses[id] = use{agent: parent, name: name, ambiguous: seen}
	input := stream.Object(b["input"])
	if input == nil {
		return stream.Mark("gap")
	}
	op, target := operation(name, input)
	if (op == "read" || op == "write" || op == "search") && target == "" {
		return stream.Mark("gap")
	}
	r := stream.Mark("call.started")
	r.Op = op
	r.Ref.Item, r.Ref.Agent, r.Ref.Target = id, parent, target
	if a.IncludeText && op == "shell" {
		r.Value = input.Display("command")
	}
	return r
}

func (a *Adapter) result(b stream.Fields, parent string) stream.Projection {
	id := b.Text("tool_use_id")
	if id == "" {
		return stream.Mark("gap")
	}
	r := stream.Mark("call.returned")
	r.Owner = 1
	r.Ref.Item, r.Ref.Agent = id, parent
	switch string(b["is_error"]) {
	case "false", "":
		r.Result = "ok"
	case "true":
		r.Result = "error"
	default:
		return stream.Mark("gap")
	}
	if a.IncludeText {
		r.Value = b.Display("content")
	}
	return r
}
