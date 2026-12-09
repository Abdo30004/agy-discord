package ipc

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

const (
	opHandshake uint32 = 0
	opFrame     uint32 = 1
	opClose     uint32 = 2
	opPing      uint32 = 3
	opPong      uint32 = 4

	maxFrameSize = 1024 * 1024 // 1 MiB safety limit
)

// Activity mirrors the Discord Rich Presence activity payload.
type Activity struct {
	Details    string      `json:"details,omitempty"`
	State      string      `json:"state,omitempty"`
	Timestamps *Timestamps `json:"timestamps,omitempty"`
	Assets     *Assets     `json:"assets,omitempty"`
}

// Timestamps sets start/end Unix epoch seconds on the Discord presence card.
type Timestamps struct {
	Start int64 `json:"start,omitempty"`
	End   int64 `json:"end,omitempty"`
}

// Assets sets large/small icons and hover text on the Discord presence card.
type Assets struct {
	LargeImage string `json:"large_image,omitempty"`
	LargeText  string `json:"large_text,omitempty"`
	SmallImage string `json:"small_image,omitempty"`
	SmallText  string `json:"small_text,omitempty"`
}

// Client manages a persistent Discord IPC Rich Presence connection.
type Client struct {
	mu       sync.Mutex
	stateMu  sync.RWMutex
	clientID string
	dialFn   func() (io.ReadWriteCloser, error)
	conn     io.ReadWriteCloser
	pid      int
	nonceSeq atomic.Uint64
	isConn   bool
	lastErr  string
}

// NewClient creates a Discord IPC client for the given Discord Application ID.
func NewClient(clientID string) *Client {
	return &Client{
		clientID: clientID,
		dialFn:   dialDiscordPipe,
		pid:      os.Getpid(),
	}
}

// NewClientWithDialer creates a Discord IPC client with a custom transport dialer (used in tests).
func NewClientWithDialer(clientID string, dialFn func() (io.ReadWriteCloser, error)) *Client {
	return &Client{
		clientID: clientID,
		dialFn:   dialFn,
		pid:      os.Getpid(),
	}
}

// Connected reports whether an active IPC connection is open.
func (c *Client) Connected() bool {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.isConn
}

// LastError returns the most recent IPC error string, if any.
func (c *Client) LastError() string {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.lastErr
}

func (c *Client) setState(connected bool, errStr string) {
	c.stateMu.Lock()
	c.isConn = connected
	c.lastErr = errStr
	c.stateMu.Unlock()
}

// SetClientID updates the configured Discord Application ID and resets any existing connection.
func (c *Client) SetClientID(clientID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.clientID == clientID {
		return
	}
	c.clientID = clientID
	c.closeLocked()
}

// Connect opens the Discord IPC pipe and performs the v1 handshake if not already connected.
func (c *Client) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ensureConnectedLocked()
}

// SetActivity sends a SET_ACTIVITY payload to Discord, connecting if necessary.
func (c *Client) SetActivity(act *Activity) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err := c.ensureConnectedLocked(); err != nil {
		return err
	}

	if err := c.sendActivityLocked(act); err != nil {
		// Retry once on broken pipe / stale connection.
		c.closeLocked()
		if connErr := c.ensureConnectedLocked(); connErr != nil {
			c.setState(false, connErr.Error())
			return connErr
		}
		if retryErr := c.sendActivityLocked(act); retryErr != nil {
			c.closeLocked()
			c.setState(false, retryErr.Error())
			return retryErr
		}
	}

	c.setState(true, "")
	return nil
}

// ClearActivity clears the active Rich Presence card without closing the IPC pipe.
func (c *Client) ClearActivity() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return nil
	}
	if err := c.sendActivityLocked(nil); err != nil {
		c.closeLocked()
		c.setState(false, err.Error())
		return err
	}
	c.setState(true, "")
	return nil
}

// Close closes the underlying Discord IPC connection.
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closeLocked()
}

func (c *Client) closeLocked() error {
	c.setState(false, c.LastError())
	if c.conn == nil {
		return nil
	}
	err := c.conn.Close()
	c.conn = nil
	return err
}

func (c *Client) ensureConnectedLocked() error {
	if c.conn != nil {
		return nil
	}
	if c.clientID == "" {
		err := errors.New("discord clientId is not configured")
		c.setState(false, err.Error())
		return err
	}

	conn, err := c.dialFn()
	if err != nil {
		c.setState(false, err.Error())
		return err
	}
	c.conn = conn

	handshake := map[string]any{
		"v":         1,
		"client_id": c.clientID,
	}
	if err := writeFrame(c.conn, opHandshake, handshake); err != nil {
		c.closeLocked()
		c.setState(false, err.Error())
		return fmt.Errorf("handshake write: %w", err)
	}

	op, payload, err := readFrame(c.conn)
	if err != nil {
		c.closeLocked()
		c.setState(false, err.Error())
		return fmt.Errorf("handshake read: %w", err)
	}
	if op == opClose {
		c.closeLocked()
		err := fmt.Errorf("discord closed connection during handshake: %s", string(payload))
		c.setState(false, err.Error())
		return err
	}

	var resp rpcResponse
	if err := json.Unmarshal(payload, &resp); err == nil && resp.Evt == "ERROR" {
		c.closeLocked()
		err := fmt.Errorf("discord handshake error: %s", string(payload))
		c.setState(false, err.Error())
		return err
	}

	c.setState(true, "")
	return nil
}

func (c *Client) sendActivityLocked(act *Activity) error {
	args := map[string]any{
		"pid": c.pid,
	}
	if act != nil {
		args["activity"] = act
	} else {
		args["activity"] = nil
	}

	req := map[string]any{
		"cmd":   "SET_ACTIVITY",
		"args":  args,
		"nonce": c.nextNonce(),
	}

	if err := writeFrame(c.conn, opFrame, req); err != nil {
		return err
	}

	for {
		op, payload, err := readFrame(c.conn)
		if err != nil {
			return err
		}
		switch op {
		case opPing:
			_ = writeFrameRaw(c.conn, opPong, payload)
			continue
		case opPong:
			continue
		case opClose:
			return fmt.Errorf("discord closed connection: %s", string(payload))
		case opFrame:
			var resp rpcResponse
			if err := json.Unmarshal(payload, &resp); err == nil && resp.Evt == "ERROR" {
				return fmt.Errorf("discord RPC error: %s", string(payload))
			}
			return nil
		default:
			return nil
		}
	}
}

func (c *Client) nextNonce() string {
	seq := c.nonceSeq.Add(1)
	return fmt.Sprintf("agy-%d-%d", time.Now().UnixNano(), seq)
}

type rpcResponse struct {
	Cmd string `json:"cmd"`
	Evt string `json:"evt"`
}

func writeFrame(w io.Writer, op uint32, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return writeFrameRaw(w, op, body)
}

func writeFrameRaw(w io.Writer, op uint32, body []byte) error {
	header := make([]byte, 8+len(body))
	binary.LittleEndian.PutUint32(header[0:4], op)
	binary.LittleEndian.PutUint32(header[4:8], uint32(len(body)))
	copy(header[8:], body)
	_, err := w.Write(header)
	return err
}

func readFrame(r io.Reader) (uint32, []byte, error) {
	var header [8]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return 0, nil, err
	}
	op := binary.LittleEndian.Uint32(header[0:4])
	length := binary.LittleEndian.Uint32(header[4:8])
	if length > maxFrameSize {
		return 0, nil, fmt.Errorf("discord IPC frame too large: %d bytes", length)
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return 0, nil, err
	}
	return op, payload, nil
}
