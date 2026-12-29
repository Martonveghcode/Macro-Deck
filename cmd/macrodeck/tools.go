//go:build decktools

package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"

	"macrodeck/internal/server"
)

var dev, stdio bool

func init() {
	flag.BoolVar(&dev, "dev", false, "serve web/dist from disk in dry run")
	flag.BoolVar(&stdio, "stdio", false, "accept stats and stop on standard input")
}

func monitorInput(srv *server.Server, stop func()) {
	if stdio {
		go func() {
			in := bufio.NewScanner(os.Stdin)
			for in.Scan() {
				switch strings.TrimSpace(in.Text()) {
				case "stats":
					rx, tx, n := srv.Stats()
					fmt.Printf("STATS %d %d %d %d\n", runtime.NumGoroutine(), rx, tx, n)
				case "stop":
					stop()
					return
				}
			}
			stop()
		}()
	}
}
