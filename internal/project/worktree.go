package project

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"syscall"
	"time"
)

const (
	maxInventory = 1 << 20
	maxWorkspace = 16 << 20
	maxPaths     = 1024
)

// Workspace fingerprints the logical index and actual bytes, never Git's
// cached clean flags. Incomplete coverage cannot authorize continuation.
func Workspace(ctx context.Context, root string, id Identity) ([32]byte, error) {
	return workspace(ctx, root, id, nil)
}

// FileChange is an operator-selected replacement of one regular file.
// The prediction never writes to the working tree.
type FileChange struct {
	Path, Before, After string
}

// ExpectedWorkspace requires the exact original bytes in both scans and
// predicts the fingerprint after only the preselected edit.
func ExpectedWorkspace(ctx context.Context, root string, id Identity, change FileChange) ([32]byte, error) {
	if !ArtifactPath(change.Path) || len(change.Before) > MaxArtifact || len(change.After) > MaxArtifact || change.Before == change.After {
		return [32]byte{}, ErrArtifact
	}
	return workspace(ctx, root, id, &change)
}

func workspace(ctx context.Context, root string, id Identity, change *FileChange) ([32]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	first, err := sample(ctx, root, id, change)
	if err != nil {
		return [32]byte{}, err
	}
	second, err := sample(ctx, root, id, change)
	if err != nil || first != second {
		return [32]byte{}, ErrArtifact
	}
	return first, nil
}

type inventoryDiagnostics struct{ seen bool }

func (d *inventoryDiagnostics) Write(p []byte) (int, error) {
	d.seen = d.seen || len(p) > 0
	return len(p), nil
}

func inventory(ctx context.Context, root string, args ...string) ([]byte, error) {
	cmd := gitCommand(ctx, root, append([]string{"-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false"}, args...)...)
	var diagnostics inventoryDiagnostics
	cmd.Stderr = &diagnostics
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil, ErrArtifact
	}
	data, err := io.ReadAll(io.LimitReader(out, maxInventory+1))
	out.Close()
	// Git may omit paths with a warning and still exit successfully.
	if cmd.Wait() != nil || err != nil || diagnostics.seen || len(data) > maxInventory {
		return nil, ErrArtifact
	}
	return data, nil
}

func sample(ctx context.Context, root string, id Identity, change *FileChange) (result [32]byte, err error) {
	current, err := Inspect(ctx, root)
	if err != nil || current != id {
		return result, ErrArtifact
	}
	anchor, err := InspectAnchor(ctx, root)
	if err != nil {
		return result, err
	}
	index, err := inventory(ctx, root, "ls-files", "-z", "--stage")
	if err != nil {
		return result, err
	}
	// ls-files can show identical entries for intent-to-add and staged empty
	// files. Include both path and status so an edit to an existing file
	// cannot be mistaken for its deletion. With renames disabled, each
	// entry has two NUL-terminated fields.
	staged, err := inventory(ctx, root, "diff", "--cached", "--name-status", "-z",
		"--no-renames", "--no-ext-diff", "--no-textconv", "--ita-invisible-in-index", "HEAD", "--")
	if err != nil || bytes.Count(staged, []byte{0}) > 2*maxPaths {
		return result, ErrArtifact
	}
	untracked, err := inventory(ctx, root, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return result, err
	}
	// Never read ignored content or skip a possible input silently.
	ignored, err := inventory(ctx, root, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	if err != nil || len(ignored) != 0 {
		return result, ErrArtifact
	}
	if bytes.Count(index, []byte{0})+bytes.Count(untracked, []byte{0}) > maxPaths {
		return result, ErrArtifact
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return result, err
	}
	defer dir.Close()
	h := sha256.New()
	h.Write(id.Revision[:])
	h.Write(anchor.Branch[:])
	put := func(b []byte) {
		h.Write(binary.BigEndian.AppendUint64(nil, uint64(len(b))))
		h.Write(b)
	}
	put(index)
	put(staged)
	put(untracked)
	found := false
	remaining := int64(maxWorkspace)
	for _, list := range []struct {
		raw     []byte
		tracked bool
	}{{index, true}, {untracked, false}} {
		for entry := range bytes.SplitSeq(list.raw, []byte{0}) {
			if len(entry) == 0 {
				continue
			}
			if list.tracked {
				meta, name, ok := bytes.Cut(entry, []byte{'\t'})
				if !ok || !(bytes.HasPrefix(meta, []byte("100644 ")) || bytes.HasPrefix(meta, []byte("100755 "))) || !bytes.HasSuffix(meta, []byte(" 0")) {
					return result, ErrArtifact
				}
				entry = name
			}
			if ctx.Err() != nil || !ArtifactPath(string(entry)) {
				return result, ErrArtifact
			}
			put(entry)
			info, body, err := workingFile(dir, entry, remaining, list.tracked)
			if err != nil {
				return result, err
			}
			if info == nil {
				h.Write([]byte{0})
				continue
			}
			h.Write([]byte{1})
			h.Write(binary.BigEndian.AppendUint32(nil, uint32(info.Mode())))
			if change != nil && change.Path == string(entry) {
				if found || string(body) != change.Before {
					return result, ErrArtifact
				}
				body = []byte(change.After)
				found = true
			}
			put(body)
			remaining -= info.Size()
		}
	}
	if change != nil && !found {
		return result, ErrArtifact
	}
	copy(result[:], h.Sum(nil))
	return result, nil
}

func workingFile(dir *os.Root, entry []byte, remaining int64, tracked bool) (os.FileInfo, []byte, error) {
	// Root confines path resolution, but links inside the root
	// could still substitute a different tracked directory.
	for i, b := range string(entry) {
		if b != '/' {
			continue
		}
		parent, err := dir.Lstat(string(entry[:i]))
		if errors.Is(err, os.ErrNotExist) && tracked {
			break
		}
		if err != nil || !parent.IsDir() {
			return nil, nil, ErrArtifact
		}
	}
	info, err := dir.Lstat(string(entry))
	if tracked && errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > remaining {
		return nil, nil, ErrArtifact
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Nlink != 1 {
		return nil, nil, ErrArtifact
	}
	f, err := dir.OpenFile(string(entry), os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, nil, ErrArtifact
	}
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		f.Close()
		return nil, nil, ErrArtifact
	}
	body, err := io.ReadAll(io.LimitReader(f, info.Size()+1))
	f.Close()
	if err != nil || int64(len(body)) != info.Size() {
		return nil, nil, ErrArtifact
	}
	return info, body, nil
}

// CurrentFile is for scoped prompt matching under an isolated launch. A
// staged change or an edit hidden by Git's cached flags invalidates the rule.
// Never substitute this for a committed-only verification read.
func (c Commit) CurrentFile(ctx context.Context, path string) ([]byte, error) {
	raw, err := c.File(ctx, path)
	if err != nil {
		return nil, err
	}
	delta, err := inventory(ctx, c.root, "diff", "--cached", "--name-only", "-z", "--no-ext-diff", "--no-textconv", "--no-renames", "--ita-invisible-in-index", c.oid, "--", path)
	if err != nil || len(delta) != 0 || ctx.Err() != nil {
		return nil, ErrArtifact
	}
	dir, err := os.OpenRoot(c.root)
	if err != nil {
		return nil, ErrArtifact
	}
	defer dir.Close()
	_, body, err := workingFile(dir, []byte(path), MaxArtifact, false)
	if err != nil || !bytes.Equal(raw, body) || ctx.Err() != nil {
		return nil, ErrArtifact
	}
	return raw, nil
}
