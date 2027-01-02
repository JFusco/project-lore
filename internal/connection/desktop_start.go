package connection

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"github.com/JFusco/project-lore/internal/stream"
)

// ErrDesktopSuggestions identifies an automatic turn stopped before the
// first request. It grants no permission to discard that turn or continue.
var ErrDesktopSuggestions = fmt.Errorf("automatic Desktop suggestions before Send: %w", errConnection)

// SignedDesktopStart checks the pre-submission observation from a trusted
// signed-in operator. The operator must separately verify the account and
// retain the returned thread for the native request and edit checks. This
// read-only check never issues a receipt or connects to a provider.
func SignedDesktopStart(raw []byte, root string) (string, error) {
	return desktopThread(raw, root, "openai")
}

// The trusted operator reduces the entire new profile immediately before
// Send. Missing counts are unknown. Never accept these fields from a hook.
func desktopThread(raw []byte, root, provider string) (string, error) {
	if len(raw) > 32<<10 || root == "" {
		return "", errConnection
	}
	f := stream.Object(raw)
	thread := f.Bounded("thread", 256)
	if !desktopID(thread) || f.Bounded("root", 4096) != root || f.Text("provider") != provider ||
		string(f["servers"]) != "1" || string(f["unknown_processes"]) != "0" ||
		string(f["isolated"]) != "true" || string(f["profiles"]) != "1" || string(f["threads"]) != "1" ||
		string(f["inferences"]) != "0" || string(f["tools"]) != "0" {
		return "", errConnection
	}
	if len(f) == 11 && string(f["turns"]) == "0" {
		return thread, nil
	}
	if provider == "openai" && len(f) == 12 && string(f["turns"]) == "1" &&
		suggestionBeforeSend(f["before_send"], root, thread) {
		return "", ErrDesktopSuggestions
	}
	return "", errConnection
}

func desktopID(id string) bool {
	return id != "" && strings.IndexFunc(id, unicode.IsSpace) < 0 && strings.IndexFunc(id, unicode.IsControl) < 0
}

// The projection groups the native pair followed by the project hook pair.
// Preserve order within each source. Never infer a cause from callback
// timing, the prompt text or the name UserPromptSubmit alone.
func suggestionBeforeSend(raw []byte, root, thread string) bool {
	var rows []json.RawMessage
	if json.Unmarshal(raw, &rows) != nil || len(rows) != 4 {
		return false
	}
	config, start := stream.Object(rows[0]), stream.Object(rows[1])
	session, submit := stream.Object(rows[2]), stream.Object(rows[3])
	turn := start.Bounded("turn", 256)
	return len(config) == 3 && config.Text("type") == "session_configured" &&
		config.Bounded("thread", 256) == thread && config.Text("thread_source") == "ambient_suggestions" &&
		len(start) == 3 && start.Text("type") == "task_started" &&
		start.Bounded("thread", 256) == thread && desktopID(turn) &&
		len(session) == 4 && session.Text("type") == "SessionStart" && session.Text("source") == "startup" &&
		session.Bounded("session", 256) == thread && session.Bounded("cwd", 4096) == root &&
		len(submit) == 4 && submit.Text("type") == "UserPromptSubmit" &&
		submit.Bounded("session", 256) == thread && submit.Bounded("cwd", 4096) == root &&
		submit.Bounded("turn", 256) == turn
}

// Pin the first observation on the same lock as the callbacks. A runner
// cannot retry a bad observation or replace it after seeing a session ID.
func (h *host) beforeDesktopSend(ctx context.Context, raw []byte) error {
	if !h.mu.TryLock() {
		h.overlap.Store(true)
		h.cancelClient()
		return errConnection
	}
	defer h.mu.Unlock()
	if h.closed {
		return errConnection
	}
	id, err := desktopThread(raw, h.s.launch.Root, "sample")
	if err != nil || ctx.Err() != nil || h.overlap.Load() || h.s.phase != startup || h.s.native != "" || h.loop.seen[id] {
		h.s.phase = invalid
		h.cancelClient()
		return errConnection
	}
	h.s.native = id
	return nil
}
