// Package project verifies physical Git checkouts without granting access.
package project

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var ErrCheckout = errors.New("cannot verify checkout")

// Identity is comparable. The registry stores digests only, never local paths.
type Identity struct {
	Repository, Checkout, Revision [32]byte
}

func physical(path string) (string, error) {
	p, err := filepath.EvalSymlinks(path)
	if err != nil || !filepath.IsAbs(p) || strings.ContainsAny(p, "\r\n") {
		return "", ErrCheckout
	}
	return p, nil
}

func key(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", ErrCheckout
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return "", ErrCheckout
	}
	return fmt.Sprintf("%d/%d/%s", st.Dev, st.Ino, path), nil
}

func gitCommand(ctx context.Context, root string, args ...string) *exec.Cmd {
	args = append([]string{"--no-replace-objects", "--literal-pathspecs", "-C", root}, args...)
	cmd := exec.CommandContext(ctx, "git", args...)
	// A descendant holding a diagnostic or output pipe open must not
	// strand a checkout check after cancellation or Git exit.
	cmd.WaitDelay = 100 * time.Millisecond
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=", "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0",
	}
	return cmd
}

// Inspect accepts only the exact root. Ignore inherited Git redirects,
// replacement objects, user configuration and lazy network fetches.
func Inspect(ctx context.Context, root string) (Identity, error) {
	var id Identity
	root, err := physical(root)
	if err != nil {
		return id, err
	}
	cmd := gitCommand(ctx, root,
		"rev-parse", "--path-format=absolute", "--show-toplevel", "--absolute-git-dir",
		"--git-common-dir", "--verify", "HEAD^{commit}")
	raw, err := cmd.Output()
	if ctx.Err() != nil {
		return id, ctx.Err()
	}
	if err != nil {
		return id, ErrCheckout
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(lines) != 4 || lines[0] != root {
		return id, ErrCheckout
	}
	gitDir, err := physical(lines[1])
	if err != nil {
		return id, err
	}
	common, err := physical(lines[2])
	if err != nil {
		return id, err
	}
	dot := filepath.Join(root, ".git")
	if gitDir == common {
		if dot != gitDir {
			return id, ErrCheckout
		}
	} else {
		// Copying a linked worktree also copies its forward .git pointer.
		// Require the admin directory to point back to this checkout.
		if filepath.Dir(gitDir) != filepath.Join(common, "worktrees") {
			return id, ErrCheckout
		}
		data, err := os.ReadFile(filepath.Join(gitDir, "gitdir"))
		if err != nil {
			return id, ErrCheckout
		}
		back := strings.TrimSuffix(string(data), "\n")
		if !filepath.IsAbs(back) {
			// Keep every component so resolution checks it before any "..".
			back = gitDir + string(filepath.Separator) + back
		}
		if resolved, err := physical(back); err != nil || resolved != dot {
			return id, ErrCheckout
		}
	}
	commit, err := hex.DecodeString(lines[3])
	if err != nil || (len(commit) != 20 && len(commit) != 32) {
		return id, ErrCheckout
	}
	repo, err := key(common)
	if err != nil {
		return id, err
	}
	work, err := key(root)
	if err != nil {
		return id, err
	}
	metadata, err := key(gitDir)
	if err != nil {
		return id, err
	}
	return Identity{sha256.Sum256([]byte(repo)), sha256.Sum256([]byte(work + "\x00" + metadata)), sha256.Sum256(commit)}, nil
}
