package connection

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"strings"
	"time"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

// Inspect decoded strings throughout the request. A duplicate in a system
// message or metadata, even with alternate escaping, invalidates the sample.
// Reject duplicate keys rather than accepting the decoder's last occurrence.
func countRequest(raw []byte, prompt, block string) bool {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var prompts, blocks, advice, headers int
	var walk func(int) bool
	walk = func(depth int) bool {
		if depth > 48 {
			return false
		}
		v, err := d.Token()
		if err != nil {
			return false
		}
		switch v := v.(type) {
		case string:
			prompts += strings.Count(v, prompt)
			if block != "" {
				blocks += strings.Count(v, block)
			}
			advice += strings.Count(v, journal.LayoutAdvice)
			headers += strings.Count(v, `{"lore":`)
		case json.Delim:
			var seen map[string]bool
			if v == '{' {
				seen = map[string]bool{}
			}
			for d.More() {
				if seen != nil {
					key, err := d.Token()
					k, ok := key.(string)
					if err != nil || !ok || seen[k] || len(seen) >= 1024 || strings.Contains(k, prompt) || strings.Contains(k, journal.LayoutAdvice) || strings.Contains(k, `{"lore":`) {
						return false
					}
					seen[k] = true
				}
				if !walk(depth + 1) {
					return false
				}
			}
			_, err = d.Token()
			if err != nil {
				return false
			}
		}
		return true
	}
	want := 0
	if block != "" {
		want = 1
	}
	return walk(0) && prompts == 1 && blocks == want && advice == want && headers == want
}

// Observe the actual provider input independently of what the hook wrote.
// Only a user prompt and a text block in the client input qualify.
func observe(raw []byte, client, prompt, block, root string) ([32]byte, error) {
	var zero [32]byte
	key, kind := "messages", "text"
	if client == "codex-cli" || client == "codex-desktop" {
		key, kind = "input", "input_text"
	}
	f := stream.Object(raw)
	var messages []json.RawMessage
	if f == nil || json.Unmarshal(f[key], &messages) != nil || !countRequest(raw, prompt, block) {
		return zero, errConnection
	}
	wantRole, expected := "developer", block
	if client == "claude-code" {
		wantRole = "user"
		expected = "<system-reminder>\nUserPromptSubmit hook additional context: " + block + "\n</system-reminder>"
	}
	var user string
	metadata := make(map[string]bool)
	found := false
	for _, message := range messages {
		m := stream.Object(message)
		role := m.Text("role")
		if client == "codex-desktop" && (len(m) != 3 || m.Text("type") != "message") {
			return zero, errConnection
		}
		if role != "user" && role != "developer" && role != "system" {
			return zero, errConnection
		}
		if kind == "text" && role != "user" {
			return zero, errConnection
		}
		if kind == "input_text" && m["type"] != nil && m.Text("type") != "message" {
			return zero, errConnection
		}
		var content []json.RawMessage
		if json.Unmarshal(m["content"], &content) != nil || len(content) == 0 {
			return zero, errConnection
		}
		for _, part := range content {
			p := stream.Object(part)
			text := p.Bounded("text", 1<<20)
			if p.Text("type") != kind || text == "" || client == "codex-desktop" && len(p) != 2 {
				return zero, errConnection
			}
			switch {
			case block != "" && role == wantRole && text == expected:
				found = true
			case role == "user" && text == prompt:
				user = text
			case role == "user":
				// Clients put their own metadata before the task in user text.
				// One known frame of each kind is allowed before the original prompt.
				label := clientFrame(client, text, root)
				if user != "" || label == "" || metadata[label] {
					return zero, errConnection
				}
				metadata[label] = true
			}
		}
	}
	if user == "" || found != (block != "") || client == "codex-desktop" && !metadata["environment"] {
		return zero, errConnection
	}
	return sha256.Sum256([]byte(user)), nil
}

// Accept only the framing observed in the isolated, single-turn profiles.
// The scheduled prompt and the approved block are checked independently.
// A new wrapper is unsupported until we exercise it against a local request.
func clientFrame(client, text, root string) string {
	if strings.Contains(text, task) || strings.Contains(text, unrelated) || len(text) > 16<<10 {
		return ""
	}
	if client == "codex-cli" || client == "codex-desktop" {
		if codexEnvironment(text, root) {
			return "environment"
		}
		return ""
	}
	const open, close = "<system-reminder>", "</system-reminder>"
	frame := strings.TrimSuffix(text, "\n")
	body, ok := strings.CutPrefix(frame, open+"\n")
	if !ok {
		return ""
	}
	body, ok = strings.CutSuffix(body, "\n"+close)
	if !ok || strings.Contains(body, open) || strings.Contains(body, close) {
		return ""
	}
	const budgetOpen, budgetClose = "<total_tokens>", "</total_tokens>"
	const datePrefix = "Today's date is "
	environment, isEnvironment := strings.CutPrefix(strings.TrimLeft(body, "# "), "Environment\n")
	model, isModel := strings.CutPrefix(body, "You are powered by ")
	switch {
	case isEnvironment && strings.TrimSpace(environment) != "":
		return "environment"
	case isModel && strings.TrimSpace(model) != "" && !strings.ContainsAny(model, "\r\n"):
		return "model"
	case strings.HasPrefix(body, budgetOpen) && strings.HasSuffix(body, budgetClose):
		count := strings.TrimSuffix(strings.TrimPrefix(body, budgetOpen), budgetClose)
		// Claude Code appends this literal unit in its local profile.
		count = strings.TrimSuffix(count, " tokens left")
		if count != "" && strings.Trim(count, "0123456789") == "" {
			return "budget"
		}
	case strings.HasPrefix(body, datePrefix):
		if _, err := time.Parse(time.DateOnly+".", strings.TrimPrefix(body, datePrefix)); err == nil {
			return "date"
		}
	}
	return ""
}

func codexEnvironment(text, root string) bool {
	const open, close = "<environment_context>", "</environment_context>"
	cwd := "<cwd>" + root + "</cwd>"
	if root == "" || !strings.HasPrefix(text, open+"\n") || !strings.HasSuffix(text, "\n"+close) ||
		strings.Count(text, open) != 1 || strings.Count(text, close) != 1 || !strings.Contains(text, cwd) ||
		strings.Count(text, "<cwd>") != 1 || strings.Count(text, "</cwd>") != 1 {
		return false
	}

	// Preserve the literal checkout comparison when the path contains XML characters.
	var escaped strings.Builder
	_ = xml.EscapeText(&escaped, []byte(root))
	frame := strings.Replace(text, cwd, "<cwd>"+escaped.String()+"</cwd>", 1)
	d := xml.NewDecoder(strings.NewReader(frame))
	var environment struct {
		Text     string                       `xml:",chardata"`
		CWD      []string                     `xml:"cwd"`
		Metadata []struct{ XMLName xml.Name } `xml:",any"`
	}
	if d.Decode(&environment) != nil || d.InputOffset() != int64(len(frame)) ||
		strings.TrimSpace(environment.Text) != "" || len(environment.CWD) != 1 || environment.CWD[0] != root {
		return false
	}
	for _, child := range environment.Metadata {
		if child.XMLName.Space != "" {
			return false
		}
		switch child.XMLName.Local {
		case "shell", "current_date", "timezone", "filesystem":
		default:
			return false
		}
	}
	return true
}
