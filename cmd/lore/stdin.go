package main

import (
	"context"
	"os"
)

// Stdin may be a blocking pipe that ignores Close until the writer sends
// another byte. Let the process finish cleanup without waiting for that writer.
// A pending read owns its buffer and cannot modify a returned caller slice.
type stdin struct{ ctx context.Context }

func (in stdin) Read(p []byte) (int, error) {
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	buf := make([]byte, len(p))
	go func() {
		n, err := os.Stdin.Read(buf)
		done <- result{buf[:n], err}
	}()
	select {
	case <-in.ctx.Done():
		return 0, in.ctx.Err()
	case r := <-done:
		return copy(p, r.data), r.err
	}
}
