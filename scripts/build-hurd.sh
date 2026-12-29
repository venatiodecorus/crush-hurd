#!/bin/sh
# Cross-build a static Hurd/amd64 crush binary.
set -eu
cd "$(dirname "$0")/.."
: "${GOROOT:=$HOME/dev/irc/hurdkit-go}"
PREFIX="${PREFIX:-$HOME/opt/x86_64-gnu}"
export GOROOT PATH="$GOROOT/bin:$PREFIX/bin:$PATH"
export GOOS=hurd GOARCH=amd64 CGO_ENABLED=1 GOTOOLCHAIN=local
export CC="$PREFIX/bin/x86_64-gnu-gcc"
mkdir -p build
go build -o build/crush-hurd .
