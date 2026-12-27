package event

import (
	"errors"
	"strings"
	"testing"
)

func TestBoundary(t *testing.T) {
	const head = `{"v":1,"seq":1,"turn":1,`
	for _, body := range []string{
		`"kind":"turn.started"}`, `"kind":"call.started","op":"write","target":1,"call":1}`,
		`"kind":"process.exited","owner":1,"call":1,"exit":0}`,
	} {
		if _, err := Decode([]byte(head + body)); err != nil {
			t.Errorf("rejected %s", body)
		}
	}
	for _, body := range []string{
		`"kind":"turn.started","prompt":"DEMO_SECRET"}`, `"kind":"turn.started","project":1}`,
		`"kind":"turn.started","call":1}`, `"kind":"turn.started","TURN":2}`,
		`"kind":"call.started","call":1,"op":"DEMO_SECRET","target":1}`,
		`"kind":"turn.started","turn":2}`, `"kind":"turn.started","tu\u0072n":2}`,
		`"kind":"process.exited","call":1,"owner":1}`, `"kind":"turn.started"}{}`,
		`"kind":"check.finished","owner":2,"call":1,"target":1,"result":"passed"}`,
		`"kind":"gap","target":null}`, `"kind":"garbage"}`, `"kind":"turn.started","out":{"body":"DEMO_SECRET"}}`,
		`"kind":"turn.started","seq":0}`, `"kind":"turn.started"}` + strings.Repeat(" ", MaxBytes),
	} {
		if _, err := Decode([]byte(head + body)); !errors.Is(err, ErrInvalid) {
			t.Errorf("accepted invalid case %s", body)
		}
	}
}
