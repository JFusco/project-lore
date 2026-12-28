package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/journal"
)

func printLessons(out io.Writer, lessons []journal.Lesson, machine bool) error {
	if machine {
		return json.NewEncoder(out).Encode(struct {
			Version int              `json:"version"`
			Lessons []journal.Lesson `json:"lessons"`
		}{1, lessons})
	}
	var b bytes.Buffer
	if len(lessons) == 0 {
		fmt.Fprintln(&b, "No approved lessons matched.")
	}
	for _, l := range lessons {
		fmt.Fprintf(&b, "Lesson %d · revision %d · %s\n  %s\n", l.ID, l.Revision, l.State, l.Topic)
		if l.Advice != "" {
			fmt.Fprintf(&b, "  %s\n", l.Advice)
		}
		if l.Reason != "" {
			fmt.Fprintf(&b, "  Reason · %s\n", l.Reason)
		}
		fmt.Fprintf(&b, "  Source · %s · group %d\n", l.Client, l.Group)
	}
	_, err := b.WriteTo(out)
	return err
}

func printLessonAction(out io.Writer, id int64, action string, machine bool) error {
	if machine {
		return json.NewEncoder(out).Encode(struct {
			Version int    `json:"version"`
			ID      int64  `json:"id"`
			Action  string `json:"action"`
		}{1, id, action})
	}
	label := map[string]string{"expose": "delivery acknowledged", "link": "case linked · awaiting check", "suspend": "suspended", "forget": "group forgotten"}
	_, err := fmt.Fprintf(out, "Lesson %d · %s\n", id, label[action])
	return err
}

func printUsageReport(out io.Writer, r journal.LessonStatus, machine bool) error {
	if machine {
		return json.NewEncoder(out).Encode(struct {
			Version int `json:"version"`
			journal.LessonStatus
		}{1, r})
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "Lesson %d · %s\n", r.ID, r.State)
	if len(r.Receipts) == 0 {
		fmt.Fprintln(&b, "  No session retrievals recorded.")
	}
	for _, u := range r.Receipts {
		fmt.Fprintf(&b, "  Session %d · retrieved", u.Session)
		if u.Exposed {
			fmt.Fprint(&b, " · delivered")
		}
		if u.Case != 0 {
			fmt.Fprintf(&b, " · case %d", u.Case)
		}
		fmt.Fprintf(&b, "\n  Use · %s      Outcome · %s\n", u.Use, u.Outcome)
	}
	_, err := b.WriteTo(out)
	return err
}
