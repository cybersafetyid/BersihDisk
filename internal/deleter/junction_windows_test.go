package deleter

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Junctions are everywhere in Windows dependency folders (pnpm), so deleting a
// folder must remove the junction and leave what it points at.
func TestDeleteLeavesJunctionTargets(t *testing.T) {
	for _, mode := range []string{ModePermanent, ModeTrash} {
		t.Run(mode, func(t *testing.T) {
			target := t.TempDir()
			precious := filepath.Join(target, "precious.txt")
			if err := os.WriteFile(precious, []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(t.TempDir(), "node_modules")
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(dir, "linked"), target).CombinedOutput(); err != nil {
				t.Fatalf("mklink: %v %s", err, out)
			}
			res := New(func(Progress) {}).Delete([]Item{{Path: dir, Size: 1}}, mode)
			if res.Failed != 0 {
				t.Fatalf("delete failed: %+v", res.Failures)
			}
			if _, err := os.Stat(precious); err != nil {
				t.Fatalf("%s delete went through the junction: %v", mode, err)
			}
		})
	}
}
