package mounts

import "os"

// List returns every mount point (bind mounts included), or nil when the table
// cannot be read.
func List() []string {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil
	}
	return parseMountinfo(string(data))
}
