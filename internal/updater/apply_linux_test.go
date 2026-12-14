//go:build linux

package updater

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCanReplaceExecutableLinux(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "Mila")
	if err := os.WriteFile(exe, []byte{0x7f, 'E', 'L', 'F'}, 0o755); err != nil {
		t.Fatal(err)
	}
	if !CanReplaceExecutable(exe) {
		t.Fatalf("expected writable temp executable %s to be replaceable", exe)
	}
	if CanReplaceExecutable("/usr/bin/Mila") {
		t.Fatalf("expected system /usr/bin path not to be replaceable")
	}
	if CanReplaceExecutable("") {
		t.Fatalf("expected empty path not to be replaceable")
	}
}
