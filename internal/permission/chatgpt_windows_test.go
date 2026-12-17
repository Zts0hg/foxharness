package permission

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

/* planFixture wraps a synthetic authorization with the test user's DPAPI key. */
func planFixture(data []byte) ([]byte, error) {
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out); err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte("Vulpine-ChatGPT-DPAPI-v1\x00"), unsafe.Slice(out.Data, int(out.Size))...), nil
}
