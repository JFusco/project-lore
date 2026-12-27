package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Check relative links with the wiki moved out of the checkout in mind.
func TestWikiLinks(t *testing.T) {
	root := filepath.Join("..", "..", "wiki")
	links := regexp.MustCompile(`\]\(([^)]+)\)`)
	found := map[string]bool{}
	var visit func(string)
	visit = func(name string) {
		if found[name] {
			return
		}
		found[name] = true
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range links.FindAllSubmatch(data, -1) {
			ref := string(m[1])
			target := filepath.Join(filepath.Dir(name), ref)
			if filepath.IsAbs(ref) || !filepath.IsLocal(target) || !strings.HasSuffix(target, ".md") {
				t.Fatalf("invalid wiki link from %s", name)
			}
			visit(target)
		}
	}
	visit("INDEX.md")
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		// Merged PRs create standalone journal entries with frontmatter links.
		// The managed wiki checker validates those relationships.
		if filepath.Dir(rel) == "journal" && strings.Contains(d.Name(), "-pr-") {
			return nil
		}
		if strings.HasSuffix(p, ".md") && !found[rel] {
			t.Errorf("unreachable wiki page %s", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
