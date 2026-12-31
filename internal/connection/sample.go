// Package connection runs an explicitly approved, local client exercise.
// It owns a temporary checkout and registry. No operator database, existing
// client profile or remote model participates.
package connection

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/JFusco/project-lore/internal/evidence"
	"github.com/JFusco/project-lore/internal/journal"
)

var errConnection = errors.New("client connection unverified")

const task = "Check the JSON layout."
const unrelated = "Check the weather."

func condition() journal.Condition {
	return journal.Condition{Path: "sample.json", Goal: task}
}

type sampleRepo string

func (r sampleRepo) git(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "user.name=Sample", "-c", "user.email=sample@example.invalid", "-c", "core.hooksPath=/dev/null"}, args...)...)
	cmd.Dir = string(r)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ALLOW_PROTOCOL="}
	cmd.WaitDelay = 100 * time.Millisecond
	b, err := cmd.Output()
	return strings.TrimSpace(string(b)), err
}

func (r sampleRepo) init(ctx context.Context) error {
	_, err := r.git(ctx, "init", "-q", "--template=")
	return err
}

// Publish only the selected target against the operator's original parent.
func (r sampleRepo) commit(ctx context.Context, data []byte, parent string) (string, error) {
	git := func(args ...string) (string, error) { return r.git(ctx, args...) }
	if err := os.WriteFile(filepath.Join(string(r), condition().Path), data, 0600); err != nil {
		return "", err
	}
	if _, err := git("add", "--", condition().Path); err != nil {
		return "", err
	}
	tree, err := git("write-tree")
	if err != nil {
		return "", err
	}
	args := []string{"commit-tree", tree, "-m", "sample"}
	if parent != "" {
		args = append(args, "-p", parent)
	}
	id, err := git(args...)
	if err != nil {
		return "", err
	}
	_, err = git("update-ref", "HEAD", id, parent)
	return id, err
}

// Build real, distinct failing bases in the scratch repository. Each grant
// covers only its selected base and one verification of the witnessed child.
// The caller's explicit sample approval applies only to this fixed rule.
func sample(ctx context.Context, registry *journal.Registry, root string) (journal.Checkout, journal.Lesson, error) {
	var c journal.Checkout
	var lesson journal.Lesson
	r := sampleRepo(root)
	if err := r.init(ctx); err != nil {
		return c, lesson, err
	}
	q := condition()
	var parent string
	for _, n := range []string{"1", "2", "3"} {
		base, err := r.commit(ctx, []byte("["+n+"]"), parent)
		if err != nil {
			return c, lesson, err
		}
		c, err = registry.Enroll(ctx, root, journal.Options{Capture: true, Injection: n == "3"})
		if err != nil {
			return c, lesson, err
		}
		if n == "3" {
			break
		}
		plan := journal.RepairPlan{Client: "claude-code", Task: "sample-" + n, Check: journal.JSONLayout, Condition: q, Origin: "independent"}
		ticket, err := c.PrepareRepair(ctx, plan)
		if err != nil {
			return c, lesson, err
		}
		after := []byte("[\n  " + n + "\n]\n")
		parent, err = r.commit(ctx, after, base)
		if err != nil {
			return c, lesson, err
		}
		oid, err := hex.DecodeString(parent)
		if err != nil {
			return c, lesson, err
		}
		result, err := ticket.Verify(ctx, journal.Edit{Production: journal.Production{Session: ticket.Session(), Case: ticket.Case(), Revision: sha256.Sum256(oid)}, Client: plan.Client, Task: plan.Task, Target: q.Path, Digest: sha256.Sum256(after), Settled: true})
		if err != nil || result != evidence.Recovered {
			return c, lesson, errConnection
		}
	}
	drafts, err := c.Drafts(ctx, 0, false)
	if err != nil || len(drafts) != 1 {
		return c, lesson, errConnection
	}
	detail, err := c.ReviewDetail(ctx, drafts[0].ID)
	if err != nil {
		return c, lesson, err
	}
	lesson, err = c.Decide(ctx, detail.ID, journal.Decision{Action: "approve", Review: detail.Review, Text: journal.LayoutAdvice})
	return c, lesson, err
}
