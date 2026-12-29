package windows

import (
	"context"
	"golang.org/x/sys/windows"
	"macrodeck/internal/config"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
	"unsafe"
)

func TestNativeLayoutsAndUnicode(t *testing.T) {
	if unsafe.Sizeof(input{}) != 40 || unsafe.Sizeof(shellInfo{}) != 112 || unsafe.Sizeof(openFileName{}) != 152 {
		t.Fatal("expected Windows x64 ABI")
	}
	if unsafe.Sizeof(mouseEvent{}) != 40 || unsafe.Offsetof(mouseEvent{}.Flags) != 20 || unsafe.Sizeof(pointerInfo{}) != 24 {
		t.Fatal("incorrect mouse input ABI")
	}
	units, err := pasteUnits("\u00e9\U0001f30d\r\n\tz\n")
	want := []uint16{233, 0xd83c, 0xdf0d, 13, 10, 9, 'z', 13, 10, 0}
	if err != nil || !slices.Equal(units, want) {
		t.Fatalf("bad clipboard encoding %v", units)
	}
	batch := pasteKeys()
	for i, key := range []uint16{17, 'V', 'V', 17} {
		if batch[i].Kind != 1 || batch[i].Key != key || batch[i].Flags != uint32(i/2)*2 {
			t.Fatal("incorrect paste chord")
		}
	}
}
func TestNativeProbe(t *testing.T) {
	exe, err := filepath.Abs("../../tests/sandbox/probe.exe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(exe); err != nil {
		t.Skip("run scripts/test.ps1 to build the isolated probe")
	}
	if !Interactive() {
		t.Skip("interactive desktop required")
	}
	marker := filepath.Join(filepath.Dir(exe), "probe.done")
	for _, kind := range []config.Kind{config.Executable, config.File} {
		t.Run(string(kind), func(t *testing.T) {
			if err := os.Remove(marker); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			defer os.Remove(marker)
			a := config.Action{Type: kind, Value: exe}
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			if err := (Runner{}).Run(ctx, a); err != nil {
				t.Fatal(err)
			}
			for {
				if b, err := os.ReadFile(marker); err == nil && len(b) > 0 {
					return
				}
				select {
				case <-ctx.Done():
					t.Fatal("probe did not finish")
				case <-time.After(10 * time.Millisecond):
				}
			}
		})
	}
}
func TestCancelledInputDoesNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := (Runner{}).Run(ctx, config.Action{Type: config.Text, Value: "ignored"})
	if err != context.Canceled {
		t.Fatal(err)
	}
}

func TestTextShortcutTarget(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"already focused", "click copy paste "}, {"background field", "click copy paste "},
		{"arrow", ""}, {"focus lost", "click "}, {"moved", "click "}, {"changed during copy", "click copy "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := pasteTarget{root: 11, child: 12, x: -75, y: 160}
			active := target.root
			if tc.name == "background field" {
				active = 22
			}
			var trace string
			err := pasteInto(t.Context(), "sample", func() (pasteTarget, bool) { return target, tc.name != "arrow" },
				func() error {
					trace += "click "
					active = target.root
					if tc.name == "focus lost" {
						active = 22
					}
					if tc.name == "moved" {
						target.x++
					}
					return nil
				},
				func() uintptr { return active },
				func(s string, send func(uintptr) error) error {
					if s != "sample" {
						t.Fatal("wrong payload")
					}
					trace += "copy "
					if tc.name == "changed during copy" {
						active = 22
					}
					return send(42)
				},
				func(seq uintptr) error {
					if seq != 42 {
						t.Fatal("wrong sequence")
					}
					trace += "paste "
					return nil
				})
			if trace != tc.want || (err == nil) != (trace == "click copy paste ") {
				t.Fatalf("trace %q err %v", trace, err)
			}
		})
	}
}

func TestPasteBindings(t *testing.T) {
	for _, proc := range []*windows.LazyProc{cursorInfo, loadCursor, pointWindow, ancestor, createWindow, destroyWindow, openClip, closeClip, emptyClip, setClip, clipSequence, clipOwner, registerFormat, globalAlloc, globalFree, globalLock, globalUnlock, moveMemory, sendInput} {
		if err := proc.Find(); err != nil {
			t.Fatal(err)
		}
	}
}
