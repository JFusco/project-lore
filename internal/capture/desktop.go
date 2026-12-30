package capture

import (
	"context"
	"io"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
)

// DesktopHook only observes. No response, transcript access or execution.
func DesktopHook(ctx context.Context, c journal.Checkout, project, binding string, in io.Reader) error {
	expected, err := c.DesktopBinding(ctx, project, 0)
	if err != nil || expected != binding {
		return journal.ErrDenied
	}
	h, err := readHook(in, project)
	if err != nil {
		return err
	}
	if h.Agent != "" || h.AgentType != "" || h.PromptID != "" || h.Name != "SessionStart" && h.Source != "" {
		return journal.ErrDenied
	}
	signal := journal.DesktopSignal{Native: h.Session}
	if h.Name == "SessionStart" {
		if h.Source != "startup" && h.Source != "resume" || h.Prompt != "" {
			return journal.ErrDenied
		}
		signal.Start = h.Source
	} else {
		if h.Name == "PermissionDenied" || h.Name == "PostToolUseFailure" || h.Name == "StopFailure" {
			return journal.ErrDenied
		}
		signal.Callback, err = h.project(event.Live("codex-desktop"))
		if err != nil {
			return err
		}
	}
	return c.RecordDesktop(ctx, binding, signal)
}
