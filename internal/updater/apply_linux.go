//go:build linux

package updater

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// CanReplaceExecutable reports whether the current process can atomically replace its own Linux binary.
func CanReplaceExecutable(exePath string) bool {
	cleaned := strings.TrimSpace(exePath)
	if cleaned == "" {
		return false
	}
	for _, roPrefix := range []string{"/usr/", "/bin/", "/sbin/", "/snap/", "/nix/store/"} {
		if strings.HasPrefix(cleaned, roPrefix) {
			return false
		}
	}
	info, err := os.Stat(cleaned)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	dir := filepath.Dir(cleaned)
	probe, err := os.CreateTemp(dir, ".mila-write-probe-*")
	if err != nil {
		return false
	}
	probePath := probe.Name()
	_ = probe.Close()
	_ = os.Remove(probePath)
	return true
}

// ApplyAndRelaunch atomically replaces the running Linux binary and spawns the updated process detached.
func ApplyAndRelaunch(stagedPath, currentExePath string, _ int, _ bool) error {
	if strings.TrimSpace(stagedPath) == "" || strings.TrimSpace(currentExePath) == "" {
		return errors.New("missing update path")
	}

	dir := filepath.Dir(currentExePath)
	base := filepath.Base(currentExePath)
	tmpTarget := filepath.Join(dir, fmt.Sprintf(".%s.update-%d", base, os.Getpid()))

	if err := copyFileExecutable(stagedPath, tmpTarget); err != nil {
		_ = os.Remove(tmpTarget)
		return fmt.Errorf("failed to stage replacement binary: %w", err)
	}

	if err := os.Rename(tmpTarget, currentExePath); err != nil {
		_ = os.Remove(tmpTarget)
		return fmt.Errorf("failed to replace executable: %w", err)
	}
	_ = os.Remove(stagedPath)

	cmd := exec.Command(currentExePath)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("updated binary installed, but failed to relaunch: %w", err)
	}
	return nil
}

func copyFileExecutable(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
