package cli_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestApprovalStaysWithCheckoutAndCommit(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	base := t.TempDir()
	root := filepath.Join(base, "DEMO_SECRET")
	linked := filepath.Join(base, "linked")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
		if data, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(data))
		}
	}
	git("init", "-q", root)
	commit := func() {
		git("-C", root, "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", "test", "--allow-empty")
	}
	commit()
	t.Chdir(root)
	invoke(t, 1, nil, "project", "status")
	invoke(t, 0, nil, "project", "approve", "--help")
	invoke(t, 1, nil, "project", "status")
	var result struct {
		Status  string
		Capture *bool `json:"live_capture"`
	}
	out := invoke(t, 0, nil, "project", "approve", "--json")
	if json.Unmarshal([]byte(out), &result) != nil || result.Status != "approved" || result.Capture == nil || *result.Capture {
		t.Fatal(out)
	}
	invoke(t, 2, nil, "project", "forget")
	if !strings.Contains(invoke(t, 0, nil, "project", "status"), "approved") {
		t.Fatal("missing approval")
	}
	git("-C", root, "worktree", "add", "-q", "--detach", linked, "HEAD")
	t.Chdir(linked)
	invoke(t, 1, nil, "project", "status")
	invoke(t, 0, nil, "project", "approve")
	reverse := filepath.Join(root, ".git", "worktrees", "linked", "gitdir")
	valid, err := os.ReadFile(reverse)
	if err != nil {
		t.Fatal(err)
	}
	relative, err := filepath.Rel(filepath.Dir(reverse), linked)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{linked, relative} {
		if err := os.WriteFile(reverse, []byte(target+"/missing/../.git\n"), 0600); err != nil {
			t.Fatal(err)
		}
		invoke(t, 1, nil, "project", "status")
		invoke(t, 1, nil, "project", "approve")
	}
	if err := os.WriteFile(reverse, valid, 0600); err != nil {
		t.Fatal(err)
	}
	invoke(t, 0, nil, "project", "status")
	copyDir := filepath.Join(base, "copy")
	if err := os.CopyFS(copyDir, os.DirFS(linked)); err != nil {
		t.Fatal(err)
	}
	t.Chdir(copyDir)
	t.Setenv("GIT_DIR", filepath.Join(root, ".git"))
	t.Setenv("GIT_WORK_TREE", root)
	invoke(t, 1, nil, "project", "status")
	invoke(t, 1, nil, "project", "approve")
	t.Chdir(root)
	commit()
	invoke(t, 1, nil, "project", "status")
	invoke(t, 0, nil, "project", "forget", "--confirm")
	invoke(t, 1, nil, "project", "status")
	t.Chdir(linked)
	invoke(t, 0, nil, "project", "status")
}
