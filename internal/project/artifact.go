package project

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"strings"
)

var ErrArtifact = errors.New("unavailable committed artifact")

const MaxArtifact = 1 << 20

// ArtifactPath accepts only literal, root-relative Git paths.
func ArtifactPath(path string) bool {
	if len(path) > 4096 || path == "." || !fs.ValidPath(path) || strings.ContainsAny(path, "\\\x00\r\n") {
		return false
	}
	for _, part := range strings.Split(path, "/") {
		if strings.EqualFold(part, ".git") {
			return false
		}
	}
	return true
}

type Commit struct{ root, oid string }

func objectID(s string, expected []byte) bool {
	raw, err := hex.DecodeString(s)
	if err != nil || len(raw) != 20 && len(raw) != 32 {
		return false
	}
	key := sha256.Sum256(raw)
	return bytes.Equal(key[:], expected)
}

// Head pins subsequent reads to the exact commit authorized by the registry.
func Head(ctx context.Context, root string, id Identity) (Commit, error) {
	raw, err := gitCommand(ctx, root, "rev-parse", "--verify", "HEAD^{commit}").Output()
	c := Commit{root, strings.TrimSuffix(string(raw), "\n")}
	if err != nil || !objectID(c.oid, id.Revision[:]) {
		return Commit{}, ErrArtifact
	}
	return c, nil
}

func (c Commit) read(ctx context.Context, args ...string) ([]byte, error) {
	cmd := gitCommand(ctx, c.root, args...)
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil, ErrArtifact
	}
	body, readErr := io.ReadAll(io.LimitReader(out, MaxArtifact+1))
	out.Close()
	if cmd.Wait() != nil || readErr != nil || len(body) > MaxArtifact {
		return nil, ErrArtifact
	}
	return body, nil
}

// Parent rejects merges, skipped commits and unrelated history. Read the
// actual commit header so local revision walking settings cannot add edges.
func (c Commit) Parent(ctx context.Context, approved []byte) (Commit, error) {
	body, err := c.read(ctx, "cat-file", "commit", c.oid)
	if err != nil {
		return Commit{}, err
	}
	header, _, ok := bytes.Cut(body, []byte("\n\n"))
	if !ok {
		return Commit{}, ErrArtifact
	}
	var oid string
	for line := range strings.SplitSeq(string(header), "\n") {
		if value, found := strings.CutPrefix(line, "parent "); found {
			if oid != "" || !objectID(value, approved) {
				return Commit{}, ErrArtifact
			}
			oid = value
		}
	}
	if oid == "" {
		return Commit{}, ErrArtifact
	}
	return Commit{c.root, oid}, nil
}

// File reads one normal blob. No working tree, symlink, smudge filter,
// external diff driver or caller-provided revision can supply its bytes.
func (c Commit) File(ctx context.Context, path string) ([]byte, error) {
	if !ArtifactPath(path) {
		return nil, ErrArtifact
	}
	line, err := c.read(ctx, "ls-tree", "--full-tree", "-z", c.oid, "--", path)
	if err != nil {
		return nil, err
	}
	meta, name, ok := bytes.Cut(line, []byte{'\t'})
	fields := strings.Fields(string(meta))
	if !ok || string(name) != path+"\x00" || len(fields) != 3 || fields[1] != "blob" ||
		(fields[0] != "100644" && fields[0] != "100755") {
		return nil, ErrArtifact
	}
	return c.read(ctx, "cat-file", "blob", fields[2])
}
