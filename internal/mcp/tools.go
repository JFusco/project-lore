package mcp

import (
	"context"
	"encoding/json"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

// Reader is the non-recording subset of an authorized checkout.
type Reader interface {
	Search(context.Context, string) ([]journal.Lesson, error)
	Lesson(context.Context, int64) (journal.Lesson, error)
	Handoff(context.Context, int64) (journal.Handoff, error)
}

const maxID = 1<<53 - 1

func listTools() object {
	text := object{"type": "string", "minLength": 1, "maxLength": 480, "description": "One line of up to 16 literal search words, at most 480 UTF-8 bytes."}
	tool := func(name, description, required string, properties object) object {
		return object{"name": name, "description": description,
			"inputSchema": object{"type": "object", "properties": properties, "required": []string{required}, "additionalProperties": false},
			"annotations": object{"readOnlyHint": true, "destructiveHint": false, "idempotentHint": true, "openWorldHint": false},
		}
	}
	return object{"tools": []object{
		tool("search_memory", "Find up to three approved lessons in this checkout.", "query", object{"query": text}),
		tool("get_memory", "Read one eligible lesson version by its numeric ID.", "id", object{"id": object{"type": "integer", "minimum": 1, "maximum": maxID}}),
		tool("get_memory_context", "Find approved lessons for task keywords in this checkout.", "task", object{"task": text, "limit": object{"type": "integer", "minimum": 1, "maximum": 3, "default": 3}}),
		tool("handoff_get", "Preview one selected task. Data only. Cannot continue work.", "task", object{"task": object{"type": "integer", "minimum": 1, "maximum": maxID}}),
	}}
}

type lookup struct {
	task  int64
	id    int64
	query string
	limit int
}

func parseLookup(params stream.Fields) (lookup, bool) {
	if !only(params, "name", "arguments", "_meta") {
		return lookup{}, false
	}
	args := stream.Object(params["arguments"])
	l := lookup{limit: 3}
	switch params.Text("name") {
	case "handoff_get":
		valid := len(args) == 1 && json.Unmarshal(args["task"], &l.task) == nil && l.task > 0 && l.task <= maxID
		return l, valid
	case "get_memory":
		valid := len(args) == 1 && json.Unmarshal(args["id"], &l.id) == nil && l.id > 0 && l.id <= maxID
		return l, valid
	case "search_memory":
		if len(args) != 1 {
			return lookup{}, false
		}
		l.query = args.Bounded("query", 480)
	case "get_memory_context":
		if !only(args, "task", "limit") {
			return lookup{}, false
		}
		if raw, ok := args["limit"]; ok {
			var n int
			if json.Unmarshal(raw, &n) != nil || n < 1 || n > 3 {
				return lookup{}, false
			}
			l.limit = n
		}
		l.query = args.Bounded("task", 480)
	default:
		return lookup{}, false
	}
	return l, journal.SearchTerms(l.query) != ""
}

func unavailable() object {
	return object{"isError": true, "content": []object{{"type": "text", "text": "Lesson unavailable."}}}
}

func (l lookup) read(ctx context.Context, reader Reader) object {
	if l.task != 0 {
		h, err := reader.Handoff(ctx, l.task)
		if err != nil || ctx.Err() != nil {
			return object{"isError": true, "content": []object{{"type": "text", "text": "Handoff unavailable."}}}
		}
		return structured(h)
	}
	var lessons []journal.Lesson
	var err error
	if l.id != 0 {
		var lesson journal.Lesson
		lesson, err = reader.Lesson(ctx, l.id)
		lessons = []journal.Lesson{lesson}
	} else {
		lessons, err = reader.Search(ctx, l.query)
	}
	if err != nil || ctx.Err() != nil {
		return unavailable()
	}
	data := object{"version": 1, "lessons": lessons[:min(len(lessons), l.limit)]}
	return structured(data)
}

func structured(data any) object {
	text, err := json.Marshal(data)
	if err != nil {
		return unavailable()
	}
	return object{"structuredContent": data, "content": []object{{"type": "text", "text": string(text)}}}
}
