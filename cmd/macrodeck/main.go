package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"golang.org/x/sys/windows"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"macrodeck"
	"macrodeck/internal/alexa"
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
	inbox := flag.Bool("inbox", false, "open the local prompt inbox")
	flag.Parse()
	root := filepath.Join(os.Getenv("LOCALAPPDATA"), "MacroDeck")
	custom := *path != ""
	useTray := *tray && !stdio && !dev
	var event, inboxEvent windows.Handle
	if useTray && !custom {
		h, existing, err := instance(*inbox)
		if err != nil || existing {
			return err
		}
		event = h
		defer windows.CloseHandle(h)
		name, _ := windows.UTF16PtrFromString(inboxEventName)
		inboxEvent, err = windows.CreateEvent(nil, 0, 0, name)
		if err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			return err
		}
		defer windows.CloseHandle(inboxEvent)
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
	if dev {
		d.Live = false
	}
	web, err := assets.Dashboard()
	if err != nil {
		return err
	}
	if dev {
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
	editor := server.NewEditor(d, *path, dev, engine, store, ha)
	srv, err := server.Listen(d.Port, web, store, engine, editor)
	if d.Port == config.DefaultPort && errors.Is(err, windows.WSAEADDRINUSE) {
		slog.Warn("port 8768 is busy, trying loopback port 8769")
		srv, err = server.Listen(config.DefaultPort+1, web, store, engine, editor)
	}
	if err != nil {
		return err
	}
	if useTray && !custom {
		cfg, loadErr := alexa.Load(filepath.Join(root, "alexa.local.json"))
		if loadErr == nil {
			voice, cancel := context.WithCancel(ctx)
			done := make(chan struct{})
			go func() { defer close(done); srv.RunAlexa(voice, cfg) }()
			defer func() { cancel(); <-done }()
		} else if !os.IsNotExist(loadErr) {
			slog.Warn("Alexa disabled", "error", loadErr)
		}
	}
	ha.Enable(d.Home.Enabled)
	go func() {
		if err := player.RunOnDemand(ctx, store); err != nil && ctx.Err() == nil {
			slog.Warn("Windows media unavailable", "error", err)
		}
	}()
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve() }()
	mode := "DRY RUN"
	if d.Live {
		mode = "LIVE"
	}
	if !useTray {
		fmt.Printf("Macro Deck | %s | Ctrl+C to stop\n%s\n", mode, srv.URL())
		monitorInput(srv, stop)
	}
	if *inbox {
		go openPromptInbox(srv.URL())
	}
	if *open || dev {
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
		runTray(ctx, stop, srv.URL(), filepath.Dir(*path), event, inboxEvent)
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
