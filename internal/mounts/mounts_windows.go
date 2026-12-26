package mounts

import "golang.org/x/sys/windows"

// List returns every drive root and mounted folder of every volume (the
// documented FindFirstVolume + GetVolumePathNamesForVolumeName walk), or nil when
// the volumes cannot be enumerated.
func List() []string {
	name := make([]uint16, windows.MAX_PATH)
	h, err := windows.FindFirstVolume(&name[0], uint32(len(name)))
	if err != nil {
		return nil
	}
	defer windows.FindVolumeClose(h)

	var out []string
	paths := make([]uint16, 32*1024)
	for {
		var n uint32
		if windows.GetVolumePathNamesForVolumeName(&name[0], &paths[0], uint32(len(paths)), &n) == nil {
			out = append(out, splitMultiString(paths[:n])...)
		}
		if windows.FindNextVolume(h, &name[0], uint32(len(name))) != nil {
			return out
		}
	}
}

// Network returns nothing: a mapped share is a drive of its own, which a walk of
// another drive never enters.
func Network() []string { return nil }
