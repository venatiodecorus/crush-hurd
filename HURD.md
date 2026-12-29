# Crush on GNU/Hurd (hurdkit)

This branch adds a native, static `hurd/amd64` port of Crush and runs in the
hurdkit Hurd VM. See `PLAN.md` for the full investigation, patch rationale,
progress log, and verification evidence.

## Build

Prerequisites:

- Cross toolchain in `$HOME/opt/x86_64-gnu` (see hurdkit/toolchain).
- The hurdkit Go port built at `$HOME/dev/irc/hurdkit-go` with the Hurd
  `Setctty` fix in `patches/hurdkit-go/0001-syscall-hurd-setctty.patch`
  applied:

  ```sh
  git clone --depth 1 --branch hurdkit https://github.com/hurdkit/go ~/dev/irc/hurdkit-go
  cd ~/dev/irc/hurdkit-go
  git apply /path/to/crush-hurd/patches/hurdkit-go/0001-syscall-hurd-setctty.patch
  cd src
  export GOROOT_BOOTSTRAP=/usr/lib/go
  export GOOS=hurd GOARCH=amd64 CGO_ENABLED=1
  export CC_FOR_TARGET=$HOME/opt/x86_64-gnu/bin/x86_64-gnu-gcc
  export CXX_FOR_TARGET=$HOME/opt/x86_64-gnu/bin/x86_64-gnu-g++
  export PATH=$HOME/opt/x86_64-gnu/bin:$PATH
  ./make.bash
  ```

Build the binary (always `CGO_ENABLED=1`; Hurd requires cgo linking):

```sh
./scripts/build-hurd.sh
file build/crush-hurd
# ELF 64-bit LSB executable, x86-64, statically linked, ... for GNU/Hurd 0.0.0
```

## Run in the hurdkit VM

Use the Hurd VM harness (an overlay is created; base images are never modified):

```sh
cd ~/dev/irc/node-hurd
VM_NAME=crush-hurd BASE_IMG=$HOME/dev/irc/hurdkit/img/hurd.vm.qcow2 \
  CPU_NUM=4 RAM_MB=4096 scripts/vm.sh up
VM_NAME=crush-hurd scripts/vm.sh put ~/dev/irc/crush-hurd/build/crush-hurd /tmp/crush-hurd
VM_NAME=crush-hurd scripts/vm.sh run 'chmod +x /tmp/crush-hurd && /tmp/crush-hurd --version'
```

Interactive use over SSH:

```sh
ssh -t -i ~/dev/irc/hurdkit/img/keys/root_p384 -p 3550 root@127.0.0.1 \
  'TERM=xterm-256color /tmp/crush-hurd'
```

## Patched dependencies

All changes are local modules under `third_party/` wired in with `replace`
directives in `go.mod`; see `third_party/PROVENANCE.md` for the upstream
version of each. Nothing modifies the Go module cache.

- `third_party/x-sys` (`golang.org/x/sys/unix`): Hurd/amd64 types, termios
  and ioctl constants, syscall/mmap/socket/access wrappers.
- `third_party/x-term`, `x-termios`, `ultraviolet`, `bubbletea`, `xpty`,
  `creack-pty`: enable Hurd in Unix terminal/PTY paths; `creack-pty` opens a
  PTY via libc `openpty` and uses Hurd's `syscall.Ioctl`.
- `third_party/ncruces-sqlite3`: enable Hurd in the `flock` file-locking and
  BSD shared-memory WAL paths (`vfs/`).
- `third_party/clipboard`: enable Hurd in the Unix command-based clipboard.
- `third_party/machineid`: read `/etc/machine-id` on Hurd.
- Crush-local build-tag edits: native OS notifications disabled on Hurd
  (`internal/ui/notification`).
- Crush-local `internal/fsext/create.go` Hurd fallback: Hurd's `O_NOFOLLOW`
  implies `O_NOTRANS`, so `os.Root` directory handles opened from `/` bypass
  translator mount points such as Hurdbox's 9pfs workspace and writes land in
  the underlying directory. `createNoFollowHurd` checks `ResolvePath`, opens
  the parent by absolute path (which crosses the translator), and uses the
  shared no-follow `openChildFile`; see the `shortcut:` comment for the
  parent-component swap window. The underlying Hurd Go `os.Root`/`O_NOFOLLOW`
  mount-point behavior remains an upstream caveat.
- Go port: `patches/hurdkit-go/0001-syscall-hurd-setctty.patch` routes
  `SysProcAttr.Setctty` through the fork+exec helper and calls
  `ioctl(fd, TIOCSCTTY)` after fd setup (needed for shell/terminal PTYs).

## Known degraded features

- Clipboard is unsupported (xsel/xclip/wl-paste are not available; text input
  logs a warning and continues).
- Native desktop notifications are disabled; OSC/bell backends still work.
- `fsnotify` file watching uses the unsupported backend (log tail/workspace
  watchers may not react to external file changes).
- `machineid` falls back to `/etc/machine-id`, then MAC address hashing if the
  file is missing.
- Peer credential lookup is unsupported on Hurd; the server skips the peer UID
  check (unix socket directories stay owner-only) and PID diagnostics report
  unsupported.
- Clipboard/native-notification/fsnotify are non-fatal; everything else tested
  below works.
