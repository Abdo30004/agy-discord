//go:build !windows

package ipc

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"
)

func dialDiscordPipe() (io.ReadWriteCloser, error) {
	dirs := []string{}
	for _, env := range []string{"XDG_RUNTIME_DIR", "TMPDIR", "TMP", "TEMP"} {
		if v := os.Getenv(env); v != "" {
			dirs = append(dirs, v)
		}
	}
	dirs = append(dirs, "/tmp")

	var lastErr error
	for _, dir := range dirs {
		for i := 0; i < 10; i++ {
			candidates := []string{
				filepath.Join(dir, fmt.Sprintf("discord-ipc-%d", i)),
				filepath.Join(dir, "app", "com.discordapp.Discord", fmt.Sprintf("discord-ipc-%d", i)),
			}
			for _, sock := range candidates {
				conn, err := net.DialTimeout("unix", sock, 500*time.Millisecond)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
		}
	}
	return nil, fmt.Errorf("no running Discord IPC socket found: %w", lastErr)
}
