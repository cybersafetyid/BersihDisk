package safety

import (
	"path/filepath"
	"testing"
)

// A whole app-data or sync container is never removable, its contents are.
func TestGuardKeepsContainersButNotTheirContents(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, rel := range []string{"Library/Application Support", "Library/Mobile Documents", "AppData/Local/Programs", "OneDrive"} {
		dir := filepath.Join(home, filepath.FromSlash(rel))
		if _, blocked := Guard(dir); !blocked {
			t.Errorf("Guard(%q) allowed the whole container", rel)
		}
		if reason, blocked := Guard(filepath.Join(dir, "SomeApp")); blocked {
			t.Errorf("Guard blocked the content of %q: %s", rel, reason)
		}
	}
}
