package deleter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPermanentDeleteRemovesReadOnlyFolders(t *testing.T) {
	root := filepath.Join(t.TempDir(), "mod")
	sub := filepath.Join(root, "pkg", "inner")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "a.go"), []byte("x"), 0o444); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{sub, filepath.Dir(sub), root} {
		if err := os.Chmod(d, 0o555); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { // let TempDir clean up if the delete failed
		for _, d := range []string{root, filepath.Dir(sub), sub} {
			_ = os.Chmod(d, 0o755)
		}
	})

	res := New(func(Progress) {}).Delete([]Item{{Path: root, Size: 1}}, ModePermanent)

	if res.Failed != 0 {
		t.Fatalf("delete failed: %+v", res.Failures)
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		t.Fatalf("folder still there: %v", err)
	}
}
