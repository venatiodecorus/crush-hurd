# Plan: Port Charm Crush to hurdkit (GNU/Hurd x86_64)

Status: working Hurd/amd64 port built and verified in the hurdkit VM on 2026-12-29.
This document distills the initial investigation and records the port progress and
verification evidence. Remaining work is optional upstreaming/fork follow-up; see
"Progress log" and "Verification checklist" below.

## Progress log (2026-12-29)

Completed in the `crush-hurd` repository (branch `hurd`, pinned to upstream
`65d4ec1c91a4551bb5f6038a9c794046c0280191`):

1. **Repo + toolchain** — upstream checkout initialized with `PLAN.md` committed;
   hurdkit Go port built at `~/dev/irc/hurdkit-go` (Go 1.28-devel);
   `scripts/build-hurd.sh` builds a static `build/crush-hurd`.
2. **`x/sys/unix` Hurd/amd64 foundation** — vendored `third_party/x-sys` adds
   `unix/syscall_hurd_amd64.go`: `Winsize`/`Termios`/`Flock_t`/`Timespec`
   aliases, Hurd termios/ioctl/fcntl flags, error/signal aliases, and wrappers
   (`Read`, `Write`, `Flock`, `FcntlInt`, `FcntlFlock`, `Dup2`, `Access`,
   `Mkfifo`, `Getpagesize`, `Mmap`/`Munmap`/`MmapPtr`/`MunmapPtr`, `Mprotect`,
   `SetsockoptInt`, `Fsync`, `Kill`, `NsecToTimespec`/`NsecToTimeval`).
3. **Terminal/PTY stack** — Hurd build tags wired through `x-term`, `x-termios`,
   `ultraviolet`, `bubbletea/v2`, `xpty`; `creack-pty/pty_hurd.go` opens PTYs
   with libc `openpty` and uses `syscall.Ioctl`; `clipboard` and `machineid`
   patched as local modules; native notifications stub updated in Crush.
4. **Go port `Setctty` fix** — `patches/hurdkit-go/0001-syscall-hurd-setctty.patch`
   adds child-side `ioctl(fd, TIOCSCTTY)` after fd wiring for
   `SysProcAttr.Setctty`. Without it, `pty.Start`/`pty.StartWithSize` failed with
   `fork/exec /bin/sh: input/output error` because Hurd's `posix_spawn`
   `tcsetpgrp` file action ran in the parent and returned `EIO`.
5. **SQLite/ncruces runtime fix** — vendored `third_party/ncruces-sqlite3`
   enables `hurd` in `vfs/` locking and WAL shared-memory build tags. Before this
   `crush session list` failed with `sqlite3: disk I/O error` on the first
   PRAGMA because Hurd selected `lock_other.go` (`SupportsFileLocking = false`)
   and `shm_other.go`.
6. **VM verification** — see evidence below.

### Verification evidence (hurdkit VM, port 3550)

Host binary:

```text
build/crush-hurd: ELF 64-bit LSB executable, x86-64, statically linked, ... for GNU/Hurd 0.0.0
readelf -l: no INTERP; readelf -d: no dynamic section
go version -m: go1.28-devel_005e1b3a, GOOS=hurd GOARCH=amd64, CGO_ENABLED=1
```

Guest commands and results:

- `/tmp/crush-hurd --version` -> `crush version v0.0.0-20261229191438-0d1e1c02d7c4+dirty`, exit 0.
- `/tmp/crush-hurd --help` -> help text, exit 0; `server --help` -> exit 0.
- `CRUSH_DATA_DIR=/tmp/crushwork/.crush /tmp/crush-hurd session list` ->
  exit 0; creates/initializes `/tmp/crushwork/.crush/crush.db` (143360 bytes,
  migrations applied); `session new` exits 0.
- Shell PTY tests built cross (`go test -c ./internal/shell`, 70 MB Hurd test
  binary) and run in guest: `TestPlatformInteractiveShell`, `TestSignaledExitCode`,
  `TestInteractiveSessionCapturesOutput`, `...ExitCode`, `...AcceptsInput`,
  `...Resize`, `...ShrinkKeepsText`, `...ClosesOnExit` all PASS. Output shows a
  real `/dev/ttyp0` PTY, correct `stty size`, raw-mode flag changes, and
  `SIGWINCH`/resize behavior.
- Direct Hurd smoke binary tests `xpty.NewUnixPty/Resize/Size`, `pty.Open`,
  `pty.StartWithSize` running `/bin/sh` (output `/dev/ttyp0`, `33 99`),
  `term.MakeRaw/GetState/Restore`, `termios.SetWinsize`/`GetWinsize` -> all OK.
- Local HTTPS OpenAI-compatible mock at `https://10.0.2.2:18443/v1` with a
  self-signed CA (`SSL_CERT_FILE`): `crush run --verbose` streamed
  `Hello from the mock HTTPS provider!`, exit 0; server log confirms POST
  `/v1/chat/completions` with model and conversation payload.
- Full agent tool loop over HTTPS mock: model emitted a `bash` tool call
  (`echo CRUSH_TOOL_OK; uname -s; cat /tmp/agentwork2/file.txt`), Crush executed
  it, and the next request contained the tool result
  `CRUSH_TOOL_OK`, `hurd`, and `AGENT_FILE_CONTENT`; final answer
  `TOOL_LOOP_DONE`, exit 0.
- TUI over `ssh -tt` in a local PTY harness (initial 100x30, resized to 120x40,
  Ctrl+C): Drew Charm provider picker, handled resize redraws, exited via quit
  confirmation with status 0; log only shows expected clipboard/no-agent
  warnings.
- `crush server --host unix:///tmp/crush-net.sock`: `/v1/health` 200; client
  `CRUSH_CLIENT_SERVER=1 crush --host unix:///tmp/crush-net.sock run -y ...`
  completed tool loop (`TOOL_LOOP_DONE`), WAL files created; works with
  SQLite/shared-memory path.
- `crush server --host tcp://127.0.0.1:18086` with
  `CRUSH_SERVER_AUTH_TOKEN=supersecrettoken123`: health 200; `/v1/version`
  401 without token, 200 with Bearer token; client run over TCP with token
  completed tool loop (`TOOL_LOOP_DONE`), exit 0.
- Guest HTTP connectivity to host (`curl http://10.0.2.2:18081/`) works.

### Post-port follow-up: Hurdbox 9pfs file tools (issue #49)

- **Symptom:** Crush's `write`/`edit`/`edit_batch` tools reported success under
  `hurdbox crush` but the host 9pfs workspace did not change; `bash` worked.
- **Root cause:** `internal/fsext.CreateNoFollow` walks from
  `os.OpenRoot("/")` using `os.Root`/`openat`. Go passes `O_NOFOLLOW` for each
  component; on Hurd glibc that adds `O_NOTRANS`, so the final component at the
  workspace mount point returns the underlying directory node instead of the
  9pfs translator port (root-owned translators pass the nofollow check, but
  the handle is the untranslated node). Relative opens then stay underneath and
  bypass the host 9p server; absolute opens and shell redirection cross the
  translator normally.
- **Fix:** `internal/fsext/create.go` has a Hurd-only `createNoFollowHurd`
  fallback that rechecks `ResolvePath`, creates/opens the parent directory by
  absolute path (crossing the translator), verifies the handle with `sameDir`,
  and uses the shared `openChildFile` no-follow final open. Documented
  `shortcut:` covers the unpinned parent-component swap window; Linux behavior
  is unchanged. Underlying Hurd Go `os.Root`/`O_NOFOLLOW` semantics remain a
  caveat for other users of `os.Root` across translator mounts.
- **Verification (2026-12-29):**
  - `bash ~/dev/irc/hurdbox/tests/test-agent-request.sh` with the temporary
    `if agent == "crush":` bash workaround removed from
    `tests/fake_provider.py`: `pi: ... OK`, `crush: request/response +
    workspace edit + outside-file isolation OK`, `AGENT_REQUEST_TEST_OK`.
  - Temporary Hurdbox harness driving Crush's `edit` (after `view`) then
    `edit` with `edits` batch through the same provider/proxy: both persisted
    to host `host-file` (`edited-by-crush` then `edited-by-batch`) and the
    outside sentinel stayed unreadable; `AGENT_REQUEST_TEST_OK`.
  - Linux: `go test ./internal/fsext` and `go test ./internal/agent/tools`
    pass. Cross-built Hurd test binaries for both packages succeed; Hurd VM
    `internal/fsext.test -test.v` passes (permission tests skip as root).
  - Hurdbox `docs/ancillary-issues.md` #49 marked resolved and the Python
    `shlex` workaround removed.

## Goal

Build a native static `hurd/amd64` `crush` binary with the hurdkit Go port and run it in
the hurdkit Hurd VM (TUI + server + shell/PTY + SQLite at minimum). Keep the port
maintainable and upstreamable; do not block on OpenCode.

## Decision and scope

- **Crush was chosen over OpenCode** because it is a single Go binary and the hurdkit Go
  port already exists. OpenCode requires a Bun runtime port (and an OpenTUI Zig native
  library), which is a separate, much larger project.
- **Dependency strategy:** use local module copies under `third_party/` plus `replace`
  directives in this repo. Do **not** create separate GitHub forks for every dependency
  up front, and do **not** edit the Go module cache. Only the modules that need source
  changes are copied; everything else comes from the normal module proxy.
- Go has no patch-on-build mechanism, so the `third_party/<module>` directories must
  contain the patched source (vendored forks inside this repo). Optionally keep
  `patches/<module>/*.patch` and a sync script if a patch-style review workflow is
  preferred; the build needs the materialized directories either way.
- Non-goals for the first pass: upstream releases, clipboard, native desktop
  notifications, working filesystem watchers, `go test ./...` (some tests import
  `modernc.org/sqlite`, which is not selected for Hurd in production builds).

## Current repository state and setup

`~/dev/irc/crush-hurd` is now the Crush working tree on branch `hurd`, with
upstream pinned to `65d4ec1c91a4551bb5f6038a9c794046c0280191`, `PLAN.md`
tracked, the Hurd port implemented in commits on this branch, and the build
binary at `build/crush-hurd` (ignored by git). Setup commands used:

```sh
cd ~/dev/irc/crush-hurd
git init
git remote add upstream https://github.com/charmbracelet/crush.git
git fetch --depth 1 upstream 65d4ec1c91a4551bb5f6038a9c794046c0280191
git checkout -b hurd FETCH_HEAD
```

Pin upstream Crush to `65d4ec1c91a4551bb5f6038a9c794046c0280191` (2026-12-29,
`dev`/main snapshot, `go.mod` requires Go `1.27.5`). Upstream moves quickly; update the
pin deliberately and re-check the dependency patch set.

Investigation artifacts (disposable scratch, useful for reference only) were left in
`/tmp/opencode/`:

- `/tmp/opencode/crush` — Crush checkout at the commit above
- `/tmp/opencode/hurdkit-go` — built hurdkit Go port
- `/tmp/opencode/gohello/hello1` — static Hurd Go smoke binary
- `/tmp/opencode/crush-build-errors.log` — baseline failure log

Do not rely on `/tmp/opencode` persisting; clone fresh if missing.

## Toolchain (x86_64-gnu Go)

- Go port: <https://github.com/hurdkit/go>, branch `hurdkit`, commit
  `005e1b3a61fe024f021f985f35f899d4f94f52c4` ("syscall: fix Hurd spawn wiring and
  complete the API surface", 2026-12-13). It reports `go1.28-devel`.
- Supported target: `GOOS=hurd GOARCH=amd64`. `go tool dist list` includes `hurd/amd64`.
- **CGO/external linking is mandatory.** `CGO_ENABLED=0` fails with:
  `hurd/amd64 requires external (cgo) linking, but cgo is not enabled`.
  Every Hurd Go link is static and calls libc for syscalls/runtime; the Go port has a
  libc-based syscall layer and a prebuilt `libc_hurd_amd64.syso`.
- Cross C toolchain prefix: `$HOME/opt/x86_64-gnu` (`bin/x86_64-gnu-gcc`,
  `bin/x86_64-gnu-readelf`, etc.). Hurd glibc headers are under
  `$HOME/opt/x86_64-gnu/include` (notably `bits/termios.h`, `bits/ioctls.h`,
  `pty.h`, `stdlib.h`).
- Bootstrap requirement is Go >= 1.26; host `/usr/lib/go` is Go 1.27.5 and works.

### Build the Go port

```sh
git clone --depth 1 --branch hurdkit https://github.com/hurdkit/go ~/dev/irc/hurdkit-go
cd ~/dev/irc/hurdkit-go/src
export GOROOT_BOOTSTRAP=/usr/lib/go
export GOOS=hurd GOARCH=amd64 CGO_ENABLED=1
export CC_FOR_TARGET=$HOME/opt/x86_64-gnu/bin/x86_64-gnu-gcc
export CXX_FOR_TARGET=$HOME/opt/x86_64-gnu/bin/x86_64-gnu-g++
export PATH=$HOME/opt/x86_64-gnu/bin:$PATH
./make.bash
```

This completed successfully during the investigation. Linker warnings about `madvise`
being unimplemented and static `getaddrinfo` needing matching glibc are expected.

### Cross-build environment

```sh
export GOROOT=~/dev/irc/hurdkit-go
export PATH=$GOROOT/bin:$HOME/opt/x86_64-gnu/bin:$PATH
export GOOS=hurd GOARCH=amd64 CGO_ENABLED=1 GOTOOLCHAIN=local
export CC=$HOME/opt/x86_64-gnu/bin/x86_64-gnu-gcc
```

`GOTOOLCHAIN=local` is important: the port is `go1.28-devel`, while Crush's `go.mod`
says `go 1.27.5`; do not let Go try to download a toolchain.

Crush's `Taskfile.yaml` and `.goreleaser.yml` force `CGO_ENABLED=0`; do not use the
stock Taskfile build directly for Hurd, or override with `CGO_ENABLED=1`. Add a small
`scripts/build-hurd.sh` (or a Hurd-specific task) later.

A smoke check from the investigation produced a static Hurd ELF:

```sh
cd /tmp/opencode/gohello
CGO_ENABLED=1 go build -o hello1 .
file hello1
# ELF 64-bit LSB executable, x86-64, statically linked, for GNU/Hurd
x86_64-gnu-readelf -l hello1   # no INTERP / dynamic section
```

## Baseline build result (before patches)

Command:

```sh
cd ~/dev/irc/crush-hurd
go build -o build/crush-hurd .
```

Fails in five packages; exact first-pass errors are in
`/tmp/opencode/crush-build-errors.log`:

```text
# github.com/atotto/clipboard
clipboard.go:10:9: undefined: readAll
clipboard.go:15:9: undefined: writeAll

# github.com/creack/pty
ioctl_inner.go:18:37: undefined: syscall.SYS_IOCTL

# github.com/denisbrodbeck/machineid
id.go:29:13: undefined: machineID

# charm.land/bubbletea/v2
tea.go:816:8: p.listenForResize undefined
tea.go:902:8: undefined: suspendSupported
tea.go:1252:6: undefined: ttySupported
tea.go:1304:13: undefined: ttySupported
tty.go:21:2: undefined: suspendProcess
tty.go:31:11: p.initInput undefined

# golang.org/x/sys/unix
unix/ioctl_unsigned.go:39:47: undefined: Winsize
unix/ioctl_unsigned.go:48:47: undefined: Termios
unix/ioctl_unsigned.go:64:42: undefined: Winsize
unix/ioctl_unsigned.go:65:12: undefined: Winsize
unix/ioctl_unsigned.go:70:42: undefined: Termios
unix/ioctl_unsigned.go:71:12: undefined: Termios
```

More errors may surface in dependent packages once these compile (Charm terminal stack,
Crush's own `unix.*` callers); iterate with `go build`.

## Dependency port map

Versions below are from the pinned Crush `go.mod` / `go.sum` at the commit above.
Copy each patched module to `third_party/<short-name>` (with its `go.mod` and license
intact) and add the matching `replace` line; record upstream module version/commit in a
small `PROVENANCE` file. Keep only modules that actually need edits.

| Module (pinned version) | Why it fails / what is missing | Required work |
|---|---|---|
| `golang.org/x/sys` `v0.51.0` | On `hurd`, `unix` selects only `endian_little.go`, `ioctl_unsigned.go`, `vgetrandom_unsupported.go`. `syscall_hurd.go` has cgo `ioctl`; `syscall_hurd_386.go` has only 386 `Winsize`/`Termios`. No amd64 types/constants or core Unix wrappers. | Add Hurd/amd64 files to `unix/`: `Winsize` (`Row/Col/Xpixel/Ypixel uint16`), `Termios` matching Hurd ABI, ioctl constants (`TIOCGETA`, `TIOCSETA`, `TIOCGWINSZ`, `TIOCSWINSZ`, `TIOCSTI`), termios flag/cc constants (`IGNBRK`, `BRKINT`, `PARMRK`, `ISTRIP`, `INLCR`, `IGNCR`, `ICRNL`, `IXON`, `OPOST`, `ECHO`, `ECHONL`, `ICANON`, `ISIG`, `IEXTEN`, `CSIZE`, `PARENB`, `CS8`, `VMIN`, `VTIME`, `TABDLY`, `TAB0`, `BSDLY`, `BS0`, `IUTF8`, etc.), and wrappers `Read`, `Flock`, `FcntlInt`, `Dup2`, `Stderr`, `F_DUPFD_CLOEXEC`, `LOCK_EX/NB/UN`, `EWOULDBLOCK`. `IoctlGet/SetTermios/Winsize` and `IoctlSetPointerInt` already exist in `ioctl_unsigned.go` once types exist. Source of truth for layout/values: Hurd headers in `$HOME/opt/x86_64-gnu/include` and generated Go port `src/syscall/{ztypes,zerrors}_hurd_amd64.go`. Define `Termios` with `Ispeed`/`Ospeed` field names (same layout as Go std's `X__ispeed`/`X__ospeed`) so `charmbracelet/x/termios` compiles. |
| `github.com/charmbracelet/x/term` `v0.2.2` | Build tags omit `hurd`; falls to `term_other.go` (all operations return "not implemented"). | Add `hurd` to `term_unix.go`; add Hurd ioctl constants (`TIOCGETA`/`TIOCSETA`, or use BSD file if values match—verify against headers); exclude `hurd` from `term_other.go`. Needs `unix.Read`, `IoctlGet/SetTermios`, `IoctlGetWinsize` from patched `x/sys`. |
| `github.com/charmbracelet/x/termios` `v0.1.1` | Build tags omit `hurd`; used by Ultraviolet/xpty once Hurd tags are enabled. | Add `hurd` to `termios.go` and `termios_other.go` (speed helpers); add Hurd constants file: `ioctlGets=TIOCGETA`, `ioctlSets=TIOCSETA`, winsize ioctls. Uses `unix.Termios` fields `Iflag/Oflag/Cflag/Lflag/Cc/Ispeed/Ospeed`. |
| `github.com/charmbracelet/ultraviolet` `v0.0.0-20261229025949-248a43a2084f` | Build tags omit `hurd`; `terminal_other.go`, `tty_other.go`, `winch_other.go` selected, returning `ErrPlatformNotSupported` for raw mode/tty/winsize. | Add `hurd` to `terminal_unix.go`, `tty_unix.go`, `winch_unix.go` (and optionally `terminal_tabdly.go`/`terminal_bsdly.go`; otherwise the `_other` optimizers no-op is fine). `poll_default.go` fallback reader is acceptable; no inotify/kqueue needed. Uses `x/term` and `x/termios`. |
| `charm.land/bubbletea/v2` `v2.4.2` | `tty_unix.go`/`signals_unix.go` build tags omit `hurd`; missing `initInput`, `ttySupported`, `suspendSupported`, `suspendProcess`, `listenForResize`. | Add `hurd` to `tty_unix.go` and `signals_unix.go`. `termios_other.go` currently selects on Hurd (`checkOptimizedMovements` no-op), or wire it to Hurd flags. Go port provides `SIGTSTP`, `SIGCONT`, `SIGWINCH`. |
| `github.com/charmbracelet/x/xpty` `v0.1.4` | `pty_unix.go` build tags omit `hurd`; `pty_other.go` selected (only `setWinsize`/`size` stubs, returning `ErrUnsupported`). `NewUnixPty` in `pty.go` uses `creack/pty.Open()`. | Add `hurd` to `pty_unix.go` and exclude `hurd` from `pty_other.go` to avoid duplicate methods. Uses `x/termios`; real PTY creation comes from patched `creack/pty`. |
| `github.com/creack/pty` `v1.1.25-0.20260601142114-9246436fffe8` | `ioctl_inner.go` (`!windows && !solaris && !aix`) compiles on Hurd and uses undefined `syscall.SYS_IOCTL`; `pty_unsupported.go` has `open()` returning `ErrUnsupported`. | Exclude `hurd` from `ioctl_inner.go`/`pty_unsupported.go`/other unsupported files as needed and add Hurd implementation. Implement `open()` via Hurd libc `openpty` (`pty.h`) or `posix_openpt`/`grantpt`/`unlockpt`/`ptsname` (`stdlib.h`), plus `ioctlInner`/winsize using libc ioctl or patched `x/sys/unix`. CGO_ENABLED=1 is already required for Hurd, so a small cgo file is viable; static libc is in the prefix. Verify `winsize_unsupported.go`/`ioctl_unsupported.go` tags do not conflict. |
| `github.com/atotto/clipboard` `v0.1.4` | Used by `charm.land/bubbles/v2` textinput/textarea. `clipboard_unix.go` build tag omits `hurd`, so `readAll`/`writeAll` are undefined. | Add `hurd` to `clipboard_unix.go` (it shells out to xsel/xclip/wl-paste; missing tools return errors at runtime, which text input tolerates). |
| `github.com/denisbrodbeck/machineid` `v1.0.1` | Only used by Crush `internal/event/identifier.go`; no Hurd filename -> `machineID` undefined. | Prefer fixing in Crush without a module fork: split `identifier.go` so the `machineid` import is in a `!hurd` file and add a Hurd file that skips `machineid.ProtectedID` (falls through to MAC-address hashing/`fallbackId`). Alternatively add a tiny `id_hurd.go` local replacement reading `/etc/machine-id`. |
| `github.com/ncruces/go-sqlite3` `v0.36.0` | Runtime failure on Hurd: `vfs` build tags omit Hurd, selecting `lock_other.go` (`SupportsFileLocking=false`) and `shm_other.go`, so opening SQLite fails with `sqlite3: disk I/O error`. | Vendored to `third_party/ncruces-sqlite3`; added `hurd` to `vfs` flock/BSD WAL build tags (`lock.go`, `os_bsd.go`, `shm.go`, `shm_bsd.go`, `shm_memlk.go` and negative tags). |

### Crush-local edits (no dependency copy)

- `internal/ui/notification/native_beeep.go` has `//go:build !solaris && !illumos`;
  include `!hurd`. Add `hurd` to `native_stub.go` (`//go:build solaris || illumos || hurd`)
  so Hurd reports `NativeSupported=false` and uses OSC/bell/noop instead of beeep's
  unsupported stubs.
- `internal/event/identifier.go` — see machineid row.
- `internal/clipboard/clipboard_not_supported.go` already selects on Hurd (build tag
  excludes Hurd) — no change.
- `internal/db/connect_ncruces.go` already selects on Hurd (pure-Go WASM SQLite via
  `ncruces/go-sqlite3`); `connect_modernc.go` is excluded. Verify ncruces builds after
  `x/sys` is patched. Do not compile `internal/db` tests that import `modernc.org/sqlite`.
- `internal/pinentry/platform_other.go` / `owner_other.go` no-op cleanly; `tty_unix.go`
  and `inject_unix.go` are already excluded on Hurd.
- `internal/peercred` returns `errors.ErrUnsupported` on Hurd; the Unix server's
  `checkPeer` skips peer UID validation in that case (socket directory is
  owner-only) and `peercred.PID` diagnostics report unsupported.
- `internal/lock/lock_unix.go` uses `unix.Flock`; `internal/cmd/stderr_other.go` uses
  `unix.FcntlInt`, `unix.Dup2`, `unix.Stderr`; these are dependency `x/sys` work, not
  Crush changes.
- `fsnotify` selects `backend_other.go` (unsupported); compile is fine, file watching
  (e.g. log tail) is degraded. Only patch later if required for a feature.
- `golang.org/x/term` `v0.49.0` is in the module graph and currently selects
  `term_unsupported.go`; check whether Crush runtime actually calls it (`go mod why`)
  and add a Hurd patch only if needed. `charmbracelet/x/term` is the main terminal lib.
- Add `replace` directives to `go.mod` for every `third_party/` module. Optionally add a
  `scripts/build-hurd.sh` with the env above and a `scripts/sync-third-party.sh` if you
  keep patch files separately.

### Useful exact values/notes from the investigation

- Go port termios ABI (`src/syscall/ztypes_hurd_amd64.go`):
  `Iflag/Oflag/Cflag/Lflag uint32; Cc [20]uint8; X__ispeed uint32; X__ospeed uint32`.
  For `x/sys/unix` expose the speed fields as `Ispeed`/`Ospeed` at the same offsets.
- Hurd `bits/ioctls.h`: `TIOCGETA`, `TIOCSETA` (BSD-style termios ioctls), plus
  `TIOCGWINSZ`, `TIOCSWINSZ`, `TIOCSTI`; `syscall/zerrors_hurd_amd64.go` lists
  `TIOCGETA=0x62251713`, `TIOCSETA=0xa2251714`, `TIOCGWINSZ=0x50200768`,
  `TIOCSWINSZ=0x90200767`, `TIOCSTI=0x80080772`.
- Some termios flags are not in Go std's generated zerrors (e.g. `ECHO`/`ECHONL`,
  `TABDLY`/`TAB0`, `BSDLY`/`BS0`, `IUTF8`); take values from
  `$HOME/opt/x86_64-gnu/include/bits/termios.h` and `bits/ioctls.h`.
- Hurd libc has `openpty` in `pty.h` and `posix_openpt`/`grantpt`/`unlockpt`/`ptsname`
  in `stdlib.h`.
- Go port std `syscall` already has `Flock`, `Fcntl`, `Dup2`, and `SysProcAttr`
  (`Setsid`, `Setctty`, `Setpgid`, etc.), and signals `SIGWINCH`, `SIGCONT`, `SIGTSTP`.
- `ncruces/go-sqlite3` currently also fails through the same `x/sys/unix` errors; it
  should compile once the Hurd shim exists (pure Go / wazero; no modernc code).

## Porting order / milestones

1. **Set up repo + toolchain**
   - Initialize `crush-hurd` at pinned Crush commit; build `hurdkit/go`; confirm
     `gohello` static Hurd ELF builds (already verified once).
   - Add `third_party/` skeleton + `replace` entries for the modules listed above.
2. **`x/sys/unix` Hurd/amd64 support** (foundation)
   - Add types/constants and wrappers; run:
     `go build golang.org/x/sys/unix` with the Hurd env.
   - Keep the change minimal and mergeable; note it may be worth upstreaming.
3. **Terminal stack + tiny patches**
   - Patch `x/term`, `x/termios`, `ultraviolet`, `bubbletea/v2`, `xpty`,
     `creack/pty`, `atotto/clipboard`; make Crush-local machineid/notification edits.
   - Iterate `go build -o build/crush-hurd .` until clean; fix any newly exposed
     `x/sys/unix` symbols or Crush callsite issues (likely `unix.Flock`/`FcntlInt`/
     `Dup2` and terminal constants).
4. **Static binary gate**
   - `file build/crush-hurd` -> ELF 64-bit, x86-64, statically linked, GNU/Hurd.
   - `x86_64-gnu-readelf -l build/crush-hurd` shows no `INTERP`; `-d` shows no dynamic
     section; `go version -m build/crush-hurd` shows `GOOS=hurd GOARCH=amd64 CGO_ENABLED=1`.
5. **Hurd VM smoke test**
   - Use the hurdkit repo VM harness (`/home/tony/dev/irc/hurdkit`):
     `make run` or `make run-nokvm` (boot an overlay of
     `img/hurd.packages.qcow2`, never write the base image directly), then SSH:
     `ssh -i img/keys/root_p384 -p 2222 root@127.0.0.1` (see
     `skills/CROSS_TESTING.md` in hurdkit for copy/run details).
   - Copy `crush-hurd` to `/tmp` in the guest; run `crush --version`, `crush --help`,
     and exercise non-LLM paths first. Set a temp `CRUSH_DATA_DIR`/config if needed;
     confirm SQLite opens (check logs for DB errors) and `crush serve` starts and
     answers health/probe locally.
   - Add/run a small temporary cross-compiled Hurd Go smoke program (or exercises via
     `crush`) that opens a PTY with patched `xpty`/`creack/pty`, runs `/bin/sh -c 'tty;
     stty size; stty -echo; ...'`, tests `MakeRaw`/winsize resize and SIGWINCH.
   - Test TUI over `ssh -t` (raw mode, input, resize). Test shell tool command execution
     (PTY path), HTTP/TLS/network provider connection (use a harmless local endpoint or
     mock), subprocesses/MCP/LSP if practical.
6. **Cleanup / upstream** (done except optional PRs)
   - `third_party/PROVENANCE.md`, `HURD.md`, and `scripts/build-hurd.sh` added;
     `patches/hurdkit-go/0001-syscall-hurd-setctty.patch` records the Go port fix.
   - Known degraded features documented: clipboard unsupported, native notifications
     disabled, fsnotify/file-watching unsupported, machineid fallback, peercred
     unsupported fallback. Submitting patches/PRs upstream remains optional follow-up.

## Verification checklist

- [x] `hurdkit/go` built (or reused) with Go >=1.26 bootstrap and `x86_64-gnu-gcc`;
      `Setctty` patch applied (`patches/hurdkit-go/0001-syscall-hurd-setctty.patch`).
- [x] `GOOS=hurd GOARCH=amd64 CGO_ENABLED=1 go build -o build/crush-hurd .` succeeds
      with all `replace` directives in `go.mod` (`./scripts/build-hurd.sh`).
- [x] Binary is a static Hurd ELF (no dynamic section) and runs in the guest.
- [x] `crush --help` / `crush --version` exit 0 in guest.
- [x] SQLite DB opens/initializes in guest (ncruces fallback, WAL shared memory).
- [x] Shell/tool PTY works; interactive terminal raw mode and resize work.
- [x] `crush server` (Unix socket and TCP with token) starts and is reachable;
      provider HTTP/TLS works; agent tool loop works end-to-end.
- [x] Degraded features documented, not silently broken (see `HURD.md`).

## Risks / troubleshooting

- **Experimental Go port:** last commit Dec 2026; runtime/netpoll/signal/spawn edge
  cases may still need fixes in `hurdkit/go` (a separate repo; budget for a patch/fork
  there). The static libc link emits expected `madvise`/`getaddrinfo` warnings.
- **Do not use `CGO_ENABLED=0`** for Hurd; it is unsupported by the port, and Crush's
  default Taskfile/goreleaser settings assume it. Always pass env overrides.
- **Do not edit `$(go env GOMODCACHE)`**; use `third_party` + `replace`. If using
  `vendor/` instead, remember `go mod vendor` overwrites local edits.
- **`x/sys/unix` may need more symbols** than the initial grep shows once Charm deps
  compile; build iteratively and inspect `undefined: unix.X` errors. Avoid importing
  Linux-only raw syscall numbers (`syscall.SYS_IOCTL` etc.); use libc wrappers/cgo.
- **Avoid `go test ./...` initially:** test-only imports (`modernc.org/sqlite`,
  `creack/pty` in some tests, Linux-tagged tests) may fail for reasons unrelated to the
  shipped binary. Test with focused build + VM smoke first.
- **PTY/termios correctness is the main runtime risk:** termios struct layout and ioctl
  numbers must match Hurd, not Linux; verify with `stty` inside the guest.
- **Hurd `O_NOFOLLOW` skips translator mounts:** Go's `os.Root` uses
  `O_NOFOLLOW` per component; Hurd glibc maps that to `O_NOTRANS` and can
  return the underlying node for a root-owned mount point. Crush's
  `fsext.CreateNoFollow` has a Hurd fallback (see above); other code using
  `os.Root` across 9pfs/translator mounts needs the same care until the Hurd Go
  port changes `os.Root`/`O_NOFOLLOW` handling.
- **Degraded features by design on Hurd first pass:** clipboard, native notifications,
  fsnotify watchers, modernc SQLite (ncruces used instead), pinentry terminal injection.
