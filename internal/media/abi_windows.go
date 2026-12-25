// Minimal x64 WinRT ABI, from Windows SDK windows.media.control.h and
// windows.foundation.h. No projection DLL or external media helper.
package media

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	base              = windows.NewLazySystemDLL("combase.dll")
	roInit            = base.NewProc("RoInitialize")
	roUninit          = base.NewProc("RoUninitialize")
	createString      = base.NewProc("WindowsCreateString")
	deleteString      = base.NewProc("WindowsDeleteString")
	rawString         = base.NewProc("WindowsGetStringRawBuffer")
	factory           = base.NewProc("RoGetActivationFactory")
	iidUnknown        = guid("00000000-0000-0000-c000-000000000046")
	iidAgile          = guid("94ea2b94-e9cc-49e0-c0ff-ee64ca8f5b90")
	iidAsync          = guid("00000036-0000-0000-c000-000000000046")
	iidManagerStatics = guid("2050c4ee-11a0-57de-aed7-c97c70338245")
	managerReady      = guid("10f0074e-923d-5510-8f4a-dde37754ca0e")
	propertiesReady   = guid("84593a3d-951a-55b6-8353-5205e577797b")
	boolReady         = guid("c1d3d1a2-ae17-5a5f-b5a2-bdcc8844889a")
	sessionsChanged   = guid("2e2a8630-dc8c-530a-9746-bc984d4b029e")
	playbackChanged   = guid("2bdf1426-d41f-5896-897f-efc0b0fa7392")
	propertiesChanged = guid("0f2ce2b7-afa7-5ed0-8cb6-8c40cf9b3a5f")
)

func guid(s string) windows.GUID {
	g, err := windows.GUIDFromString("{" + s + "}")
	if err != nil {
		panic(err)
	}
	return g
}
func check(hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("WinRT HRESULT 0x%08x", uint32(hr))
	}
	return nil
}

type object struct{ table *[32]uintptr }

// IUnknown occupies slots 0..2, IInspectable 3..5.
//
//go:uintptrescapes
func (o *object) call(slot int, args ...uintptr) error {
	if o == nil {
		return errors.New("null WinRT object")
	}
	hr, _, _ := syscall.SyscallN(o.table[slot], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	runtime.KeepAlive(o)
	return check(hr)
}
func (o *object) release() {
	if o != nil {
		_ = o.call(2)
	}
}
func (o *object) get(slot int) (*object, error) {
	var v *object
	err := o.call(slot, uintptr(unsafe.Pointer(&v)))
	return v, err
}
func (o *object) str(slot int) string {
	var h uintptr
	if o.call(slot, uintptr(unsafe.Pointer(&h))) != nil || h == 0 {
		return ""
	}
	defer deleteString.Call(h)
	var n uint32
	buf, _, _ := rawString.Call(h, uintptr(unsafe.Pointer(&n)))
	if buf == 0 {
		return ""
	}
	p := *(**uint16)(unsafe.Pointer(&buf))
	return windows.UTF16ToString(unsafe.Slice(p, min(n, 1024)))
}

// A delegate exposes only its exact typed interface, IUnknown and IAgileObject.
// Keep it pinned and rooted while COM owns references. Callbacks only signal
// buffered channels, never performing COM calls on a foreign thread.
type delegate struct {
	table *[4]uintptr
	refs  atomic.Int32
	iid   windows.GUID
	pin   runtime.Pinner
	wake  chan struct{}
}

var roots sync.Map
var vtable = [4]uintptr{windows.NewCallback(query), windows.NewCallback(add), windows.NewCallback(drop), windows.NewCallback(invoke)}

func newDelegate(id windows.GUID, ch chan struct{}) *delegate {
	d := &delegate{table: &vtable, iid: id, wake: ch}
	d.refs.Store(1)
	d.pin.Pin(d)
	roots.Store(d, true)
	return d
}
func query(d *delegate, iid *windows.GUID, out **delegate) uintptr {
	*out = nil
	if *iid != iidUnknown && *iid != iidAgile && *iid != d.iid {
		return 0x80004002
	}
	add(d)
	*out = d
	return 0
}
func add(d *delegate) uintptr { return uintptr(d.refs.Add(1)) }
func drop(d *delegate) uintptr {
	n := d.refs.Add(-1)
	if n == 0 {
		roots.Delete(d)
		d.pin.Unpin()
	}
	return uintptr(n)
}
func invoke(d *delegate, sender, args uintptr) uintptr {
	select {
	case d.wake <- struct{}{}:
	default:
	}
	return 0
}

func (o *object) subscribe(slot int, id windows.GUID, ch chan struct{}) (func(), error) {
	d := newDelegate(id, ch)
	defer drop(d)
	var token int64
	if err := o.call(slot, uintptr(unsafe.Pointer(d)), uintptr(unsafe.Pointer(&token))); err != nil {
		return nil, err
	}
	return func() { _ = o.call(slot+1, uintptr(token)) }, nil
}

// IAsyncOperation<T> has put_Completed at 6 and GetResults at 8.
func await[T any](ctx context.Context, source *object, slot int, id windows.GUID) (T, error) {
	var result T
	if err := ctx.Err(); err != nil {
		return result, err
	}
	op, err := source.get(slot)
	if err != nil {
		return result, err
	}
	defer op.release()
	ch := make(chan struct{}, 1)
	d := newDelegate(id, ch)
	defer drop(d)
	if err = op.call(6, uintptr(unsafe.Pointer(d))); err != nil {
		return result, err
	}
	select {
	case <-ch:
		err = op.call(8, uintptr(unsafe.Pointer(&result)))
		return result, err
	case <-ctx.Done():
		var info *object
		if op.call(0, uintptr(unsafe.Pointer(&iidAsync)), uintptr(unsafe.Pointer(&info))) == nil {
			_ = info.call(9) // IAsyncInfo.Cancel
			info.release()
		}
		return result, ctx.Err()
	}
}

func request(ctx context.Context) (*object, error) {
	name, _ := windows.UTF16FromString("Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager")
	var class uintptr
	hr, _, _ := createString.Call(uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)-1), uintptr(unsafe.Pointer(&class)))
	if err := check(hr); err != nil {
		return nil, err
	}
	defer deleteString.Call(class)
	var statics *object
	hr, _, _ = factory.Call(class, uintptr(unsafe.Pointer(&iidManagerStatics)), uintptr(unsafe.Pointer(&statics)))
	if err := check(hr); err != nil {
		return nil, err
	}
	defer statics.release()
	return await[*object](ctx, statics, 6, managerReady)
}
