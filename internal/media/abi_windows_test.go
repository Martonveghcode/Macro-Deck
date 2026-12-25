package media

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// Exercise the actual COM delegate through the system calling convention.
// The test has no reference to a desktop playback session.
func TestDelegateLifetime(t *testing.T) {
	ch := make(chan struct{}, 1)
	d := newDelegate(propertiesChanged, ch)
	var iface *delegate
	if query(d, &playbackChanged, &iface) == 0 || iface != nil {
		t.Fatal("wrong delegate type accepted")
	}
	if query(d, &propertiesChanged, &iface) != 0 || iface != d {
		t.Fatal("no typed delegate")
	}
	if query(d, &iidAgile, &iface) != 0 {
		t.Fatal("not agile")
	}
	drop(iface)
	drop(d)
	if _, ok := roots.Load(d); !ok {
		t.Fatal("not rooted while referenced")
	}
	invoke(d, 0, 0)
	invoke(d, 0, 0)
	if len(ch) != 1 {
		t.Fatal("callbacks did not coalesce")
	}
	drop(d)
	if _, ok := roots.Load(d); ok {
		t.Fatal("last release did not unpin delegate")
	}
}

// Return an in-process IAsyncOperation<bool> fixture. These slots follow the
// Windows SDK ABI. Completion can fire synchronously during registration.
func TestControlDispatch(t *testing.T) {
	if testing.Short() {
		t.SkipNow()
	}
	var sessionTable, opTable [32]uintptr
	op := &object{table: &opTable}
	session := &object{table: &sessionTable}
	var observed atomic.Int32
	var releases atomic.Int32
	opTable[2] = windows.NewCallback(func(*object) uintptr { releases.Add(1); return 0 })
	opTable[6] = windows.NewCallback(func(_ *object, handler *delegate) uintptr {
		if handler.iid != boolReady {
			return 0x80004002
		}
		return invoke(handler, 0, 1)
	})
	opTable[8] = windows.NewCallback(func(_ *object, out *uint8) uintptr { *out = 1; return 0 })
	for _, slot := range []int{16, 17, 20} {
		sessionTable[slot] = windows.NewCallback(func(_ *object, out **object) uintptr { observed.Store(int32(slot)); *out = op; return 0 })
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	for _, tc := range []struct {
		name string
		slot int32
	}{{"next", 16}, {"previous", 17}, {"toggle", 20}} {
		if err := control(ctx, session, tc.name); err != nil {
			if err.Error() == "desktop locked" {
				t.Skip("requires unlocked desktop")
			}
			t.Fatal(err)
		}
		if observed.Load() != tc.slot {
			t.Fatal(tc.name, "went to the wrong method")
		}
	}
	if releases.Load() != 3 {
		t.Fatal("operation references leaked")
	}
	if control(ctx, nil, "next") != ErrUnavailable {
		t.Fatal("missing session accepted")
	}
}
