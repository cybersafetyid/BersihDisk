//go:build !windows

package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileBytesIgnoresHolesInSparseFiles(t *testing.T) {
	p := filepath.Join(t.TempDir(), "disk.img")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(1 << 30); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := FileBytes(info); got > 1<<20 {
		t.Errorf("an empty 1 GiB sparse file counts %d bytes", got)
	}
}
