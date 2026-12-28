package cli_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/webui"
)

func TestDetailedImportFiltersDisplayText(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	get := startUI(t)
	marker := "sk-" + strings.Repeat("_", 8)
	cases := []struct {
		name, output string
		redacted     bool
	}{
		{"hyphenated word", "Fix the task-scheduler retry", false},
		{"dash separator", "Before\n" + strings.Repeat("-", 60) + "\nAfter", false},
		{"equals separator", "Before\n" + strings.Repeat("=", 60) + "\nAfter", false},
		{"standalone marker", marker, true},
		{"marker after equals", "example=" + marker, true},
		{"marker after quote", `example "` + marker + `"`, true},
		{"long alphanumeric run", strings.Repeat("a1", 20), true},
		{"symbol first", "/" + strings.Repeat("a", 39), true},
		{"multiple leading symbols", "+/_-" + strings.Repeat("b", 36), true},
		{"short run", "+" + strings.Repeat("a", 38), false},
		{"separator before marker", strings.Repeat("-", 60) + "\n/" + strings.Repeat("b", 39), true},
		{"long mixed run", strings.Repeat("a_+/-=", 7), true},
	}
	var stream strings.Builder
	stream.WriteString(`{"type":"thread.started","thread_id":"filter"}
{"type":"turn.started","prompt":"Fix the task-scheduler retry"}
`)
	for i, tc := range cases {
		fmt.Fprintf(&stream, `{"type":"item.started","item":{"type":"command_execution","id":"sample-%d","status":"in_progress"}}
{"type":"item.completed","item":{"type":"command_execution","id":"sample-%d","status":"completed","exit_code":0,"aggregated_output":%q}}
`, i, i, tc.output)
	}
	stream.WriteString("{\"type\":\"turn.completed\"}\n")
	invoke(t, 0, strings.NewReader(stream.String()), "watch", "--stdin", "--details")
	p := get(200)
	if len(p.Sessions) != 1 {
		t.Fatal("missing detailed session")
	}
	values := p.Sessions[0].Values
	if v := values[1]; v.Text != "Fix the task-scheduler retry" || v.Redacted {
		t.Error("hyphenated word was suppressed in the request")
	}
	for i, tc := range cases {
		// Each command contributes a start, a return and an exit.
		v := values[int64(3+3*i)]
		want := tc.output
		if tc.redacted {
			want = "[redacted]"
		}
		if v.Text != want || v.Redacted != tc.redacted || v.Truncated {
			t.Errorf("%s: unexpected display value", tc.name)
		}
	}
}

func TestDetailsKeepsReturnWithoutStartAsEvidenceGap(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	get := startUI(t)
	stream := `{"type":"thread.started","thread_id":"missing-start"}
{"type":"turn.started"}
{"type":"item.completed","item":{"type":"command_execution","id":"sample","status":"completed","aggregated_output":"A recorded result."}}
{"type":"turn.completed"}
`
	invoke(t, 0, strings.NewReader(stream), "watch", "--stdin", "--details")
	p := get(200)
	if len(p.Sessions) != 1 {
		t.Fatal("missing detailed session")
	}
	s := p.Sessions[0]
	if len(s.Snapshot.Calls) != 0 || s.Snapshot.Gaps != 1 || s.Status != "Evidence gaps" {
		t.Fatal("a return without a start must remain an evidence gap")
	}
	if len(s.Entries) != 3 || s.Entries[1].Event.Kind != "call.returned" || s.Entries[1].Conflicted {
		t.Fatal("missing undisputed return receipt")
	}
	if v := s.Values[s.Entries[1].Event.Seq]; len(s.Values) != 1 || v.Text != "A recorded result." || v.Redacted {
		t.Fatal("output was lost from the return receipt")
	}
}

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
