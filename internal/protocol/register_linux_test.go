//go:build linux

package protocol

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegisterLinuxDesktopEntry(t *testing.T) {
	tmpHome := t.TempDir()
	tmpBinDir := filepath.Join(tmpHome, "bin")
	if err := os.MkdirAll(tmpBinDir, 0o755); err != nil {
		t.Fatal(err)
	}
	exePath := filepath.Join(tmpBinDir, "Mila App")
	if err := os.WriteFile(exePath, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("XDG_DATA_HOME", filepath.Join(tmpHome, "data"))
	t.Setenv("PATH", "") // isolate from host xdg-mime / desktop DB mutations

	if err := Register(exePath); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	desktopPath := filepath.Join(tmpHome, "data", "applications", "mila.desktop")
	raw, err := os.ReadFile(desktopPath)
	if err != nil {
		t.Fatalf("expected desktop entry at %s: %v", desktopPath, err)
	}
	body := string(raw)
	if !strings.Contains(body, `MimeType=x-scheme-handler/mila;`) {
		t.Fatalf("missing mime type in desktop entry:\n%s", body)
	}
	wantExec := `Exec="` + exePath + `" %u`
	if !strings.Contains(body, wantExec) {
		t.Fatalf("expected %q in desktop entry:\n%s", wantExec, body)
	}
}
