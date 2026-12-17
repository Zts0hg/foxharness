//go:build windows

package chatgpt

import (
	"bytes"
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// TestPlanWrittenStore checks the cross-package file format on each OS.
const sealedStoreHeader = "Vulpine-ChatGPT-DPAPI-v1\x00"

/* protectStore uses the current user's Windows Data Protection key. */
func protectStore(data []byte, seal bool) ([]byte, error) {
	if !seal {
		var found bool
		data, found = bytes.CutPrefix(data, []byte(sealedStoreHeader))
		if !found {
			return nil, errors.New("missing ChatGPT account store header")
		}
	}
	if len(data) == 0 {
		return nil, errors.New("empty ChatGPT account store")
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

/* tryFileLock takes an OS byte-range lock released on handle/process close. */
func tryFileLock(file *os.File, shared bool) (bool, error) {
	flags := uint32(windows.LOCKFILE_FAIL_IMMEDIATELY)
	if !shared {
		flags |= windows.LOCKFILE_EXCLUSIVE_LOCK
	}
	err := windows.LockFileEx(windows.Handle(file.Fd()), flags, 0, 1, 0, &windows.Overlapped{})
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return false, nil
	}
	return err == nil, err
}
