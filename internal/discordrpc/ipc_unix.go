//go:build !windows

package discordrpc

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

func dialIPC(timeout time.Duration) (net.Conn, error) {
	dirs := candidateDirs()
	for _, dir := range dirs {
		for i := 0; i < 10; i++ {
			sockPath := filepath.Join(dir, fmt.Sprintf("discord-ipc-%d", i))
			if _, err := os.Stat(sockPath); err != nil {
				continue
			}
			conn, err := net.DialTimeout("unix", sockPath, timeout)
			if err == nil {
				return conn, nil
			}
		}
	}
	return nil, fmt.Errorf("discord ipc socket not found")
}

func candidateDirs() []string {
	seen := make(map[string]struct{})
	var out []string
	add := func(p string) {
		if p == "" {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}

	xdg := os.Getenv("XDG_RUNTIME_DIR")
	add(xdg)
	if xdg != "" {
		add(filepath.Join(xdg, "app", "com.discordapp.Discord"))
		add(filepath.Join(xdg, "app", "com.discordapp.DiscordCanary"))
		add(filepath.Join(xdg, "app", "dev.vencord.Vesktop"))
		add(filepath.Join(xdg, "snap.discord"))
	}
	add(os.Getenv("TMPDIR"))
	add(os.Getenv("TMP"))
	add(os.Getenv("TEMP"))
	add("/tmp")
	return out
}
