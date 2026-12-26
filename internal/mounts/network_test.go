package mounts

import (
	"reflect"
	"testing"
)

func TestParseNetworkMountinfo(t *testing.T) {
	in := "36 25 8:2 / /home rw shared:1 - ext4 /dev/sda2 rw\n" +
		"40 25 0:40 / /mnt/nas rw shared:2 master:1 - nfs4 nas:/srv rw\n" +
		"41 25 0:41 / /mnt/my\\040share rw - cifs //nas/share rw\n"
	got := parseNetworkMountinfo(in)
	if want := []string{"/mnt/nas", "/mnt/my share"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
