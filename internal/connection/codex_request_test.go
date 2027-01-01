package connection

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/delivery"
)

// Use a producer so that success needs no registry. The same check precedes
// lesson confirmation and the first possible edit on a receiver.
func TestCodexRequestOrigin(t *testing.T) {
	s := session{native: "root", turn: "one", phase: firstRequest, producer: true,
		launch: delivery.Launch{Client: "codex-cli", Prompt: task}}
	const ids = `"session_id":"root","thread_id":"root","turn_id":"one"`
	const input = `"input":[{"role":"user","content":[{"type":"input_text","text":"Check the JSON layout."}]}]`
	body := func(options, metadata string) []byte {
		return []byte(`{` + options + input + `,"client_metadata":{` + metadata + `}}`)
	}
	nested := func(fields string) string {
		b, err := json.Marshal("{" + fields + "}")
		if err != nil {
			t.Fatal(err)
		}
		return ids + `,"x-codex-turn-metadata":` + string(b)
	}
	for _, raw := range [][]byte{
		body("", ids),
		body(`"type":"response.create","generate":true,`, nested(ids+`,"request_kind":"turn","history_initialization":"new"`)),
	} {
		if err := s.confirm(t.Context(), raw); err != nil {
			t.Fatal("the original generating request was rejected")
		}
	}
	other := strings.Replace(ids, `"one"`, `"two"`, 1)
	for name, raw := range map[string][]byte{
		"absent":            []byte("{" + input + "}"),
		"outer incomplete":  body("", `"thread_id":"root","turn_id":"one"`),
		"warmup":            body(`"generate":false,`, ids),
		"ambiguous":         body(`"generate":null,`, ids),
		"event":             body(`"type":"response.completed",`, ids),
		"continuation":      body(`"previous_response_id":"earlier",`, ids),
		"conversation":      body(`"conversation":"earlier",`, ids),
		"template":          body(`"prompt":{"id":"another"},`, ids),
		"turn":              body("", other),
		"session":           body("", strings.Replace(ids, "root", "other", 1)),
		"thread":            body("", strings.Replace(ids, `"thread_id":"root"`, `"thread_id":"other"`, 1)),
		"repeated":          body("", ids+`,"turn_id":"one"`),
		"delegated":         body("", ids+`,"x-openai-subagent":"child"`),
		"fork":              body("", nested(ids+`,"forked_from_thread_id":"parent"`)),
		"resumed":           body("", nested(ids+`,"history_initialization":"cold_resume"`)),
		"nested delegation": body("", nested(ids+`,"parent_turn_id":"parent"`)),
		"conflicting root":  body("", nested(ids+`,"root_turn_id":"other"`)),
		"nested turn":       body("", nested(other)),
		"nested incomplete": body("", nested(`"turn_id":"one"`)),
		"nested prewarm":    body("", nested(ids+`,"request_kind":"prewarm"`)),
		"nested duplicate":  body("", nested(ids+`,"turn_id":"one"`)),
		"malformed":         body("", ids+`,"x-codex-turn-metadata":"{"`),
	} {
		t.Run(name, func(t *testing.T) {
			if s.confirm(t.Context(), raw) != errConnection {
				t.Fatal("credited an unbound request")
			}
		})
	}
}
