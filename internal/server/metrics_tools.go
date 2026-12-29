//go:build decktools

package server

import (
	"net"
	"sync/atomic"
)

type serverMetrics struct{ rx, tx, requests atomic.Uint64 }

func (s *Server) instrument(ln net.Listener) net.Listener { return counterListener{ln, s} }
func (s *Server) countRequest()                           { s.requests.Add(1) }
func (s *Server) Stats() (uint64, uint64, uint64)         { return s.rx.Load(), s.tx.Load(), s.requests.Load() }

// Count HTTP bytes at the TCP boundary, including headers and chunk framing.
type counterListener struct {
	net.Listener
	s *Server
}

func (l counterListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return counterConn{c, l.s}, nil
}

type counterConn struct {
	net.Conn
	s *Server
}

func (c counterConn) Read(b []byte) (int, error) {
	n, e := c.Conn.Read(b)
	c.s.rx.Add(uint64(n))
	return n, e
}
func (c counterConn) Write(b []byte) (int, error) {
	n, e := c.Conn.Write(b)
	c.s.tx.Add(uint64(n))
	return n, e
}
