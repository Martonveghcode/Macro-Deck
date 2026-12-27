package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"golang.org/x/sys/windows"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"macrodeck"
	"macrodeck/internal/config"
	"macrodeck/internal/home"
	"macrodeck/internal/macros"
	"macrodeck/internal/media"
	"macrodeck/internal/server"
	"macrodeck/internal/state"
	native "macrodeck/internal/windows"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Macro Deck stopped", "error", err)
		os.Exit(1)
	}
}
func run() error {
	path := flag.String("config", "", "path to trusted local deck JSON")
	tray := flag.Bool("tray", true, "show system tray menu")
	open := flag.Bool("open", false, "open paired browser tab")
	dev := flag.Bool("dev", false, "serve web/dist from disk in dry run")
	stdio := flag.Bool("stdio", false, "accept stats and stop on standard input")
	flag.Parse()
	root := filepath.Join(os.Getenv("LOCALAPPDATA"), "MacroDeck")
	custom := *path != ""
	useTray := *tray && !*stdio && !*dev
	var event windows.Handle
	if useTray && !custom {
		h, existing, err := instance()
		if err != nil || existing {
			return err
		}
		event = h
		defer windows.CloseHandle(h)
	}
	if !custom {
		*path = filepath.Join(root, "deck.local.json")
	}
	data := assets.Default
	if _, stat := os.Stat(*path); custom || !os.IsNotExist(stat) {
		var err error
		data, err = config.Read(*path, 2<<20)
		if err != nil {
			return err
		}
	}
	d, err := config.Parse(data)
	if err != nil {
		return err
	}
	d.Defaults()
	if *dev {
		d.Live = false
	}
	web, err := fs.Sub(assets.Web, "web/dist")
	if err != nil {
		return err
	}
	if *dev {
		web = os.DirFS("web/dist")
	}
	store := state.New(d)
	player := media.New()
	engine := macros.New(d, native.Runner{}, player, store)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	opt, err := home.LoadOptions(filepath.Join(root, "home.local.json"))
	if err != nil {
		return err
	}
	ha := home.New(ctx, opt.Server, filepath.Join(root, "home.dpapi"), store.Home)
	ha.Configure(opt)
	defer ha.Close()
	engine.UseHome(ha)
	editor := server.NewEditor(d, *path, *dev, engine, store, ha)
	srv, err := server.Listen(d.Port, web, store, engine, editor)
	if d.Port == config.DefaultPort && errors.Is(err, windows.WSAEADDRINUSE) {
		slog.Warn("port 8768 is busy, trying loopback port 8769")
		srv, err = server.Listen(config.DefaultPort+1, web, store, engine, editor)
	}
	if err != nil {
		return err
	}
	ha.Enable(d.Home.Enabled)
	go func() {
		if err := player.Run(ctx, store.Media); err != nil && ctx.Err() == nil {
			slog.Warn("Windows media unavailable", "error", err)
		}
	}()
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve() }()
	mode := "DRY RUN"
	if d.Live {
		mode = "LIVE"
	}
	fmt.Printf("Macro Deck | %s | Ctrl+C to stop\n%s\n", mode, srv.URL())
	if *stdio {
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
	if *open || *dev {
		go func() {
			if err := native.Open(srv.URL()); err != nil {
				slog.Warn("open the console link manually", "error", err)
			}
		}()
	}
	if useTray {
		var serveFailure error
		finished := make(chan struct{})
		go func() {
			defer close(finished)
			select {
			case <-ctx.Done():
			case serveFailure = <-serveErr:
				stop()
			}
		}()
		runTray(ctx, stop, srv.URL(), filepath.Dir(*path), event)
		stop()
		<-finished
		err = serveFailure
	} else {
		select {
		case <-ctx.Done():
		case err = <-serveErr:
			stop()
		}
	}
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	grace, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	httpErr := srv.Shutdown(grace)
	jobsErr := engine.Shutdown(grace)
	select {
	case <-player.Done():
	case <-grace.Done():
		return grace.Err()
	}
	return errors.Join(err, httpErr, jobsErr)
}
