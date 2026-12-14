//go:build unix

package packageinstall

import "syscall"

const nonblockingRead = syscall.O_NONBLOCK
