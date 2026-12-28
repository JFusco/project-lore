package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/webui"
)

func TestTextStaysOptInAndDoesNotReplaceReceipts(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	get := startUI(t)
	stream := `{"type":"thread.started","thread_id":"one"}
{"type":"turn.started","prompt":"Check the current marker."}
{"type":"item.started","item":{"type":"command_execution","id":"a","command":"cat marker","status":"in_progress"}}
{"type":"item.completed","item":{"type":"command_execution","id":"a","aggregated_output":"Authorization: Bearer DEMO_SECRET","status":"completed","exit_code":0}}
{"type":"item.completed","item":{"type":"reasoning","text":"DEMO_SECRET"}}
{"type":"item.completed","item":{"type":"agent_message","text":"Marker exists."}}
{"type":"turn.completed","usage":{"input_tokens":320,"cached_input_tokens":0,"output_tokens":19}}
`
	watch(t, stream)
	if len(get(200).Sessions[0].Values) != 0 {
		t.Fatal("text was retained without opt-in")
	}
	details := func(input string) {
		out := invoke(t, 0, strings.NewReader(input), "watch", "--stdin", "--details", "--json")
		if strings.Contains(out, "marker") || strings.Contains(out, "Marker") {
			t.Fatal("display text leaked into receipt stream")
		}
	}
	details(stream)
	if len(get(200).Sessions[0].Values) != 0 {
		t.Fatal("replay backfilled private content")
	}
	stream = strings.Replace(stream, "one", "two", 1)
	details(stream)
	details(strings.Replace(stream, "Marker exists.", "Different answer", 1))
	var found bool
	for _, s := range get(200).Sessions {
		if len(s.Values) == 0 {
			continue
		}
		found = true
		reply := s.Values[5]
		if reply.Input == nil || *reply.Input != 320 || reply.Cached == nil || *reply.Cached != 0 || reply.Output == nil || *reply.Output != 19 {
			t.Fatal("reported usage was lost")
		}
		if len(s.Values) != 4 || s.Values[1].Text != "Check the current marker." || s.Values[2].Text != "cat marker" || !s.Values[3].Redacted || s.Values[5].Text != "Marker exists." {
			t.Fatal("unexpected text or replay replaced original content")
		}
		if len(s.Snapshot.Calls) != 1 || s.Snapshot.Calls[0].Check != "unknown" {
			t.Fatal("text affected the evidence")
		}
	}
	if !found {
		t.Fatal("missing details")
	}
	invoke(t, 0, nil, "project", "forget", "--confirm")
	get(503)
	invoke(t, 0, nil, "project", "approve")
	get(503)
	if len(startUI(t)(200).Sessions) > 0 {
		t.Fatal("forgotten text resurfaced")
	}
}

func TestDetailedImportBoundsTextBeforeStorageAndSurvivesInterruption(t *testing.T) {
	home := checkout(t)
	invoke(t, 0, nil, "project", "approve")
	get := startUI(t)
	header := `{"type":"thread.started","thread_id":"partial"}
{"type":"turn.started","prompt":"` + strings.Repeat("猫 ", 1050) + `"}
{"type":"item.started","item":{"type":"command_execution","id":"a","command":"echo something","status":"in_progress"}}
`
	read := func(stream string) webui.Page {
		invoke(t, 0, strings.NewReader(stream), "watch", "--stdin", "--details")
		return get(200)
	}
	first := read(header)
	if len(first.Sessions) != 1 {
		t.Fatal("missing interrupted session")
	}
	row := first.Sessions[0]
	prompt := row.Values[1]
	if !prompt.Truncated || len(prompt.Text) > 4096 || row.Snapshot.UnresolvedCalls != 1 {
		t.Fatal("missing truncation or pending command")
	}
	resumed := read(header + `{"type":"item.completed","item":{"type":"command_execution","id":"a","status":"completed","exit_code":0,"aggregated_output":"` + strings.Repeat("ok ", 1450) + `DEMO_SECRET"}}
{"type":"turn.completed"}
`)
	if len(resumed.Sessions) != 1 || len(resumed.Sessions[0].Snapshot.Calls) != 1 || !resumed.Sessions[0].Values[4].Redacted {
		t.Fatal("resumed output was lost or leaked a sensitive prefix")
	}
	invoke(t, 0, nil, "project", "forget", "--confirm")
	if err := filepath.WalkDir(home, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if bytes.Contains(b, []byte("echo something")) || bytes.Contains(b, []byte("DEMO_SECRET")) {
			t.Error("display text remained after forget")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
