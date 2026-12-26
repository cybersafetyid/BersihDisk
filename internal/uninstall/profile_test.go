package uninstall

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
)

func TestCleanProfileKeepsPathLinesShared(t *testing.T) {
	edit := ProfileEdit{Lines: []*regexp.Regexp{pathMentions(".cargo/bin")}}
	shared := []string{
		`export PATH="$HOME/.cargo/bin:$HOME/go/bin:$PATH"`,
		`set -gx PATH $HOME/.cargo/bin $HOME/go/bin $PATH`,
		`fish_add_path $HOME/.cargo/bin /opt/tools`,
	}
	for _, line := range shared {
		if _, removed := CleanProfile(line+"\n", edit); len(removed) != 0 {
			t.Errorf("removed a line that adds other folders: %s", line)
		}
	}
	own := []string{
		`export PATH="$HOME/.cargo/bin:$PATH"`,
		`PATH=$PATH:$HOME/.cargo/bin # rust`,
		`set -gx PATH "$HOME/.cargo/bin" $PATH`,
		`fish_add_path -g $HOME/.cargo/bin`,
	}
	for _, line := range own {
		if _, removed := CleanProfile(line+"\n", edit); len(removed) != 1 {
			t.Errorf("kept the tool's own line: %s", line)
		}
	}
}

func TestProfileApplyKeepsSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	real := filepath.Join(dir, "dotfiles-zshrc")
	link := filepath.Join(dir, ".zshrc")
	if err := os.WriteFile(real, []byte("export FOO=1\nalias a=b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	job := profileJob{file: link, edit: ProfileEdit{Lines: []*regexp.Regexp{exportsVar("FOO")}}}
	if _, err := job.apply(); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Lstat(link); err != nil || st.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was replaced: %v", err)
	}
	if got, _ := os.ReadFile(real); string(got) != "alias a=b\n" {
		t.Fatalf("target = %q", got)
	}
}
