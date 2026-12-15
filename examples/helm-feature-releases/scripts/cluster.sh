#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd "$(dirname "$0")" && pwd)
action=${1:-up}
source "$script_dir/lab-config.sh" "${2:-}"
export KIND_EXPERIMENTAL_PROVIDER=podman
kubeconfig="$lab_dir/kubeconfig"

case "$action" in
  up|status)
    clusters=$(kind get clusters)
    if printf '%s\n' "$clusters" | grep -Fxq "$lab_name"; then
      if [[ $action == up ]]; then
        kind export kubeconfig --name "$lab_name" --kubeconfig "$kubeconfig"
        printf 'Reusing Kind cluster %s\n' "$lab_name"
      else
        printf 'Kind context: %s\nKubeconfig: %s\n' "kind-$lab_name" "$kubeconfig"
      fi
    elif [[ $action == up ]]; then
      mkdir -p "$lab_dir"
      kind create cluster --name "$lab_name" --kubeconfig "$kubeconfig" --wait 120s
    else
      printf 'Kind cluster is down\n'
    fi
    ;;
  down)
    if [[ -s $kubeconfig ]]; then
      kind delete cluster --name "$lab_name" --kubeconfig "$kubeconfig"
      rm -f -- "$kubeconfig"
    fi
    ;;
  *)
    printf 'Usage: bash scripts/cluster.sh [up|status|down] [LAB_DIR]\n' >&2
    exit 2
    ;;
esac
