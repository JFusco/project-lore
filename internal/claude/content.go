package claude

import (
	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/stream"
)

func model(f stream.Fields) content.Value {
	v := content.Filter(f.Text("model"))
	if v.Redacted {
		return content.Value{}
	}
	return content.Value{Model: v.Text}
}
func reply(f stream.Fields) content.Value {
	v := f.Display("result")
	usage := stream.Object(f["usage"])
	v.Input = usage.Count("input_tokens")
	v.Output = usage.Count("output_tokens")
	return v
}
