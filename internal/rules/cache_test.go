package rules

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCacheMatcher(t *testing.T) {
	home := t.TempDir()
	mk := func(rel string) string {
		p := filepath.Join(home, filepath.FromSlash(rel))
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	touch := func(rel string) {
		mk(filepath.Dir(rel))
		if err := os.WriteFile(filepath.Join(home, filepath.FromSlash(rel)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	touch("app/package.json")
	touch("Documents/thesis.docx")
	mk("app/node_modules/react")
	mk("notes/node_modules")  // no package.json beside it
	mk("photos/build")        // a name alone is not enough
	mk(".npm/_cacache/index") // a known cache location
	mk(".m2/repository")      // may hold local artifacts
	mk(".cache/huggingface")  // opt-in category

	m := NewCacheMatcher(home)
	for rel, want := range map[string]bool{
		"app/node_modules":       true,
		"app/node_modules/react": true,
		".npm/_cacache":          true,
		".npm/_cacache/index":    true,
		"app":                    false,
		"app/package.json":       false,
		"Documents":              false,
		"Documents/thesis.docx":  false,
		"notes/node_modules":     false,
		"photos/build":           false,
		".m2/repository":         false,
		".cache/huggingface":     false,
		".npm":                   false,
	} {
		if got := m.Match(filepath.Join(home, filepath.FromSlash(rel))); got != want {
			t.Errorf("Match(%q) = %v, want %v", rel, got, want)
		}
	}
}
