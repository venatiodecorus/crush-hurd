//go:build darwin || netbsd || freebsd || openbsd || hurd || dragonfly
// +build darwin netbsd freebsd openbsd hurd dragonfly

package termios

import "golang.org/x/sys/unix"

const (
	ioctlGets       = unix.TIOCGETA
	ioctlSets       = unix.TIOCSETA
	ioctlGetWinSize = unix.TIOCGWINSZ
	ioctlSetWinSize = unix.TIOCSWINSZ
)
