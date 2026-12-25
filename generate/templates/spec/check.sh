#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
test -s spec/README.md
grep -q '^Feature:' spec/*.feature
grep -q '^[[:space:]]*Scenario:' spec/*.feature
{{run}}
