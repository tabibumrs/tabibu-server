package extension

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/BryanMwangi/pine/logger"
)

const defaultCallTimeout = 30 * time.Second
const maxIPCLineBytes = 4 * 1024 * 1024 // 4 MB per message; large enough for any real payload

// Conn manages the stdio JSON-RPC channel to a single extension process.
// stdin (runtime → extension) and stdout (extension → runtime) are the
// file descriptors inherited by the child process — no sockets required.
type Conn struct {
	enc     *json.Encoder
	mu      sync.Mutex // guards enc (writes to stdin)
	pending sync.Map   // id → chan ExtensionMessage
}

// NewConn wraps the child's stdin/stdout in a Conn and starts the read loop.
// handler is called for every unsolicited message (fire-and-forget, no id).
// Correlated responses (messages with a matching pending id) are delivered
// directly to the waiting Call caller.
func NewConn(stdin io.Writer, stdout io.Reader, handler func(ExtensionMessage)) *Conn {
	c := &Conn{enc: json.NewEncoder(stdin)}
	go c.readLoop(stdout, handler)
	return c
}

// Send writes a fire-and-forget message to the extension's stdin.
func (c *Conn) Send(msg RuntimeMessage) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.enc.Encode(msg)
}

// Call sends a message and waits for the correlated response.
// The id field on msg must be set and unique.
func (c *Conn) Call(ctx context.Context, msg RuntimeMessage) (ExtensionMessage, error) {
	if msg.ID == "" {
		return ExtensionMessage{}, fmt.Errorf("ipc: Call requires a non-empty message id")
	}
	ch := make(chan ExtensionMessage, 1)
	c.pending.Store(msg.ID, ch)
	defer c.pending.Delete(msg.ID)

	if err := c.Send(msg); err != nil {
		return ExtensionMessage{}, err
	}

	timeout := defaultCallTimeout
	select {
	case resp := <-ch:
		return resp, nil
	case <-time.After(timeout):
		return ExtensionMessage{}, fmt.Errorf("ipc: call %q timed out after %s", msg.ID, timeout)
	case <-ctx.Done():
		return ExtensionMessage{}, ctx.Err()
	}
}

func (c *Conn) readLoop(r io.Reader, handler func(ExtensionMessage)) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, maxIPCLineBytes), maxIPCLineBytes)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var msg ExtensionMessage
		if err := json.Unmarshal(line, &msg); err != nil {
			continue // malformed line; extension is responsible for valid NDJSON
		}
		if msg.ID != "" {
			if ch, ok := c.pending.Load(msg.ID); ok {
				ch.(chan ExtensionMessage) <- msg
				continue
			}
		}
		if handler != nil {
			handler(msg)
		}
	}
	if err := scanner.Err(); err != nil {
		logger.Error("extension ipc: read loop exited: " + err.Error())
	}
}
