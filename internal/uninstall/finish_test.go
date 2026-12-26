package uninstall

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestWaitRemovedWaitsForTheUninstaller(t *testing.T) {
	_, host, _ := sandbox(t)
	inv := New(host)
	inv.finishWait, inv.finishPoll = 50*time.Millisecond, time.Millisecond
	program := filepath.Join(t.TempDir(), "uninstall.exe")
	write(t, program, "x")

	inv.keyExists = func(string) bool { return true }
	if inv.waitRemoved(context.Background(), "key", program) == nil {
		t.Error("an uninstaller that left its key and program behind must not count as finished")
	}
	if err := inv.waitRemoved(context.Background(), "key", program+".gone"); err != nil {
		t.Errorf("program removed: %v", err)
	}
	left := 3
	inv.keyExists = func(string) bool { left--; return left > 0 }
	if err := inv.waitRemoved(context.Background(), "key", "msiexec"); err != nil {
		t.Errorf("key removed later: %v", err)
	}
}

func TestPathEntriesMatchUnexpandedVariables(t *testing.T) {
	t.Setenv("USERPROFILE", `C:\Users\u`)
	got, gone := dropPathEntries(`%USERPROFILE%\.cargo\bin;%UNSET_VAR%\x;C:\b`, []string{`C:\Users\u\.cargo\bin`}, ";")
	if got != `%UNSET_VAR%\x;C:\b` || len(gone) != 1 {
		t.Errorf("got %q, dropped %q", got, gone)
	}
}

func TestGoBinsUsesGoEnv(t *testing.T) {
	home, host, run := sandbox(t)
	t.Setenv("GOBIN", "")
	write(t, filepath.Join(home, "gp", "bin", "tool"), "x")
	write(t, filepath.Join(home, "shared", "script"), "#!/bin/sh")
	run.bins["go"] = "/usr/bin/go"

	run.outputs["go env -json GOBIN GOPATH"] = `{"GOBIN":"","GOPATH":"` + filepath.ToSlash(filepath.Join(home, "gp")) + `"}`
	pkgs, err := goBins{}.List(context.Background(), host)
	if err != nil || len(pkgs) != 1 || pkgs[0].Name != "tool" {
		t.Errorf("GOPATH/bin: %v %v", pkgs, err)
	}

	// A shared GOBIN lists only programs built by Go.
	run.outputs["go env -json GOBIN GOPATH"] = `{"GOBIN":"` + filepath.ToSlash(filepath.Join(home, "shared")) + `"}`
	pkgs, err = goBins{}.List(context.Background(), host)
	if err != nil || len(pkgs) != 0 {
		t.Errorf("shared GOBIN: %v %v", pkgs, err)
	}
}
