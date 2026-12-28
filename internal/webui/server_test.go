package webui

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/journal"
)

func TestPrivateLinkRequiredForSessionReads(t *testing.T) {
	const host = "127.0.0.1:1234"
	h := handler(host, "example", App{recent: func(context.Context) (Page, error) {
		t.Fatal("unauthorized read")
		return Page{}, nil
	}})
	for _, test := range []struct{ method, host, origin, auth, query string }{
		{"GET", host, "", "", ""},
		{"GET", host, "", "Bearer wrong", ""},
		{"GET", "another.example", "", "Bearer example", ""},
		{"GET", host, "https://another.example", "Bearer example", ""},
		{"GET", host, "", "Bearer example", "?checkout=1"},
		{"POST", host, "", "Bearer example", ""},
	} {
		for _, route := range []string{"/api/recent", "/api/health", "/api/review"} {
			req := httptest.NewRequest(test.method, "http://"+test.host+route+test.query, nil)
			req.Header.Set("Authorization", test.auth)
			req.Header.Set("Origin", test.origin)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code/100 != 4 || w.Body.Len() != 0 || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("expected an empty, uncacheable rejection")
			}
		}
	}
}

func TestReviewRequestRequiresLocalOriginAndPrivateKey(t *testing.T) {
	const host = "127.0.0.1:1234"
	const origin = "http://" + host
	const auth = "Bearer example"
	h := handler(host, "example", App{checkout: &journal.Checkout{}})
	for _, test := range []struct{ origin, auth, site string }{
		{"", auth, ""},
		{origin, "", "same-origin"},
		{origin, auth, "same-site"},
		{"http://127.0.0.1:9999", auth, "cross-site"},
	} {
		req := httptest.NewRequest("POST", origin+"/api/review", strings.NewReader("{}"))
		req.Header.Set("X-Lore-Draft", "1")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", test.auth)
		req.Header.Set("Origin", test.origin)
		req.Header.Set("Sec-Fetch-Site", test.site)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 403 || w.Body.Len() != 0 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("expected denial before reading any decision")
		}
	}
}
