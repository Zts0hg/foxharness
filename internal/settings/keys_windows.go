//go:build windows

package settings

import (
	"bytes"
	"errors"
	"os"
	"unsafe"

	"github.com/Zts0hg/vulpine/internal/privatefile"
	"golang.org/x/sys/windows"
)

/* The private file guard recognizes this exact envelope. */
const sealedStoreHeader = privatefile.SealedKeyHeader

/* protectKeys uses the current user's Windows Data Protection key. */
func protectKeys(data []byte, seal bool) ([]byte, error) {
	if !seal {
		var found bool
		data, found = bytes.CutPrefix(data, []byte(sealedStoreHeader))
		if !found {
			return nil, errors.New("missing Keys account store header")
		}
	}
	if len(data) == 0 {
		return nil, errors.New("empty Keys account store")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if seal {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	var header []byte
	if seal {
		header = []byte(sealedStoreHeader)
	}
	return append(header, unsafe.Slice(out.Data, int(out.Size))...), nil
}

/* owned relies on DPAPI for user isolation because Windows FileInfo omits the owner. */
func owned(os.FileInfo) bool { return true }

/* singleLink verifies the actual handle's directory entry count. */
func singleLink(file *os.File, _ os.FileInfo) bool {
	var info windows.ByHandleFileInformation
	return windows.GetFileInformationByHandle(windows.Handle(file.Fd()), &info) == nil && info.NumberOfLinks == 1
}
