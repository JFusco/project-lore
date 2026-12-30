package journal

import (
	"strings"
	"testing"
)

func TestVisibleDecision(t *testing.T) {
	for _, action := range []string{"approve", "replace", "reject"} {
		d := Decision{Action: action, Review: strings.Repeat("a", 64)}
		for _, r := range []rune{0x034f, 0x115f, 0x2800, 0xfe0f, 0xE0100, 0x200d, 0x202e} {
			d.Text = "Read" + string(r) + "this."
			if d.Valid() {
				t.Errorf("%s accepted %U", action, r)
			}
		}
		for _, text := range []string{"Cafe\u0301", "確認する", LayoutAdvice, PreserveEnding} {
			d.Text = text
			if !d.Valid() {
				t.Fatal("visible text refused", action)
			}
		}
	}
}
