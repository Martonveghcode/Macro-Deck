package home

import (
	"errors"
	"golang.org/x/sys/windows"
	"macrodeck/internal/config"
	"os"
	"unsafe"
)

// Windows DPAPI binds the credential to the current Windows user. The
// configured server name is additional entropy so it cannot be retargeted.
func protect(data []byte, host string, encrypt bool) ([]byte, error) {
	if len(data) == 0 || len(data) > 32768 || host == "" {
		return nil, errors.New("invalid credential")
	}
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
func (c *Client) saveToken(token string) error {
	if token == "" {
		err := os.Remove(c.file)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	data, err := protect([]byte(token), c.base, true)
	if err != nil {
		return err
	}
	return config.Replace(c.file, data)
}
func (c *Client) loadToken() string {
	data, err := os.ReadFile(c.file)
	if err != nil {
		return ""
	}
	raw, err := protect(data, c.base, false)
	if err != nil {
		return ""
	}
	defer clear(raw)
	return string(raw)
}
