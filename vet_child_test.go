package main

import (
	"os"
	"path/filepath"
	"testing"

	"bersihdisk/internal/safety"
	"bersihdisk/internal/scanner"
)

func TestVetDeleteGradesAChildAgain(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "Chromium.app")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	a := &App{scanItems: map[string]scanner.Item{root: {Path: root, Level: safety.Safe}}}

	items, denied, _ := a.vetDelete(DeleteRequest{Paths: []string{child}, Mode: "permanent"})
	if len(items) != 0 || len(denied) != 1 {
		t.Fatalf("an app bundle inside a safe folder needs an acknowledgement: %v %v", items, denied)
	}
	items, _, mode := a.vetDelete(DeleteRequest{Paths: []string{child}, Mode: "permanent", Acknowledged: true})
	if len(items) != 1 || mode != "trash" {
		t.Errorf("acknowledged: items %v, mode %q", items, mode)
	}
}
