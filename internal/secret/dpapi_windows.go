package secret

import (
	"errors"
	"golang.org/x/sys/windows"
	"unsafe"
)

// Windows DPAPI binds the credential to the current Windows user. The
// configured server name is additional entropy so it cannot be retargeted.
func Protect(data []byte, host string, encrypt bool) ([]byte, error) {
	if len(data) == 0 || len(data) > 32768 || host == "" {
		return nil, errors.New("invalid credential")
	}
	return protect(data, host, encrypt)
}

const CacheLimit = 32 << 20

func ProtectCache(data []byte, purpose string, encrypt bool) ([]byte, error) {
	limit := CacheLimit
	if !encrypt {
		limit += 65536 // DPAPI adds metadata to the encrypted file.
	}
	if len(data) == 0 || len(data) > limit || purpose == "" {
		return nil, errors.New("invalid cache")
	}
	return protect(data, purpose, encrypt)
}

func protect(data []byte, host string, encrypt bool) ([]byte, error) {
	blob := func(b []byte) *windows.DataBlob { return &windows.DataBlob{Size: uint32(len(b)), Data: &b[0]} }
	var out windows.DataBlob
	var err error
	if encrypt {
		err = windows.CryptProtectData(blob(data), nil, blob([]byte(host)), 0, nil, 1, &out)
	} else {
		err = windows.CryptUnprotectData(blob(data), nil, blob([]byte(host)), 0, nil, 1, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
	b := unsafe.Slice(out.Data, out.Size)
	defer clear(b)
	return append([]byte(nil), b...), nil
}
