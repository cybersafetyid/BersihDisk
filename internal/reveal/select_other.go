//go:build !windows

package reveal

import "os/exec"

// selectInExplorer is only reached on Windows.
func selectInExplorer(path string) *exec.Cmd {
	return exec.Command("explorer", "/select,"+path)
}
