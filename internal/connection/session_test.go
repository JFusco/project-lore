package connection

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JFusco/project-lore/internal/delivery"
	"github.com/JFusco/project-lore/internal/journal"
)

func TestSequence(t *testing.T) {
	root, c, l := project(t)
	const providerPrefix = "/provider"
	const providerPath = providerPrefix + "/v1/messages"
	for _, scenario := range []string{"valid", "fork", "replay", "delegate", "wrong root", "wrong session", "overlap", "stale", "late", "early tool", "lost submit", "wrong stop", "second stop", "second request", "rejected provider", "cancel", "alternate first request", "alternate second request"} {
		t.Run(scenario, func(t *testing.T) {
			clientCtx, cancelClient := context.WithCancel(t.Context())
			defer cancelClient()
			h := &host{hookPath: "/hook", providerPath: providerPath, providerPrefix: providerPrefix, cancelClient: cancelClient, s: session{checkout: c, approved: l, launch: delivery.Launch{Client: "claude-code", Root: root, Prompt: task, SyntheticFixture: true, IsolatedRoot: true, Policy: journal.EnvelopePolicy{Limit: 1000, Inline: true}}}}
			post := func(path string, data any) *httptest.ResponseRecorder {
				b, _ := json.Marshal(data)
				req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, bytes.NewReader(b))
				if scenario == "cancel" && path == providerPath {
					ctx, cancel := context.WithCancel(t.Context())
					cancel()
					req = req.WithContext(ctx)
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, req)
				return w
			}
			hook := func(name string) map[string]string {
				return map[string]string{"hook_event_name": name, "cwd": root, "session_id": "sample-" + scenario}
			}
			start := hook("SessionStart")
			start["source"] = "startup"
			if scenario == "fork" {
				start["source"] = "fork"
			}
			if scenario == "wrong root" {
				start["cwd"] = root + "/other"
			}
			reject := func(w *httptest.ResponseRecorder) {
				if w.Code != 400 || w.Body.Len() != 0 || h.s.phase != invalid {
					t.Fatal("invalid request accepted")
				}
				if post("/hook", start).Code != 400 {
					t.Fatal("window reopened")
				}
			}
			w := post("/hook", start)
			if scenario == "fork" || scenario == "wrong root" {
				reject(w)
				return
			}
			if w.Code != 200 {
				t.Fatal("startup")
			}
			prompt := hook("UserPromptSubmit")
			prompt["prompt_id"] = "trial"
			prompt["prompt"] = task
			switch scenario {
			case "wrong session":
				prompt["session_id"] = "other"
			case "overlap":
				h.mu.Lock()
				refused := post("/hook", prompt)
				h.mu.Unlock()
				if refused.Code != 400 || refused.Body.Len() != 0 {
					t.Fatal("overlap accepted")
				}
				reject(post("/hook", prompt))
				return
			case "delegate":
				prompt["agent_id"] = "child"
			case "replay":
				prompt["isReplay"] = "true"
			case "stale":
				h.s.approved.Revision++
			case "lost submit":
				reject(post(providerPath, map[string]any{}))
				return
			}
			w = post("/hook", prompt)
			if scenario == "wrong session" || scenario == "replay" || scenario == "delegate" || scenario == "stale" {
				reject(w)
				return
			}
			if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(journal.LayoutAdvice)) {
				t.Fatal("missing approved context")
			}
			if scenario == "early tool" {
				reject(post("/hook", hook("PreToolUse")))
				return
			}
			if scenario == "late" {
				reject(post("/hook", prompt))
				return
			}
			content := []map[string]string{{"type": "text", "text": "<system-reminder>\nUserPromptSubmit hook additional context: " + h.s.block + "\n</system-reminder>"}, {"type": "text", "text": task}}
			request := map[string]any{"messages": []any{map[string]any{"role": "user", "content": content}}}
			if scenario == "rejected provider" {
				w = post(providerPath, map[string]any{})
				if clientCtx.Err() != context.Canceled {
					t.Fatal("provider refusal did not cancel the client")
				}
				reject(w)
				reject(post(providerPath, request))
				return
			}
			if scenario == "alternate first request" {
				reject(post(providerPath+"/", request))
				reject(post(providerPath, request))
				return
			}
			if scenario == "valid" && post("/provider-other/v1/messages", request).Code != http.StatusNotFound {
				t.Fatal("unrelated route did not return 404")
			}
			w = post(providerPath, request)
			if scenario == "cancel" {
				reject(w)
				return
			}
			if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("message_stop")) {
				t.Fatal("provider response")
			}
			if scenario == "second request" {
				reject(post(providerPath, request))
				return
			}
			end := hook("Stop")
			end["prompt_id"] = "trial"
			if scenario == "wrong stop" {
				end["prompt_id"] = "other"
			}
			if scenario == "alternate second request" {
				reject(post(providerPath+"/", request))
				reject(post("/hook", end))
				return
			}
			w = post("/hook", end)
			if scenario == "wrong stop" {
				reject(w)
				return
			}
			if w.Code != 200 || h.s.phase != complete {
				t.Fatal("no completion")
			}
			if scenario == "second stop" {
				reject(post("/hook", end))
			}
		})
	}
}
