package health

import (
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
	data := strings.Replace(rss, "</channel>", "<item><category>outage</category><category>investigating</category></item></channel>", 1)
	if services, err := incidents([]byte(data)); err != nil || services[0].Status != "incident" {
		t.Fatal(services, err)
	}
	if _, err := incidents([]byte(strings.Replace(rss, "resolved", "new-state", 1))); err == nil {
		t.Fatal("unexpected category reported a clear feed")
	}
}
