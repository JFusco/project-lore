package cli_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestConnectArguments(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, args := range [][]string{
		{}, {"--local", "--client", "claude-code"},
		{"--client", "codex-cli", "--approve-sample"},
		{"--local", "--client", "desktop", "--approve-sample"},
		{"--local", "--client", "codex-cli", "--approve-sample", "--confirm-receipt"},
		{"--local", "--client", "claude-code", "--approve-sample", "DEMO_SECRET"},
	} {
		invoke(t, 2, nil, append([]string{"connect"}, args...)...)
	}
	if !strings.Contains(invoke(t, 0, nil, "connect", "--help"), "--approve-sample") {
		t.Fatal("missing consent")
	}
	invoke(t, 1, nil, "connect", "--client", "claude-code", "--local", "--approve-sample", "--json")
}

// The installed CLIs are never invoked by repository checks. A disposable
// process speaks their two input formats over the real local listener.
func TestConnect(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("ANTHROPIC_API_KEY", "DEMO_SECRET")
	t.Setenv("OPENAI_API_KEY", "DEMO_SECRET")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TMPDIR", dir)
	fixture, err := os.ReadFile("testdata/connected.cjs")
	if err != nil {
		t.Fatal(err)
	}
	for _, bin := range []string{"claude", "codex"} {
		path := filepath.Join(dir, bin)
		if err := os.WriteFile(path, fixture, 0700); err != nil {
			t.Fatal(err)
		}
		if resolved, err := exec.LookPath(bin); err != nil || resolved != path {
			t.Fatalf("%s does not resolve to its test double", bin)
		}
	}
	for _, tc := range []struct {
		client string
		match  bool
	}{
		{"claude-code", true}, {"claude-code", false},
		{"codex-cli", true}, {"codex-cli", false},
	} {
		state, copies := "confirmed", 1
		if !tc.match {
			state, copies = "withheld", 0
		}
		t.Run(tc.client+"/"+state, func(t *testing.T) {
			args := []string{"connect", "--client", tc.client, "--approve-sample", "--local", "--json"}
			if !tc.match {
				args = append(args, "--unrelated")
			}
			text := invoke(t, 0, nil, args...)
			var got struct {
				Version                int
				Client, Mode, Delivery string
				Copies                 int `json:"first_request_copies"`
			}
			if json.Unmarshal([]byte(text), &got) != nil || got.Version != 1 || got.Client != tc.client || got.Mode != "local_sample" || got.Delivery != state || got.Copies != copies || strings.Contains(text, dir) {
				t.Fatal("unexpected receipt")
			}
		})
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 2 {
		t.Fatal("temporary state remains")
	}
}
