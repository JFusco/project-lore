package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/journal"
)

func TestSeedSelectedExport(t *testing.T) {
	home := checkout(t)
	invoke(t, 0, nil, "seed", "--help")
	var key struct{ Result journal.SeedScope }
	requireOK(t, json.Unmarshal([]byte(invoke(t, 0, nil, "seed", "scope", "--json")), &key))
	folder, err := filepath.EvalSymlinks(home)
	requireOK(t, err)
	requireOK(t, os.Chmod(folder, 0700))
	file := filepath.Join(folder, "selected")
	scope := key.Result
	row := map[string]any{"checkout": scope.Checkout, "revision": scope.Revision, "session": "fixture-one", "turn": 1, "client": "codex-cli", "at": time.Now().Add(-time.Hour), "prompt": "How many?", "answer": "Four."}
	export := map[string]any{"version": 1, "source": "codex-cli", "checkout": scope.Checkout, "revision": scope.Revision, "records": []any{row}}
	save := func() {
		body, err := json.Marshal(export)
		requireOK(t, err)
		requireOK(t, os.WriteFile(file, body, 0600))
	}
	save()
	args := []string{"seed", "preview", "--source", "codex-cli", "--file", file, "--checkout", scope.Checkout, "--revision", scope.Revision, "--json"}
	invoke(t, 2, nil, args...)
	args = append(args, "--authorize", "--content")
	invoke(t, 1, nil, args...)
	invoke(t, 0, nil, "enrollment", "enable", "--capture", "--confirm")
	invoke(t, 1, nil, args...)
	invoke(t, 0, nil, "enrollment", "enable", "--capture", "--conversations", "--confirm")
	for _, revision := range []string{strings.Repeat("AB", 32), strings.Repeat("aB", 32)} {
		export["revision"], row["revision"] = revision, revision
		save()
		invoke(t, 2, nil, append(args, "--revision", revision)...)
	}
	if !strings.Contains(invoke(t, 0, nil, "seed", "list", "--json"), `"result":[]`) {
		t.Fatal("noncanonical revision created a batch")
	}
	export["revision"], row["revision"] = scope.Revision, scope.Revision
	save()
	invoke(t, 2, nil, append(args, "--days", "31")...)
	link := filepath.Join(folder, "link")
	requireOK(t, os.Symlink(file, link))
	invoke(t, 2, nil, append(args, "--file", link)...)
	var p struct {
		Version int
		Result  journal.SeedBatch
	}
	preview := invoke(t, 0, nil, args...)
	requireOK(t, json.Unmarshal([]byte(preview), &p))
	if p.Version != 1 || p.Result.Eligible != 1 || p.Result.Cursor != 0 || strings.Contains(preview, "How many?") {
		t.Fatal(preview)
	}
	id := strconv.FormatInt(p.Result.ID, 10)
	commit := []string{"seed", "import", "--batch", id, "--file", file, "--json"}
	invoke(t, 2, nil, commit...)
	commit = append(commit, "--confirm")
	row["answer"] = "Changed"
	save()
	invoke(t, 2, nil, commit...)
	if !strings.Contains(invoke(t, 0, nil, "seed", "list", "--json"), `"cursor":0`) {
		t.Fatal("rotation advanced cursor")
	}
	row["answer"] = "Four."
	save()
	if !strings.Contains(invoke(t, 0, nil, commit...), `"added":1`) {
		t.Fatal("missing record")
	}
	requireOK(t, json.Unmarshal([]byte(invoke(t, 0, nil, args...)), &p))
	repeat := strconv.FormatInt(p.Result.ID, 10)
	if !strings.Contains(invoke(t, 0, nil, "seed", "import", "--batch", repeat, "--file", file, "--confirm", "--json"), `"added":0`) {
		t.Fatal("repeated canonical import added a duplicate")
	}
	invoke(t, 0, nil, "seed", "forget", "--batch", repeat, "--confirm")
	invoke(t, 2, nil, "seed", "forget", "--batch", id)
	invoke(t, 0, nil, "seed", "forget", "--batch", id, "--confirm")
	invoke(t, 1, nil, commit...)
	if !strings.Contains(invoke(t, 0, nil, "seed", "list", "--json"), `"result":[]`) {
		t.Fatal("batch survived removal")
	}
	invoke(t, 0, nil, args...)
	invoke(t, 0, nil, "enrollment", "pause")
	invoke(t, 1, nil, args...)
}
