#!/bin/bash

set -e
echo build.sh $PWD
export CMD_PATH=./cmd

BUILD_SHA=$(git rev-parse --short HEAD 2>/dev/null || echo "dev")
BUILD_TIME=$(date -u '+%Y-%m-%dT%H:%M:%SZ')
LDFLAGS="-X github.com/flowmatters/openwater-core/util.BuildSHA=${BUILD_SHA} -X github.com/flowmatters/openwater-core/util.BuildTime=${BUILD_TIME}"

cd pre/ow-specgen
go build .
cd ../..

# Stale generated wrappers are prevented by ow-specgen exiting non-zero on any
# failure, which `set -e` above turns into an aborted build. Do NOT add an
# `rm -f generated_*.go` here: deleting and recreating the wrappers immediately
# before compiling them makes the Go build cache intermittently compile against
# the pre-deletion state, and build.sh then fails roughly every second run with
# spurious "undefined" errors. Orphaned wrappers (from a model file that was
# renamed or removed) are cleared by pre_build.sh, which does not compile
# straight afterwards.
./pre/ow-specgen/ow-specgen models/**/*
for item in `ls cmd`
do
  echo $CMD_PATH/$item
  go build -ldflags "$LDFLAGS" $CMD_PATH/$item
  go install -ldflags "$LDFLAGS" $CMD_PATH/$item
done

echo libopenwater
if [[ "$OSTYPE" == "msys"* || "$OSTYPE" == "cygwin"* || "$OSTYPE" == "win"* ]]; then
  LIB_EXT=dll
elif [[ "$OSTYPE" == "darwin"* ]]; then
  LIB_EXT=dylib
else
  LIB_EXT=so
fi
go build -ldflags "$LDFLAGS" -buildmode=c-shared -o libopenwater.$LIB_EXT ./libopenwater
mkdir -p ../bin
# Copy to a temporary name and rename into place. Overwriting the library in
# place (plain cp) changes the file under any process that has it loaded
# (e.g. Python via ctypes), which then crashes; a rename leaves running
# processes with the old file and gives new ones the new library.
for f in libopenwater.*; do
  cp "$f" "../bin/$f.tmp.$$"
  mv -f "../bin/$f.tmp.$$" "../bin/$f"
done

ls -lh
