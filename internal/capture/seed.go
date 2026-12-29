package capture

import (
	"context"
	"crypto/sha256"
	"encoding/json/jsontext"
	"encoding/json/v2"

	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/JFusco/project-lore/internal/journal"
)

// A trusted operator exports one client from one physical checkout and
// revision. Repeat the scope per turn so concatenated projects fail closed.
type export struct {
	Version int    `json:"version"`
	Source  string `json:"source"`
	journal.SeedScope
	Records []jsontext.Value `json:"records"`
}

type exchangeRecord struct {
	journal.SeedScope
	Client    string    `json:"client"`
	Session   string    `json:"session"`
	Turn      int64     `json:"turn"`
	At        time.Time `json:"at"`
	Requested string    `json:"requested"`
	Observed  string    `json:"observed"`
	Prompt    string    `json:"prompt"`
	Answer    string    `json:"answer"`
	Input     string    `json:"input"`
	Output    string    `json:"output"`
}

func decodeSeed(data []byte, dst any) bool {
	return json.Unmarshal(data, dst, json.RejectUnknownMembers(true)) == nil
}

func SeedReader(project, path string) journal.SeedReader {
	return func(ctx context.Context, b journal.SeedBatch) (journal.SeedInput, error) {
		var in journal.SeedInput
		if b.Source == "codex-desktop" {
			in.Unsupported = 1
			return in, nil
		}
		clean, err := filepath.EvalSymlinks(path)
		if err != nil || clean != path || !filepath.IsAbs(path) {
			return in, journal.ErrSeed
		}
		if rel, err := filepath.Rel(project, path); err != nil || filepath.IsLocal(rel) {
			return in, journal.ErrSeed
		}
		if strings.HasPrefix(b.Source, "review-") {
			return readSeedReview(ctx, project, path, b)
		}
		dir, err := os.OpenRoot(filepath.Dir(path))
		if err != nil {
			return in, err
		}
		defer dir.Close()
		info, err := dir.Stat(".")
		if err != nil || !privateDir(info) {
			return in, journal.ErrSeed
		}
		name := filepath.Base(path)
		meta, err := dir.Lstat(name)
		if err != nil {
			return in, err
		}
		if meta.Size() > 4<<20 {
			in.Oversized = 1
			return in, nil
		}
		raw, err := readFile(dir, name, 4<<20)
		if err != nil {
			return in, err
		}
		return readExport(ctx, b, raw)
	}
}

func inWindow(at int64, b journal.SeedBatch) bool {
	return at <= b.Until && at > b.Until-int64(b.Days)*86400000
}

func readExport(ctx context.Context, b journal.SeedBatch, raw []byte) (journal.SeedInput, error) {
	var data export
	in := journal.SeedInput{Digest: sha256.Sum256(raw)}
	if !decodeSeed(raw, &data) || data.Version != 1 || data.Records == nil {
		return in, journal.ErrSeed
	}
	if data.SeedScope != b.SeedScope || data.Source != b.Source {
		in.Excluded = len(data.Records)
		return in, nil
	}
	for _, line := range data.Records {
		if err := ctx.Err(); err != nil {
			return in, err
		}
		var r exchangeRecord
		if !decodeSeed(line, &r) {
			return in, journal.ErrSeed
		}
		if r.SeedScope != b.SeedScope || r.Client != b.Source {
			// A mixed or ambiguous file is never partially attributed.
			return journal.SeedInput{Digest: in.Digest, SeedCounts: journal.SeedCounts{Excluded: len(data.Records)}}, nil
		}
		if len(line) > 64<<10 {
			in.Oversized++
			continue
		}
		if r.Session == "" || len(r.Session) > 256 || r.Turn < 1 || r.Turn > 1<<31 || !inWindow(r.At.UnixMilli(), b) {
			in.Excluded++
			continue
		}
		if r.Input == "" {
			r.Input = "prompt"
		}
		if r.Output == "" {
			r.Output = "answer"
		}
		switch r.Input {
		case "prompt", "partial", "redacted", "reference":
		default:
			in.Unsupported++
			continue
		}
		switch r.Output {
		case "answer", "partial", "redacted", "refusal", "structured":
		default:
			in.Unsupported++
			continue
		}
		if len(in.Rows) >= 64 {
			in.Oversized++
			continue
		}
		row := journal.SeedRow{Dispatch: journal.Dispatch{Client: b.Source, Workflow: "conversation", Role: "assistant", Stage: "conversation", Origin: "unknown"},
			Native: r.Session, Turn: r.Turn, At: r.At.UnixMilli(), Request: journal.SeedSide{Kind: r.Input, Model: r.Requested, Text: r.Prompt}, Reply: journal.SeedSide{Kind: r.Output, Model: r.Observed, Text: r.Answer}}
		if !b.Content && (r.Prompt != "" || r.Answer != "") {
			return in, journal.ErrSeed
		}
		in.Rows = append(in.Rows, row)
		in.Bytes += len(line)
	}
	return in, nil
}
