package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JFusco/project-lore/internal/health"
)

func TestPrintHealthFreshness(t *testing.T) {
	observed := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	checked := observed.Add(time.Minute)
	report := health.Report{
		Version: 1,
		Next:    checked.Add(time.Minute),
		Providers: []health.Provider{
			{
				Name: "OpenAI", Freshness: "stale", URL: "https://status.openai.com",
				Checked: checked, Observed: &observed, Error: "HTTP 503",
				Services: []health.Service{{Name: "Codex API", Status: "partial_outage"}},
			},
			{
				Name: "Anthropic", Freshness: "unavailable", URL: "https://status.claude.com",
				Checked: checked, Error: "Connection failed",
			},
		},
	}
	var out bytes.Buffer
	if err := printHealth(&out, report, false); err != nil {
		t.Fatal(err)
	}
	stale, unavailable, found := strings.Cut(out.String(), "Anthropic  ")
	if !found || !strings.Contains(stale, "Stale (HTTP 503), last successful check 2026-12-28T12:00:00Z") ||
		!strings.Contains(stale, "Codex API  partial outage (stale)\n") {
		t.Fatalf("missing stale observation or service in %q", out.String())
	}
	_, rows, _ := strings.Cut(unavailable, "\n")
	if rows != "  Unavailable (Connection failed)\n" {
		t.Fatalf("unexpected unavailable provider rows %q", rows)
	}

	out.Reset()
	if err := printHealth(&out, report, true); err != nil {
		t.Fatal(err)
	}
	const wantJSON = `{
		"version": 1, "next_check": "2026-12-28T12:02:00Z",
		"providers": [
			{"name": "OpenAI", "freshness": "stale", "url": "https://status.openai.com",
			 "checked_at": "2026-12-28T12:01:00Z", "observed_at": "2026-12-28T12:00:00Z",
			 "services": [{"name": "Codex API", "status": "partial_outage"}], "error": "HTTP 503"},
			{"name": "Anthropic", "freshness": "unavailable", "url": "https://status.claude.com",
			 "checked_at": "2026-12-28T12:01:00Z", "error": "Connection failed"}
		]
	}`
	var got, want any
	if err := json.Unmarshal([]byte(wantJSON), &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected health JSON %s (decode error: %v)", out.Bytes(), err)
	}
}

type unavailableHealthTransport struct{}

func (unavailableHealthTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusServiceUnavailable, Body: http.NoBody}, nil
}

type healthOutputFunc func([]byte) (int, error)

func (f healthOutputFunc) Write(p []byte) (int, error) { return f(p) }

func TestHealthOutputFailure(t *testing.T) {
	transport := http.DefaultTransport
	http.DefaultTransport = unavailableHealthTransport{}
	t.Cleanup(func() { http.DefaultTransport = transport })

	for _, tc := range []struct {
		name   string
		args   []string
		cancel bool
		want   string
	}{
		{"text", []string{"health"}, false, "could not write health report\n"},
		{"JSON", []string{"health", "--json"}, false, "could not write health report\n"},
		{"interrupted", []string{"health"}, true, "Interrupted.\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			wrote := false
			out := healthOutputFunc(func([]byte) (int, error) {
				wrote = true
				if tc.cancel {
					cancel()
				}
				return 0, errors.New("PRIVATE_WRITER_MARKER")
			})
			var diagnostics bytes.Buffer
			if code := Run(ctx, tc.args, nil, out, &diagnostics); code != 1 || !wrote || diagnostics.String() != tc.want {
				t.Fatalf("exit %d, write attempted %t, diagnostics %q", code, wrote, diagnostics.String())
			}
		})
	}
}
