//go:build !decktools

package main

import (
	"io"
	"os"

	"macrodeck/internal/server"
)

const dev, stdio = false, false

// A headless host can tie the server's lifetime to its stdin pipe.
// Tray launches do not read stdin or print the private dashboard URL.
func monitorInput(_ *server.Server, stop func()) {
	if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeNamedPipe != 0 {
		go func() { _, _ = io.Copy(io.Discard, os.Stdin); stop() }()
	}
}
