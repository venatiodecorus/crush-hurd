//go:build hurd

package pty

/*
#include <errno.h>
#include <pty.h>

static int hurd_openpty(int *master, int *slave) {
	if (openpty(master, slave, NULL, NULL, NULL) == 0) {
		return 0;
	}
	return errno;
}
*/
import "C"

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	TIOCGWINSZ = syscall.TIOCGWINSZ
	TIOCSWINSZ = syscall.TIOCSWINSZ
)

func open() (pty, tty *os.File, err error) {
	var master, slave C.int
	if e := C.hurd_openpty(&master, &slave); e != 0 {
		return nil, nil, syscall.Errno(e)
	}
	// Mark both ends close-on-exec; os/exec passes explicitly assigned files.
	_, _ = syscall.Fcntl(int(master), syscall.F_SETFD, syscall.FD_CLOEXEC)
	_, _ = syscall.Fcntl(int(slave), syscall.F_SETFD, syscall.FD_CLOEXEC)
	return os.NewFile(uintptr(master), "/dev/ptmx"), os.NewFile(uintptr(slave), "/dev/pts"), nil
}

func ioctlInner(fd, cmd uintptr, ptr unsafe.Pointer) error {
	return syscall.Ioctl(int(fd), uint(cmd), uintptr(ptr))
}
