package daemon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"time"

	"github.com/Abdo30004/agy-discord/internal/hook"
)

var fastClient = &http.Client{
	Timeout: 350 * time.Millisecond,
}

var controlClient = &http.Client{
	Timeout: 2 * time.Second,
}

// HealthCheck checks whether the local daemon is reachable.
func HealthCheck(listenAddr string) bool {
	resp, err := fastClient.Get("http://" + listenAddr + "/health")
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// EnsureRunning verifies the daemon is up, or spawns a detached daemon process
// using exePath and waits briefly for it to listen.
func EnsureRunning(exePath, listenAddr string) error {
	if HealthCheck(listenAddr) {
		return nil
	}

	cmd := exec.Command(exePath, "daemon")
	configureDetached(cmd)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("spawn daemon: %w", err)
	}
	_ = cmd.Process.Release()

	deadline := time.Now().Add(1500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if HealthCheck(listenAddr) {
			return nil
		}
		time.Sleep(40 * time.Millisecond)
	}
	return fmt.Errorf("daemon did not become ready on %s", listenAddr)
}

// SendEvent posts a sanitized hook event to the daemon.
func SendEvent(listenAddr string, ev hook.SanitizedEvent) error {
	body, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	resp, err := fastClient.Post("http://"+listenAddr+"/event", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("daemon returned status %d", resp.StatusCode)
	}
	return nil
}

// FetchStatus queries GET /status on the running daemon.
func FetchStatus(listenAddr string) (StatusResponse, error) {
	var out StatusResponse
	resp, err := controlClient.Get("http://" + listenAddr + "/status")
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("status returned HTTP %d", resp.StatusCode)
	}
	err = json.NewDecoder(resp.Body).Decode(&out)
	return out, err
}

// Reload tells the running daemon to re-read config.json and refresh Rich Presence.
func Reload(listenAddr string) error {
	resp, err := controlClient.Post("http://"+listenAddr+"/reload", "application/json", nil)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("reload returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// Shutdown requests a graceful daemon stop.
func Shutdown(listenAddr string) error {
	resp, err := controlClient.Post("http://"+listenAddr+"/shutdown", "application/json", nil)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	return nil
}
