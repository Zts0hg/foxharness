//go:build !darwin && !dragonfly && !freebsd && !illumos && !linux && !netbsd && !openbsd && !solaris && !windows

package settings

import (
	"errors"
	"os"
)

/* owned fails closed without platform ownership checks. */
func owned(os.FileInfo) bool { return false }

/* singleLink rejects unverifiable files. */
func singleLink(*os.File, os.FileInfo) bool { return false }

/* protectKeys refuses unprotected storage. */
func protectKeys([]byte, bool) ([]byte, error) {
	return nil, errors.New("private credentials unavailable")
}
