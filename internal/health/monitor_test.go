package health

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type feedTransport func(*http.Request) *http.Response

func (f feedTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }

func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

const rss = `<rss xmlns:atom="http://www.w3.org/2005/Atom"><channel>
<link>https://status.x.ai</link><atom:link href="https://status.x.ai/feed.xml" rel="self"/>
<item><category>disruption</category><category>resolved</category></item></channel></rss>`

func TestSharedRefreshFailureAndRecovery(t *testing.T) {
	var requests atomic.Int32
	m := New()
	now := time.Unix(100000, 0)
	m.now = func() time.Time { return now }
	unavailable := false
	m.client.Transport = feedTransport(func(r *http.Request) *http.Response {
		requests.Add(1)
		if r.Method != "GET" || r.Body != nil || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("private request state escaped")
		}
		switch r.URL.String() {
		case "https://status.openai.com/api/v2/summary.json":
			if unavailable {
				return response(503, "private error text")
			}
			return response(200, `{"status":{"indicator":"none"},"components":[{"name":"Images","status":"operational"},{"name":"Codex API","status":"partial_outage"}]}`)
		case "https://status.claude.com/api/v2/summary.json":
			return response(200, `{"components":[{"name":"Claude Code","status":"operational"},{"name":"Claude API (api.anthropic.com)","status":"degraded_performance"}]}`)
		case "https://status.x.ai/feed.xml":
			return response(200, rss)
		default:
			t.Error("unexpected destination")
			return response(400, "")
		}
	})
	read := func() Report {
		r, err := m.Read(t.Context())
		if err != nil {
			t.Error(err)
		}
		return r
	}
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() { read() })
	}
	wg.Wait()
	first := read().Providers
	if requests.Load() != 3 || first[0].Services[0].Status != "partial_outage" || first[0].Services[1].Status != "unknown" || first[1].Services[1].Status != "degraded_performance" || first[2].Services[0].Status != "no_incidents" {
		t.Fatal(first)
	}
	unavailable = true
	now = now.Add(Interval)
	second := read().Providers
	if second[0].Freshness != "stale" || second[0].Error != "HTTP 503" || !second[0].Observed.Equal(*first[0].Observed) || second[1].Freshness != "current" || second[1].Checked.Equal(first[1].Checked) {
		t.Fatal(second)
	}
	unavailable = false
	now = now.Add(Interval)
	last := read().Providers
	if requests.Load() != 9 || last[0].Freshness != "current" || last[0].Error != "" || !last[0].Observed.Equal(now) {
		t.Fatal(last)
	}
}

func TestUnavailableFeedsNeverReportSuccessOrFollowRedirects(t *testing.T) {
	m := New()
	m.client.Transport = feedTransport(func(r *http.Request) *http.Response {
		switch r.URL.Host {
		case "status.openai.com":
			res := response(302, "")
			res.Header.Set("Location", "https://elsewhere.invalid/")
			return res
		case "status.claude.com":
			res := response(200, `{"components":[{"name":"Claude Code","status":"operational"}]}`)
			res.Header.Set("Age", "300")
			return res
		case "status.x.ai":
			return response(200, "<html>unavailable</html>")
		default:
			t.Error("redirect followed")
			return response(403, "")
		}
	})
	report, err := m.Read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range report.Providers {
		if p.Freshness != "unavailable" || p.Error == "" || p.Observed != nil || len(p.Services) != 0 {
			t.Fatal(p)
		}
	}
}

func TestIncidentFeedDoesNotPromiseUptime(t *testing.T) {
	const (
		active    = "<item><category>outage</category><category>investigating</category></item>"
		ambiguous = "<item><category>new-state</category></item>"
		resolved  = "<item><category>resolved</category></item>"
	)
	head, _, _ := strings.Cut(rss, "<item>")
	for _, tc := range []struct {
		name, items, want string
	}{
		{"resolved and active", resolved + active, "incident"},
		{"ambiguous before active", ambiguous + active, "incident"},
		{"ambiguous after active", active + ambiguous, "incident"},
		{"only ambiguous", ambiguous, ""},
		{"resolved and ambiguous", resolved + ambiguous, ""},
		{"one item with conflicting categories", "<item><category>active</category><category>resolved</category></item>", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			services, err := incidents([]byte(head + tc.items + "</channel></rss>"))
			if tc.want == "" {
				if err == nil {
					t.Fatalf("uncertain feed reported %v", services)
				}
			} else if err != nil || len(services) != 1 || services[0].Status != tc.want {
				t.Fatalf("want %s, got %v, %v", tc.want, services, err)
			}
		})
	}
}

func TestIncidentFeedTrailingContent(t *testing.T) {
	for _, tc := range []struct {
		name, suffix string
		valid        bool
	}{
		{"bare document", "", true},
		{"whitespace", " \t\n\r", true},
		{"comment and instruction", "\n<!-- end --><?status done?>", true},
		{"second element", "<extra/>", false},
		{"text", "extra", false},
		{"malformed markup", "<broken", false},
		{"XML declaration", `<?xml version="1.0"?>`, false},
		{"whitespace in CDATA", "<![CDATA[ ]]>", false},
		{"malformed instruction", "<?status!?>", false},
		{"invalid comment character", "<!-- \x00 -->", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			services, err := incidents([]byte(rss + tc.suffix))
			if !tc.valid {
				if err == nil {
					t.Fatalf("invalid document reported %v", services)
				}
			} else if err != nil || len(services) != 1 || services[0].Status != "no_incidents" {
				t.Fatalf("want no_incidents, got %v, %v", services, err)
			}
		})
	}
}

func TestRefreshExpiresAtEitherDeadline(t *testing.T) {
	for _, tc := range []struct {
		name         string
		expire       func(*Monitor, time.Time)
		wantRequests int32
	}{
		{"neither deadline", func(*Monitor, time.Time) {}, 3},
		{"monotonic deadline", func(m *Monitor, now time.Time) { m.expires = now }, 6},
		{"wall deadline", func(m *Monitor, now time.Time) { m.report.Next = now.UTC() }, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := New()
			start := time.Now()
			now := start
			m.now = func() time.Time { return now }
			var requests atomic.Int32
			m.client.Transport = feedTransport(func(*http.Request) *http.Response {
				requests.Add(1)
				return response(http.StatusServiceUnavailable, "")
			})
			report, err := m.Read(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if m.expires != start.Add(Interval) {
				t.Fatalf("private deadline lost the clock reading: got %v", m.expires)
			}
			data, err := json.Marshal(report)
			want := `"next_check":"` + start.UTC().Add(Interval).Format(time.RFC3339Nano) + `"`
			if err != nil || !strings.Contains(string(data), want) {
				t.Fatalf("want %s in report, got %s, %v", want, data, err)
			}

			now = start.Add(Interval - time.Second)
			// Move each deadline independently to model a split between the clocks.
			tc.expire(m, now)
			if _, err := m.Read(t.Context()); err != nil {
				t.Fatal(err)
			}
			if got := requests.Load(); got != tc.wantRequests {
				t.Fatalf("made %d requests, want %d", got, tc.wantRequests)
			}
		})
	}
}

type observedCancelContext struct {
	context.Context
	waiting chan struct{}
}

func (ctx observedCancelContext) Done() <-chan struct{} {
	select {
	case ctx.waiting <- struct{}{}:
	default:
	}
	return ctx.Context.Done()
}

func TestCanceledWaiterDoesNotBlockOnRefresh(t *testing.T) {
	m := New()
	var requests atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	m.client.Transport = feedTransport(func(*http.Request) *http.Response {
		if requests.Add(1) == 1 {
			close(started)
			<-release
		}
		return response(http.StatusServiceUnavailable, "")
	})
	first := make(chan error, 1)
	go func() {
		_, err := m.Read(t.Context())
		first <- err
	}()
	<-started

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	waiting := make(chan struct{}, 1)
	waiter := make(chan error, 1)
	go func() {
		_, err := m.Read(observedCancelContext{ctx, waiting})
		waiter <- err
	}()
	timeout := time.NewTimer(2 * time.Second)
	defer timeout.Stop()
	select {
	case <-waiting:
		cancel()
		select {
		case err := <-waiter:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("waiting Read returned %v, want context.Canceled", err)
			}
		case <-timeout.C:
			t.Error("canceled Read is still waiting on the refresh")
		}
	case <-timeout.C:
		cancel()
		t.Error("waiting Read did not listen for cancellation")
	}

	close(release)
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if got := requests.Load(); got != 3 {
		t.Fatalf("made %d requests, want 3", got)
	}
}
