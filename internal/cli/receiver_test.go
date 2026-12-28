package cli_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/journal"
)

func receivePrice(t *testing.T, script string, c journal.Checkout, l journal.Lesson, source journal.Condition, arms ...string) {
	t.Helper()
	for _, arm := range arms {
		receiveArm(t, script, c, l, source, arm)
	}
}

func receiveArm(t *testing.T, script string, c journal.Checkout, l journal.Lesson, source journal.Condition, arm string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 35*time.Second)
	defer cancel()
	requireOK(t, os.WriteFile(source.Path, []byte("9.5"), 0600))
	cmd := exec.CommandContext(ctx, "node", script, arm)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "TMPDIR=" + t.TempDir()}
	input, err := cmd.StdinPipe()
	requireOK(t, err)
	defer input.Close()
	output, err := cmd.StdoutPipe()
	requireOK(t, err)
	requireOK(t, cmd.Start())
	defer func() {
		if cmd.ProcessState == nil {
			cancel()
			_ = cmd.Wait()
		}
	}()
	send := json.NewEncoder(input)
	lines := bufio.NewScanner(output)
	lines.Buffer(make([]byte, 1024), 1024)
	var submitted, retrieved, written bool
	var receipt struct {
		Delivery, Version string
		Request, Action   int
	}
	for lines.Scan() {
		var msg struct{ Prompt, Price string }
		requireOK(t, json.Unmarshal(lines.Bytes(), &msg))
		if receipt.Delivery != "" {
			t.Fatal("extra event")
		}
		switch {
		case msg.Prompt != "":
			if submitted || (msg.Prompt == priceTask) != (arm != "unrelated") {
				t.Fatal("unexpected prompt")
			}
			submitted = true
			response := map[string]string{"lesson": "", "withheld": advice}
			// Explicit fixture mapping from the 703-cent rule to this 905-cent task.
			// Neither a search result nor a substring can select the lesson.
			if msg.Prompt == priceTask && arm != "withheld" {
				current, err := c.PromptLesson(ctx, l.ID, l.Revision, source)
				requireOK(t, err)
				if current != l || current.Advice != advice {
					t.Fatal("unexpected lesson")
				}
				retrieved = true
				response = map[string]string{"lesson": fmt.Sprintf("Lesson %d v%d. %s", current.ID, current.Revision, current.Advice)}
			}
			requireOK(t, send.Encode(response))
		case msg.Price != "":
			if !submitted || written || arm == "unrelated" {
				t.Fatal("unexpected tool response")
			}
			// The trusted simulator materializes the local tool result. Only this
			// single fixture target can change. The worker has no generic writer.
			requireOK(t, os.WriteFile(source.Path, []byte(msg.Price), 0600))
			written = true
			requireOK(t, send.Encode(map[string]bool{"saved": true}))
		default:
			requireOK(t, json.Unmarshal(lines.Bytes(), &receipt))
		}
	}
	requireOK(t, lines.Err())
	requireOK(t, cmd.Wait())
	want := map[string]string{"delivered": "confirmed", "withheld": "absent", "unrelated": "absent", "missing": "unknown"}[arm]
	if !submitted || receipt.Delivery != want || receipt.Version == "" || receipt.Request > receipt.Action || retrieved != (arm == "delivered" || arm == "missing") || written != (arm != "unrelated") {
		t.Fatalf("unexpected %s evidence", arm)
	}
	actual, err := os.ReadFile(source.Path)
	requireOK(t, err)
	outcome := "matches key"
	if arm == "unrelated" {
		if string(actual) != "9.5" {
			t.Fatal("unrelated write")
		}
		outcome = "unchanged"
	} else if string(actual) != answer {
		t.Fatal("independent target check failed")
	}
	t.Logf("Codex %s  %s  retrieved=%t  delivery=%s  target=%s  request=%dms  action=%dms", receipt.Version, arm, retrieved, receipt.Delivery, outcome, receipt.Request, receipt.Action)
}
