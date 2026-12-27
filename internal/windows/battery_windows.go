package windows

import (
	"golang.org/x/sys/windows"
	"strings"
	"unsafe"
)

type Battery struct {
	Connected *bool  `json:"connected,omitempty"`
	Name      string `json:"name"`
	Level     int    `json:"level"`
}

var getPower = kernel.NewProc("GetSystemPowerStatus")
var prop = windows.NewLazySystemDLL("setupapi.dll").NewProc("SetupDiGetDevicePropertyW")

// Bluetooth battery properties can persist after a disconnect. Ask the
// device container for its actual connection state when supported.
type propertyKey struct {
	Key    windows.DEVPROPKEY
	Store  uint32
	Locale *uint16
}
type deviceProperty struct {
	Key        propertyKey
	Type, Size uint32
	Data       *byte
}

var query = windows.NewLazySystemDLL("api-ms-win-devices-query-l1-1-0.dll")
var getProperties = query.NewProc("DevGetObjectProperties")
var freeProperties = query.NewProc("DevFreeObjectProperties")

func connectionState(set windows.DevInfo, device *windows.DevInfoData) *bool {
	if getProperties.Find() != nil || freeProperties.Find() != nil {
		return nil
	}
	container := windows.DEVPROPKEY{FmtID: windows.DEVPROPGUID(guid("8c7ed206-3f8a-4827-b3ab-ae9e1faefc6c")), PID: 2}
	var id windows.GUID
	var kind uint32
	ok, _, _ := prop.Call(uintptr(set), uintptr(unsafe.Pointer(device)), uintptr(unsafe.Pointer(&container)), uintptr(unsafe.Pointer(&kind)), uintptr(unsafe.Pointer(&id)), unsafe.Sizeof(id), 0, 0)
	if ok == 0 {
		return nil
	}
	text, _ := windows.UTF16PtrFromString(id.String())
	connected := propertyKey{Key: windows.DEVPROPKEY{FmtID: windows.DEVPROPGUID(guid("78c34fc8-104a-4aca-9ea4-524d52996e57")), PID: 55}}
	var count uint32
	var p *deviceProperty
	hr, _, _ := getProperties.Call(2, uintptr(unsafe.Pointer(text)), 0, 1, uintptr(unsafe.Pointer(&connected)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&p)))
	if int32(hr) < 0 || p == nil {
		return nil
	}
	defer freeProperties.Call(uintptr(count), uintptr(unsafe.Pointer(p)))
	if count == 1 && p.Type == 0x11 && p.Size == 1 && p.Data != nil {
		return new(*p.Data != 0)
	}
	return nil
}

func Batteries() []Battery {
	list := []Battery{}
	var status [12]byte
	if ok, _, _ := getPower.Call(uintptr(unsafe.Pointer(&status[0]))); ok != 0 && status[1]&128 == 0 && status[2] <= 100 {
		list = append(list, Battery{new(true), "PC", int(status[2])})
	}
	set, err := windows.SetupDiGetClassDevsEx(nil, "", 0, windows.DIGCF_PRESENT|windows.DIGCF_ALLCLASSES, 0, "")
	if err != nil {
		return list
	}
	defer set.Close()
	key := windows.DEVPROPKEY{FmtID: windows.DEVPROPGUID(guid("104ea319-6ee2-4701-bd47-8ddbf425bbe5")), PID: 2}
	seen := map[string]bool{}
	for i := 0; ; i++ {
		d, err := set.EnumDeviceInfo(i)
		if err != nil {
			break
		}
		id, _ := set.DeviceInstanceID(d)
		if !strings.HasPrefix(id, "BTH") && !strings.HasPrefix(id, "HID") {
			continue
		}
		var level byte
		var kind uint32
		ok, _, _ := prop.Call(uintptr(set), uintptr(unsafe.Pointer(d)), uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&kind)), uintptr(unsafe.Pointer(&level)), 1, 0, 0)
		if ok == 0 || level > 100 {
			continue
		}
		name, _ := set.DeviceRegistryProperty(d, windows.SPDRP_FRIENDLYNAME)
		if name == nil {
			name, _ = set.DeviceRegistryProperty(d, windows.SPDRP_DEVICEDESC)
		}
		if n, ok := name.(string); ok && !seen[n] {
			list = append(list, Battery{connectionState(set, d), n, int(level)})
			seen[n] = true
		}
	}
	return list
}
