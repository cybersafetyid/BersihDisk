//go:build !darwin && !linux && !windows

package mounts

// List returns nothing: there is no supported mount table on this OS.
func List() []string { return nil }
