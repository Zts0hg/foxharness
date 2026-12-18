//go:build darwin || dragonfly || freebsd || illumos || linux || netbsd || openbsd || solaris

package settings

import (
	"os"
	"syscall"
)

/* owned requires the effective user to own the credential directory and file. */
func owned(info os.FileInfo) bool {
	meta, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(meta.Uid) == os.Geteuid()
}

/* singleLink rejects hard-linked keys. */
func singleLink(_ *os.File, info os.FileInfo) bool { return info.Sys().(*syscall.Stat_t).Nlink == 1 }

/* protectKeys relies on verified owner-only permissions. */
func protectKeys(b []byte, _ bool) ([]byte, error) { return b, nil }
