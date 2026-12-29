// Package stream bounds input and reconciles redelivery across one-turn adapters.
package stream

import (
	"bufio"
	"context"
	"errors"
	"io"
	"time"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

const (
	maxLine   = 64 << 10
	maxStream = 16 << 20
	maxLines  = 4096
)

var ErrStream = errors.New("invalid or oversized stream")

// Reference is transient. Agent denotes the parent tool-use ID.
type Reference struct{ Item, Agent, Target string }

// Recorder lets the adapter layer work without importing its storage
// implementation. The journal owns all access and replay decisions.
type Recorder interface {
	ID() int64
	Read(context.Context) ([]event.Entry, error)
	RecordStream(context.Context, event.Event, Reference, int64, content.Value) (event.Entry, bool, error)
}

type Source[S Recorder] interface {
	OpenStream(context.Context, event.Source, string) (S, error)
}

type Projection struct {
	event.Event
	Ref   Reference
	Value content.Value
}

func Mark(kind string) Projection { return Projection{Event: event.Event{Kind: kind}} }

type Adapter interface {
	Source() event.Source
	Header(Fields) (string, []Projection)
	Next(Fields) ([]Projection, error)
	Ended() bool
}

// Notify receives the local session ID once before the first observation,
// then only freshly committed rows. Redelivery never fires a second receipt.
type Notify func(session int64, entry *event.Entry) error

type watcher struct {
	session          Recorder
	notify           Notify
	previous         []event.Entry
	position, cursor int64
}

// ReadSlice limits the in-memory record. Drain oversized lines without
// interpreting their tails as new events. An unterminated tail is never used.
func readLine(r *bufio.Reader) ([]byte, error) {
	line, err := r.ReadSlice('\n')
	if !errors.Is(err, bufio.ErrBufferFull) {
		return line, err
	}
	for errors.Is(err, bufio.ErrBufferFull) {
		_, err = r.ReadSlice('\n')
	}
	// Preserve the distinction between a truncated oversized record and
	// EOF at a record boundary. Neither case yields a parseable object.
	if errors.Is(err, io.EOF) {
		return nil, io.ErrUnexpectedEOF
	}
	return nil, err
}

func Watch[S Recorder](ctx context.Context, c Source[S], in io.Reader, a Adapter, notify Notify) (int64, error) {
	limited := &io.LimitedReader{R: in, N: maxStream + 1}
	r := bufio.NewReaderSize(limited, maxLine)
	header, err := readLine(r)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return 0, err
	}
	id, initial := a.Header(Object(header))
	if err != nil || id == "" {
		return 0, ErrStream
	}
	s, err := c.OpenStream(ctx, a.Source(), id)
	if err != nil {
		return 0, err
	}
	previous, err := s.Read(ctx)
	if err != nil {
		return 0, err
	}
	w := watcher{s, notify, previous, 0, int64(len(previous))}
	if err := notify(s.ID(), nil); err != nil {
		w.notify = nil
		return 0, errors.Join(err, w.disconnect(ctx))
	}
	for _, p := range initial {
		if err := w.record(ctx, p); err != nil {
			return 0, errors.Join(err, w.disconnect(ctx))
		}
	}
	return s.ID(), w.consume(ctx, r, limited, a)
}

func (w *watcher) consume(ctx context.Context, r *bufio.Reader, limited *io.LimitedReader, a Adapter) error {
	// Count input observations independently of historical disconnects.
	emitted := 0
	for n := 1; ; n++ {
		line, err := readLine(r)
		// Read-ahead can leave the extra byte buffered after a complete record.
		if limited.N == 0 && r.Buffered() == 0 || n >= maxLines && err == nil {
			return errors.Join(ErrStream, w.disconnect(ctx))
		}
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				if errors.Is(err, io.EOF) && len(line) == 0 && a.Ended() {
					return nil
				}
				return w.disconnect(ctx)
			}
			if ctx.Err() == nil && a.Source() == event.ClaudeCode() {
				return errors.Join(err, w.loss(ctx, "stream.error"))
			}
			return errors.Join(err, w.disconnect(ctx))
		}
		if err := ctx.Err(); err != nil {
			return errors.Join(err, w.disconnect(ctx))
		}
		rows, err := a.Next(Object(line))
		emitted += len(rows)
		if err != nil || emitted > 2*maxLines {
			return errors.Join(ErrStream, w.disconnect(ctx))
		}
		for _, p := range rows {
			if err := w.record(ctx, p); err != nil {
				return errors.Join(err, w.disconnect(ctx))
			}
		}
	}
}

// Loss belongs to the reader, not to an input position. On full-prefix
// replay, walk past historical disconnects but preserve them in the journal.
func (w *watcher) record(ctx context.Context, p Projection) error {
	for w.position < int64(len(w.previous)) {
		kind := w.previous[w.position].Event.Kind
		if kind != "stream.lost" && kind != "stream.error" {
			break
		}
		w.position++
	}
	p.Version, p.Turn, p.Seq = 1, 1, w.position+1
	row, added, err := w.session.RecordStream(ctx, p.Event, p.Ref, w.cursor, p.Value)
	if err != nil {
		return err
	}
	w.position++
	if !added {
		return nil
	}
	w.cursor++
	if w.notify == nil {
		return nil
	}
	return w.notify(w.session.ID(), &row)
}

func (w *watcher) disconnect(ctx context.Context) error { return w.loss(ctx, "stream.lost") }

func (w *watcher) loss(ctx context.Context, kind string) error {
	if w.position < w.cursor {
		if kind != "stream.error" {
			return nil
		}
		// A read error can add evidence at a previously truncated boundary.
		// Stop if this replay is behind input or already has a read error here.
		for _, r := range w.previous[w.position:] {
			if r.Event.Kind != "stream.lost" {
				return nil
			}
		}
	}
	// SIGINT stops this reader. It says nothing about the upstream process.
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	return w.record(cleanup, Mark(kind))
}
