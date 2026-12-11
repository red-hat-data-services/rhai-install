#!/usr/bin/env bash
set -euo pipefail

example_dir=$(cd "$(dirname "$0")/.." && pwd)
make_command=${1:-make}
lab_dir=$(mktemp -d)

cleanup() {
  local status=$?
  "$make_command" -C "$example_dir" LAB_DIR="$lab_dir" down || status=1
  exit "$status"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

"$make_command" -C "$example_dir" LAB_DIR="$lab_dir" run
