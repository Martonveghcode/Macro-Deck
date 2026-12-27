package windows

import (
	"errors"
	"golang.org/x/sys/windows"
	"math"
	"runtime"
	"syscall"
	"unsafe"
)

type comObject struct{ table *[32]uintptr }

//go:uintptrescapes
func (o *comObject) call(slot int, args ...uintptr) bool {
	if o == nil {
		return false
	}
	hr, _, _ := syscall.SyscallN(o.table[slot], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	runtime.KeepAlive(o)
	return int32(hr) >= 0
}
func (o *comObject) release() { o.call(2) }
func guid(s string) windows.GUID {
	g, err := windows.GUIDFromString("{" + s + "}")
	if err != nil {
		panic(err)
	}
	return g
}

type AudioState struct {
	Volume *int  `json:"volume"`
	Muted  *bool `json:"muted"`
}

var coCreate = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")

// Use the current default multimedia endpoint each time so switching devices
// takes effect without restarting. No audio samples are captured.
func Audio(action string, value int) (AudioState, error) {
	var result AudioState
	if action != "" && !Interactive() {
		return result, errDesktop
	}
	failure := errors.New("audio device unavailable")
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInit.Call(0, 0)
	if int32(hr) < 0 {
		return result, failure
	}
	defer windows.CoUninitialize()
	cls := guid("bcde0395-e52f-467c-8e3d-c4579291692e")
	iid := guid("a95664d2-9614-4f35-a746-de8db63617e6")
	endpoint := guid("5cdf2c82-841e-4546-9722-0cf74078229a")
	var en *comObject
	hr, _, _ = coCreate.Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&en)))
	if int32(hr) < 0 || en == nil {
		return result, failure
	}
	defer en.release()
	for flow := range 2 {
		var device, volume *comObject
		if !en.call(4, uintptr(flow), 1, uintptr(unsafe.Pointer(&device))) {
			continue
		}
		defer device.release()
		if !device.call(3, uintptr(unsafe.Pointer(&endpoint)), 23, 0, uintptr(unsafe.Pointer(&volume))) {
			continue
		}
		defer volume.release()
		if flow == 0 {
			var scalar float32
			if action == "volume" {
				if value < 0 || value > 100 || !volume.call(7, uintptr(math.Float32bits(float32(value)/100)), 0) {
					return result, failure
				}
			}
			if volume.call(9, uintptr(unsafe.Pointer(&scalar))) {
				v := int(math.Round(float64(scalar) * 100))
				result.Volume = &v
			}
		} else {
			var mute uint32
			if action == "mic" && !volume.call(14, uintptr(value), 0) {
				return result, failure
			}
			if volume.call(15, uintptr(unsafe.Pointer(&mute))) {
				b := mute != 0
				result.Muted = &b
			}
		}
	}
	if action == "volume" && result.Volume == nil || action == "mic" && result.Muted == nil {
		return result, failure
	}
	return result, nil
}
