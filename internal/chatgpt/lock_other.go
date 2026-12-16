//go:build !darwin && !dragonfly && !freebsd && !illumos && !linux && !netbsd && !openbsd && !solaris && !windows

package chatgpt

import (
	"fmt"
	"os"
)

/* owned fails closed on unsupported systems. */
func owned(os.FileInfo) bool { return false }

/* singleLink fails closed on unsupported systems. */
func singleLink(*os.File, os.FileInfo) bool { return false }

/* tryFileLock refuses unsupported platforms rather than fabricating ownership. */
func tryFileLock(*os.File, bool) (bool, error) {
	return false, fmt.Errorf("credential locking is unsupported on this platform")
}
