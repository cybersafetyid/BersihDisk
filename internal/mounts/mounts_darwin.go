package mounts

import "golang.org/x/sys/unix"

// List returns every mount point, or nil when the table cannot be read.
// MNT_NOWAIT uses cached data, so an unreachable network share cannot stall it.
func List() []string { return list(0) }

// Network returns the mount points of filesystems that are not local: network
// shares and automounts.
func Network() []string { return list(unix.MNT_LOCAL) }

// list returns the mount points lacking every flag in without.
func list(without uint32) []string {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil {
		return nil
	}
	buf := make([]unix.Statfs_t, n+8) // room for a disk mounted in between
	n, err = unix.Getfsstat(buf, unix.MNT_NOWAIT)
	if err != nil {
		return nil
	}
	out := make([]string, 0, n)
	for _, st := range buf[:n] {
		if without != 0 && st.Flags&without != 0 {
			continue
		}
		out = append(out, unix.ByteSliceToString(st.Mntonname[:]))
	}
	return out
}
