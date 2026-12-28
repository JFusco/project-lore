package main

import (
	"bytes"
	"context"
	"os"
)

// A client can leave both pipes open without draining a single response.
// Like stdin, a blocked process write owns its buffer until the OS releases
// it. On interrupt let main finish registry cleanup and exit immediately.
type stdout struct{ ctx context.Context }

func (out stdout) Write(p []byte) (int, error) {
	if err := out.ctx.Err(); err != nil {
		return 0, err
	}
	type result struct {
		n   int
		err error
	}
	done := make(chan result, 1)
	data := bytes.Clone(p)
	go func() {
		n, err := os.Stdout.Write(data)
		done <- result{n, err}
	}()
	select {
	case <-out.ctx.Done():
		return 0, out.ctx.Err()
	case r := <-done:
		return r.n, r.err
	}
}
