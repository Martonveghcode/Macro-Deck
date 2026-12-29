package alexa

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"regexp"
	"time"

	"golang.org/x/crypto/ssh"
)

// The fallback accepts HTTP over a dedicated SSH listener, without
// forwarding to a PC port or using the user's SSH configuration or keys.
// Host fingerprint published at https://localhost.run/docs/security
const hostFingerprint = "SHA256:pG6qrBxubYfWa1Zadu/V0NUgjEDiBds/7e2xzte/QNM"

var backupAddress = regexp.MustCompile(`https://[a-z0-9-]{8,63}\.(?:app\.)?lhr\.life\b`)

func backup(parent context.Context, handler http.Handler, serve func(context.Context, <-chan string)) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	const host = "localhost.run:22"
	socket, err := (&net.Dialer{Timeout: 8 * time.Second}).DialContext(ctx, "tcp", host)
	if err != nil {
		return err
	}
	defer socket.Close()
	stop := context.AfterFunc(ctx, func() { socket.Close() })
	defer stop()
	socket.SetDeadline(time.Now().Add(15 * time.Second))
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		return err
	}
	conn, channels, requests, err := ssh.NewClientConn(socket, host, &ssh.ClientConfig{
		User:              "nokey",
		Auth:              []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyAlgorithms: []string{ssh.KeyAlgoED25519},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			if ssh.FingerprintSHA256(key) != hostFingerprint {
				return errors.New("unexpected localhost.run host key")
			}
			return nil
		},
	})
	if err != nil {
		return fmt.Errorf("handshake: %w", err)
	}
	link := ssh.NewClient(conn, channels, requests)
	defer link.Close()
	ln, err := link.Listen("tcp", "localhost:80")
	if err != nil {
		return fmt.Errorf("listener: %w", err)
	}
	session, err := link.NewSession()
	if err != nil {
		return fmt.Errorf("session: %w", err)
	}
	stream, err := session.StdoutPipe()
	if err != nil {
		return err
	}
	go func() {
		if session.Shell() != nil {
			cancel()
		}
	}()
	socket.SetDeadline(time.Time{})
	srv := &http.Server{Handler: handler, ReadTimeout: 4 * time.Second, WriteTimeout: 6 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 32768}
	go func() { srv.Serve(ln); cancel() }()
	urls := make(chan string, 1)
	go func() {
		defer cancel()
		lines := bufio.NewScanner(stream)
		for lines.Scan() {
			if url := backupAddress.FindString(lines.Text()); url != "" {
				select {
				case urls <- url:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	serve(ctx, urls)
	return nil
}

// Only one transport may register at a time. Follow free hostname rotations
// and hand the relay back to the primary as soon as its DNS is ready.
func (cfg Settings) standby(ctx context.Context, primary string, receiver http.Handler, status func(string)) bool {
	status("connecting")
	recovered := false
	err := backup(ctx, receiver, func(ctx context.Context, urls <-chan string) {
		var current string
		var renew time.Time
		delay := 20 * time.Second
		failures := 0
		for ctx.Err() == nil {
			select {
			case <-ctx.Done():
				return
			case current = <-urls:
				renew = time.Time{}
			case <-time.After(delay):
				if current == "" {
					return
				}
				if primary != "" && reachable(ctx, primary) && cfg.register(ctx, primary) {
					recovered = true
					return
				}
			}
			ok := false
			if time.Now().After(renew) {
				ok = cfg.register(ctx, current)
				if ok {
					renew = time.Now().Add(25 * time.Minute)
				}
			} else {
				ok = reachable(ctx, current)
			}
			if ok {
				status("ready")
				failures = 0
				delay = 45 * time.Second
			} else {
				status("offline")
				failures++
				if failures >= 3 {
					return
				}
				delay = 4 * time.Second
			}
		}
	})
	if err != nil && ctx.Err() == nil {
		slog.Warn("Alexa backup unavailable", "error", err)
	}
	return recovered
}
