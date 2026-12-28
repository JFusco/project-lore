package cli_test

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/claude"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

// This flag belongs to a test binary. No operational registry, client
// settings or credentials participate. The regular suite stays offline.
var receiver = flag.Bool("price-rehearsal", false, "ask the operator before exercising installed Codex with a local fixture")

var controls = flag.Bool("price-controls", false, "exercise negative controls with the local provider and no approval")

const advice = "When formatting a price, always show two digits after the decimal point, including a leading zero for single-digit cents."
const priceTask = "Format 905 cents as a price in state.txt."
const answer = "9.05"

func requireOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// The fixture owns the writer, including both revision and task binding.
// An imported Claude Write record alone cannot supply a commit witness.
func repairPrice(t *testing.T, c journal.Checkout, q journal.Condition, task string) int64 {
	t.Helper()
	ctx := t.Context()
	input := strings.ReplaceAll(writeMessages+writeFinished, "sample", task)
	var call int64
	session, err := stream.Watch(ctx, c, strings.NewReader(input), &claude.Adapter{}, func(_ int64, row *event.Entry) error {
		if row != nil && row.Event.Kind == "call.started" {
			call = row.Event.Call
		}
		return nil
	})
	requireOK(t, err)
	receipt, err := c.StartCheck(ctx, session, call, q)
	requireOK(t, err)
	v, err := c.PrepareVerification(ctx, session, receipt.Case, q)
	requireOK(t, err)
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "user.name=Fixture", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		out, err := cmd.Output()
		requireOK(t, err)
		return strings.TrimSpace(string(out))
	}
	base := git("rev-parse", "HEAD")
	requireOK(t, os.WriteFile(q.Path, []byte("7.03"), 0600))
	git("add", "--", q.Path)
	oid := git("commit-tree", git("write-tree"), "-p", base, "-m", "price repair")
	raw, err := hex.DecodeString(oid)
	requireOK(t, err)
	proof := journal.Production{Session: session, Case: receipt.Case, Revision: sha256.Sum256(raw)}
	git("update-ref", "HEAD", oid, base)
	result, err := v.Verify(ctx, proof)
	requireOK(t, err)
	if result != evidence.Recovered {
		t.Fatal(result)
	}
	if _, err = c.Drafts(ctx, receipt.Group, false); !errors.Is(err, journal.ErrDenied) {
		t.Fatal("child grant advanced", err)
	}
	t.Logf("Claude Code synthetic import %s  •  %s  •  child access denied", task, result)
	return receipt.Group
}

func TestPriceRehearsal(t *testing.T) {
	ctx := t.Context()
	script, err := filepath.Abs("../../scripts/transport/rehearsal.cjs")
	requireOK(t, err)
	checkout(t)
	root, err := os.Getwd()
	requireOK(t, err)
	store := t.TempDir()
	requireOK(t, os.Chmod(store, 0700))
	r, err := journal.OpenRegistry(ctx, store)
	requireOK(t, err)
	t.Cleanup(func() { r.Close() })
	source := journal.Condition{Path: "state.txt", Goal: "Format 703 cents.", Expected: "7.03", Prerequisite: "profile.txt"}
	var group int64
	for i, wrong := range []string{"7.3", "7.003"} {
		revision(t, wrong, "two decimal places")
		c, err := r.Enroll(ctx, root, journal.Options{Capture: true})
		requireOK(t, err)
		next := repairPrice(t, c, source, fmt.Sprintf("repair-%d", i+1))
		if i == 1 && next != group {
			t.Fatal("different rules")
		}
		group = next
	}
	revision(t, "9.5", "two decimal places")
	c, err := r.Enroll(ctx, root, journal.Options{Injection: true})
	requireOK(t, err)
	drafts, err := c.Drafts(ctx, group, false)
	requireOK(t, err)
	if len(drafts) != 1 || drafts[0].State != "pending" || len(drafts[0].Support) != 2 || drafts[0].Latest != nil {
		t.Fatal("expected a single pending version")
	}
	t.Log("Two independent failures repaired  •  one pending draft  •  no live support")
	if *controls {
		receivePrice(t, script, c, journal.Lesson{}, source, "withheld", "unrelated")
		return
	}
	if *receiver {
		fmt.Println(advice)
		fmt.Println("Disposable price fixture only. Type approve to test version 1 through the installed Codex CLI and a local provider.")
		if line, err := bufio.NewReaderSize(os.Stdin, 64).ReadSlice('\n'); err != nil || string(line) != "approve\n" {
			t.Fatal("no operator approval")
		}
	}
	// The unattended unit test uses a synthetic decision and no client.
	lesson, err := c.Decide(ctx, group, journal.Decision{Action: "approve", Review: drafts[0].Review, Text: advice})
	requireOK(t, err)
	if lesson.Revision != 1 || lesson.Advice != advice {
		t.Fatal("unexpected version")
	}
	wrong := source
	wrong.Expected = answer
	if _, err = c.PromptLesson(ctx, lesson.ID, 1, wrong); !errors.Is(err, journal.ErrDenied) {
		t.Fatal("unregistered rule", err)
	}
	if _, err = c.PromptLesson(ctx, lesson.ID, 2, source); !errors.Is(err, journal.ErrDenied) {
		t.Fatal("wrong version", err)
	}
	got, err := c.PromptLesson(ctx, lesson.ID, 1, source)
	requireOK(t, err)
	if got != lesson {
		t.Fatal("wrong advice")
	}
	if *receiver {
		receivePrice(t, script, c, lesson, source, "delivered", "withheld", "unrelated", "missing")
	}
	off, err := r.Enroll(ctx, root, journal.Options{Handoff: true})
	requireOK(t, err)
	for _, denied := range []journal.Checkout{c, off} {
		if _, err = denied.PromptLesson(ctx, lesson.ID, 1, source); !errors.Is(err, journal.ErrDenied) {
			t.Fatal("injection without current opt-in", err)
		}
	}
}
