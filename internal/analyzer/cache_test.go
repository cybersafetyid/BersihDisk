package analyzer

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCacheSkipsAMeasuredFolderUntilForgotten(t *testing.T) {
	root := t.TempDir()
	inner := filepath.Join(root, "a", "b")
	big := filepath.Join(inner, "big")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(big, make([]byte, cacheFrom+1), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := NewCache()
	size := func(dir string) int64 {
		a := New(func(Progress) {})
		a.Cache = cache
		res, err := a.List(dir)
		if err != nil || len(res.Entries) != 1 {
			t.Fatalf("%s: %+v %v", dir, res.Entries, err)
		}
		return res.Entries[0].Size
	}
	want := int64(cacheFrom + 1)
	if got := size(root); got != want {
		t.Fatalf("first listing = %d, want %d", got, want)
	}
	if err := os.Remove(big); err != nil {
		t.Fatal(err)
	}
	// The inner folder was measured with its parent, so it is not walked again.
	if got := size(filepath.Join(root, "a")); got != want {
		t.Errorf("cached = %d, want %d", got, want)
	}
	cache.Forget([]string{big})
	if got := size(filepath.Join(root, "a")); got != 0 {
		t.Errorf("after Forget = %d, want 0", got)
	}
}

func TestListCountsUnreadableFolders(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("file modes do not keep this user out")
	}
	root := t.TempDir()
	locked := filepath.Join(root, "a", "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(locked, 0o755) }()
	res, err := New(func(Progress) {}).List(root)
	if err != nil || res.Denied != 1 {
		t.Errorf("denied = %d, err %v", res.Denied, err)
	}
}
