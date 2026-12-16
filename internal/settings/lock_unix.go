//go:build darwin || dragonfly || freebsd || illumos || linux || netbsd || openbsd || solaris

package settings

import (
	"golang.org/x/sys/unix"
	"os"
)

/* lockSettings locks the stable directory across replacement of settings.json. */
func lockSettings(dir string) (*os.File, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
