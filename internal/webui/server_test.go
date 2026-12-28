package webui

import (
	"context"
	"net/http/httptest"
	"testing"
)

func TestPrivateLinkRequiredForSessionReads(t *testing.T) {
	const host = "127.0.0.1:1234"
	h := handler(host, "example", func(context.Context) (Page, error) {
		t.Fatal("unauthorized read")
		return Page{}, nil
	})
	for _, test := range []struct{ method, host, origin, auth, query string }{
		{"GET", host, "", "", ""},
		{"GET", host, "", "Bearer wrong", ""},
		{"GET", "another.example", "", "Bearer example", ""},
		{"GET", host, "https://another.example", "Bearer example", ""},
		{"GET", host, "", "Bearer example", "?checkout=1"},
		{"POST", host, "", "Bearer example", ""},
	} {
		for _, route := range []string{"/api/recent", "/api/health"} {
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
