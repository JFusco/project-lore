//go:build darwin || linux

package cli_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/cli"
	"github.com/JFusco/project-lore/internal/journal"
)

func TestLearnArguments(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, args := range [][]string{{}, {"--client", "claude-code"}, {"--client", "codex-cli"}, {"--local", "--client", "desktop"}, {"--local", "--client", "codex-cli", "--approve-sample"}, {"--local", "--client", "claude-code", "--approve-sample"}} {
		invoke(t, 2, nil, append([]string{"learn"}, args...)...)
	}
	if !strings.Contains(invoke(t, 0, nil, "learn", "--help"), "scripted") {
		t.Fatal("missing scope")
	}
	invoke(t, 1, nil, "learn", "--local", "--client", "claude-code")
	invoke(t, 1, nil, "learn", "--local", "--client", "codex-cli")
}

// Respond only to the fresh review displayed by this invocation.
type reviewer struct {
	diagnostics   *bytes.Buffer
	accept, asked bool
}

func (r *reviewer) Read(b []byte) (int, error) {
	if r.asked {
		return 0, io.EOF
	}
	r.asked = true
	text := r.diagnostics.String()
	v := regexp.MustCompile("approve [a-f0-9]{16}").FindString(text)
	if !r.accept || v == "" || !strings.Contains(text, journal.LayoutAdvice) || !strings.Contains(text, "Two independent") {
		return 0, io.EOF
	}
	return copy(b, v+"\n"), nil
}
func TestLearn(t *testing.T) {
	exerciseClient(t, "claude-code", "Claude Code", "claude", "learning.cjs", []string{"verified", "decline", "changed", "replay", "exit", "lingering"})
}

func TestLearnCodex(t *testing.T) {
	exerciseClient(t, "codex-cli", "Codex CLI", "codex", "codex-learning.cjs", []string{"verified", "decline", "changed", "replay", "duplicate", "swapped", "missing-post", "warmup", "wrong-turn", "continued", "swapped-return"})
}

func exerciseClient(t *testing.T, client, name, executable, script string, modes []string) {
	t.Helper()
	t.Setenv("OPENAI_API_KEY", "DEMO_SECRET")
	fixture, err := os.ReadFile(filepath.Join("testdata", script))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			bin := filepath.Join(root, mode)
			if err := os.Mkdir(bin, 0700); err != nil {
				t.Fatal(err)
			}
			// A routing regression must not start the other installed client.
			for _, other := range []string{"codex", "claude"} {
				if other != executable {
					if err := os.WriteFile(filepath.Join(bin, other), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
						t.Fatal(err)
					}
				}
			}
			file := filepath.Join(bin, executable)
			if err := os.WriteFile(file, fixture, 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("TMPDIR", root)
			if got, err := exec.LookPath(executable); err != nil || got != file {
				t.Fatal("missing process double")
			}
			var out, diag bytes.Buffer
			in := &reviewer{diagnostics: &diag, accept: mode != "decline"}
			status := cli.Run(t.Context(), []string{"learn", "--local", "--client", client, "--json"}, in, &out, &diag)
			if !in.asked || !strings.Contains(diag.String(), name+" · local scripted exercise") || strings.Contains(diag.String()+out.String(), root) || strings.Contains(diag.String()+out.String(), "DEMO_SECRET") {
				t.Fatal("unexpected review or disclosure")
			}
			if mode == "verified" {
				var v map[string]any
				if status != 0 || json.Unmarshal(out.Bytes(), &v) != nil || v["mode"] != "local_script" || v["client"] != client || v["version"] != 1.0 || v["lesson_version"] != 1.0 || v["independent_recoveries"] != 2.0 || v["first_request_copies"] != 1.0 || v["application"] != "matched" || v["outcome"] != "recovered" || v["support_after"] != 2.0 {
					t.Fatal("missing verified result")
				}
			} else if status != 1 || out.Len() != 0 {
				t.Fatal("invalid exercise credited")
			}
			if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 {
				t.Fatal("temporary files remained")
			}
		})
	}
}
