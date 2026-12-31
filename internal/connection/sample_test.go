package connection

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/JFusco/project-lore/internal/journal"
)

func project(t *testing.T) (string, journal.Checkout, journal.Lesson) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"project", "store"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	root := filepath.Join(dir, "project")
	reg, err := journal.OpenRegistry(t.Context(), filepath.Join(dir, "store"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reg.Close() })
	c, l, err := sample(t.Context(), reg, root)
	if err != nil {
		t.Fatal(err)
	}
	return root, c, l
}

func TestSample(t *testing.T) {
	_, _, l := project(t)
	if l.State != "approved" || l.Client != "supervised" || l.Advice != journal.LayoutAdvice {
		t.Fatal("missing sample approval")
	}
}
