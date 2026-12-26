package deleter

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRealMount runs against a filesystem that is really mounted, which needs
// privileges, so CI prepares it: BD_REAL_MOUNT names a folder in which
// cache/app/remote is a mount point.
func TestRealMount(t *testing.T) {
	root := os.Getenv("BD_REAL_MOUNT")
	if root == "" {
		t.Skip("BD_REAL_MOUNT is not set")
	}
	cache := filepath.Join(root, "cache")
	precious := filepath.Join(cache, "app", "remote", "precious.txt")
	junk := []string{filepath.Join(cache, "junk"), filepath.Join(cache, "app", "junk")}
	for _, f := range append(junk, precious) {
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	del := func(keepRoot bool) Result {
		return New(func(Progress) {}).Delete([]Item{{Path: cache, Size: 1, KeepRoot: keepRoot}}, ModePermanent)
	}

	if res := del(false); res.OK != 0 {
		t.Errorf("a folder holding a mount was deleted: %+v", res)
	}
	if res := del(true); res.Failed != 0 {
		t.Errorf("emptying around the mount failed: %+v", res.Failures)
	}
	for _, f := range junk {
		if _, err := os.Lstat(f); !os.IsNotExist(err) {
			t.Errorf("%s was kept", f)
		}
	}
	if _, err := os.Lstat(precious); err != nil {
		t.Fatalf("the mounted filesystem was touched: %v", err)
	}
}
