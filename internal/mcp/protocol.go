package mcp

import (
	"encoding/json"
	"encoding/json/jsontext"
	"slices"

	"github.com/JFusco/project-lore/internal/stream"
)

type object map[string]any

func success(id any, result object) object {
	return object{"jsonrpc": "2.0", "id": id, "result": result}
}

func failure(id any, code int, message string) object {
	return object{"jsonrpc": "2.0", "id": id, "error": object{"code": code, "message": message}}
}

func only(fields stream.Fields, names ...string) bool {
	for name := range fields {
		if !slices.Contains(names, name) {
			return false
		}
	}
	return true
}

func protocolString(raw json.RawMessage) string {
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return ""
	}
	return value
}

func requestID(raw json.RawMessage) any {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '"' {
		var s string
		if json.Unmarshal(raw, &s) == nil && len(s) <= 256 {
			return s
		}
	} else {
		var n int64
		if json.Unmarshal(raw, &n) == nil {
			return n
		}
	}
	return nil
}

type phase int

const (
	fresh phase = iota
	initializing
	ready
)

func (s *server) handle(line []byte) object {
	if !json.Valid(line) {
		return failure(nil, -32700, "Parse error")
	}
	envelope := stream.Object(line)
	method := protocolString(envelope["method"])
	id := requestID(envelope["id"])
	if envelope.Text("jsonrpc") != "2.0" || method == "" || envelope["id"] != nil && id == nil {
		return failure(nil, -32600, "Invalid request")
	}
	params := stream.Fields{}
	if raw, ok := envelope["params"]; ok {
		params = stream.Object(raw)
	}
	meta := params["_meta"]
	valid := params != nil && jsontext.Value(line).IsValid() && (meta == nil || jsontext.Value(meta).Kind() == jsontext.KindBeginObject)
	if !only(envelope, "jsonrpc", "method", "id", "params") {
		if id == nil {
			return nil
		}
		return failure(id, -32600, "Invalid request")
	}
	if id == nil {
		if valid {
			s.notify(method, params)
		}
		return nil
	}
	if _, busy := s.pending[id]; busy {
		return failure(nil, -32600, "Invalid request")
	}
	invalid := failure(id, -32602, "Invalid parameters")
	if !valid {
		return invalid
	}
	switch method {
	case "initialize":
		if s.phase != fresh {
			return failure(id, -32600, "Already initialized")
		}
		info := stream.Object(params["clientInfo"])
		if protocolString(params["protocolVersion"]) == "" || protocolString(info["name"]) == "" || protocolString(info["version"]) == "" ||
			stream.Object(params["capabilities"]) == nil || !only(params, "protocolVersion", "capabilities", "clientInfo", "_meta") {
			return invalid
		}
		s.phase = initializing
		return success(id, object{
			"protocolVersion": "2025-11-25",
			"serverInfo":      object{"name": "lore", "version": "1"},
			"capabilities":    object{"tools": object{"listChanged": false}},
		})
	case "ping":
		if !only(params, "_meta") {
			return invalid
		}
		return success(id, object{})
	}
	if s.phase != ready {
		return failure(id, -32600, "Initialization required")
	}
	switch method {
	case "tools/list":
		if !only(params, "_meta") {
			return invalid
		}
		return success(id, listTools())
	case "tools/call":
		query, ok := parseLookup(params)
		if !ok {
			return invalid
		}
		if len(s.pending) >= maxCalls {
			return failure(id, -32000, "Too many pending calls")
		}
		s.start(id, query)
		return nil
	default:
		return failure(id, -32601, "Method not found")
	}
}

func (s *server) notify(method string, params stream.Fields) {
	switch method {
	case "notifications/initialized":
		if s.phase == initializing && only(params, "_meta") {
			s.phase = ready
		}
	case "notifications/cancelled":
		id := requestID(params["requestId"])
		if p := s.pending[id]; p != nil && only(params, "requestId", "reason", "_meta") {
			p.cancelled = true
			p.cancel()
		}
	}
}
