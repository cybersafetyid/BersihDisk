package scanner

import (
	"os"
	"path/filepath"
	"testing"

	"bersihdisk/internal/rules"
)

func TestScanSkipsNetworkSharesUnlessChosen(t *testing.T) {
	root := t.TempDir()
	share := filepath.Join(root, "share")
	for _, dir := range []string{filepath.Join(root, "app"), filepath.Join(share, "app")} {
		deps := filepath.Join(dir, "node_modules")
		if err := os.MkdirAll(deps, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{filepath.Join(dir, "package.json"), filepath.Join(deps, "x.js")} {
			if err := os.WriteFile(f, []byte("{}"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	real := listNetwork
	listNetwork = func() []string { return []string{share} }
	t.Cleanup(func() { listNetwork = real })

	scan := func(dir string) []Item {
		return New(func(Progress) {}).Scan([]string{dir}, []string{rules.CatNodeJS}).Items
	}
	if got := scan(root); len(got) != 1 || got[0].Path != filepath.Join(root, "app", "node_modules") {
		t.Errorf("scan of the drive found %+v", got)
	}
	if got := scan(share); len(got) != 1 {
		t.Errorf("a chosen share found %d items", len(got))
	}
}
