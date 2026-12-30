package project

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInventoryBounds(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		complete     bool
	}{
		{"limit", "dd if=/dev/zero bs=1024 count=1024 2>/dev/null", true},
		{"overflow", "dd if=/dev/zero bs=1024 count=1024 2>/dev/null; printf x", false},
		{"warning", "printf partial; echo incomplete >&2", false},
		{"inherited pipe", "printf partial; sleep 0.6 &", false},
		{"canceled", "printf partial; exec sleep 3", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "git"), []byte("#!/bin/sh\n"+tc.script+"\n"), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			ctx := t.Context()
			if tc.name == "canceled" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 100*time.Millisecond)
				defer cancel()
			}
			data, err := inventory(ctx, dir, "ls-files")
			if tc.complete {
				if err != nil || len(data) != maxInventory {
					t.Fatalf("lost complete inventory: %d, %v", len(data), err)
				}
			} else if !errors.Is(err, ErrArtifact) || len(data) != 0 {
				t.Fatalf("accepted partial inventory: %d, %v", len(data), err)
			}
		})
	}
}

func TestInventoryMissingBranch(t *testing.T) {
	// The file lists are empty and complete. A missing HEAD reference
	// still invalidates this sample, even if all lists finish first.
	dir := t.TempDir()
	script := `#!/bin/sh
case " $* " in
  *" rev-parse "*) exit 1 ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, err := readInventory(t.Context(), dir); !errors.Is(err, ErrCheckout) {
		t.Fatal("lost checkout failure", err)
	}
}

func TestInventoryOverlapsAnchor(t *testing.T) {
	// Each read must arrive before any can return, including rev-parse.
	dir := inventoryFixture(t, `
: > "$kind.arrived"
attempt=0
while :; do
  set -- ./*.arrived
  [ "$#" -eq 5 ] && break
  [ "$attempt" -lt 100 ] || exit 1
  attempt=$((attempt + 1))
  sleep 0.02
done
`)
	if _, err := readInventory(t.Context(), dir); err != nil {
		t.Fatalf("all five Git reads must overlap: %v", err)
	}
}

func TestInventoryFraming(t *testing.T) {
	const indexEntry = "100644 0000000000000000000000000000000000000001 0\ttracked"
	for _, tc := range []struct {
		name, index, staged, untracked string
		wantErr                        error
	}{
		{name: "empty"},
		{name: "limits", index: strings.Repeat(indexEntry+"\x00", maxPaths-1),
			staged: strings.Repeat("M\x00tracked\x00", maxPaths), untracked: "untracked\x00"},
		{name: "unterminated index", index: indexEntry, wantErr: ErrArtifact},
		{name: "unterminated untracked at path limit", index: strings.Repeat(indexEntry+"\x00", maxPaths),
			untracked: "untracked", wantErr: ErrArtifact},
		{name: "unterminated staged", staged: "M\x00tracked", wantErr: ErrArtifact},
		{name: "unpaired staged status", staged: "M\x00", wantErr: ErrArtifact},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := inventoryFixture(t, "")
			for name, data := range map[string]string{"index": tc.index, "staged": tc.staged, "untracked": tc.untracked} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			files, err := readInventory(t.Context(), dir)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("readInventory error = %v, want %v", err, tc.wantErr)
			}
			if err == nil && (string(files.index) != tc.index || string(files.staged) != tc.staged || string(files.untracked) != tc.untracked) {
				t.Fatal("readInventory changed the inventory bytes")
			}
		})
	}
}

func inventoryFixture(t *testing.T, beforeOutput string) string {
	t.Helper()
	dir := t.TempDir()
	logs := filepath.Join(dir, "logs")
	if err := os.Mkdir(logs, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(logs, "HEAD"), []byte("fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
set -eu
cd "${0%/*}"
case " $* " in
  *" rev-parse --absolute-git-dir --symbolic-full-name HEAD "*) kind=anchor ;;
  *" ls-files -z --stage "*) kind=index ;;
  *" diff --cached --name-status -z "*) kind=staged ;;
  *" ls-files -z --others --exclude-standard "*) kind=untracked ;;
  *" ls-files -z --others --ignored "*) kind=ignored ;;
  *) exit 1 ;;
esac
` + beforeOutput + `
if [ "$kind" = anchor ]; then
  printf '%s\nrefs/heads/fixture\n' "$PWD"
elif [ -f "$kind" ]; then
  cat "$kind"
fi
`
	if err := os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}
