//go:build !linux && !darwin && !freebsd && !dragonfly && !hurd && !netbsd && !openbsd && !solaris && !zos
// +build !linux,!darwin,!freebsd,!dragonfly,!hurd,!netbsd,!openbsd,!solaris,!zos

package pty

import (
	"os"
)

func open() (pty, tty *os.File, err error) {
	return nil, nil, ErrUnsupported
}
