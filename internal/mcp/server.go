// Package mcp serves Lore's read-only tools on a single stdio connection.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"time"
)

const maxCalls = 4

type pendingCall struct {
	cancel    context.CancelFunc
	cancelled bool
}

type reply struct {
	id     any
	result object
}

type server struct {
	ctx     context.Context
	reader  Reader
	phase   phase
	pending map[any]*pendingCall
	replies chan reply
	workers sync.WaitGroup
}

// Serve serializes protocol state and writes. Only the bounded journal reads
// run concurrently, so a slow lookup cannot prevent its own cancellation.
// The caller owns the input and must release a blocked read on shutdown.
func Serve(ctx context.Context, in io.Reader, out io.Writer, reader Reader) error {
	ctx, cancel := context.WithCancel(ctx)
	s := server{ctx: ctx, reader: reader, pending: make(map[any]*pendingCall), replies: make(chan reply, maxCalls)}
	defer s.workers.Wait()
	defer cancel()
	frames := make(chan frame)
	go readFrames(ctx, in, frames)
	enc := json.NewEncoder(out)
	for frames != nil || len(s.pending) > 0 {
		var response object
		select {
		case <-ctx.Done():
			return ctx.Err()
		case f := <-frames:
			if f.err == io.EOF {
				frames = nil
				continue
			}
			if f.err != nil {
				return f.err
			}
			response = s.handle(f.line)
		case r := <-s.replies:
			p := s.pending[r.id]
			p.cancel()
			delete(s.pending, r.id)
			if !p.cancelled {
				response = success(r.id, r.result)
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if response != nil {
			if err := enc.Encode(response); err != nil {
				return err
			}
		}
	}
	return ctx.Err()
}

func (s *server) start(id any, query lookup) {
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	s.pending[id] = &pendingCall{cancel: cancel}
	s.workers.Go(func() {
		// The channel holds every pending reply, even during shutdown.
		s.replies <- reply{id, query.read(ctx, s.reader)}
	})
}

type frame struct {
	line []byte
	err  error
}

func readFrames(ctx context.Context, in io.Reader, frames chan<- frame) {
	rd := bufio.NewReaderSize(in, 64<<10)
	for {
		line, err := rd.ReadSlice('\n')
		if err == io.EOF && len(line) > 0 {
			err = io.ErrUnexpectedEOF
		}
		line = bytes.TrimSuffix(line, []byte("\n"))
		line = bytes.TrimSuffix(line, []byte("\r"))
		if bytes.IndexByte(line, '\r') >= 0 {
			err = errors.New("unexpected carriage return")
		}
		select {
		case frames <- frame{bytes.Clone(line), err}:
		case <-ctx.Done():
			return
		}
		if err != nil {
			return
		}
	}
}
