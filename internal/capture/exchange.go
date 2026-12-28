package capture

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/journal"
)

type identity struct {
	Run      string `json:"run_id"`
	Stage    string
	Revision *int   `json:"handoff_revision"`
	Target   string `json:"target_fingerprint"`
}
type transport struct {
	Kind     string
	Identity identity
	Digest   string `json:"canonical_sha256"`
	Size     int    `json:"wire_bytes"`
}
type side struct{ kind, model, text string }
type dispatch struct {
	journal.Dispatch
	transport
	side
}

func (i identity) matches(j identity) bool {
	return i.Run == j.Run && i.Stage == j.Stage && i.Target != "" && i.Target == j.Target &&
		i.Revision != nil && j.Revision != nil && *i.Revision == *j.Revision
}

func request(dir *os.Root, run reviewState, stage string) (dispatch, error) {
	var d dispatch
	var agent struct{ Provider, Model string }
	if err := readJSON(dir, "agent.json", 4096, &agent); err != nil {
		return d, err
	}
	if err := readJSON(dir, "input-transport.json", 4096, &d.transport); err != nil {
		return d, err
	}
	id := d.Identity
	if id.Run != run.ID || id.Stage != stage || id.Revision == nil || id.Target == "" {
		return d, errReceipt
	}
	d.Client = map[string]string{"codex": "codex-cli", "claude": "claude-code"}[agent.Provider]
	if d.Client == "" {
		return d, errReceipt
	}
	d.Workflow = "review-" + run.Mode
	d.Origin = "delegated"
	d.Stage = stage
	d.Role = map[string]string{"research": "researcher", "review": "reviewer", "recheck": "reviewer", "adjudicate": "coordinator", "repair": "implementer"}[stage]
	d.kind, d.model = "dispatch", agent.Model
	if d.Kind != "inline" && d.Kind != "file-bundle" || d.Size <= 0 || d.Size > 1<<20 || len(d.Digest) != sha256.Size*2 {
		return d, errReceipt
	}
	if _, err := hex.DecodeString(d.Digest); err != nil {
		return d, errReceipt
	}
	if d.Kind == "file-bundle" {
		d.kind = "reference"
	}
	input, err := readFile(dir, "stdin.txt", 1<<20)
	if errors.Is(err, os.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	if len(input) != d.Size {
		return d, errReceipt
	}
	switch d.Kind {
	case "inline":
		sum := sha256.Sum256(input)
		if hex.EncodeToString(sum[:]) != d.Digest {
			return d, errReceipt
		}
		header, body, ok := bytes.Cut(input, []byte("\nCURRENT HANDOFF\n"))
		var packet struct {
			identity
			Mode, Requirements string
		}
		if !ok || json.NewDecoder(bytes.NewReader(body)).Decode(&packet) != nil || !packet.matches(id) || packet.Mode != run.Mode {
			return d, errReceipt
		}
		// Select only actual instruction prose and the requirements field.
		// The rest of the handoff includes source, checks and private metadata.
		first, _, _ := strings.Cut(string(header), "\n")
		if stage == "research" {
			if i := strings.Index(first, ". Examine"); i >= 0 {
				first = first[:i+1]
			}
		}
		d.text = excerpts(first, packet.Requirements)
	case "file-bundle":
		// Keep only the literal instructions between the local path and digest.
		// Never follow a reference or represent packet content as the dispatch.
		_, tail, ok := strings.Cut(string(input), "/evidence/index.json. ")
		prose, suffix, found := strings.Cut(tail, "Canonical prompt SHA-256: ")
		if !ok || !found || d.Digest == "" || suffix != d.Digest+".\n" {
			return d, errReceipt
		}
		d.text = prose
	default:
		return d, errReceipt
	}
	return d, nil
}

type finding struct{ Evidence, Rationale string }
type result struct {
	identity
	Summary               string
	Findings, Assessments []finding
	New                   []finding `json:"new_findings"`
}

// Read only the final structured result of this exact invocation. Never
// infer provider success from exit status or read the Codex tool stream.
// Read errors carry an unsupported side for the caller to use at closure
// or when the output cannot be retried. A matching result without reply
// content returns an empty side.
func (a *call) reply(dir *os.Root) (side, error) {
	m := side{kind: "unsupported"}
	var response result
	var observed string
	if a.dispatch.Client == "claude-code" {
		var envelope struct {
			Failed  bool `json:"is_error"`
			Subtype string
			Models  map[string]json.RawMessage `json:"modelUsage"`
			Output  result                     `json:"structured_output"`
		}
		if err := readJSON(dir, "stdout.log", 4<<20, &envelope); err != nil {
			return m, err
		}
		if envelope.Failed || envelope.Subtype != "success" {
			return m, nil
		}
		response = envelope.Output
		if len(envelope.Models) == 1 {
			for model := range envelope.Models {
				observed = model
			}
		}
	} else if err := readJSON(dir, "last-message.json", 4<<20, &response); err != nil {
		return m, err
	}
	if !response.matches(a.transport.Identity) {
		return m, nil
	}
	pieces := []string{response.Summary}
	for _, group := range [][]finding{response.Findings, response.New, response.Assessments} {
		for _, f := range group {
			for _, text := range []string{f.Evidence, f.Rationale} {
				if text != "" {
					pieces = append(pieces, text)
				}
			}
		}
	}
	text := excerpts(pieces...)
	if strings.TrimSpace(text) == "" {
		return side{}, nil
	}
	return side{kind: "structured", model: observed, text: text}, nil
}

func excerpts(pieces ...string) string {
	// Keep unsafe fields out before combining display excerpts. The journal
	// applies its whole-value filter and session budget to the result too.
	for i, field := range pieces {
		if content.Conversation(field).Redacted {
			pieces[i] = "(Redacted field)"
		}
	}
	return strings.Join(pieces, "\n\n")
}
