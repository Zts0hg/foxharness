//go:build unix

package packageconfig

import (
	"os"
	"syscall"
)

/*
resourceReadFlags prevents a substituted FIFO from blocking before file.Stat.
*/
const resourceReadFlags = os.O_RDONLY | syscall.O_NONBLOCK
