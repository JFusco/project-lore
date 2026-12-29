package evidence

import (
	"strings"
	"testing"
)

func TestLayoutInventory(t *testing.T) {
	before := []byte("{\"a\":1}")
	l, ok := FailedLayout(before)
	if !ok {
		t.Fatal("missing failed suite")
	}
	for v, want := range map[string]Outcome{
		"": Inconclusive, "null": Inconclusive, "{}\n": Inconclusive,
		"{\n  \"a\": 2\n}\n": Inconclusive,
		string(before):       Unchanged, "{\"a\":1}\n": Persisted,
		"{\n  \"a\": 1\n}":   Persisted,
		"{\n  \"a\": 1\n}\n": Recovered,
	} {
		if got := l.Compare(before, []byte(v)); got != want {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	for _, v := range []string{"", "[]\n", "wrong", "[] []"} {
		if _, ok := FailedLayout([]byte(v)); ok {
			t.Fatal("invalid or passing baseline")
		}
	}
	if (Layout{}).Compare(before, before) != Inconclusive {
		t.Fatal("empty inventory")
	}
}

func TestLayoutInventoryLimit(t *testing.T) {
	for _, size := range []int{65536, 65537} {
		text := strings.Repeat("x", size-9)
		before := []byte("[\"" + text + "\"]")
		after := []byte("[\n  \"" + text + "\"\n]\n")
		l, ok := FailedLayout(before)
		if len(after) != size || ok != (size == 65536) || ok && l.Compare(before, after) != Recovered {
			t.Fatalf("canonical size %d, accepted %v", len(after), ok)
		}
	}
}
