package capture

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/journal"
)

func TestSeedExports(t *testing.T) {
	ctx := t.Context()
	now := time.Now()
	b := journal.SeedBatch{SeedSelection: journal.SeedSelection{SeedScope: journal.SeedScope{Checkout: "fixture", Revision: "revision"}, Content: true, Days: 1}, Until: now.UnixMilli()}
	for _, client := range []string{"codex-cli", "claude-code", "other-cli"} {
		b.Source = client
		valid := exchangeRecord{SeedScope: b.SeedScope, Client: client, Session: "example", Turn: 1, At: now.Add(-time.Minute), Prompt: "Test", Answer: "Declined", Output: "refusal"}
		old, large, bad, mixed := valid, valid, valid, valid
		old.At = now.Add(-48 * time.Hour)
		large.Prompt = strings.Repeat("X", 65537)
		bad.Output = "reasoning"
		mixed.Checkout = "other"
		encode := func(records ...exchangeRecord) []byte {
			data, err := json.Marshal(map[string]any{"version": 1, "checkout": b.Checkout, "revision": b.Revision, "source": client, "records": records})
			must(t, err)
			return data
		}
		in, err := readExport(ctx, b, encode(old, valid, large, bad))
		must(t, err)
		if in.Excluded != 1 || in.Unsupported != 1 || in.Oversized != 1 || len(in.Rows) != 1 || in.Rows[0].Reply.Kind != "refusal" {
			t.Fatal("incorrect preview", client)
		}
		in, err = readExport(ctx, b, encode(valid, mixed))
		must(t, err)
		if len(in.Rows) != 0 || in.Excluded != 2 {
			t.Fatal("project mixing")
		}
		raw := string(encode(valid))
		for _, invalid := range []string{"{", raw + raw, strings.Replace(raw, `"version":1`, `"version":2`, 1), strings.Replace(raw, `"client":`, `"client":"foreign","client":`, 1), strings.Replace(raw, `"client":`, `"thinking":"x","client":`, 1)} {
			if _, err := readExport(ctx, b, []byte(invalid)); err == nil {
				t.Fatal("malformed input accepted")
			}
		}
		b.Content = false
		if _, err := readExport(ctx, b, encode(valid)); err == nil {
			t.Fatal("unexpected text in metadata export")
		}
		valid.Prompt, valid.Answer = "", ""
		in, err = readExport(ctx, b, encode(valid))
		must(t, err)
		if len(in.Rows) != 1 {
			t.Fatal("lost metadata")
		}
		b.Content = true
	}
	b.Source = "codex-desktop"
	in, err := SeedReader("unused", "does-not-exist")(ctx, b)
	must(t, err)
	if in.Unsupported != 1 || len(in.Rows) > 0 {
		t.Fatal("unsupported source opened")
	}
}

func TestSeedReviewSources(t *testing.T) {
	ctx := t.Context()
	fileSize := func(dir, name string) int {
		t.Helper()
		info, err := os.Stat(filepath.Join(dir, name))
		must(t, err)
		return int(info.Size())
	}
	for _, tc := range []struct {
		mode, call, provider string
		ref                  bool
	}{{"plan", "001-research", "codex", false}, {"implementation", "002-review", "claude", true}} {
		root := private(t)
		p := filepath.Join(private(t), fixtureRun)
		must(t, os.MkdirAll(filepath.Join(p, "calls"), 0700))
		base := strings.Repeat("00", 20)
		b := journal.SeedBatch{SeedSelection: journal.SeedSelection{Source: "review-" + tc.mode, Days: 30, Content: true, SeedScope: journal.SeedScope{Revision: fmt.Sprintf("%x", sha256.Sum256(make([]byte, 20)))}}}
		run := map[string]any{"schema_version": 3, "project": root, "run_id": fixtureRun, "mode": tc.mode, "status": "complete", "base": base, "inventory": map[string]any{"git_head": base}}
		write(t, p, "state.json", run)
		originalInventory := map[string]any{"git_head": base}
		original := map[string]any{"schema_version": 3, "target": map[string]any{"base": base}, "inventory": originalInventory}
		write(t, p, "original.json", original)
		d, id := fakeCall(t, p, tc.call, tc.provider, tc.ref)
		if !tc.ref {
			wire, err := os.ReadFile(filepath.Join(d, "stdin.txt"))
			must(t, err)
			wire = []byte(strings.Replace(string(wire), "private-source", strings.Repeat("private-source ", 16384), 1))
			write(t, d, "stdin.txt", wire)
			write(t, d, "input-transport.json", transport{Kind: "inline", Identity: id, Size: len(wire), Digest: fmt.Sprintf("%x", sha256.Sum256(wire))})
		}
		dispatchBytes := fileSize(d, "stdin.txt")
		write(t, d, "process.json", map[string]any{"exit_code": 0})
		b.Until = time.Now().Add(time.Minute).UnixMilli()
		in, err := projectReview(ctx, root, p, b)
		must(t, err)
		if len(in.Rows) != 1 || in.Rows[0].Reply.Text != "" {
			t.Fatal("exit became a reply")
		}
		if in.Bytes != dispatchBytes {
			t.Fatalf("missing reply byte estimate = %d, want %d", in.Bytes, dispatchBytes)
		}
		result := result{identity: id, Summary: "Visible summary."}
		replyFile := "last-message.json"
		if tc.provider == "claude" {
			replyFile = "stdout.log"
			write(t, d, replyFile, map[string]any{"subtype": "success", "modelUsage": map[string]any{"claude-opus-5-6": 1}, "structured_output": result})
		} else {
			write(t, d, replyFile, result)
		}
		done, err := projectReview(ctx, root, p, b)
		must(t, err)
		r := done.Rows[0]
		if in.Digest == done.Digest || r.Reply.Text != result.Summary || r.Workflow != b.Source ||
			(r.Request.Kind == "reference") != tc.ref || strings.Contains(r.Request.Text, "private-") || r.Request.Text == "" {
			t.Fatal("wrong dispatch or response")
		}
		wireBytes := dispatchBytes + fileSize(d, replyFile)
		if done.Bytes != wireBytes {
			t.Fatalf("completed byte estimate = %d, want %d", done.Bytes, wireBytes)
		}
		_, stage, _ := strings.Cut(tc.call, "-")
		broken, _ := fakeCall(t, p, "003-"+stage, tc.provider, tc.ref)
		oversized, _ := fakeCall(t, p, "004-"+stage, tc.provider, tc.ref)
		must(t, os.Truncate(filepath.Join(oversized, "stdin.txt"), (1<<20)+1))
		excluded, _ := fakeCall(t, p, "005-"+stage, tc.provider, tc.ref)
		old := time.UnixMilli(b.Until).Add(-31 * 24 * time.Hour)
		must(t, os.Chtimes(filepath.Join(excluded, "started.json"), old, old))
		for _, malformed := range []string{`{"summary":`, `[]`} {
			write(t, broken, replyFile, []byte(malformed))
			mixed, err := projectReview(ctx, root, p, b)
			must(t, err)
			if len(mixed.Rows) != 2 || mixed.Rows[0].Reply != r.Reply || mixed.Rows[1].Reply != (journal.SeedSide{Kind: "unsupported"}) {
				t.Fatal("malformed reply affected the completed exchanges")
			}
			want := wireBytes + fileSize(broken, "stdin.txt") + len(malformed)
			if mixed.Bytes != want || mixed.Oversized != 1 || mixed.Excluded != 1 {
				t.Fatalf("wrong byte estimate or exclusion counts: %+v, want %d bytes", mixed.SeedCounts, want)
			}
		}
		unsafe := filepath.Join(broken, replyFile)
		must(t, os.Remove(unsafe))
		must(t, os.Symlink(filepath.Join(d, replyFile), unsafe))
		if _, err := projectReview(ctx, root, p, b); !errors.Is(err, errReceipt) {
			t.Fatal("unsafe reply was not rejected", err)
		}
		originalInventory["git_head"] = strings.Repeat("ab", 20)
		write(t, p, "original.json", original)
		rejected, err := projectReview(ctx, root, p, b)
		must(t, err)
		if len(rejected.Rows) != 0 || rejected.Excluded != 1 {
			t.Fatal("accepted contradictory original HEAD", tc.mode)
		}
		originalInventory["git_head"] = base
		write(t, p, "original.json", original)
		if _, err := SeedReader(root, p)(ctx, b); !errors.Is(err, journal.ErrSeed) {
			t.Fatal("copied directory accepted")
		}
		for _, wrong := range []string{"project", "base", "run_id", "mode"} {
			save := run[wrong]
			run[wrong] = "unrelated"
			write(t, p, "state.json", run)
			rejected, err := projectReview(ctx, root, p, b)
			must(t, err)
			if len(rejected.Rows) != 0 || rejected.Excluded != 1 {
				t.Fatal("accepted wrong", wrong)
			}
			run[wrong] = save
		}
	}
}
