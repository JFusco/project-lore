package webui

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

// App binds the viewer and decisions to one grant for the launch lifetime.
// Demo apps have no checkout and cannot accept a decision.
type App struct {
	recent   Load
	checkout *journal.Checkout
	examples []journal.ReviewDetail
}

func Local(c journal.Checkout) App {
	return App{recent: recent(c), checkout: &c}
}

func (a App) review(w http.ResponseWriter, r *http.Request, host string) {
	var group int64
	if values := r.Header.Values("X-Lore-Draft"); len(values) > 0 {
		id, err := strconv.ParseInt(values[0], 10, 54)
		if len(values) != 1 || err != nil || id <= 0 || strconv.FormatInt(id, 10) != values[0] {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		group = id
	}
	if r.Method == http.MethodPost {
		if a.checkout == nil || len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != "http://"+host ||
			(r.Header.Get("Sec-Fetch-Site") != "" && r.Header.Get("Sec-Fetch-Site") != "same-origin") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if group == 0 || len(r.Header.Values("Content-Type")) != 1 || r.Header.Get("Content-Type") != "application/json" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		decision, ok := readDecision(w, r)
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		lesson, err := a.checkout.Decide(r.Context(), group, decision)
		switch {
		case errors.Is(err, journal.ErrReview):
			w.WriteHeader(http.StatusConflict)
		case errors.Is(err, journal.ErrLimit):
			w.WriteHeader(http.StatusUnprocessableEntity)
		case err != nil:
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			writeReview(w, lesson)
		}
		return
	}
	if group == 0 {
		drafts, err := a.queue(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writeReview(w, drafts)
		return
	}
	detail, err := a.detail(r.Context(), group)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	writeReview(w, detail)
}

func writeReview(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (a App) queue(ctx context.Context) ([]journal.Draft, error) {
	if a.checkout != nil {
		return a.checkout.Drafts(ctx, 0, true)
	}
	result := make([]journal.Draft, 0, len(a.examples))
	for _, example := range a.examples {
		d := example.Draft
		d.Latest, d.Cases, d.Review = nil, nil, ""
		result = append(result, d)
	}
	return result, nil
}

func (a App) detail(ctx context.Context, id int64) (journal.ReviewDetail, error) {
	if a.checkout != nil {
		return a.checkout.ReviewDetail(ctx, id)
	}
	for _, example := range a.examples {
		if example.ID == id {
			return example, nil
		}
	}
	return journal.ReviewDetail{}, journal.ErrDenied
}

func readDecision(w http.ResponseWriter, r *http.Request) (journal.Decision, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	if err != nil || !jsontext.Value(body).IsValid() {
		return journal.Decision{}, false
	}
	fields := stream.Object(body)
	if len(fields) != 4 || string(fields["v"]) != "1" {
		return journal.Decision{}, false
	}
	v := journal.Decision{Action: fields.Text("action"), Review: fields.Text("review"), Text: fields.Bounded("text", 480)}
	return v, v.Valid()
}
