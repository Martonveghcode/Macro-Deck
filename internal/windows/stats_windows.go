package windows

import (
	"fmt"
	"golang.org/x/sys/windows"
	"math"
	"strings"
	"sync"
	"time"
	"unsafe"
)

var (
	kernel       = windows.NewLazySystemDLL("kernel32.dll")
	systemTimes  = kernel.NewProc("GetSystemTimes")
	memoryStatus = kernel.NewProc("GlobalMemoryStatusEx")
	pdh          = windows.NewLazySystemDLL("pdh.dll")
	openQuery    = pdh.NewProc("PdhOpenQueryW")
	addCounter   = pdh.NewProc("PdhAddEnglishCounterW")
	collect      = pdh.NewProc("PdhCollectQueryData")
	values       = pdh.NewProc("PdhGetFormattedCounterArrayW")
	factoryDX    = windows.NewLazySystemDLL("dxgi.dll").NewProc("CreateDXGIFactory1")
)

type totals struct {
	idle, kernel, user, rx, tx uint64
	at                         time.Time
}

func counters() totals {
	t := totals{at: time.Now()}
	systemTimes.Call(uintptr(unsafe.Pointer(&t.idle)), uintptr(unsafe.Pointer(&t.kernel)), uintptr(unsafe.Pointer(&t.user)))
	var table *windows.MibIfTable2
	if windows.GetIfTable2Ex(windows.MibIfTableNormal, &table) == nil {
		defer windows.FreeMibTable(unsafe.Pointer(table))
		for _, row := range unsafe.Slice(&table.Table[0], table.NumEntries) {
			if row.OperStatus != 1 || row.InterfaceAndOperStatusFlags&1 == 0 {
				continue
			}
			t.rx += row.InOctets
			t.tx += row.OutOctets
		}
	}
	return t
}

type adapter struct {
	Name                             [128]uint16
	Vendor, Device, SubSys, Revision uint32
	Dedicated, System, Shared        uint64
	Low, High                        uint32
	Flags                            uint32
}

func bestGPU() adapter {
	var best adapter
	var factory *comObject
	id := guid("770aae78-f26f-4dba-a829-253c83d1b387")
	hr, _, _ := factoryDX.Call(uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&factory)))
	if int32(hr) < 0 {
		return best
	}
	defer factory.release()
	for i := uintptr(0); i < 32; i++ {
		var card *comObject
		if !factory.call(12, i, uintptr(unsafe.Pointer(&card))) {
			break
		}
		var a adapter
		if card.call(10, uintptr(unsafe.Pointer(&a))) && a.Flags&2 == 0 && a.Dedicated > best.Dedicated {
			best = a
		}
		card.release()
	}
	return best
}

type pdhValue struct {
	Name   *uint16
	Status uint32
	Value  float64
}

func counterArray(h uintptr) []pdhValue {
	if h == 0 {
		return nil
	}
	var size, n uint32
	read := func(p uintptr) uintptr {
		r, _, _ := values.Call(h, 0x200, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&n)), p)
		return r
	}
	read(0)
	if size == 0 || size > 16<<20 {
		return nil
	}
	buf := make([]byte, size)
	if read(uintptr(unsafe.Pointer(&buf[0]))) != 0 || n == 0 || int(n) > len(buf)/int(unsafe.Sizeof(pdhValue{})) {
		return nil
	}
	return unsafe.Slice((*pdhValue)(unsafe.Pointer(&buf[0])), n)
}

// One process-wide PDH query. Group usage by engine across processes and
// report the busiest engine on the adapter with the most dedicated memory.
type Sampler struct {
	mu                sync.Mutex
	prev              totals
	cached            map[string]float64
	gpu               adapter
	query, load, used uintptr
}

func (s *Sampler) init() {
	s.gpu = bestGPU()
	openQuery.Call(0, 0, uintptr(unsafe.Pointer(&s.query)))
	if s.query == 0 {
		return
	}
	for name, h := range map[string]*uintptr{`\GPU Engine(*)\Utilization Percentage`: &s.load, `\GPU Adapter Memory(*)\Dedicated Usage`: &s.used} {
		path, _ := windows.UTF16PtrFromString(name)
		addCounter.Call(s.query, uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(h)))
	}
}
func (s *Sampler) Sample() map[string]float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	last := s.prev
	if time.Since(last.at) < 700*time.Millisecond {
		return s.cached
	}
	if last.at.IsZero() {
		s.init()
	}
	current := counters()
	s.prev = current
	result := map[string]float64{}
	var mem struct {
		Length, Load                                                  uint32
		Total, Free, Page, AvailPage, Virtual, AvailVirtual, Extended uint64
	}
	mem.Length = uint32(unsafe.Sizeof(mem))
	if ok, _, _ := memoryStatus.Call(uintptr(unsafe.Pointer(&mem))); ok != 0 && mem.Total > 0 {
		result["memoryBytes"] = float64(mem.Total - mem.Free)
		result["memory"] = 100 * result["memoryBytes"] / float64(mem.Total)
	}
	if !last.at.IsZero() {
		elapsed := current.at.Sub(last.at).Seconds()
		total := current.kernel + current.user - last.kernel - last.user
		idle := current.idle - last.idle
		if total > 0 && total >= idle {
			result["cpu"] = 100 * float64(total-idle) / float64(total)
		}
		if current.rx >= last.rx {
			result["down"] = float64(current.rx-last.rx) / elapsed
		}
		if current.tx >= last.tx {
			result["up"] = float64(current.tx-last.tx) / elapsed
		}
	}
	if s.query != 0 {
		collect.Call(s.query)
		target := fmt.Sprintf("luid_0x%08x_0x%08x_", s.gpu.High, s.gpu.Low)
		engines := map[string]float64{}
		for _, h := range []uintptr{s.load, s.used} {
			for _, v := range counterArray(h) {
				if v.Status > 1 || v.Name == nil || math.IsNaN(v.Value) || math.IsInf(v.Value, 0) {
					continue
				}
				_, suffix, ok := strings.Cut(strings.ToLower(windows.UTF16PtrToString(v.Name)), target)
				if !ok {
					continue
				}
				if h == s.used && s.gpu.Dedicated > 0 {
					result["vramBytes"] = v.Value
					result["vram"] = min(100, 100*v.Value/float64(s.gpu.Dedicated))
				} else if h == s.load {
					engines[suffix] += v.Value
					result["gpu"] = min(100, max(result["gpu"], engines[suffix]))
				}
			}
		}
	}
	s.cached = result
	return result
}
