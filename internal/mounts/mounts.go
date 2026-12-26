// Package mounts reads the operating system's mount table, so a disk or share
// mounted anywhere — not only in the usual places — can be recognised.
package mounts

import (
	"strconv"
	"strings"
	"unicode/utf16"
)

// networkFS are the Linux filesystem types that live on another machine.
var networkFS = map[string]bool{
	"nfs": true, "nfs4": true, "cifs": true, "smb3": true, "smbfs": true, "afs": true,
	"ncpfs": true, "ceph": true, "glusterfs": true, "davfs": true,
	"fuse.sshfs": true, "fuse.rclone": true, "fuse.davfs": true, "fuse.glusterfs": true,
	"fuse.s3fs": true,
}

// parseNetworkMountinfo is parseMountinfo limited to network filesystems. The
// type is the first field after the " - " separator.
func parseNetworkMountinfo(content string) []string {
	var out []string
	for _, line := range strings.Split(content, "\n") {
		before, after, ok := strings.Cut(line, " - ")
		f, t := strings.Fields(before), strings.Fields(after)
		if ok && len(f) >= 5 && len(t) >= 1 && networkFS[t[0]] {
			out = append(out, unescape(f[4]))
		}
	}
	return out
}

// splitMultiString splits the NUL-separated, doubly-terminated UTF-16 list
// Windows returns.
func splitMultiString(b []uint16) []string {
	var out []string
	start := 0
	for i, c := range b {
		if c != 0 {
			continue
		}
		if i > start {
			out = append(out, string(utf16.Decode(b[start:i])))
		}
		start = i + 1
	}
	return out
}

// parseMountinfo extracts the mount points from Linux's /proc/self/mountinfo,
// whose fifth field is the mount point with spaces and the like octal-escaped.
// It lives here rather than in the Linux file so it is tested on every OS.
func parseMountinfo(content string) []string {
	var out []string
	for _, line := range strings.Split(content, "\n") {
		if f := strings.Fields(line); len(f) >= 5 {
			out = append(out, unescape(f[4]))
		}
	}
	return out
}

func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if v, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(v))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
