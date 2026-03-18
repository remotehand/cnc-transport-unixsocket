package unixsocket

import (
	"errors"
	"net"
	"os"
)

// Listener accepts CNC connections on a Unix domain socket.
type Listener struct {
	ln   net.Listener
	path string
}

// Listen creates a Unix domain socket at path and starts listening.
// The socket file is removed first if it already exists.
func Listen(path string) (*Listener, error) {
	// Remove stale socket file if present.
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	return &Listener{ln: ln, path: path}, nil
}

// Accept waits for and returns the next CNC connection.
func (l *Listener) Accept() (*Conn, error) {
	c, err := l.ln.Accept()
	if err != nil {
		return nil, err
	}
	return NewConn(c), nil
}

// Close stops the listener and removes the socket file.
func (l *Listener) Close() error {
	err := l.ln.Close()
	os.Remove(l.path)
	return err
}

// Addr returns the listener's network address.
func (l *Listener) Addr() net.Addr { return l.ln.Addr() }
