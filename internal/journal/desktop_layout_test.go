package journal

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/evidence"
)

func TestDesktopSourceNeedsNativeEdit(t *testing.T) {
	ctx := t.Context()
	reg, root := registry(t, dir(t)), fixtureRepo(t)
	q := Condition{Path: "sample.json", Goal: "Check the JSON layout."}
	must(t, os.WriteFile(filepath.Join(root, q.Path), []byte("[1]"), 0600))
	fixtureGit(t, root, "add", "--", q.Path)
	fixtureCommit(t, root, "fixture")
	c, err := reg.Enroll(ctx, root, Options{Capture: true})
	must(t, err)
	plan := RepairPlan{Client: "codex-desktop", Task: "source", Check: JSONLayout, Condition: q, Origin: "independent"}
	if _, err = c.PrepareRepair(ctx, plan); !errors.Is(err, ErrDenied) {
		t.Fatal("generic desktop plan accepted")
	}
	b := DesktopTurn{Session: "session", Turn: "turn", Call: "call"}
	if _, err = c.PrepareDesktopSource(ctx, "source", q, DesktopTurn{}); !errors.Is(err, ErrDenied) {
		t.Fatal("unbound source")
	}
	ticket, err := c.PrepareDesktopSource(ctx, "source", q, b)
	must(t, err)
	_, err = ticket.BeginLaunch(ctx)
	must(t, err)
	w := editFixture(t, ticket, "[\n  1\n]\n")
	if out, err := ticket.Verify(ctx, w); out != evidence.Inconclusive || !errors.Is(err, ErrCheck) {
		t.Error("unwitnessed repair credited", out, err)
	}
	if _, err = ticket.Verify(ctx, w); err == nil {
		t.Error("spent verification replayed")
	}
	if _, err = reg.Resolve(ctx, root); err == nil {
		t.Error("child access granted")
	}
}

func TestDesktopFileChangeProjection(t *testing.T) {
	b := DesktopTurn{Session: "root", Turn: "one", Call: "patch"}
	const raw = `{"method":"item/started","params":{"threadId":"root","turnId":"one","item":{"id":"patch","type":"fileChange","status":"inProgress","changes":[{"path":"sample.json","kind":{"type":"update"}}]}}}
{"method":"item/completed","params":{"threadId":"root","turnId":"one","item":{"id":"patch","type":"fileChange","status":"completed","changes":[{"path":"sample.json","kind":{"type":"update"}}]}}}
{"method":"turn/completed","params":{"threadId":"root","turn":{"id":"one","status":"completed","error":null}}}
`
	valid := func(stream string) bool { return b.witness([]byte(stream), "sample.json") }
	if !valid(raw) {
		t.Fatal("projection refused")
	}
	for _, pair := range [][2]string{
		{"root", "other"}, {"one", "other"}, {"patch", "other"}, {"sample.json", "sibling.json"},
		{"update", "add"}, {"inProgress", "completed"}, {"completed", "failed"},
		{`"threadId"`, `"threadId":"other","threadId"`},
		{`"error":null`, `"error":{}`}, {`"error":null`, `"error":null,"replay":true`},
	} {
		if valid(strings.Replace(raw, pair[0], pair[1], 1)) {
			t.Error("accepted conflicting notification", pair[0])
		}
	}
	if valid(raw+raw) || valid(`{"type":"thread.started","thread_id":"root"}`) {
		t.Error("accepted replay or CLI stream")
	}
}

func TestDesktopGrantBoundaries(t *testing.T) {
	reg, root := registry(t, dir(t)), fixtureRepo(t)
	q := Condition{Path: "sample.json", Goal: "Check the JSON layout."}
	must(t, os.WriteFile(filepath.Join(root, q.Path), []byte("[1]"), 0600))
	fixtureGit(t, root, "add", "--", q.Path)
	fixtureCommit(t, root, "fixture")
	ctx := t.Context()
	c, err := reg.Enroll(ctx, root, Options{Capture: true, Injection: true})
	must(t, err)
	b := DesktopTurn{Session: "session", Turn: "turn", Call: "call"}
	if _, err = c.PrepareDesktopSource(ctx, "source", q, b); !errors.Is(err, ErrDenied) {
		t.Fatal("source allowed injection")
	}
	c, err = reg.Enroll(ctx, root, Options{Capture: true, Injection: true, Handoff: true})
	must(t, err)
	body, d, err := c.DesktopLayout(ctx, b.Session, b.Turn, q, LayoutVersion{ID: 1, Revision: 1}, 1000)
	if body != "" || d.SessionID() != 0 || !errors.Is(err, ErrDenied) {
		t.Fatal("handoff grant allowed Desktop delivery")
	}
}
