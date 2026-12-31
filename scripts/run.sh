#!/bin/sh
# Build and run the Windows app from the MSYS2 UCRT64 shell.
set -eu
cd "$(dirname "$0")/.."
./scripts/build.sh
exec ./build/bin/Whats4/bin/Whats4.exe "$@"
