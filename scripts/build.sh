#!/bin/sh
# The Windows build runs in the MSYS2 UCRT64 shell.
set -eu
cd "$(dirname "$0")/.."
exec ./scripts/build-windows.sh "$@"
