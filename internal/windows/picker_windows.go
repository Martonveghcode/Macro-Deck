package windows

import (
	"errors"
	"golang.org/x/sys/windows"
	"macrodeck/internal/config"
	"runtime"
	"unicode/utf16"
	"unsafe"
)

// OPENFILENAMEW on Windows amd64. Only a native user selection authorizes
// an additional program or file for the lifetime of the local editor session.
type openFileName struct {
	Size                                 uint32
	Owner, Instance                      uintptr
	Filter, CustomFilter                 *uint16
	MaxCustomFilter, FilterIndex         uint32
	File                                 *uint16
	MaxFile                              uint32
	FileTitle                            *uint16
	MaxFileTitle                         uint32
	InitialDir, Title                    *uint16
	Flags                                uint32
	FileOffset, FileExtension            uint16
	DefaultExtension                     *uint16
	CustomData, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx                   uint32
}

// These picker modes never authorize a file as a macro target.
const (
	BackgroundImage  config.Kind = "image"
	BackgroundFolder config.Kind = "folder"
)

func pickFolder() (string, error) {
	title, _ := windows.UTF16PtrFromString("Choose a folder of background pictures for Macro Deck")
	var display [windows.MAX_PATH]uint16
	// BROWSEINFOW, with the resizable filesystem-only folder picker.
	info := struct {
		owner, root     uintptr
		name, title     *uint16
		flags           uint32
		callback, param uintptr
		image           int32
	}{name: &display[0], title: title, flags: 0x01 | 0x10 | 0x40 | 0x200}
	dll := windows.NewLazySystemDLL("shell32.dll")
	item, _, _ := dll.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&info)))
	if item == 0 {
		return "", nil
	}
	defer windows.NewLazySystemDLL("ole32.dll").NewProc("CoTaskMemFree").Call(item)
	path := make([]uint16, 32768)
	ok, _, _ := dll.NewProc("SHGetPathFromIDListEx").Call(item, uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)), 0)
	if ok == 0 {
		return "", errors.New("folder unavailable")
	}
	action := config.Action{Type: config.File, Value: windows.UTF16ToString(path)}
	return action.Value, action.Validate()
}

func Pick(kind config.Kind) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !Interactive() {
		return "", errDesktop
	}
	hr, _, _ := coInit.Call(0, 2)
	if int32(hr) < 0 {
		return "", errors.New("cannot start picker")
	}
	defer windows.CoUninitialize()
	if kind == BackgroundFolder {
		return pickFolder()
	}
	filter := "All files\x00*.*\x00\x00"
	prompt := "Choose a trusted file for Macro Deck"
	if kind == config.Executable {
		filter = "Windows applications\x00*.exe\x00\x00"
		prompt = "Choose a Windows application for Macro Deck"
	} else if kind == BackgroundImage {
		filter = "Pictures\x00*.jpg;*.jpeg;*.png;*.gif;*.webp;*.bmp;*.avif\x00\x00"
		prompt = "Choose a background image for Macro Deck"
		kind = config.File
	}
	filters := utf16.Encode([]rune(filter))
	title, _ := windows.UTF16PtrFromString(prompt)
	path := make([]uint16, 32768)
	dialog := openFileName{File: &path[0], MaxFile: uint32(len(path)), Title: title, Filter: &filters[0], FilterIndex: 1,
		Flags: 0x80000 | 0x1000 | 0x800 | 8 | 4 | 0x2000000}
	dialog.Size = uint32(unsafe.Sizeof(dialog))
	dll := windows.NewLazySystemDLL("comdlg32.dll")
	ok, _, _ := dll.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&dialog)))
	if ok == 0 {
		code, _, _ := dll.NewProc("CommDlgExtendedError").Call()
		if code != 0 {
			return "", errors.New("Windows file picker failed")
		}
		return "", nil
	}
	action := config.Action{Type: kind, Value: windows.UTF16ToString(path)}
	return action.Value, action.Validate()
}
