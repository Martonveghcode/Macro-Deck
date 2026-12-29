package alexa

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// Settings live outside the deck file and only apply to the default tray
// instance. Importing a layout cannot configure an Internet endpoint.
type Settings struct {
	SkillID    string
	Relay      string
	Key        string
	ShareOnLAN bool
	Backup     bool
}

var skillPattern = regexp.MustCompile("^amzn1[.]ask[.]skill[.][0-9a-fA-F-]{36}$")
var relayURL = regexp.MustCompile("^https://[a-z0-9-]+\\.netlify\\.app/alexa$")
var quickURL = regexp.MustCompile("https://[a-z0-9-]+\\.trycloudflare\\.com\\b")

func Load(path string) (Settings, error) {
	var cfg Settings
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if json.Unmarshal(data, &cfg) != nil || !skillPattern.MatchString(cfg.SkillID) || !relayURL.MatchString(cfg.Relay) || len(cfg.Key) < 32 {
		return Settings{}, errors.New("invalid Alexa relay settings")
	}
	return cfg, nil
}

var client = &http.Client{Timeout: 9 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (cfg Settings) register(ctx context.Context, url string) bool {
	req, err := http.NewRequestWithContext(ctx, "PUT", cfg.Relay, strings.NewReader(url))
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Key)
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == 204
}

func reachable(ctx context.Context, url string) bool {
	req, err := http.NewRequestWithContext(ctx, "GET", url+"/ready", nil)
	if err != nil {
		return false
	}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == 204
}

// Always tunnel a dedicated loopback listener. The main app's port must
// never be supplied to cloudflared, even when the editor changes port.
func (cfg Settings) Run(ctx context.Context, receive func(string), status func(string)) {
	status("connecting")
	exe, err := os.Executable()
	if err != nil {
		status("offline")
		return
	}
	binary := filepath.Join(filepath.Dir(exe), "cloudflared.exe")
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		status("offline")
		return
	}
	srv := &http.Server{Handler: New(cfg.SkillID, receive), ReadTimeout: 4 * time.Second, WriteTimeout: 6 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 32768}
	defer srv.Close()
	go srv.Serve(ln)
	for ctx.Err() == nil {
		cfg.tunnel(ctx, binary, "http://"+ln.Addr().String(), srv.Handler, status)
		if cfg.Backup && ctx.Err() == nil {
			cfg.standby(ctx, "", srv.Handler, status)
		}
		status("offline")
		select {
		case <-ctx.Done():
			return
		case <-time.After(15 * time.Second):
			status("connecting")
		}
	}
}

func (cfg Settings) tunnel(parent context.Context, binary, origin string, receiver http.Handler, status func(string)) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "tunnel", "--no-autoupdate", "--url", origin)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	output, err := cmd.StderrPipe()
	if err != nil {
		return
	}
	if cmd.Start() != nil {
		output.Close()
		return
	}
	urls := make(chan string, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		lines := bufio.NewScanner(output)
		for lines.Scan() {
			if url := quickURL.FindString(lines.Text()); url != "" {
				select {
				case urls <- url:
				default:
				}
			}
		}
		cancel()
		cmd.Wait()
	}()
	defer func() { cancel(); <-done }()
	var url string
	select {
	case <-ctx.Done():
		return
	case <-time.After(45 * time.Second):
		return
	case url = <-urls:
	}
	// A new quick-tunnel hostname can initially return NXDOMAIN. Give the
	// record time to propagate before querying the relay's DNS resolver.
	select {
	case <-ctx.Done():
		return
	case <-time.After(10 * time.Second):
	}
	// Renew the one-hour registration while the tunnel is healthy. Retry
	// initial DNS propagation and recover from a dropped connection or sleep.
	var renew time.Time
	failures := 0
	for ctx.Err() == nil {
		delay := time.Minute
		ok := false
		if time.Now().After(renew) {
			ok = cfg.register(ctx, url)
			if ok {
				renew = time.Now().Add(25 * time.Minute)
			}
		} else {
			ok = reachable(ctx, url)
		}
		if !ok && cfg.Backup && ctx.Err() == nil {
			ok = cfg.standby(ctx, url, receiver, status)
			if ok {
				renew = time.Now().Add(25 * time.Minute)
			}
		}
		if ok {
			failures = 0
			status("ready")
		} else {
			failures++
			if failures >= 12 {
				return
			}
			if failures >= 3 || !renew.IsZero() {
				status("offline")
			}
			delay = time.Duration(min(failures*4, 20)) * time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
	}
}
