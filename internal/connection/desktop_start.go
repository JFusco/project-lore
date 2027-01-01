package connection

import (
	"context"
	"strings"
	"unicode"

	"github.com/JFusco/project-lore/internal/stream"
)

// SignedDesktopStart checks the pre-submission observation from a trusted
// signed-in operator. The operator must separately verify the account and
// retain the returned thread for the native request and edit checks. This
// read-only check never issues a receipt or connects to a provider.
func SignedDesktopStart(raw []byte, root string) (string, error) {
	id := desktopThread(raw, root, "openai")
	if id == "" {
		return "", errConnection
	}
	return id, nil
}

// The trusted operator reduces the entire new profile immediately before
// Send. Missing counts are unknown. Never accept these fields from a hook.
func desktopThread(raw []byte, root, provider string) string {
	if len(raw) > 32<<10 || root == "" {
		return ""
	}
	f := stream.Object(raw)
	if len(f) != 11 || f.Bounded("root", 4096) != root || f.Text("provider") != provider ||
		string(f["servers"]) != "1" || string(f["unknown_processes"]) != "0" ||
		string(f["isolated"]) != "true" || string(f["profiles"]) != "1" || string(f["threads"]) != "1" ||
		string(f["turns"]) != "0" || string(f["inferences"]) != "0" || string(f["tools"]) != "0" {
		return ""
	}
	thread := f.Bounded("thread", 256)
	if strings.IndexFunc(thread, unicode.IsSpace) >= 0 || strings.IndexFunc(thread, unicode.IsControl) >= 0 {
		return ""
	}
	return thread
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
	id := desktopThread(raw, h.s.launch.Root, "sample")
	if ctx.Err() != nil || h.overlap.Load() || h.s.phase != startup || h.s.native != "" || id == "" || h.loop.seen[id] {
		h.s.phase = invalid
		h.cancelClient()
		return errConnection
	}
	h.s.native = id
	return nil
}
