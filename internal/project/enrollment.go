package project

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

var ErrMarkerConflict = errors.New("enrollment marker conflict")

// Anchor is for enrolled checkouts only. Bind the HEAD reflog's physical
// identity and append position to notice a switch back to the same SHA.
// The operator must protect Git metadata from the worker.
type Anchor struct {
	Branch, History [32]byte
	admin           string
	offset          int64
	device, inode   uint64
}

func InspectAnchor(ctx context.Context, root string) (Anchor, error) {
	var a Anchor
	raw, err := gitCommand(ctx, root, "rev-parse", "--absolute-git-dir", "--symbolic-full-name", "HEAD").Output()
	if err != nil {
		return a, ErrCheckout
	}
	dir, ref, ok := bytes.Cut(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n"))
	if !ok || len(ref) == 0 || bytes.ContainsRune(ref, '\n') {
		return a, ErrCheckout
	}
	a.admin, err = physical(string(dir))
	if err != nil {
		return Anchor{}, ErrCheckout
	}
	a.Branch = sha256.Sum256(ref)
	log := filepath.Join(a.admin, "logs", "HEAD")
	info, err := os.Lstat(log)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return Anchor{}, ErrCheckout
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Nlink != 1 {
		return Anchor{}, ErrCheckout
	}
	a.offset, a.device, a.inode = info.Size(), uint64(st.Dev), uint64(st.Ino)
	a.History = sha256.Sum256([]byte(fmt.Sprintf("%d/%d/%d/%d", st.Dev, st.Ino, info.Size(), info.ModTime().UnixNano())))
	return a, nil
}

// The only local installation is an inert marker in this worktree's
// administrative directory. It is never interpreted as a hook or grant.
func (a Anchor) name() string { return filepath.Join(a.admin, "lore-enrollment-v1") }

func (a Anchor) Install(marker []byte) error {
	if a.admin == "" || len(marker) != 32 {
		return ErrCheckout
	}
	f, err := os.OpenFile(a.name(), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return ErrMarkerConflict
	}
	if err != nil {
		return err
	}
	_, err = f.Write(marker)
	return errors.Join(err, f.Sync(), f.Close())
}

func (a Anchor) Matches(marker []byte) bool {
	if len(marker) != 32 || a.admin == "" {
		return false
	}
	f, err := os.OpenFile(a.name(), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return false
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || fi.Mode() != 0600 || fi.Size() != 32 {
		return false
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || st.Nlink != 1 || int(st.Uid) != os.Geteuid() {
		return false
	}
	var buf [32]byte
	_, err = io.ReadFull(f, buf[:])
	return err == nil && bytes.Equal(buf[:], marker)
}

func (a Anchor) Remove(marker []byte) error {
	if _, err := os.Lstat(a.name()); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if !a.Matches(marker) {
		return ErrCheckout
	}
	if os.Remove(a.name()) != nil {
		return ErrCheckout
	}
	return nil
}

// AdvancedOnce checks continuity, never authorship. Only a trusted writer
// can attest the new object. Count records without retaining reflog text.
func (a Anchor) AdvancedOnce(b Anchor, base, child [32]byte) bool {
	if a.admin == "" || b.admin != a.admin || b.Branch != a.Branch || b.device != a.device || b.inode != a.inode || b.offset <= a.offset || b.offset-a.offset > 4096 {
		return false
	}
	f, err := os.OpenFile(filepath.Join(a.admin, "logs", "HEAD"), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, b.offset-a.offset)
	_, err = f.ReadAt(buf, a.offset)
	if err != nil || buf[len(buf)-1] != '\n' || bytes.Count(buf, []byte{'\n'}) != 1 {
		return false
	}
	old, rest, ok := bytes.Cut(buf, []byte(" "))
	next, _, found := bytes.Cut(rest, []byte(" "))
	return ok && found && objectID(string(old), base[:]) && objectID(string(next), child[:])
}
