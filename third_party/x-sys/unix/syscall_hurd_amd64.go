// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build hurd && amd64

package unix

/*
#include <errno.h>
#include <fcntl.h>
#include <stddef.h>
#include <sys/mman.h>
#include <sys/socket.h>
#include <sys/stat.h>
#include <unistd.h>

static int go_hurd_mprotect(void *addr, size_t len, int prot) {
	if (mprotect(addr, len, prot) == 0) return 0;
	return errno;
}

static int go_hurd_setsockopt_int(int fd, int level, int opt, int val) {
	if (setsockopt(fd, level, opt, &val, sizeof(val)) == 0) return 0;
	return errno;
}

static int go_hurd_access(const char *path, int mode) {
	if (access(path, mode) == 0) return 0;
	return errno;
}

static void *go_hurd_mmap(void *addr, size_t len, int prot, int flags, int fd, off_t off, int *errp) {
	void *p = mmap(addr, len, prot, flags, fd, off);
	if (p == MAP_FAILED) {
		*errp = errno;
		return NULL;
	}
	*errp = 0;
	return p;
}

static int go_hurd_munmap(void *addr, size_t len) {
	if (munmap(addr, len) == 0) return 0;
	return errno;
}
*/
import "C"

import (
	"syscall"
	"unsafe"
)

// Aliases normally provided by aliases.go, which excludes hurd.
type Signal = syscall.Signal
type Errno = syscall.Errno
type SysProcAttr = syscall.SysProcAttr
type Timespec = syscall.Timespec
type Timeval = syscall.Timeval
type Flock_t = syscall.Flock_t

var (
	Stdin  = 0
	Stdout = 1
	Stderr = 2
)

// Errno values used by dependencies; sourced from the Go Hurd port.
const (
	EINTR       = syscall.EINTR
	EIO         = syscall.EIO
	ENOENT      = syscall.ENOENT
	ENXIO       = syscall.ENXIO
	EWOULDBLOCK = syscall.EWOULDBLOCK
	EACCES      = syscall.EACCES
	EAGAIN      = syscall.EAGAIN
	EBUSY       = syscall.EBUSY
	EDEADLK     = syscall.EDEADLK
	ENOLCK      = syscall.ENOLCK
	ENOSPC      = syscall.ENOSPC
	ENOTSUP     = syscall.ENOTSUP
	EOPNOTSUPP  = syscall.EOPNOTSUPP
	EPERM       = syscall.EPERM
	ERANGE      = syscall.ERANGE
	ESRCH       = syscall.ESRCH
	ETIMEDOUT   = syscall.ETIMEDOUT
)

// fcntl/flock constants from the Go Hurd port.
const (
	F_DUPFD_CLOEXEC = syscall.F_DUPFD_CLOEXEC
	LOCK_SH         = syscall.LOCK_SH
	LOCK_EX         = syscall.LOCK_EX
	LOCK_NB         = syscall.LOCK_NB
	LOCK_UN         = syscall.LOCK_UN

	O_NOFOLLOW = syscall.O_NOFOLLOW

	F_GETLK  = syscall.F_GETLK
	F_SETLK  = syscall.F_SETLK
	F_SETLKW = syscall.F_SETLKW
	F_RDLCK  = syscall.F_RDLCK
	F_WRLCK  = syscall.F_WRLCK
	F_UNLCK  = syscall.F_UNLCK

	R_OK = 4
	W_OK = 2
	X_OK = 1
	F_OK = 0
)

// Terminal ioctls from GNU/Hurd bits/ioctls.h.
const (
	TIOCGETA   = 0x62251713
	TIOCSETA   = 0xa2251714
	TIOCSETAW  = 0xa2251715
	TIOCSETAF  = 0xa2251716
	TIOCGWINSZ = 0x50200768
	TIOCSWINSZ = 0x90200767
	TIOCSTI    = 0x80080772
)

// Termios flags from GNU/Hurd bits/termios.h.
const (
	IGNBRK  = 0x1
	BRKINT  = 0x2
	IGNPAR  = 0x4
	PARMRK  = 0x8
	INPCK   = 0x10
	ISTRIP  = 0x20
	INLCR   = 0x40
	IGNCR   = 0x80
	ICRNL   = 0x100
	IXON    = 0x200
	IXOFF   = 0x400
	IXANY   = 0x800
	IMAXBEL = 0x2000
	IUCLC   = 0x4000

	OPOST  = 0x1
	ONLCR  = 0x2
	OCRNL  = 0x10
	ONOCR  = 0x20
	ONLRET = 0x40
	OLCUC  = 0x20000
	TABDLY = 3<<10 | 1<<2
	TAB0   = 0
	BSDLY  = 1 << 15
	BS0    = 0

	CSIZE  = 0x300
	CS5    = 0
	CS6    = 0x100
	CS7    = 0x200
	CS8    = 0x300
	CSTOPB = 0x400
	CREAD  = 0x800
	PARENB = 0x1000
	PARODD = 0x2000
	HUPCL  = 0x4000
	CLOCAL = 0x8000

	ECHOKE  = 0x1
	ECHOE   = 0x2
	ECHOK   = 0x4
	ECHO    = 0x8
	ECHONL  = 0x10
	ECHOPRT = 0x20
	ECHOCTL = 0x40
	ISIG    = 0x80
	ICANON  = 0x100
	IEXTEN  = 0x400
	TOSTOP  = 1 << 22
	FLUSHO  = 1 << 23
	XCASE   = 1 << 24
	PENDIN  = 1 << 29
	NOFLSH  = 1 << 31
)

// Control character indices from GNU/Hurd bits/termios.h.
const (
	VEOF     = 0
	VEOL     = 1
	VEOL2    = 2
	VERASE   = 3
	VWERASE  = 4
	VKILL    = 5
	VREPRINT = 6
	VINTR    = 8
	VQUIT    = 9
	VSUSP    = 10
	VDSUSP   = 11
	VSTART   = 12
	VSTOP    = 13
	VLNEXT   = 14
	VDISCARD = 15
	VMIN     = 16
	VTIME    = 17
	VSTATUS  = 18
)

type Winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

type Termios struct {
	Iflag  uint32
	Oflag  uint32
	Cflag  uint32
	Lflag  uint32
	Cc     [20]uint8
	Ispeed uint32
	Ospeed uint32
}

func Read(fd int, p []byte) (int, error) {
	return syscall.Read(fd, p)
}

func Write(fd int, p []byte) (int, error) {
	return syscall.Write(fd, p)
}

func Flock(fd int, how int) error {
	return syscall.Flock(fd, how)
}

func FcntlInt(fd uintptr, cmd, arg int) (int, error) {
	return syscall.Fcntl(int(fd), cmd, arg)
}

func Dup2(oldfd, newfd int) error {
	return syscall.Dup2(oldfd, newfd)
}

const (
	SIGWINCH = syscall.SIGWINCH

	SOL_SOCKET   = syscall.SOL_SOCKET
	SO_KEEPALIVE = syscall.SO_KEEPALIVE

	PROT_NONE  = syscall.PROT_NONE
	PROT_READ  = syscall.PROT_READ
	PROT_WRITE = syscall.PROT_WRITE

	MAP_PRIVATE = syscall.MAP_PRIVATE
	MAP_SHARED  = syscall.MAP_SHARED
	MAP_ANON    = syscall.MAP_ANON
	MAP_FIXED   = syscall.MAP_FIXED
)

func Access(path string, mode uint32) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	if e := C.go_hurd_access((*C.char)(unsafe.Pointer(p)), C.int(mode)); e != 0 {
		return Errno(e)
	}
	return nil
}

func Mkfifo(path string, mode uint32) error {
	return syscall.Mkfifo(path, mode)
}

func Getpagesize() int {
	return syscall.Getpagesize()
}

func Mmap(fd int, offset int64, length int, prot int, flags int) ([]byte, error) {
	return syscall.Mmap(fd, offset, length, prot, flags)
}

func Munmap(b []byte) error {
	return syscall.Munmap(b)
}

func MmapPtr(fd int, offset int64, addr unsafe.Pointer, length uintptr, prot int, flags int) (unsafe.Pointer, error) {
	var e C.int
	p := C.go_hurd_mmap(addr, C.size_t(length), C.int(prot), C.int(flags), C.int(fd), C.off_t(offset), &e)
	if e != 0 {
		return nil, Errno(e)
	}
	return p, nil
}

func MunmapPtr(addr unsafe.Pointer, length uintptr) error {
	if e := C.go_hurd_munmap(addr, C.size_t(length)); e != 0 {
		return Errno(e)
	}
	return nil
}

func Mprotect(b []byte, prot int) error {
	if len(b) == 0 {
		return nil
	}
	if e := C.go_hurd_mprotect(unsafe.Pointer(&b[0]), C.size_t(len(b)), C.int(prot)); e != 0 {
		return Errno(e)
	}
	return nil
}

func SetsockoptInt(fd, level, opt int, value int) error {
	if e := C.go_hurd_setsockopt_int(C.int(fd), C.int(level), C.int(opt), C.int(value)); e != 0 {
		return Errno(e)
	}
	return nil
}

func FcntlFlock(fd uintptr, cmd int, lk *Flock_t) error {
	return syscall.FcntlFlock(fd, cmd, lk)
}

func Kill(pid int, sig Signal) error {
	return syscall.Kill(pid, sig)
}

func NsecToTimespec(nsec int64) Timespec {
	return syscall.NsecToTimespec(nsec)
}

func NsecToTimeval(nsec int64) Timeval {
	return syscall.NsecToTimeval(nsec)
}

func Fsync(fd int) error {
	return syscall.Fsync(fd)
}
