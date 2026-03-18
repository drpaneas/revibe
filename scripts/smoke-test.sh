#!/bin/sh

set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
tmpdir=$(mktemp -d "${TMPDIR:-/tmp}/revibe-smoke.XXXXXX")
binary="$tmpdir/revibe"
spec_file="$tmpdir/hello.spec.md"
log_file="$tmpdir/hello.log"
sample_file="$repo_root/testdata/hello.go"

if [ -n "${CLAUDE_CODE_USE_VERTEX:-}" ]; then
	if [ -z "${ANTHROPIC_VERTEX_PROJECT_ID:-}" ]; then
		echo "ANTHROPIC_VERTEX_PROJECT_ID must be set when CLAUDE_CODE_USE_VERTEX is enabled." >&2
		exit 1
	fi
elif [ -z "${ANTHROPIC_API_KEY:-}" ]; then
	echo "Set ANTHROPIC_API_KEY or enable Vertex auth before running the smoke test." >&2
	exit 1
fi

echo "Building revibe into $binary"
go build -o "$binary" "$repo_root"

echo "Running live smoke test against $sample_file"
"$binary" -o "$spec_file" "$sample_file" 2> "$log_file"

if [ ! -s "$spec_file" ]; then
	echo "Smoke test failed: spec file was not created." >&2
	exit 1
fi

if ! grep -q "Spec written to" "$log_file"; then
	echo "Smoke test failed: expected success message in $log_file" >&2
	exit 1
fi

echo "Smoke test passed."
echo "Spec: $spec_file"
echo "Log:  $log_file"
