#!/bin/sh
set -eu
ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"

GOFLAGS=-trimpath go test ./spec
printf 'spec checks: all ok\n'
