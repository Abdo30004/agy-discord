package ipc

import (
	"encoding/json"
	"io"
	"net"
	"testing"
)

func TestClientHandshakeAndSetActivity(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer serverConn.Close()

	done := make(chan error, 1)
	var received []map[string]any

	go func() {
		defer close(done)
		// 1. Expect handshake
		op, payload, err := readFrame(serverConn)
		if err != nil {
			done <- err
			return
		}
		if op != opHandshake {
			done <- io.ErrUnexpectedEOF
			return
		}
		var hs map[string]any
		_ = json.Unmarshal(payload, &hs)
		received = append(received, hs)

		if err := writeFrame(serverConn, opFrame, map[string]any{
			"cmd": "DISPATCH",
			"evt": "READY",
		}); err != nil {
			done <- err
			return
		}

		// 2. Expect SET_ACTIVITY
		op, payload, err = readFrame(serverConn)
		if err != nil {
			done <- err
			return
		}
		if op != opFrame {
			done <- io.ErrUnexpectedEOF
			return
		}
		var req map[string]any
		_ = json.Unmarshal(payload, &req)
		received = append(received, req)

		if err := writeFrame(serverConn, opFrame, map[string]any{
			"cmd":   "SET_ACTIVITY",
			"nonce": req["nonce"],
		}); err != nil {
			done <- err
			return
		}

		// 3. Expect CLEAR_ACTIVITY
		op, payload, err = readFrame(serverConn)
		if err != nil {
			done <- err
			return
		}
		if op != opFrame {
			done <- io.ErrUnexpectedEOF
			return
		}
		var clr map[string]any
		_ = json.Unmarshal(payload, &clr)
		received = append(received, clr)

		_ = writeFrame(serverConn, opFrame, map[string]any{
			"cmd":   "SET_ACTIVITY",
			"nonce": clr["nonce"],
		})
	}()

	client := NewClientWithDialer("1234567890", func() (io.ReadWriteCloser, error) {
		return clientConn, nil
	})
	defer client.Close()

	err := client.SetActivity(&Activity{
		Details: "Workspace: agy-discord",
		State:   "Running command (CLI)",
	})
	if err != nil {
		t.Fatalf("SetActivity failed: %v", err)
	}
	if !client.Connected() {
		t.Fatalf("expected client to be connected")
	}

	if err := client.ClearActivity(); err != nil {
		t.Fatalf("ClearActivity failed: %v", err)
	}

	if err := <-done; err != nil {
		t.Fatalf("mock server error: %v", err)
	}

	if len(received) != 3 {
		t.Fatalf("expected 3 frames, got %d", len(received))
	}
	if received[0]["client_id"] != "1234567890" {
		t.Fatalf("unexpected handshake client_id: %v", received[0])
	}
	if received[1]["cmd"] != "SET_ACTIVITY" {
		t.Fatalf("unexpected command: %v", received[1])
	}
	clrArgs := received[2]["args"].(map[string]any)
	if clrArgs["activity"] != nil {
		t.Fatalf("expected nil activity on clear, got %v", clrArgs["activity"])
	}
}
