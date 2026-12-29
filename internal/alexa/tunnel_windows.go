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
	if cfg.Backup && strings.HasSuffix(url, ".lhr.life") {
		req.Header.Set("X-MacroDeck-Compact-Skill", cfg.SkillID)
	}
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
	key := ""
	if cfg.Backup {
		key = cfg.Key
	}
	srv := &http.Server{Handler: receiver(cfg.SkillID, key, receive), ReadTimeout: 4 * time.Second, WriteTimeout: 6 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 32768}
	defer srv.Close()
	go srv.Serve(ln)
	cfg.tunnel(ctx, binary, "http://"+ln.Addr().String(), srv.Handler, status)
}

// Keep the backup independent of the cloudflared process. An assigned name
// can remain unresolvable even when cloudflared reports a healthy connection.
type quickTunnel struct {
	url    string
	done   <-chan struct{}
	cancel context.CancelFunc
}

func (q quickTunnel) stop() {
	if q.cancel != nil {
		q.cancel()
		<-q.done
	}
}

func startQuick(parent context.Context, binary, origin string) quickTunnel {
	ctx, cancel := context.WithCancel(parent)
	cmd := exec.CommandContext(ctx, binary, "tunnel", "--no-autoupdate", "--url", origin)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	output, err := cmd.StderrPipe()
	if err != nil {
		cancel()
		return quickTunnel{}
	}
	if cmd.Start() != nil {
		output.Close()
		cancel()
		return quickTunnel{}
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
	select {
	case <-ctx.Done():
	case <-time.After(45 * time.Second):
	case url := <-urls:
		return quickTunnel{url, done, cancel}
	}
	cancel()
	<-done
	return quickTunnel{}
}

func (cfg Settings) tunnel(ctx context.Context, binary, origin string, receiver http.Handler, status func(string)) {
	primary := startQuick(ctx, binary, origin)
	defer func() { primary.stop() }()
	select {
	case <-ctx.Done():
		return
	case <-primary.done:
	case <-time.After(10 * time.Second):
	}
	var renew, failedSince time.Time
	// All registrations are serialized here and in standby. Rotate an
	// unusable primary after ten minutes without dropping a working backup.
	tryPrimary := func(check context.Context) bool {
		if primary.url != "" && reachable(check, primary.url) && cfg.register(check, primary.url) {
			renew = time.Now().Add(25 * time.Minute)
			failedSince = time.Time{}
			return true
		}
		if failedSince.IsZero() {
			failedSince = time.Now()
		}
		if check.Err() == nil && (primary.url == "" || time.Since(failedSince) >= 10*time.Minute) {
			primary.stop()
			primary = startQuick(ctx, binary, origin)
			failedSince = time.Now()
		}
		return false
	}
	ready := tryPrimary(ctx)
	for ctx.Err() == nil {
		if !ready && cfg.Backup {
			ready = cfg.standby(ctx, tryPrimary, receiver, status)
		}
		if !ready {
			status("offline")
			select {
			case <-ctx.Done():
				return
			case <-time.After(15 * time.Second):
			}
			ready = tryPrimary(ctx)
			continue
		}
		status("ready")
		select {
		case <-ctx.Done():
			return
		case <-primary.done:
			primary.stop()
			primary = quickTunnel{}
			ready = false
		case <-time.After(time.Minute):
			if time.Now().After(renew) {
				ready = tryPrimary(ctx)
			} else {
				ready = reachable(ctx, primary.url)
			}
		}
	}
}
