package windows

import (
	"context"
	"macrodeck/internal/config"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"
)

func TestNativeLayoutsAndUnicode(t *testing.T) {
	if unsafe.Sizeof(input{}) != 40 || unsafe.Sizeof(shellInfo{}) != 112 || unsafe.Sizeof(openFileName{}) != 152 {
		t.Fatal("expected Windows x64 ABI")
	}
	batch := keys("é🌍\r\n\t")
	if len(batch) != 10 || batch[0].Scan != 233 || batch[2].Scan != 0xd83c || batch[4].Scan != 0xdf0d || batch[6].Key != 13 || batch[8].Key != 9 {
		t.Fatalf("incorrect UTF-16 batch %v", batch)
	}
	for i := 0; i < len(batch); i += 2 {
		if batch[i].Kind != 1 || batch[i+1].Flags != batch[i].Flags|2 {
			t.Fatal("unpaired keyboard input")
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
