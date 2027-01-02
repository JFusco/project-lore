package connection

import (
	"strings"
	"testing"
)

const cleanDesktopStart = `{"root":"/project","thread":"fresh","provider":"sample","isolated":true,"servers":1,"unknown_processes":0,"profiles":1,"threads":1,"turns":0,"inferences":0,"tools":0}`

func TestDesktopStartupEvidence(t *testing.T) {
	if id, err := desktopThread([]byte(cleanDesktopStart), "/project", "sample"); id != "fresh" || err != nil {
		t.Fatal("clean startup refused")
	}
	for name, change := range map[string][2]string{
		"account":       {"sample", "openai"},
		"no-server":     {`"servers":1`, `"servers":0`},
		"second-server": {`"servers":1`, `"servers":2`},
		"unidentified":  {`"unknown_processes":0`, `"unknown_processes":1`},
		"shared":        {"true", "false"},
		"missing":       {`"tools":0`, `"unknown":0`},
		"unknown":       {`"inferences":0`, `"inferences":null`},
		"extra":         {`"tools":0`, `"tools":0,"other":0`},
		"duplicates":    {`"tools":0`, `"tools":1,"tools":0`},
		"no-profile":    {`"profiles":1`, `"profiles":0`},
		"other-profile": {`"profiles":1`, `"profiles":2`},
		"mixed":         {`"threads":1`, `"threads":2`},
		"turn":          {`"turns":0`, `"turns":1`},
		"request":       {`"inferences":0`, `"inferences":1`},
		"string-count":  {`"tools":0`, `"tools":"0"`},
		"blank":         {"fresh", " "},
		"control":       {"fresh", `root\u0001`},
		"long":          {"fresh", strings.Repeat("a", 257)},
		"oversize":      {`"fresh"`, `"fresh"` + strings.Repeat(" ", 32<<10)},
	} {
		data := strings.Replace(cleanDesktopStart, change[0], change[1], 1)
		if id, err := desktopThread([]byte(data), "/project", "sample"); id != "" || err != errConnection {
			t.Error("accepted", name)
		}
	}
}

func TestSignedDesktopStart(t *testing.T) {
	clean := strings.Replace(cleanDesktopStart, "sample", "openai", 1)
	if id, err := SignedDesktopStart([]byte(clean), "/project"); id != "fresh" || err != nil {
		t.Fatal("missing observed thread")
	}
	for _, raw := range []string{
		cleanDesktopStart,
		strings.Replace(clean, "/project", "/other", 1),
		strings.Replace(clean, `"unknown_processes":0`, `"unknown_processes":1`, 1),
		strings.Replace(clean, `"turns":0,"inferences":0,"tools":0`, `"turns":1,"inferences":3,"tools":2`, 1),
	} {
		if id, err := SignedDesktopStart([]byte(raw), "/project"); id != "" || err == nil {
			t.Error("unverified startup identified a task")
		}
	}
}
