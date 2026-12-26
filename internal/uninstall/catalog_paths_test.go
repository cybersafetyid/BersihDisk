package uninstall

import "testing"

// Folders that hold more than the tool's own files must not be listed whole.
func TestCatalogDoesNotTakeSharedFolders(t *testing.T) {
	shared := map[string]bool{"~/sdk": true, "~/.nuget": true}
	for _, tl := range tools() {
		for _, r := range tl.paths {
			if shared[r.Spec] {
				t.Errorf("%s removes all of %s", tl.id, r.Spec)
			}
		}
	}
}
