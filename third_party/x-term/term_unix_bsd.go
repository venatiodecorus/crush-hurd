//go:build darwin || dragonfly || freebsd || hurd || netbsd || openbsd
// +build darwin dragonfly freebsd hurd netbsd openbsd

package term

import "golang.org/x/sys/unix"

const (
	ioctlReadTermios  = unix.TIOCGETA
	ioctlWriteTermios = unix.TIOCSETA
)
