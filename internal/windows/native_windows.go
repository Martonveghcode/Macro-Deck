// Package windows implements local actions for a normal interactive desktop.
package windows

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"macrodeck/internal/config"
)

var (
	user           = windows.NewLazySystemDLL("user32.dll")
	openDesktop    = user.NewProc("OpenInputDesktop")
	closeDesktop   = user.NewProc("CloseDesktop")
	userObjectInfo = user.NewProc("GetUserObjectInformationW")
	keyState       = user.NewProc("GetAsyncKeyState")
	sendInput      = user.NewProc("SendInput")
	shell          = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	coInit         = windows.NewLazySystemDLL("ole32.dll").NewProc("CoInitializeEx")
	errDesktop     = errors.New("interactive desktop unavailable or locked")
)

type Runner struct{}

// Interactive rejects the secure desktop and disconnected input sessions.
func Interactive() bool {
	h, _, _ := openDesktop.Call(0, 0, 1) // DESKTOP_READOBJECTS
	if h == 0 {
		return false
	}
	defer closeDesktop.Call(h)
	var name [128]uint16
	var needed uint32
	ok, _, _ := userObjectInfo.Call(h, 2, uintptr(unsafe.Pointer(&name[0])), unsafe.Sizeof(name), uintptr(unsafe.Pointer(&needed)))
	return ok != 0 && strings.EqualFold(windows.UTF16ToString(name[:]), "default") && windows.GetForegroundWindow() != 0
}

func (Runner) Run(ctx context.Context, a config.Action) error {
	if err := a.Validate(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !Interactive() {
		return errDesktop
	}
	if a.Type == config.File || a.Type == config.Executable {
		st, err := os.Stat(a.Value)
		if err != nil || !st.Mode().IsRegular() {
			return errors.New("file unavailable")
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	switch a.Type {
	case config.StoreApp:
		return Open(`shell:AppsFolder\` + a.Value)
	case config.Website, config.File:
		return Open(a.Value)
	case config.Executable:
		return launch(a.Value)
	case config.Text:
		return pasteAtPointer(ctx, a.Value)
	}
	return errors.New("unsupported action")
}

func launch(path string) error {
	p, _ := windows.UTF16PtrFromString(path)
	args, _ := windows.UTF16PtrFromString(windows.EscapeArg(path))
	dir, _ := windows.UTF16PtrFromString(filepath.Dir(path))
	var pi windows.ProcessInformation
	var si windows.StartupInfo
	si.Cb = uint32(unsafe.Sizeof(si))
	if err := windows.CreateProcess(p, args, nil, nil, false, 0, nil, dir, &si, &pi); err != nil {
		return fmt.Errorf("CreateProcessW: %w", err)
	}
	windows.CloseHandle(pi.Thread)
	windows.CloseHandle(pi.Process)
	return nil
}

// SHELLEXECUTEINFOW uses natural pointer alignment on Windows x64.
type shellInfo struct {
	Size, Mask                        uint32
	Window                            uintptr
	Verb, File, Parameters, Directory *uint16
	Show                              int32
	Instance, IDList, Class, ClassKey uintptr
	HotKey                            uint32
	Icon, Process                     uintptr
}

func Open(value string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInit.Call(0, 2) // COINIT_APARTMENTTHREADED
	if int32(hr) < 0 {
		return fmt.Errorf("CoInitializeEx: %08x", uint32(hr))
	}
	defer windows.CoUninitialize()
	verb, _ := windows.UTF16PtrFromString("open")
	target, err := windows.UTF16PtrFromString(value)
	if err != nil {
		return err
	}
	// NOASYNC | NOCLOSEPROCESS | FLAG_NO_UI
	si := shellInfo{Mask: 0x100 | 0x40 | 0x400, Verb: verb, File: target, Show: 1}
	si.Size = uint32(unsafe.Sizeof(si))
	ok, _, err := shell.Call(uintptr(unsafe.Pointer(&si)))
	if si.Process != 0 {
		windows.CloseHandle(windows.Handle(si.Process))
	}
	if ok == 0 {
		return fmt.Errorf("ShellExecuteExW: %w", err)
	}
	return nil
}

type input struct {
	Kind        uint32
	_           uint32
	Key, Scan   uint16
	Flags, Time uint32
	Extra       uintptr
	_           [8]byte
}
