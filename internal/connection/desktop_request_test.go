package connection

import (
	"strconv"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/delivery"
)

func TestDesktopRequestBoundary(t *testing.T) {
	const ids = `"session_id":"root","thread_id":"root","turn_id":"one"`
	const frame = `{"type":"message","role":"user","content":[{"type":"input_text","text":"<environment_context>\n<cwd>/scratch</cwd>\n</environment_context>"}]},`
	const input = `"input":[` + frame + `{"type":"message","role":"user","content":[{"type":"input_text","text":"Check the JSON layout."}]}]`
	body := func(suffix string) []byte { return []byte(`{` + input + `,"client_metadata":{` + ids + suffix + `}}`) }
	desk := session{native: "root", turn: "one", phase: firstRequest, producer: true, launch: delivery.Launch{Client: "codex-desktop", Root: "/scratch", Prompt: task, IsolatedRoot: true, SyntheticFixture: true}}
	cli := desk
	cli.launch.Client = "codex-cli"
	for _, origin := range []string{"Codex", "Codex Desktop"} {
		request := body(`,"originator":"` + origin + `"`)
		if cli.confirm(t.Context(), request) == nil {
			t.Error("CLI credited a Desktop request")
		}
		fresh := desk
		if fresh.confirm(t.Context(), request) != nil {
			t.Error("refused isolated Desktop request")
		}
	}
	const origin = `,"originator":"Codex"`
	nested := func(fields string) string {
		return origin + `,"x-codex-turn-metadata":` + strconv.Quote("{"+ids+fields+"}")
	}
	for _, name := range []string{"codex_exec", "codex_cli_rs"} {
		label := `,"originator":` + strconv.Quote(name)
		inner := `,"x-codex-turn-metadata":` + strconv.Quote("{"+ids+label+"}")
		if cli.confirm(t.Context(), body(label)) != nil || cli.confirm(t.Context(), body(label+inner)) != nil || cli.confirm(t.Context(), body(inner)) == nil {
			t.Errorf("unexpected CLI origin policy for %s", name)
		}
	}
	valid := string(body(origin))
	for fault, raw := range map[string]string{
		"absent environment": strings.Replace(valid, frame, "", 1),
		"wrong checkout":     strings.Replace(valid, "/scratch", "/elsewhere", 1),
		"replayed input":     strings.Replace(valid, `"type":"message"`, `"isReplay":true,"type":"message"`, 1),
		"delegated part":     strings.Replace(valid, `"type":"input_text"`, `"parent_thread_id":"parent","type":"input_text"`, 1),
	} {
		candidate := desk
		if raw == valid || candidate.confirm(t.Context(), []byte(raw)) == nil {
			t.Errorf("accepted %s", fault)
		}
	}
	for name, extra := range map[string]string{
		"missing": "", "cli": `,"originator":"codex_exec"`,
		"extension": `,"originator":"codex_vscode"`, "lookalike": `,"originator":"orca_desktop"`,
		"fork": origin + `,"parent_thread_id":"previous"`, "null": `,"originator":null`,
		"nested CLI":       nested(`,"originator":"codex_exec"`),
		"nested delegated": nested(`,"x-openai-subagent":"child"`),
		"unclassified":     origin + `,"source":"background"`,
	} {
		if desk.confirm(t.Context(), body(extra)) == nil {
			t.Errorf("credited %s", name)
		}
	}
}
