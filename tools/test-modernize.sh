#!/usr/bin/env bash
# Simulate both go fix exit conventions independently of the installed Go.
set -euo pipefail

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export PATH="$tmp:$PATH"

# Early Go 1.26 prints a patch with exit zero. Any stdout must fail.
ln -s "$(type -P echo)" "$tmp/go"
if just modernize-check > "$tmp/output" 2> "$tmp/error"; then
    echo "modernize-check accepted a pending edit" >&2
    exit 1
fi
grep -Fq 'fix -diff ./...' "$tmp/output"

# No stdout alone does not establish success.
ln -sf "$(type -P false)" "$tmp/go"
if just modernize-check 2> "$tmp/error"; then
    echo "modernize-check hid a tool error" >&2
    exit 1
fi

ln -sf "$(type -P true)" "$tmp/go"
just modernize-check
