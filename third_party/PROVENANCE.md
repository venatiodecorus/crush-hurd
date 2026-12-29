# Vendored dependency forks for GNU/Hurd

These are unmodified upstream modules (from the pinned Crush `go.mod`/`go.sum`)
with minimal Hurd/amd64 build-tag and platform support additions.

| Directory | Upstream module | Version | Hurd changes |
|---|---|---|---|
| `x-sys` | `golang.org/x/sys` | `v0.51.0` | `unix/syscall_hurd_amd64.go`: Hurd amd64 types, termios/ioctl constants, syscall wrappers |
| `x-term` | `github.com/charmbracelet/x/term` | `v0.2.2` | Enable `hurd` in Unix terminal implementation using BSD termios ioctls |
| `x-termios` | `github.com/charmbracelet/x/termios` | `v0.1.1` | Enable `hurd`, use Hurd/BSD termios ioctls and `unix` constants |
| `ultraviolet` | `github.com/charmbracelet/ultraviolet` | `v0.0.0-20261229025949-248a43a2084f` | Enable `hurd` in Unix terminal/tty/winch files |
| `bubbletea` | `charm.land/bubbletea/v2` | `v2.4.2` | Enable `hurd` in Unix tty/signals/termios files |
| `xpty` | `github.com/charmbracelet/x/xpty` | `v0.1.4` | Enable `hurd` in Unix PTY sizing |
| `creack-pty` | `github.com/creack/pty` | `v1.1.25-0.20260601142114-9246436fffe8` | `pty_hurd.go`: open PTY via libc `openpty` and ioctl via Hurd syscall |
| `clipboard` | `github.com/atotto/clipboard` | `v0.1.4` | Enable `hurd` in Unix clipboard command implementation |
| `machineid` | `github.com/denisbrodbeck/machineid` | `v1.0.1` | `id_hurd.go`: read `/etc/machine-id` (missing `go.mod` restored) |
| `ncruces-sqlite3` | `github.com/ncruces/go-sqlite3` | `v0.36.0` | Enable `hurd` in `vfs/` file locking and WAL shared-memory build tags (uses flock/BSD path) |
