// Package health reads public service status. It has no access to the journal.
package health

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"strings"
)

type source struct {
	name, home, feed string
	parse            func([]byte) ([]Service, error)
}

var sources = []source{
	{"OpenAI", "https://status.openai.com", "/api/v2/summary.json", summary("Codex API", "CLI", "Codex in ChatGPT Desktop", "Codex on Web", "VS Code extension", "Responses")},
	{"Anthropic", "https://status.claude.com", "/api/v2/summary.json", summary("Claude Code", "Claude API (api.anthropic.com)")},
	{"xAI", "https://status.x.ai", "/feed.xml", incidents},
}

var invalid = errors.New("unrecognized feed")

type Service struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// Select exact service names. An unrelated outage or a healthy page-wide
// indicator cannot establish the state of a missing coding component.
func summary(names ...string) func([]byte) ([]Service, error) {
	return func(body []byte) ([]Service, error) {
		var page struct{ Components []Service }
		if json.Unmarshal(body, &page) != nil || len(page.Components) == 0 {
			return nil, invalid
		}
		states := make(map[string]string)
		for _, s := range page.Components {
			if _, ok := states[s.Name]; ok {
				states[s.Name] = "unknown"
				continue
			}
			switch s.Status {
			case "operational", "degraded_performance", "partial_outage", "major_outage", "under_maintenance":
				states[s.Name] = s.Status
			default:
				states[s.Name] = "unknown"
			}
		}
		var services []Service
		known := false
		for _, name := range names {
			state, ok := states[name]
			if !ok {
				state = "unknown"
			} else if state != "unknown" {
				known = true
			}
			services = append(services, Service{name, state})
		}
		if !known {
			return nil, invalid
		}
		return services, nil
	}
}

// xAI publishes incident history rather than positive availability.
// Never render incident HTML or follow links taken from a feed.
func incidents(body []byte) ([]Service, error) {
	var rss struct {
		XMLName xml.Name `xml:"rss"`
		Channel struct {
			Links []string `xml:"link"`
			Items []struct {
				Categories []string `xml:"category"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	if xml.Unmarshal(body, &rss) != nil || len(rss.Channel.Items) == 0 {
		return nil, invalid
	}
	// RSS and Atom self links share a local name. A namespaced self
	// link can occur last and has no text.
	found := false
	for _, link := range rss.Channel.Links {
		if strings.TrimSuffix(strings.TrimSpace(link), "/") == "https://status.x.ai" {
			found = true
			break
		}
	}
	if !found {
		return nil, invalid
	}
	state := "no_incidents"
	for _, item := range rss.Channel.Items {
		resolved, active := false, false
		for _, cat := range item.Categories {
			switch strings.ToLower(strings.TrimSpace(cat)) {
			case "resolved":
				resolved = true
			case "active", "ongoing", "investigating", "identified", "monitoring", "unresolved":
				active = true
			}
		}
		if active == resolved {
			return nil, invalid
		}
		if active {
			state = "incident"
		}
	}
	return []Service{{"Grok · provider feed", state}}, nil
}
