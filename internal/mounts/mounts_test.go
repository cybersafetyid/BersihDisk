package mounts

import (
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestParseMountinfo(t *testing.T) {
	got := parseMountinfo("22 1 8:2 / / rw - ext4 /dev/sda2 rw\n" +
		`40 22 0:35 / /home/me/My\040NAS rw shared:1 - fuse.sshfs nas: rw` + "\n")
	if want := []string{"/", "/home/me/My NAS"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestListIncludesRoot(t *testing.T) {
	want := "/"
	switch runtime.GOOS {
	case "windows":
		want = os.Getenv("SystemDrive") + `\`
	case "darwin", "linux":
	default:
		t.Skip("no mount table on this OS")
	}
	for _, m := range List() {
		if strings.EqualFold(m, want) {
			return
		}
	}
	t.Errorf("%q is missing from %q", want, List())
}

func TestSplitMultiString(t *testing.T) {
	got := splitMultiString([]uint16{'C', ':', '\\', 0, 'D', ':', '\\', 0, 0})
	if want := []string{`C:\`, `D:\`}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
