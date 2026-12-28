// Package webui serves the local Sessions, Events and Review app.
package webui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/JFusco/project-lore/internal/health"
)

//go:embed dist/*
var assets embed.FS

type Load func(context.Context) (Page, error)

func Serve(ctx context.Context, out io.Writer, app App) error {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer ln.Close()
	host := ln.Addr().String()
	key := rand.Text()
	srv := http.Server{
		Handler:     handler(host, key, app),
		ReadTimeout: 10 * time.Second, ReadHeaderTimeout: 4 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second,
		MaxHeaderBytes: 8192,
		BaseContext:    func(net.Listener) context.Context { return ctx },
	}
	// The browser removes the fragment before requesting any session data.
	if _, err := fmt.Fprintf(out, "http://%s/#%s\n", host, key); err != nil {
		return err
	}
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		timeout, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if srv.Shutdown(timeout) != nil {
			srv.Close()
		}
	})
	err = srv.Serve(ln)
	if !stop() {
		<-done
	}
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func handler(host, key string, app App) http.Handler {
	monitor := health.New()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		origin := r.Header.Get("Origin")
		if r.Host != host || (origin != "" && origin != "http://"+host) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.RawQuery != "" || r.URL.ForceQuery || (r.Method != http.MethodGet && !(r.Method == http.MethodPost && r.URL.Path == "/api/review")) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.URL.Path {
		case "/api/recent", "/api/health", "/api/review":
			if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+key)) != 1 {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if r.URL.Path == "/api/review" {
				app.review(w, r, host)
				return
			}
			if r.URL.Path == "/api/health" {
				report, err := monitor.Read(r.Context())
				if err != nil {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				h.Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(report)
				return
			}
			data, err := app.recent(r.Context())
			if err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			h.Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(data)
		case "/", "/lore.js", "/lore.css", "/codex.png", "/claude-code.png", "/grok-build.png":
			name := r.URL.Path
			if name == "/" {
				name = "/index.html"
			}
			body, err := assets.ReadFile("dist" + name)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			h.Set("Content-Type", map[string]string{"/index.html": "text/html; charset=utf-8", "/lore.css": "text/css", "/lore.js": "text/javascript", "/codex.png": "image/png", "/claude-code.png": "image/png", "/grok-build.png": "image/png"}[name])
			w.Write(body)
		default:
			http.NotFound(w, r)
		}
	})
}
