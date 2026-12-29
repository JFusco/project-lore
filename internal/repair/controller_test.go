package repair

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/evidence"
	"github.com/JFusco/project-lore/internal/journal"
)

// A trusted operator owns Git and the private registry. The synthetic
// client has only one write capability and never sees a review token.
func TestRun(t *testing.T) {
	ctx := t.Context()
	root, store := t.TempDir(), t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.Chmod(store, 0700))
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.invalid"}, args...)...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		cmd.Dir = root
		data, err := cmd.Output()
		must(err)
		return strings.TrimSpace(string(data))
	}
	git("init", "-q")
	registry, err := journal.OpenRegistry(ctx, store)
	must(err)
	defer registry.Close()
	plan := journal.RepairPlan{Origin: "independent", Check: journal.JSONLayout, Condition: journal.Condition{Goal: "Check formatting.", Prerequisite: "policy"}}
	must(os.WriteFile(filepath.Join(root, "policy"), []byte("v1"), 0600))
	for i, producer := range []struct{ client, output, file string }{
		{"codex-cli", codexEdit, "one.json"},
		{"claude-code", claudeEdit, "two.json"},
	} {
		plan.Client = producer.client
		plan.Task = producer.file
		plan.Condition.Path = producer.file
		name := filepath.Join(root, producer.file)
		initial := []byte("[1]")
		must(os.WriteFile(name, initial, 0600))
		git("add", "--", "policy", producer.file)
		git("commit", "-qm", "test: failing baseline")
		base := git("rev-parse", "HEAD")
		checkout, err := registry.Enroll(ctx, root, journal.Options{Capture: true})
		must(err)
		result := Result{Root: "/work", Settled: true, Initial: sha256.Sum256(initial), Content: []byte("[\n  1\n]\n"), Stream: []byte(strings.ReplaceAll(producer.output, "state", producer.file))}
		published := 0
		publish := func(ctx context.Context, raw []byte) ([32]byte, error) {
			published++
			must(os.WriteFile(name, raw, 0600))
			git("add", "--", producer.file)
			child := git("commit-tree", git("write-tree"), "-p", base, "-m", "test: repair")
			id, err := hex.DecodeString(child)
			must(err)
			git("update-ref", "HEAD", child, base)
			return sha256.Sum256(id), nil
		}
		for _, mode := range []string{"wrong-start", "unsettled", "no-testimony"} {
			bad := result
			switch mode {
			case "wrong-start":
				bad.Initial = sha256.Sum256([]byte("other"))
			case "unsettled":
				bad.Settled = false
			case "no-testimony":
				bad.Stream = nil
			}
			got, err := Run(ctx, checkout, plan, func(context.Context) (Result, error) { return bad, nil }, publish)
			if !errors.Is(err, journal.ErrCheck) || got != evidence.Inconclusive || published != 0 {
				t.Fatal(mode, got, err)
			}
		}
		got, err := Run(ctx, checkout, plan, func(context.Context) (Result, error) { return result, nil }, publish)
		must(err)
		if got != evidence.Recovered || published != 1 {
			t.Fatal(got, published)
		}
		if _, err = checkout.Search(ctx, "layout"); !errors.Is(err, journal.ErrDenied) {
			t.Fatal("child grant advanced automatically")
		}
		checkout, err = registry.Enroll(ctx, root, journal.Options{Capture: true})
		must(err)
		ds, err := checkout.Drafts(ctx, 0, false)
		must(err)
		if len(ds) != i {
			t.Fatal("unexpected pending count", len(ds))
		}
		if i == 1 {
			if len(ds[0].Support) != 2 || len(ds[0].Producers) != 2 || ds[0].State != "pending" {
				t.Fatal("missing independent support")
			}
			d, err := checkout.ReviewDetail(ctx, ds[0].ID)
			must(err)
			if len(d.Cases) != 8 {
				t.Fatal("ineligible observations were lost")
			}
			_, err = checkout.Decide(ctx, d.ID, journal.Decision{Action: "reject", Review: d.Review, Text: "Insufficient scope."})
			must(err)
			hits, err := checkout.Search(ctx, "JSON")
			must(err)
			if len(hits) != 0 {
				t.Fatal("rejected advice recalled")
			}
		}
	}
}
