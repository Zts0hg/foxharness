//go:build darwin || dragonfly || freebsd || illumos || linux || netbsd || openbsd || solaris

package chatgpt

import (
	"errors"
	"golang.org/x/sys/unix"
	"os"
	"syscall"
)

/* owned checks the user ID on the opened inode. */
func owned(info os.FileInfo) bool {
	meta, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(meta.Uid) == os.Geteuid()
}

/* singleLink rejects a second directory entry referencing a private file. */
func singleLink(_ *os.File, info os.FileInfo) bool { return info.Sys().(*syscall.Stat_t).Nlink == 1 }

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
