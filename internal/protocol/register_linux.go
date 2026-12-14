//go:build linux

package protocol

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func escapeDesktopExecArg(arg string) string {
	var b strings.Builder
	b.Grow(len(arg) + 4)
	b.WriteByte('"')
	for _, r := range arg {
		switch r {
		case '\\', '"', '$', '`':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('"')
	return b.String()
}

func xdgDataHome() (string, error) {
	if env := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); env != "" {
		return env, nil
	}
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return "", errors.New("protocol: cannot determine home directory")
	}
	return filepath.Join(home, ".local", "share"), nil
}

// Register creates a per-user XDG desktop entry for the mila:// URI scheme.
func Register(exePath string) error {
	exePath = strings.TrimSpace(exePath)
	if exePath == "" {
		return errors.New("protocol: empty executable path")
	}
	absExe, err := filepath.Abs(exePath)
	if err == nil {
		exePath = absExe
	}

	dataDir, err := xdgDataHome()
	if err != nil {
		return err
	}
	appsDir := filepath.Join(dataDir, "applications")
	if err := os.MkdirAll(appsDir, 0o755); err != nil {
		return err
	}

	desktopPath := filepath.Join(appsDir, "mila.desktop")
	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=Mila
Comment=Minimalist desktop anime streaming client
Exec=%s %%u
Terminal=false
Categories=AudioVideo;Video;Player;
MimeType=x-scheme-handler/mila;
StartupWMClass=Mila
`, escapeDesktopExecArg(exePath))

	if existing, err := os.ReadFile(desktopPath); err != nil || string(existing) != content {
		if err := os.WriteFile(desktopPath, []byte(content), 0o644); err != nil {
			return err
		}
	}

	if xdgMime, err := exec.LookPath("xdg-mime"); err == nil {
		_ = exec.Command(xdgMime, "default", "mila.desktop", "x-scheme-handler/mila").Run()
	}
	if updateDB, err := exec.LookPath("update-desktop-database"); err == nil {
		_ = exec.Command(updateDB, appsDir).Run()
	}
	return nil
}
