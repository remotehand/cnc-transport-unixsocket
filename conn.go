package unixsocket

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"

	"github.com/remotehand/cnc/serdes/cbor"
)

// MaxFrameSize limits the largest envelope accepted on the wire.
// 16 MiB should be plenty for any CNC message or channel data chunk.
const MaxFrameSize = 16 << 20

var codec = cbor.Codec{}

// Conn wraps a net.Conn with length-prefixed CBOR envelope read/write.
//
// Wire format per frame:
//
//	[4 bytes big-endian uint32: payload length N] [N bytes: CBOR-encoded Envelope]
type Conn struct {
	raw net.Conn

	rmu sync.Mutex // serialises reads
	wmu sync.Mutex // serialises writes
}

// NewConn wraps an existing net.Conn (typically from Accept or Dial).
func NewConn(c net.Conn) *Conn {
	return &Conn{raw: c}
}

// Send encodes v as CBOR and writes it inside an Envelope of the given type.
func (c *Conn) Send(mt MessageType, v any) error {
	payload, err := codec.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	return c.SendRaw(Envelope{Type: mt, Payload: payload})
}

// SendRaw writes a pre-built Envelope to the wire.
func (c *Conn) SendRaw(env Envelope) error {
	frame, err := codec.Marshal(env)
	if err != nil {
		return fmt.Errorf("marshal envelope: %w", err)
	}
	if len(frame) > MaxFrameSize {
		return fmt.Errorf("frame too large: %d > %d", len(frame), MaxFrameSize)
	}

	c.wmu.Lock()
	defer c.wmu.Unlock()

	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(frame)))
	if _, err := c.raw.Write(hdr[:]); err != nil {
		return err
	}
	_, err = c.raw.Write(frame)
	return err
}

// Receive reads the next Envelope from the wire.
func (c *Conn) Receive() (Envelope, error) {
	c.rmu.Lock()
	defer c.rmu.Unlock()

	var hdr [4]byte
	if _, err := io.ReadFull(c.raw, hdr[:]); err != nil {
		return Envelope{}, err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n > MaxFrameSize {
		return Envelope{}, fmt.Errorf("frame too large: %d > %d", n, MaxFrameSize)
	}

	buf := make([]byte, n)
	if _, err := io.ReadFull(c.raw, buf); err != nil {
		return Envelope{}, err
	}

	var env Envelope
	if err := codec.Unmarshal(buf, &env); err != nil {
		return Envelope{}, fmt.Errorf("unmarshal envelope: %w", err)
	}
	return env, nil
}

// DecodePayload decodes an Envelope's payload into dst.
func DecodePayload(env Envelope, dst any) error {
	return codec.Unmarshal(env.Payload, dst)
}

// Close closes the underlying connection.
func (c *Conn) Close() error {
	return c.raw.Close()
}

// LocalAddr returns the local network address.
func (c *Conn) LocalAddr() net.Addr { return c.raw.LocalAddr() }

// RemoteAddr returns the remote network address.
func (c *Conn) RemoteAddr() net.Addr { return c.raw.RemoteAddr() }

// Raw returns the underlying net.Conn.
func (c *Conn) Raw() net.Conn { return c.raw }

var ErrListenerClosed = errors.New("listener closed")
