package cli_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/cli"
	"github.com/JFusco/project-lore/internal/webui"
)

func startUIClient(t *testing.T, args ...string) func(path, draft, decision string, want int) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	r, w := io.Pipe()
	done := make(chan int, 1)
	go func() {
		defer w.Close()
		done <- cli.Run(ctx, append([]string{"ui"}, args...), nil, w, io.Discard)
	}()
	client := http.Client{Transport: &http.Transport{}, Timeout: 5 * time.Second}
	t.Cleanup(func() {
		cancel()
		r.Close()
		client.CloseIdleConnections()
		if code := <-done; code != 0 {
			t.Errorf("ui exit %d", code)
		}
	})
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(strings.TrimSpace(line))
	if err != nil || u.Hostname() != "127.0.0.1" || u.Fragment == "" {
		t.Fatal("expected private loopback link")
	}
	key := u.Fragment
	u.Fragment = ""
	origin := "http://" + u.Host
	return func(path, draft, decision string, want int) []byte {
		t.Helper()
		method := http.MethodGet
		if decision != "" {
			method = http.MethodPost
		}
		req, err := http.NewRequestWithContext(ctx, method, origin+path, strings.NewReader(decision))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+key)
		if draft != "" {
			req.Header.Set("X-Lore-Draft", draft)
		}
		if decision != "" {
			req.Header.Set("Origin", origin)
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != want || strings.Contains(string(b), "DEMO_SECRET") {
			t.Fatalf("unsafe or unexpected response (HTTP %d)", res.StatusCode)
		}
		if want != 200 && len(b) > 0 {
			t.Fatal("denial returned content")
		}
		return b
	}
}

func startUI(t *testing.T, args ...string) func(int) webui.Page {
	t.Helper()
	client := startUIClient(t, args...)
	return func(want int) webui.Page {
		t.Helper()
		b := client("/api/recent", "", "", want)
		var p webui.Page
		if want == 200 {
			if err := json.Unmarshal(b, &p); err != nil {
				t.Fatal(err)
			}
		}
		return p
	}
}

func TestUITracksApprovedSessionsAndRevocation(t *testing.T) {
	input, err := os.ReadFile("testdata/codex.events")
	if err != nil {
		t.Fatal(err)
	}
	checkout(t)
	invoke(t, 1, nil, "ui")
	invoke(t, 2, nil, "ui", "--demo", "extra")
	invoke(t, 0, nil, "project", "approve")
	get := startUI(t)
	if len(get(200).Sessions) != 0 {
		t.Fatal("unexpected initial sessions")
	}
	watch(t, string(input))
	p := get(200)
	if p.Demo || len(p.Sessions) != 1 {
		t.Fatal("missing local session")
	}
	row := p.Sessions[0]
	if row.Client != "codex-cli" || row.Title != "" || row.Project != nil || len(row.Snapshot.Calls) != 1 || row.Status != "Nonzero exit" {
		t.Fatal("unexpected session summary", row.Status)
	}
	exit := row.Snapshot.Calls[0].Exit
	if exit == nil || *exit != 7 {
		t.Fatal("lost command exit")
	}
	invoke(t, 0, nil, "project", "forget", "--confirm")
	get(503)
}

func TestUIShowsFailedTurnWithUnresolvedCommand(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "project", "approve")
	get := startUI(t)
	watch(t, `{"type":"thread.started","thread_id":"failed-turn"}
{"type":"turn.started"}
{"type":"item.started","item":{"type":"command_execution","id":"sample","status":"in_progress"}}
{"type":"turn.failed"}
`)
	p := get(200)
	if len(p.Sessions) != 1 {
		t.Fatal("missing failed session")
	}
	s := p.Sessions[0]
	if s.Status != "Turn failed" || s.Tone != "bad" {
		t.Fatalf("unexpected session status %q (%s)", s.Status, s.Tone)
	}
	if s.Snapshot.UnresolvedCalls != 1 || len(s.Snapshot.Calls) != 1 {
		t.Fatal("failed turn lost its unresolved call")
	}
	if c := s.Snapshot.Calls[0]; c.Exit != nil || c.Response != "unknown" {
		t.Fatal("failed turn supplied an unobserved command outcome")
	}
}

func TestDemoKeepsPendingAndLateExitSeparate(t *testing.T) {
	checkout(t)
	p := startUI(t, "--demo")(200)
	var missing, late bool
	for _, s := range p.Sessions {
		for _, c := range s.Snapshot.Calls {
			if c.Check == "passed" && c.Turn == 1 && c.ID == 2 {
				missing = missing || (c.Exit == nil && s.Status == "Unresolved")
				late = late || (c.Exit != nil && *c.Exit == 1 && c.ExitedOn == 2 && s.Status == "Nonzero exit")
			}
		}
	}
	if !p.Demo || !missing || !late {
		t.Fatal("lost recovery evidence")
	}
	invoke(t, 1, nil, "project", "status")
}
