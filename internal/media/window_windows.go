package media

import (
	"golang.org/x/sys/windows"
	"macrodeck/internal/state"
	"strings"
	"unsafe"
)

var windowText = windows.NewLazySystemDLL("user32.dll").NewProc("GetWindowTextW")
var matchSpotify = windows.NewCallback(func(hwnd windows.HWND, result *state.Media) uintptr {
	if !windows.IsWindowVisible(hwnd) {
		return 1
	}
	var caption [512]uint16
	if n, _, _ := windowText.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&caption[0])), uintptr(len(caption))); n == 0 {
		return 1
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil {
		return 1
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 1
	}
	defer windows.CloseHandle(h)
	var path [1024]uint16
	length := uint32(len(path))
	if windows.QueryFullProcessImageName(h, 0, &path[0], &length) != nil || !isSpotify(windows.UTF16ToString(path[:length])) {
		return 1
	}
	result.Open = true
	// A playing Spotify window may have a useful caption before SMTC is ready.
	title := windows.UTF16ToString(caption[:])
	if artist, track, ok := strings.Cut(title, " - "); ok {
		result.Title = track
		result.Artist = artist
	}
	return 0
})

// A minimized window is still visible to EnumWindows. Closing to the tray
// leaves processes and sometimes a stale Windows media session behind.
func windowMedia() (m state.Media) {
	_ = windows.EnumWindows(matchSpotify, unsafe.Pointer(&m))
	return m
}
