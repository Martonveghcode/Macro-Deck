package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type windowLimit struct {
	Percent float64 `json:"usedPercent"`
	Minutes int     `json:"windowDurationMins"`
	Reset   int64   `json:"resetsAt"`
}
type allowance struct {
	Primary   *windowLimit `json:"primary"`
	Secondary *windowLimit `json:"secondary"`
}
type usage struct {
	Open   bool      `json:"open"`
	Limits allowance `json:"limits"`
	Tokens int64     `json:"tokens,omitempty"`
}

func codexOpen() bool {
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for err := windows.Process32First(h, &p); err == nil; err = windows.Process32Next(h, &p) {
		name := windows.UTF16ToString(p.ExeFile[:])
		if strings.EqualFold(name, "codex.exe") || strings.EqualFold(name, "ChatGPT.exe") {
			return true
		}
	}
	return false
}

// Only the CLI's rate-limit fields leave this function. Do not fetch any
// account identifiers, auth tokens or message content for the display.
func quota(ctx context.Context) allowance {
	cli := newsCLI()
	if cli == "" {
		return allowance{}
	}
	cmd := exec.CommandContext(ctx, cli, "app-server", "--disable", "apps", "--disable", "plugins")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	in, err := cmd.StdinPipe()
	if err != nil {
		return allowance{}
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return allowance{}
	}
	if cmd.Start() != nil {
		return allowance{}
	}
	defer func() { in.Close(); _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	fmt.Fprintln(in, `{"method":"initialize","id":1,"params":{"clientInfo":{"name":"macrodeck","version":"1.0"}}}`)
	lines := bufio.NewScanner(out)
	lines.Buffer(make([]byte, 8192), 1<<20)
	for lines.Scan() {
		var response struct {
			ID     int
			Result struct{ RateLimits allowance }
		}
		if json.Unmarshal(lines.Bytes(), &response) != nil {
			continue
		}
		switch response.ID {
		case 1:
			fmt.Fprintln(in, `{"method":"initialized"}`)
			fmt.Fprintln(in, `{"method":"account/rateLimits/read","id":2,"params":{}}`)
		case 2:
			return response.Result.RateLimits
		}
	}
	return allowance{}
}

// The CLI exposes percentages separately from the token total for a thread.
// Inspect only bounded tails of recent local logs for a token_count event.
func latestTokens() int64 {
	root := os.Getenv("CODEX_HOME")
	if root == "" {
		home, _ := os.UserHomeDir()
		root = filepath.Join(home, ".codex")
	}
	var newest time.Time
	var total int64
	for i := range 7 {
		paths, _ := filepath.Glob(filepath.Join(root, "sessions", time.Now().AddDate(0, 0, -i).Format("2006/01/02"), "*.jsonl"))
		for j := len(paths) - 1; j >= 0 && j >= len(paths)-12; j-- {
			fi, err := os.Stat(paths[j])
			if err != nil || !fi.ModTime().After(newest) {
				continue
			}
			f, err := os.Open(paths[j])
			if err != nil {
				continue
			}
			data, _ := io.ReadAll(io.NewSectionReader(f, max(0, fi.Size()-(2<<20)), 2<<20))
			f.Close()
			for _, line := range bytes.Split(data, []byte{'\n'}) {
				if !bytes.Contains(line[:min(len(line), 180)], []byte(`"type":"token_count"`)) {
					continue
				}
				var row struct {
					Payload struct {
						Type string
						Info struct {
							Total struct {
								Tokens int64 `json:"total_tokens"`
							} `json:"total_token_usage"`
						}
					}
				}
				if json.Unmarshal(line, &row) == nil && row.Payload.Type == "token_count" && row.Payload.Info.Total.Tokens > 0 {
					total = row.Payload.Info.Total.Tokens
					newest = fi.ModTime()
				}
			}
		}
		if total > 0 {
			break
		}
	}
	return total
}
