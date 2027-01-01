package connection

import (
	"fmt"
	"net/http"

	"github.com/JFusco/project-lore/internal/stream"
)

// Fixed terminal events. The only provider output is the word done.
func respond(w http.ResponseWriter, client string) error {
	events := []string{
		`{"type":"message_start","message":{"id":"msg_sample","type":"message","role":"assistant","content":[],"model":"claude-sonnet-4-6","stop_reason":null,"usage":{"input_tokens":5,"output_tokens":1}}}`,
		`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"done"}}`,
		`{"type":"content_block_stop","index":0}`,
		`{"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},"usage":{"output_tokens":1}}`,
		`{"type":"message_stop"}`,
	}
	if client == "codex-cli" || client == "codex-desktop" {
		const item = `{"id":"msg_sample","type":"message","role":"assistant","content":[{"type":"output_text","text":"done"}]}`
		events = []string{
			`{"type":"response.created","response":{"id":"resp_sample","object":"response","status":"in_progress","output":[]}}`,
			`{"type":"response.output_item.added","item":{"id":"msg_sample","type":"message","role":"assistant","content":[]}}`,
			`{"type":"response.output_text.delta","item_id":"msg_sample","delta":"done"}`,
			`{"type":"response.output_item.done","item":` + item + `}`,
			`{"type":"response.completed","response":{"id":"resp_sample","object":"response","status":"completed","output":[` + item + `]}}`,
		}
	}
	return sendEvents(w, events)
}

func sendEvents(w http.ResponseWriter, events []string) error {
	w.Header().Set("Content-Type", "text/event-stream")
	for _, event := range events {
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", stream.Object([]byte(event)).Text("type"), event); err != nil {
			return err
		}
	}
	return nil
}
