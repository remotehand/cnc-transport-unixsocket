package unixsocket

import (
	"context"
	"net"
)

// Dial connects to a CNC Unix domain socket at path.
func Dial(path string) (*Conn, error) {
	c, err := net.Dial("unix", path)
	if err != nil {
		return nil, err
	}
	return NewConn(c), nil
}

// DialContext connects to a CNC Unix domain socket at path,
// respecting the provided context for cancellation/deadline.
func DialContext(ctx context.Context, path string) (*Conn, error) {
	var d net.Dialer
	c, err := d.DialContext(ctx, "unix", path)
	if err != nil {
		return nil, err
	}
	return NewConn(c), nil
}
