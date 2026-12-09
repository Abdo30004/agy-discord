//go:build windows

package ipc

import (
	"fmt"
	"io"
	"os"
)

func dialDiscordPipe() (io.ReadWriteCloser, error) {
	var lastErr error
	for i := 0; i < 10; i++ {
		pipePath := fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, i)
		f, err := os.OpenFile(pipePath, os.O_RDWR, 0)
		if err == nil {
			return f, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("no running Discord IPC pipe found (discord-ipc-0..9): %w", lastErr)
}
