package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

// A mount point on the same device as its parent (macOS data volume, Linux bind
// mount) must not be measured twice.
func TestSizesSkipMountPointsOnTheSameDevice(t *testing.T) {
	root := t.TempDir()
	mounted := filepath.Join(root, "Data")
	if err := os.Mkdir(mounted, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{filepath.Join(root, "own"), filepath.Join(mounted, "foreign")} {
		if err := os.WriteFile(f, make([]byte, 100), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	all := Sizes([]string{root})[0]

	real := listMounts
	listMounts = func() []string { return []string{mounted} }
	t.Cleanup(func() { listMounts = real })

	if got := Sizes([]string{root})[0]; got != all/2 {
		t.Errorf("size = %d, want %d", got, all/2)
	}
	// Measuring the mounted folder itself still works.
	if got := Sizes([]string{mounted})[0]; got != all/2 {
		t.Errorf("mount size = %d, want %d", got, all/2)
	}
}
