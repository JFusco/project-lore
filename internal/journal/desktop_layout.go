package journal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"

	"github.com/JFusco/project-lore/internal/stream"
)

// DesktopTurn binds the observed first request to the operator's single
// pending patch. Never accept this capability from an HTTP handler's caller.
type DesktopTurn struct {
	Session, Turn, Call string
}

func (b DesktopTurn) valid(c Checkout, p RepairPlan, a *applicationPlan) bool {
	if p.Client != "codex-desktop" || !validKey(p.Task) || p.Check != JSONLayout ||
		!p.Condition.Valid() || p.Condition.Prerequisite != "" || p.Condition.Path != "sample.json" || p.Condition.Expected != "" ||
		!validKey(b.Session) || !validKey(b.Turn) || !validKey(b.Call) {
		return false
	}
	if a == nil {
		return p.Origin == "independent" && c.options == (Options{Capture: true})
	}
	d := a.pinned
	return d != nil && p.Origin == "exposed" && c.options == (Options{Capture: true, Injection: true}) &&
		d.native == sha256.Sum256([]byte(b.Session)) && d.turn == sha256.Sum256([]byte(b.Turn))
}

// PrepareDesktopSource is exclusive to the supervised layout exercise.
// Generic repairs, first prompts and resume remain closed to Desktop.
func (c Checkout) PrepareDesktopSource(ctx context.Context, task string, q Condition, b DesktopTurn) (Repair, error) {
	p := RepairPlan{Client: "codex-desktop", Task: task, Condition: q, Check: JSONLayout, Origin: "independent"}
	return c.prepareRepair(ctx, p, nil, &b)
}

// DesktopLayout exposes no receiver or general route. Only the exact
// supervised version for this sample may cross the boundary.
func (c Checkout) DesktopLayout(ctx context.Context, native, turn string, q Condition, v LayoutVersion, limit int) (string, Delivery, error) {
	if c.options != (Options{Capture: true, Injection: true}) || v.ID <= 0 || v.Revision != 1 || q.Path != "sample.json" || q.Expected != "" || q.Prerequisite != "" || !q.Valid() {
		return "", Delivery{}, ErrDenied
	}
	r, err := c.startReceiver(ctx, "codex-desktop", native)
	if err != nil {
		return "", Delivery{}, err
	}
	return r.FirstLayout(ctx, turn, PromptRule{Check: JSONLayout, Condition: q}, v, limit)
}

func (d Delivery) PrepareDesktopOutcome(ctx context.Context, task string, b DesktopTurn) (Repair, error) {
	return d.prepareOutcome(ctx, task, &b)
}

// Check the operator's bounded projection of the native file-change and
// terminal notifications. No exec-json, callbacks or assistant text. The
// operator must reject unrepresented actions and incomplete observations.
func (b DesktopTurn) witness(raw []byte, path string) bool {
	if len(raw) == 0 || len(raw) > 64<<10 {
		return false
	}
	lines := bytes.Split(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n"))
	if len(lines) != 3 {
		return false
	}
	for i, method := range []string{"item/started", "item/completed", "turn/completed"} {
		f := stream.Object(lines[i])
		p := stream.Object(f["params"])
		if len(f) != 2 || f.Text("method") != method || p.Bounded("threadId", 256) != b.Session {
			return false
		}
		if i == 2 {
			turn := stream.Object(p["turn"])
			return len(p) == 2 && len(turn) == 3 && turn.Bounded("id", 256) == b.Turn &&
				turn.Text("status") == "completed" && string(turn["error"]) == "null"
		}
		item := stream.Object(p["item"])
		var changes []json.RawMessage
		if len(p) != 3 || p.Bounded("turnId", 256) != b.Turn || len(item) != 4 ||
			item.Text("type") != "fileChange" || item.Bounded("id", 256) != b.Call ||
			item.Text("status") != [2]string{"inProgress", "completed"}[i] ||
			json.Unmarshal(item["changes"], &changes) != nil || len(changes) != 1 {
			return false
		}
		change := stream.Object(changes[0])
		kind := stream.Object(change["kind"])
		if len(change) != 2 || change.Bounded("path", 4096) != path || len(kind) != 1 || kind.Text("type") != "update" {
			return false
		}
	}
	return false
}
