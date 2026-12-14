//go:build !darwin && !dragonfly && !freebsd && !illumos && !linux && !netbsd && !openbsd && !solaris && !windows

package packageconfig

import (
	"fmt"
	"os"
)

/* tryFileLock refuses unsupported platforms rather than fabricating ownership. */
func tryFileLock(*os.File, bool) (bool, error) {
	return false, fmt.Errorf("package locking is unsupported on this platform")
}
