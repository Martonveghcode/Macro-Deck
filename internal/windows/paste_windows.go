package windows

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	pasteLock      sync.Mutex
	cursorInfo     = user.NewProc("GetCursorInfo")
	loadCursor     = user.NewProc("LoadCursorW")
	pointWindow    = user.NewProc("WindowFromPoint")
	ancestor       = user.NewProc("GetAncestor")
	createWindow   = user.NewProc("CreateWindowExW")
	destroyWindow  = user.NewProc("DestroyWindow")
	openClip       = user.NewProc("OpenClipboard")
	closeClip      = user.NewProc("CloseClipboard")
	emptyClip      = user.NewProc("EmptyClipboard")
	clipOwner      = user.NewProc("GetClipboardOwner")
	setClip        = user.NewProc("SetClipboardData")
	clipSequence   = user.NewProc("GetClipboardSequenceNumber")
	registerFormat = user.NewProc("RegisterClipboardFormatW")
	globalAlloc    = kernel.NewProc("GlobalAlloc")
	globalFree     = kernel.NewProc("GlobalFree")
	globalLock     = kernel.NewProc("GlobalLock")
	globalUnlock   = kernel.NewProc("GlobalUnlock")
	moveMemory     = kernel.NewProc("RtlMoveMemory")
	errTarget      = errors.New("hover over an editable text field and release mouse buttons and modifiers")
	errClipboard   = errors.New("clipboard unavailable")
)

type pointerInfo struct {
	Size, Flags uint32
	Cursor      uintptr
	X, Y        int32
}
type pasteTarget struct {
	root, child uintptr
	x, y        int32
}

// Only click a standard text cursor. In particular, never click the
// dashboard button again when a shortcut was pressed with the PC mouse.
func textTarget() (pasteTarget, bool) {
	var p pointerInfo
	p.Size = uint32(unsafe.Sizeof(p))
	ok, _, _ := cursorInfo.Call(uintptr(unsafe.Pointer(&p)))
	beam, _, _ := loadCursor.Call(0, 32513) // IDC_IBEAM
	if ok == 0 || beam == 0 || p.Cursor != beam {
		return pasteTarget{}, false
	}
	for _, vk := range []uintptr{1, 2, 4, 16, 17, 18, 91, 92} {
		state, _, _ := keyState.Call(vk)
		if state&0x8000 != 0 {
			return pasteTarget{}, false
		}
	}
	// Win64 passes POINT by value, including negative monitor coordinates.
	child, _, _ := pointWindow.Call(uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32)
	root, _, _ := ancestor.Call(child, 2) // GA_ROOT
	return pasteTarget{root, child, p.X, p.Y}, root != 0
}

type mouseEvent struct {
	Kind              uint32
	_                 uint32
	X, Y              int32
	Data, Flags, Time uint32
	Extra             uintptr
}

func clickPointer() error {
	batch := [2]mouseEvent{{Flags: 2}, {Flags: 4}} // left down, left up
	n, _, _ := sendInput.Call(2, uintptr(unsafe.Pointer(&batch[0])), unsafe.Sizeof(batch[0]))
	if n == 1 {
		sendInput.Call(1, uintptr(unsafe.Pointer(&batch[1])), unsafe.Sizeof(batch[1]))
	}
	if n != 2 {
		return errTarget
	}
	return nil
}

func pasteKeys() [4]input {
	return [4]input{{Kind: 1, Key: 17}, {Kind: 1, Key: 'V'}, {Kind: 1, Key: 'V', Flags: 2}, {Kind: 1, Key: 17, Flags: 2}}
}

func pasteAtPointer(ctx context.Context, value string) error {
	if !pasteLock.TryLock() {
		return errors.New("paste in progress")
	}
	defer pasteLock.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	return pasteInto(ctx, value, textTarget, clickPointer, func() uintptr {
		if !Interactive() {
			return 0
		}
		return uintptr(windows.GetForegroundWindow())
	}, writePaste, sendPaste)
}

// Keep the focus checks testable without clicking the user's desktop.
func pasteInto(ctx context.Context, value string, targetAt func() (pasteTarget, bool), click func() error,
	foreground func() uintptr, write func(string, func(uintptr) error) error, send func(uintptr) error) error {
	target, ok := targetAt()
	if !ok {
		return errTarget
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := click(); err != nil {
		return err
	}
	// Give the receiving app time to focus the field, even when it was
	// already foreground. Abort on target changes instead of redirecting.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(100 * time.Millisecond):
	}
	ready := func() bool {
		current, valid := targetAt()
		return valid && current == target && foreground() == target.root && ctx.Err() == nil
	}
	if !ready() {
		return errTarget
	}
	return write(value, func(seq uintptr) error {
		if !ready() {
			return errTarget
		}
		return send(seq)
	})
}

func sendPaste(seq uintptr) error {
	now, _, _ := clipSequence.Call()
	if seq != now {
		return errClipboard
	}
	batch := pasteKeys()
	n, _, _ := sendInput.Call(4, uintptr(unsafe.Pointer(&batch[0])), unsafe.Sizeof(input{}))
	if n != 4 {
		// Release only keys that may still be down after a partial send.
		if n > 0 {
			first := 3
			if n == 2 {
				first = 2
			}
			sendInput.Call(uintptr(4-first), uintptr(unsafe.Pointer(&batch[first])), unsafe.Sizeof(input{}))
		}
		return errTarget
	}
	// Do not let another simultaneous shortcut overwrite the payload
	// before the receiving application processes Ctrl+V.
	time.Sleep(80 * time.Millisecond)
	return nil
}

func pasteUnits(value string) ([]uint16, error) {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	return windows.UTF16FromString(strings.ReplaceAll(value, "\n", "\r\n"))
}

// SetClipboardData takes ownership of movable memory on success.
func putClip(format uintptr, units []uint16) uintptr {
	h, _, _ := globalAlloc.Call(2, uintptr(len(units)*2))
	if h == 0 {
		return 0
	}
	ptr, _, _ := globalLock.Call(h)
	if ptr != 0 {
		moveMemory.Call(ptr, uintptr(unsafe.Pointer(&units[0])), uintptr(len(units)*2))
		globalUnlock.Call(h)
		if ok, _, _ := setClip.Call(format, h); ok != 0 {
			return h
		}
	}
	globalFree.Call(h)
	return 0
}

func writePaste(value string, send func(uintptr) error) error {
	units, err := pasteUnits(value)
	if err != nil {
		return err
	}
	// A message-only window owns the clipboard without taking focus.
	class, _ := windows.UTF16PtrFromString("STATIC")
	owner, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(class)), 0, 0, 0, 0, 0, 0, ^uintptr(2), 0, 0, 0)
	if owner == 0 {
		return errClipboard
	}
	defer destroyWindow.Call(owner)
	exclude, _ := windows.UTF16PtrFromString("ExcludeClipboardContentFromMonitorProcessing")
	format, _, _ := registerFormat.Call(uintptr(unsafe.Pointer(exclude)))
	if format == 0 {
		return errClipboard
	}
	if ok, _, _ := openClip.Call(owner); ok == 0 {
		return errClipboard
	}
	var payload uintptr
	if ok, _, _ := emptyClip.Call(); ok != 0 && putClip(format, []uint16{1, 0}) != 0 {
		payload = putClip(13, units) // CF_UNICODETEXT
	}
	closeClip.Call()
	// CloseClipboard can add synthesized formats and advance the sequence.
	// Keep the owner alive until the target has received Ctrl+V.
	seq, _, _ := clipSequence.Call()
	if current, _, _ := clipOwner.Call(); payload == 0 || current != owner {
		return errClipboard
	}
	return send(seq)
}
