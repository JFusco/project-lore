// Package delivery handles one isolated CLI launch. It has no global hook,
// history reader, consent command or model-facing evidence endpoint.
package delivery

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

// Route is a preapproved task phrase with a checkout-local set of checks.
// Only policy supplies file names and expected values. A handoff selector
// names an area of work, never the task, generation or sender.
type Route struct {
	Phrase string
	Intent journal.Intent
}

// Launch is witnessed independently of hook input. The operator supplies
// the original request and a dedicated, synchronous callback channel for
// one new root with delegation disabled. Ordinary callbacks cannot attest
// either fact. Never infer these fields from stdin or a client reply.
type Launch struct {
	Client, Root, Prompt string
	IsolatedRoot         bool
	// Current CLI hosts can elevate arbitrary context to instructions.
	// Only a synthetic test launch may inline a controlled fixture.
	SyntheticFixture bool
	Layout           *LayoutChannel
	Policy           journal.EnvelopePolicy
}

type Root struct {
	mu             sync.Mutex
	closed         atomic.Bool
	actionBoundary atomic.Bool
	client, root   string
	expected       [32]byte
	intent         journal.Intent
	policy         journal.EnvelopePolicy
	layout         *journal.LayoutVersion
	receiver       *journal.Receiver
	session        [32]byte
	receipt        journal.Delivery
}

func phrase(v string) string {
	return strings.TrimSuffix(strings.TrimSpace(v), ".")
}

// Match a whole request only. A mention, substring, quoted instruction,
// negation or ambiguous registration must never select a lesson.
func match(prompt string, routes []Route) (journal.Intent, error) {
	var found *journal.Intent
	for _, route := range routes {
		if phrase(route.Phrase) == "" || len(route.Phrase) > 4096 {
			return journal.Intent{}, journal.ErrDenied
		}
		if phrase(route.Phrase) != phrase(prompt) {
			continue
		}
		if found != nil || len(route.Intent.Rules) > 8 {
			return journal.Intent{}, journal.ErrDenied
		}
		item := route.Intent
		item.Rules = append([]journal.PromptRule(nil), item.Rules...)
		if item.Resume != nil {
			p := *item.Resume
			item.Resume = &p
		}
		found = &item
	}
	if found != nil {
		return *found, nil
	}
	// Built-in continuation needs no registered phrase or task selection.
	words := strings.Fields(strings.ToLower(phrase(prompt)))
	if len(words) == 3 && (words[0] == "resume" || words[0] == "continue") {
		p := journal.Progress{Goal: words[1], Focus: words[2]}
		if p.Valid() {
			return journal.Intent{Resume: &p}, nil
		}
	}
	return journal.Intent{}, nil
}

const maxHook = 1 << 20

func native(f stream.Fields, root string) string {
	if f.Bounded("cwd", 4096) != root || f["agent_id"] != nil || f["agent_type"] != nil || f["parent_tool_use_id"] != nil || f["tool_use_id"] != nil || f["isReplay"] != nil {
		return ""
	}
	return f.Bounded("session_id", 256)
}

// Start accepts only the original SessionStart. A resume never allocates
// another attempt. The actual prompt is compared in memory and discarded.
func Start(ctx context.Context, c journal.Checkout, l Launch, routes []Route, raw []byte) (*Root, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if !l.IsolatedRoot || l.Root == "" || len(raw) > maxHook || len(routes) > 128 || len(l.Prompt) > 4096 || !utf8.ValidString(l.Prompt) || phrase(l.Prompt) == "" {
		return nil, journal.ErrDenied
	}
	f := stream.Object(raw)
	id := native(f, l.Root)
	if id == "" || f.Text("hook_event_name") != "SessionStart" || f.Text("source") != "startup" || f["prompt"] != nil {
		return nil, journal.ErrDenied
	}
	if !l.SyntheticFixture {
		l.Policy.Inline = false
	}
	intent, err := match(l.Prompt, routes)
	if err != nil {
		return nil, err
	}
	var layout *journal.LayoutVersion
	if l.Layout != nil {
		if l.SyntheticFixture || !original(f, id, "") || !l.Layout.ready(intent) || l.Policy.Limit <= 0 {
			return nil, journal.ErrDenied
		}
		v := l.Layout.Version
		layout = &v
	}
	if err = c.AuthorizeCapture(ctx, l.Root, false); err != nil {
		return nil, err
	}
	r, err := c.StartReceiver(ctx, l.Client, id)
	if err != nil {
		return nil, err
	}
	return &Root{layout: layout, client: l.Client, root: l.Root, expected: sha256.Sum256([]byte(l.Prompt)), intent: intent, policy: l.Policy, receiver: r, session: sha256.Sum256([]byte(id))}, nil
}

// CloseWindow is also called at the first tool boundary, timeout, Stop or
// loss of the ordered channel. There is no asynchronous output queue.
func (r *Root) CloseWindow() { r.actionBoundary.Store(true); r.closed.Store(true) }

// Hook returns a single synchronous reply or silence. Forward errors as
// silence to the client and keep diagnostics in the trusted controller.
func (r *Root) Hook(ctx context.Context, raw []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if len(raw) > maxHook {
		r.CloseWindow()
		return nil, journal.ErrDenied
	}
	f := stream.Object(raw)
	name := f.Text("hook_event_name")
	if name != "SessionStart" && name != "UserPromptSubmit" {
		r.CloseWindow()
		return nil, nil
	}
	if !r.mu.TryLock() {
		r.CloseWindow()
		return nil, journal.ErrDenied
	}
	defer r.mu.Unlock()
	id := native(f, r.root)
	if id == "" || sha256.Sum256([]byte(id)) != r.session {
		r.CloseWindow()
		return nil, journal.ErrDenied
	}
	turn, other := "turn_id", "prompt_id"
	if r.client == "claude-code" {
		turn, other = other, turn
	}
	if name == "UserPromptSubmit" && (f["source"] != nil || f[other] != nil || f.Bounded(turn, 256) == "" || f.Bounded("prompt", 4096) == "") {
		r.CloseWindow()
		return nil, journal.ErrDenied
	}
	if r.layout != nil && (name != "UserPromptSubmit" || !original(f, id, turn)) {
		r.CloseWindow()
		return nil, journal.ErrDenied
	}
	var text string
	var err error
	if name == "SessionStart" || r.receipt.SessionID() != 0 {
		r.CloseWindow()
		if name == "SessionStart" && f.Text("source") != "compact" && f.Text("source") != "resume" {
			return nil, journal.ErrDenied
		}
		text, err = r.receipt.Recheck(ctx, id)
	} else {
		if r.closed.Load() {
			return nil, journal.ErrDenied
		}
		defer func() {
			if r.receipt.SessionID() == 0 {
				r.CloseWindow()
			}
		}()
		prompt := f.Bounded("prompt", 4096)
		if sha256.Sum256([]byte(prompt)) != r.expected {
			return nil, journal.ErrDenied
		}
		if r.layout != nil {
			text, r.receipt, err = r.receiver.FirstLayout(ctx, f.Bounded(turn, 256), r.intent.Rules[0], *r.layout, r.policy.Limit)
		} else {
			text, r.receipt, err = r.receiver.First(ctx, f.Bounded(turn, 256), r.intent, r.policy)
		}
		if r.closed.Load() {
			return nil, journal.ErrStale
		}
	}
	if err != nil || text == "" {
		return nil, err
	}
	if ctx.Err() != nil || len(text) > min(1152, r.policy.Limit) {
		return nil, journal.ErrStale
	}
	reply, err := json.Marshal(map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": name, "additionalContext": text}})
	if ctx.Err() != nil || (r.layout != nil && r.closed.Load()) {
		r.CloseWindow()
		return nil, journal.ErrStale
	}
	return reply, err
}

// Confirm is for the independent request observer only. The operator
// must fence tool dispatch until it observes this first request.
func (r *Root) Confirm(ctx context.Context, p journal.FirstRequest) error {
	if !r.mu.TryLock() {
		r.CloseWindow()
		return journal.ErrDenied
	}
	defer r.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if r.closed.Swap(true) || p.PromptDigest != r.expected {
		return journal.ErrDenied
	}
	return r.receipt.Confirm(ctx, p)
}

// PrepareOutcome reserves the sole measured action on a confirmed root.
// Call from the ordered transport before releasing any client tool.
func (r *Root) PrepareOutcome(ctx context.Context, task string) (journal.Repair, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.closed.Load() || r.actionBoundary.Swap(true) {
		return journal.Repair{}, journal.ErrDenied
	}
	return r.receipt.PrepareOutcome(ctx, task)
}
