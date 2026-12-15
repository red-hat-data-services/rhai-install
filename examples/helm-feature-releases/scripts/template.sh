#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd "$(dirname "$0")" && pwd)
example_dir=$(cd "$script_dir/.." && pwd)
lab_dir=${1:-"$example_dir/.lab"}
if [[ $# -gt 0 ]]; then shift; fi

bash "$script_dir/registry.sh" up "$lab_dir" >&2
chart_refs=$(bash "$script_dir/publish.sh" --lab "$lab_dir")
combined=$(awk '$1 == "features-together" {print $2}' <<< "$chart_refs")
exec helm template combined "$combined" --plain-http --dry-run=client "$@"
