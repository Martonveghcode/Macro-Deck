// The only executable used for live integration tests. No network, UI or args.
package main

import (
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func main() {
	path, err := os.Executable()
	if err != nil {
		os.Exit(1)
	}
	// The marker is next to this binary, never in the caller's working directory.
	if err = os.WriteFile(filepath.Join(filepath.Dir(path), "probe.done"), []byte(strconv.FormatInt(time.Now().UnixNano(), 10)), 0600); err != nil {
		os.Exit(1)
	}
}
