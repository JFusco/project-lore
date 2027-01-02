package connection

import (
	"errors"
	"strings"
	"testing"
)

// The two native records and two project hooks are independent observations.
// A prompt body and a model request are unnecessary to attribute this refusal.
const suggestions = `{"root":"/project","thread":"root","provider":"openai","isolated":true,
 "servers":1,"unknown_processes":0,"profiles":1,"threads":1,"turns":1,"inferences":0,"tools":0,
 "before_send":[
 {"type":"session_configured","thread":"root","thread_source":"ambient_suggestions"},
 {"type":"task_started","thread":"root","turn":"one"},
 {"type":"SessionStart","source":"startup","session":"root","cwd":"/project"},
 {"type":"UserPromptSubmit","session":"root","turn":"one","cwd":"/project"}
 ]}`

func TestSignedDesktopSuggestions(t *testing.T) {
	id, err := SignedDesktopStart([]byte(suggestions), "/project")
	if id != "" || !errors.Is(err, ErrDesktopSuggestions) || !errors.Is(err, errConnection) {
		t.Fatalf("wanted a specific refusal, got %q, %v", id, err)
	}
	if id, err := desktopThread([]byte(strings.Replace(suggestions, "openai", "sample", 1)), "/project", "sample"); id != "" || err != errConnection {
		t.Error("accepted activity on the scripted route")
	}
	for name, pair := range map[string][2]string{
		"missing record":       {`{"type":"task_started","thread":"root","turn":"one"},`, ""},
		"repeated config":      {`"type":"task_started"`, `"type":"session_configured"`},
		"invalid turn":         {`"turn":"one"`, `"turn":" "`},
		"wrong submit project": {`"turn":"one","cwd":"/project"`, `"turn":"one","cwd":"/other"`},
		"late claim":           {`"before_send"`, `"after_send"`},
		"source only":          {`"before_send"`, `"thread_source"`},
		"other thread source":  {"ambient_suggestions", "ordinary"},
		"wrong config":         {`"thread":"root","thread_source"`, `"thread":"foreign","thread_source"`},
		"changed thread":       {`"task_started","thread":"root"`, `"task_started","thread":"other"`},
		"startup hook":         {`"startup","session":"root"`, `"startup","session":"other"`},
		"submission hook":      {`"UserPromptSubmit","session":"root"`, `"UserPromptSubmit","session":"other"`},
		"other turn":           {`"turn":"one"`, `"turn":"two"`},
		"missing turn":         {`"turn":"one"`, `"turn":null`},
		"wrong project":        {`"cwd":"/project"`, `"cwd":"/other"`},
		"resumed":              {"startup", "resume"},
		"missing submit":       {"UserPromptSubmit", "SessionStart"},
		"extra evidence":       {`"before_send":[`, `"before_send":[{},`},
		"hidden fork":          {`"thread_source":`, `"fork":true,"thread_source":`},
		"duplicate source":     {`"thread_source":`, `"thread_source":null,"thread_source":`},
		"prompt body":          {`"turn":"one","cwd"`, `"prompt":"secret","turn":"one","cwd"`},
		"replayed":             {`"turn":"one","cwd"`, `"isReplay":true,"turn":"one","cwd"`},
		"multiple":             {`"threads":1`, `"threads":2`},
		"extra turn":           {`"turns":1`, `"turns":2`},
		"no turn":              {`"turns":1`, `"turns":0`},
		"uncertain process":    {`"unknown_processes":0`, `"unknown_processes":1`},
		"request":              {`"inferences":0`, `"inferences":1`},
		"tool":                 {`"tools":0`, `"tools":1`},
		"wrong provider":       {"openai", "sample"},
	} {
		raw := strings.Replace(suggestions, pair[0], pair[1], 1)
		id, err := SignedDesktopStart([]byte(raw), "/project")
		if raw == suggestions || id != "" || err != errConnection {
			t.Errorf("%s: wanted generic refusal", name)
		}
	}
}
