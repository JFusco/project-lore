package capture

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/JFusco/project-lore/internal/journal"
)

// Read only the exact operator-attested native run. Never resolve a path
// supplied by a receipt or enumerate the account's other runs.
func readSeedReview(ctx context.Context, project, path string, b journal.SeedBatch) (journal.SeedInput, error) {
	var in journal.SeedInput
	home, err := user.Current()
	id := filepath.Base(path)
	if err != nil || !runID.MatchString(id) || path != filepath.Join(home.HomeDir, ".codex", "review-runs", id) || !b.Content {
		return in, journal.ErrSeed
	}
	return projectReview(ctx, project, path, b)
}

func projectReview(ctx context.Context, project, path string, b journal.SeedBatch) (journal.SeedInput, error) {
	var in journal.SeedInput
	id := filepath.Base(path)
	root, err := os.OpenRoot(path)
	if err != nil {
		return in, err
	}
	defer root.Close()
	info, err := root.Stat(".")
	if err != nil || !privateDir(info) {
		return in, journal.ErrSeed
	}
	type inventory struct {
		Head string `json:"git_head"`
	}
	var state struct {
		reviewState
		Base      string
		Inventory inventory
	}
	var original struct {
		Version   int `json:"schema_version"`
		Target    struct{ Base string }
		Inventory inventory
	}
	if readJSON(root, "state.json", 16<<20, &state) != nil || readJSON(root, "original.json", 16<<20, &original) != nil {
		return in, journal.ErrSeed
	}
	raw, err := hex.DecodeString(state.Base)
	revision := sha256.Sum256(raw)
	if err != nil || len(raw) != 20 && len(raw) != 32 || state.Version != 3 || original.Version != 3 || state.ID != id ||
		state.Status != "complete" || state.Project != project || "review-"+state.Mode != b.Source || state.Base != original.Target.Base ||
		state.Inventory.Head != state.Base || original.Inventory.Head != state.Inventory.Head ||
		hex.EncodeToString(revision[:]) != b.Revision {
		in.Excluded = 1
		return in, nil
	}
	calls, err := directory(root, "calls")
	if err != nil {
		return in, err
	}
	defer calls.Close()
	entries, err := listCalls(calls)
	if err != nil {
		return in, err
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	var previous string
	var bytes int64
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return in, err
		}
		name := entry.Name()
		match := attemptName.FindStringSubmatch(name)
		if match == nil || name[:3] == previous {
			return in, journal.ErrSeed
		}
		previous = name[:3]
		dir, err := directory(calls, name)
		if err != nil {
			return in, err
		}
		err = readSeedCall(dir, state.reviewState, name, match[2], b, &in, &bytes)
		dir.Close()
		if err != nil {
			return in, err
		}
	}
	// Pin exactly the visible projection, including order and missing sides.
	data, err := json.Marshal(in)
	if err != nil {
		return in, err
	}
	in.Digest = sha256.Sum256(data)
	return in, nil
}

func readSeedCall(dir *os.Root, run reviewState, name, stage string, b journal.SeedBatch, in *journal.SeedInput, used *int64) error {
	var launch struct{ PID int }
	if err := readJSON(dir, "started.json", 1024, &launch); err != nil || launch.PID < 1 {
		in.Excluded++
		return nil
	}
	info, err := dir.Lstat("started.json")
	if err != nil {
		return err
	}
	at := info.ModTime().UnixMilli()
	if !inWindow(at, b) {
		in.Excluded++
		return nil
	}
	if len(in.Rows) >= 64 {
		in.Oversized++
		return nil
	}
	// Count only the selected wire files and the provider's visible result.
	var agent struct{ Provider string }
	if err := readJSON(dir, "agent.json", 4096, &agent); err != nil {
		return err
	}
	reply := "last-message.json"
	if agent.Provider == "claude" {
		reply = "stdout.log"
	}
	var size int64
	for _, file := range []string{"stdin.txt", reply} {
		meta, err := dir.Lstat(file)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		size += meta.Size()
		if meta.Size() > 4<<20 || file == "stdin.txt" && meta.Size() > 1<<20 || *used+size > 16<<20 {
			in.Oversized++
			return nil
		}
	}
	*used += size
	d, err := request(dir, run, stage)
	if err != nil {
		return err
	}
	a := call{dispatch: d.Dispatch, transport: d.transport}
	result, err := a.reply(dir)
	var typeError *json.UnmarshalTypeError
	if errors.Is(err, os.ErrNotExist) {
		result = side{kind: "structured"}
	} else if err != nil && !jsonSyntaxError(err) && !errors.As(err, &typeError) {
		return err
	}
	if result.kind == "" {
		result.kind = "structured"
	}
	ordinal, _ := strconv.Atoi(name[:3])
	if ordinal < 1 {
		return journal.ErrSeed
	}
	in.Rows = append(in.Rows, journal.SeedRow{Dispatch: d.Dispatch, Native: run.ID, Call: name,
		Turn: int64(ordinal), At: at,
		Request: journal.SeedSide{Kind: d.kind, Model: d.model, Text: d.text},
		Reply:   journal.SeedSide{Kind: result.kind, Model: result.model, Text: result.text}})
	in.Bytes += int(size)
	return nil
}
