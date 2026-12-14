//go:build darwin || dragonfly || freebsd || illumos || linux || netbsd || openbsd || solaris

package packageconfig

import (
	"errors"
	"golang.org/x/sys/unix"
	"os"
)

/* tryFileLock takes a nonblocking shared/exclusive OS lock until file close. */
func tryFileLock(file *os.File, shared bool) (bool, error) {
	mode := unix.LOCK_EX
	if shared {
		mode = unix.LOCK_SH
	}
	err := unix.Flock(int(file.Fd()), mode|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EAGAIN) {
		return false, nil
	}
	return err == nil, err
}
