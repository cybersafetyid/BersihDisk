package uninstall

import (
	"path/filepath"
	"testing"
)

func TestLauncherOwnsOnlyAppImagesAndIcons(t *testing.T) {
	home := filepath.FromSlash("/home/u")
	h := Host{Env: Env{OS: "linux", Home: home, Vars: map[string]string{}}}
	for p, want := range map[string]bool{
		"/home/u/Applications/Tool.AppImage":  true,
		"/home/u/.local/share/icons/tool.png": true,
		"/home/u/Pictures/me.png":             false,
		"/home/u/projects/tool/run.sh":        false,
	} {
		if got := launcherOwns(h, filepath.FromSlash(p)); got != want {
			t.Errorf("launcherOwns(%s) = %v, want %v", p, got, want)
		}
	}
}
