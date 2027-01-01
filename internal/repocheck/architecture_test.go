package repocheck

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"testing"
)

// Read imports without compiling the packages. This includes platform-specific
// production files even on a builder that cannot execute them.
func TestPackageBoundaries(t *testing.T) {
	repo := os.DirFS("../..")
	owners := map[string]int{}
	data, err := fs.ReadFile(repo, "AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(data)) {
		fields := strings.Split(line, "|")
		if len(fields) < 4 || strings.TrimSpace(fields[2]) == "" {
			continue
		}
		name := strings.Trim(strings.TrimSpace(fields[1]), "`")
		if strings.HasPrefix(name, "internal/") {
			owners[name]++
		}
	}
	seen := map[string]bool{}
	files := token.NewFileSet()
	visit := func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == "testdata" || strings.HasPrefix(entry.Name(), ".") || strings.HasPrefix(entry.Name(), "_") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(file, ".go") || strings.HasPrefix(entry.Name(), "_") || strings.HasPrefix(entry.Name(), ".") {
			return nil
		}
		area := "cmd"
		if rel, ok := strings.CutPrefix(file, "internal/"); ok {
			area, _, _ = strings.Cut(rel, "/")
			seen["internal/"+area] = true
		}
		if strings.HasSuffix(file, "_test.go") {
			return nil
		}
		if area == "journal" {
			return nil
		}
		source, err := fs.ReadFile(repo, file)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(files, file, source, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			name, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			if reason := importViolation(area, name); reason != "" {
				t.Errorf("%s imports %q: %s", files.Position(imp.Pos()), name, reason)
			}
		}
		return nil
	}
	for _, tree := range []string{"cmd", "internal"} {
		if err := fs.WalkDir(repo, tree, visit); err != nil {
			t.Fatal(err)
		}
	}
	for name := range seen {
		if owners[name] != 1 {
			t.Errorf("AGENTS.md needs one owner row for %s, found %d", name, owners[name])
		}
	}
	for name := range owners {
		if !seen[name] {
			t.Errorf("AGENTS.md lists %s without a Go package", name)
		}
	}
}

func importViolation(area, name string) string {
	if name == "database/sql" || strings.HasPrefix(name, "database/sql/") || name == "modernc.org/sqlite" || strings.HasPrefix(name, "modernc.org/sqlite/") {
		return "use the authorized journal operation"
	}
	if area == "trace" {
		const event = "github.com/JFusco/project-lore/internal/event"
		switch name {
		case event:
			return ""
		case "os", "syscall", "net", "io/ioutil":
			return "derive the trace from events without I/O"
		}
		first, _, _ := strings.Cut(name, "/")
		if strings.Contains(first, ".") || strings.HasPrefix(name, "net/") || strings.HasPrefix(name, "os/") {
			return "trace depends on the event contract and pure standard library operations"
		}
	}
	return ""
}
