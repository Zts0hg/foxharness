//go:build windows

package settings

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
)

/* lockSettings opens a non-shared handle. Windows removes it on process exit. */
func lockSettings(dir string) (*os.File, error) {
	path := filepath.Join(dir, ".settings.lock")
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_WRITE|windows.DELETE, 0, nil, windows.CREATE_NEW, windows.FILE_FLAG_DELETE_ON_CLOSE, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}
