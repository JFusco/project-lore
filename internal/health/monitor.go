package health

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const Interval = 60 * time.Second
const maxBytes = 2 << 20

type Provider struct {
	Name      string     `json:"name"`
	Freshness string     `json:"freshness"`
	URL       string     `json:"url"`
	Checked   time.Time  `json:"checked_at"`
	Observed  *time.Time `json:"observed_at,omitempty"`
	Services  []Service  `json:"services,omitempty"`
	Error     string     `json:"error,omitempty"`
}

type Report struct {
	Version   int        `json:"version"`
	Next      time.Time  `json:"next_check"`
	Providers []Provider `json:"providers"`
}

// The cache belongs to one process. Each refresh replaces the complete
// report, so readers can safely encode a previous result concurrently.
type Monitor struct {
	client  *http.Client
	now     func() time.Time
	refresh chan struct{}
	expires time.Time
	report  Report
}

func New() *Monitor {
	return &Monitor{
		client: &http.Client{
			Timeout:       6 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		now:     time.Now,
		refresh: make(chan struct{}, 1),
	}
}

func (m *Monitor) Read(ctx context.Context) (Report, error) {
	select {
	case m.refresh <- struct{}{}:
	case <-ctx.Done():
		return Report{}, ctx.Err()
	}
	defer func() { <-m.refresh }()
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	now := m.now()
	// The monotonic deadline covers clock rollback. The wall deadline covers
	// sleep on systems where the monotonic clock pauses.
	if now.Before(m.expires) && now.Before(m.report.Next) {
		return m.report, nil
	}
	next := Report{Version: 1, Providers: make([]Provider, len(sources))}
	var wg sync.WaitGroup
	for i, src := range sources {
		wg.Go(func() {
			rows, problem := m.fetch(ctx, src)
			checked := m.now().UTC()
			p := Provider{Freshness: "unavailable", Name: src.name, URL: src.home, Checked: checked, Error: problem}
			if problem == "" {
				p.Freshness = "current"
				p.Services, p.Observed = rows, &checked
			} else if len(m.report.Providers) > i {
				last := m.report.Providers[i]
				if last.Observed != nil {
					p.Freshness = "stale"
					p.Services, p.Observed = last.Services, last.Observed
				}
			}
			next.Providers[i] = p
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	now = m.now()
	m.expires = now.Add(Interval)
	next.Next = now.UTC().Add(Interval)
	m.report = next
	return next, nil
}

func (m *Monitor) fetch(ctx context.Context, s source) ([]Service, string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.home+s.feed, nil)
	if err != nil {
		return nil, "Invalid source"
	}
	req.Header.Set("User-Agent", "ProjectLore-Status/1")
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, "Connection failed"
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "HTTP " + strconv.Itoa(resp.StatusCode)
	}
	if age := resp.Header.Get("Age"); age != "" {
		seconds, err := strconv.ParseUint(age, 10, 32)
		if err != nil || seconds > 120 {
			return nil, "Outdated feed"
		}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil || len(body) > maxBytes {
		return nil, "Incomplete feed"
	}
	services, err := s.parse(body)
	if err != nil {
		return nil, "Unrecognized feed"
	}
	return services, ""
}
