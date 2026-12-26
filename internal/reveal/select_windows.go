package reveal

import (
	"os/exec"
	"syscall"
)

// selectInExplorer builds the command line itself: Go would quote the whole
// "/select,<path>" argument when the path has spaces, which Explorer does not
// understand. A Windows file name cannot contain a quote.
func selectInExplorer(path string) *exec.Cmd {
	cmd := exec.Command("explorer")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer /select,"` + path + `"`}
	return cmd
}
