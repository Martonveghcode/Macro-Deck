package windows

import (
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"unsafe"
)

func TestPrivatePasteClipboard(t *testing.T) {
	// Run in a disposable process so its private window station and
	// clipboard cannot affect other tests or the interactive desktop.
	if os.Getenv("MACRODECK_PASTE_TEST_CHILD") != "yes" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestPrivatePasteClipboard$", "-test.count=1")
		cmd.Env = append(os.Environ(), "MACRODECK_PASTE_TEST_CHILD=yes")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, output)
		}
		return
	}
	runtime.LockOSThread()
	station, _, err := user.NewProc("CreateWindowStationW").Call(0, 0, 0x37f, 0)
	if station == 0 {
		t.Fatal(err)
	}
	old, _, _ := user.NewProc("GetProcessWindowStation").Call()
	if old == 0 || station == old {
		t.Fatal("not isolated")
	}
	if ok, _, err := user.NewProc("SetProcessWindowStation").Call(station); ok == 0 {
		t.Fatal(err)
	}
	name, _ := windows.UTF16PtrFromString("MacroDeckTest")
	desk, _, err := user.NewProc("CreateDesktopW").Call(uintptr(unsafe.Pointer(name)), 0, 0, 0, 0x1ff, 0)
	if desk == 0 {
		t.Fatal(err)
	}
	if ok, _, err := user.NewProc("SetThreadDesktop").Call(desk); ok == 0 {
		t.Fatal(err)
	}
	if cur, _, _ := user.NewProc("GetProcessWindowStation").Call(); cur != station {
		t.Fatal("wrong station")
	}
	err = writePaste("Sample \u2603\n2", func(seq uintptr) error {

		now, _, _ := clipSequence.Call()
		if seq != now {
			t.Fatalf("sequence changed %d %d", seq, now)
		}
		class, _ := windows.UTF16PtrFromString("EDIT")
		field, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(class)), 0, 0x80000004, 0, 0, 400, 200, 0, 0, 0, 0)
		if field == 0 {
			t.Fatal(err)
		}
		defer destroyWindow.Call(field)
		user.NewProc("SendMessageW").Call(field, 0x302, 0, 0) // WM_PASTE
		var data [64]uint16
		user.NewProc("GetWindowTextW").Call(field, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
		if windows.UTF16ToString(data[:]) != "Sample \u2603\r\n2" {
			t.Fatal("incorrect pasted text")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
