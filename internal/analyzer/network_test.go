package analyzer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListSkipsNetworkMounts(t *testing.T) {
	root := t.TempDir()
	share := filepath.Join(root, "share")
	if err := os.MkdirAll(share, 0o755); err != nil {
		t.Fatal(err)
	}
	defer func(old func() []string) { listNetwork = old }(listNetwork)
	listNetwork = func() []string { return []string{share} }

	res, err := New(func(Progress) {}).List(root)
	if err != nil || len(res.Entries) != 1 || !res.Entries[0].Skipped {
		t.Errorf("entries %+v, err %v", res.Entries, err)
	}
}
