//go:build !decktools

package server

import "net"

type serverMetrics struct{}

func (*Server) instrument(ln net.Listener) net.Listener { return ln }
func (*Server) countRequest()                           {}
