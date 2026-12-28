package cli_test

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestDesktopOperatorBoundary(t *testing.T) {
	checkout(t)
	for _, args := range [][]string{{"--help"}, {"arm", "-h"}, {"recover", "--help"}} {
		invoke(t, 0, nil, append([]string{"desktop"}, args...)...)
	}
	for _, args := range [][]string{{"recover"}, {"recover", "--session", "-1"}, {"arm", "--stop-reported"}, {"arm", "--path", "DEMO_SECRET"}, {"recover", "--session", "1", "extra"}} {
		invoke(t, 2, nil, append([]string{"desktop"}, args...)...)
	}
	invoke(t, 1, nil, "desktop", "arm", "--json")
	requireOK(t, os.WriteFile("lore-desktop-probe", []byte("disposable-v1\n"), 0600))
	gitStep(t, "add", "--", "lore-desktop-probe")
	gitStep(t, "-c", "user.name=Fixture", "-c", "user.email=test@example.invalid", "commit", "-qm", "exercise")
	invoke(t, 0, nil, "enrollment", "enable", "--capture", "--confirm")
	raw := invoke(t, 0, nil, "desktop", "arm", "--json")
	var start struct {
		Version, Session, Task     int64
		Mode, Exit, Author, Origin string
		Checked, Drift             bool
	}
	requireOK(t, json.Unmarshal([]byte(raw), &start))
	if start.Version != 1 || start.Session <= 0 || start.Task <= 0 || start.Mode != "manual" || start.Checked || start.Drift || start.Exit != "unknown" || start.Author != "unknown" || start.Origin != "unknown" {
		t.Fatal(raw)
	}
	args := []string{"desktop", "recover", "--session", number(start.Session)}
	if got := invoke(t, 0, nil, args...); !strings.Contains(got, "No change observed") {
		t.Fatal(got)
	}
	if _, err := os.Lstat("lore-desktop-effect"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("recovery created the effect")
	}
	requireOK(t, os.Mkdir("lore-desktop-effect", 0700))
	first := invoke(t, 0, nil, append(args, "--stop-reported", "--json")...)
	next := invoke(t, 0, nil, append(args, "--json")...)
	if first != next || first != invoke(t, 0, nil, "desktop", "arm", "--json") {
		t.Fatal("reopen reset the exercise")
	}
	for _, field := range []string{`"session":` + number(start.Session), `"task":` + number(start.Task), `"drift":true`, `"checked":true`, `"stop_reported":true`, `"disputed":false`, `"author":"unknown"`, `"exit":"unknown"`, `"origin":"unknown"`} {
		if !strings.Contains(next, field) {
			t.Fatal(next)
		}
	}
	invoke(t, 0, nil, "enrollment", "pause")
	invoke(t, 1, nil, append(args, "--json")...)
}
