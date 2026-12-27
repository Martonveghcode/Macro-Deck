package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"github.com/energye/systray"
	"golang.org/x/sys/windows"
	"image"
	"image/color"
	"image/png"
	native "macrodeck/internal/windows"
	"strings"
)

// A second normal launch asks the first instance to reopen the dashboard.
func instance() (windows.Handle, bool, error) {
	name, _ := windows.UTF16PtrFromString(`Local\MacroDeck.Open.v1`)
	h, err := windows.CreateEvent(nil, 0, 0, name)
	if err == windows.ERROR_ALREADY_EXISTS {
		defer windows.CloseHandle(h)
		return 0, true, windows.SetEvent(h)
	}
	return h, false, err
}

func trayIcon() []byte {
	icon := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			if x%16 >= 2 && x%16 <= 13 && y%16 >= 2 && y%16 <= 13 {
				c := color.RGBA{87, 167, 255, 255}
				if x >= 16 && y >= 16 {
					c = color.RGBA{119, 237, 196, 255}
				}
				icon.SetRGBA(x, y, c)
			}
		}
	}
	var data bytes.Buffer
	_ = png.Encode(&data, icon)
	header := []byte{0, 0, 1, 0, 1, 0, 32, 32, 0, 0, 1, 0, 32, 0, 0, 0, 0, 0, 22, 0, 0, 0}
	binary.LittleEndian.PutUint32(header[14:], uint32(data.Len()))
	return append(header, data.Bytes()...)
}

func runTray(ctx context.Context, stop context.CancelFunc, url, folder string, event windows.Handle) {
	show := func() { go native.Open(url) }
	systray.Run(func() {
		systray.SetIcon(trayIcon())
		systray.SetTooltip("Macro Deck")
		systray.SetOnClick(func(systray.IMenu) { show() })
		systray.SetOnRClick(func(menu systray.IMenu) { menu.ShowMenu() })
		systray.CreateMenu()
		systray.AddMenuItem("Open dashboard", "").Click(show)
		systray.AddMenuItem("Settings", "").Click(func() { go native.Open(strings.Replace(url, "/#", "/settings#", 1)) })
		systray.AddMenuItem("Open profile folder", "").Click(func() { go native.Open(folder) })
		systray.AddSeparator()
		systray.AddMenuItem("Exit Macro Deck", "").Click(func() { stop() })
		if event != 0 {
			go func() {
				for ctx.Err() == nil {
					rc, err := windows.WaitForSingleObject(event, 1000)
					if err != nil {
						return
					}
					if rc == windows.WAIT_OBJECT_0 && ctx.Err() == nil {
						show()
					}
				}
			}()
		}
		go func() { <-ctx.Done(); systray.Quit() }()
	}, stop)
}
