#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd "$(dirname "$0")" && pwd)
action=${1:-up}
source "$script_dir/lab-config.sh" "${2:-}"
id_file="$lab_dir/registry-id"
id=
if [[ -s $id_file ]]; then
  id=$(cat "$id_file")
fi

case "$action" in
  up)
    mkdir -p "$lab_dir"
    if [[ -n $id ]]; then
      existing=$(podman ps -a --filter "id=$id" --format '{{.ID}}')
      if [[ -n $existing ]]; then
        if [[ $(podman inspect --format '{{.State.Running}}' "$id") == false ]]; then
          podman start "$id" >/dev/null
        fi
        address=$(podman port "$id" 5000/tcp)
        printf 'Reusing OCI registry at %s\n' "$address"
        exit 0
      fi
    fi
    rm -f -- "$id_file"
    podman run --detach --rm --name "$lab_name-oci" --cidfile "$id_file" \
      --publish 127.0.0.1::5000 docker.io/library/registry:3.0.0 >/dev/null
    address=$(podman port "$(cat "$id_file")" 5000/tcp)
    printf 'OCI registry at %s\n' "$address"
    ;;
  address|status)
    running=
    if [[ -n $id ]]; then
      running=$(podman ps --filter "id=$id" --format '{{.ID}}')
    fi
    if [[ -z $running ]]; then
      if [[ $action == address ]]; then
        printf 'OCI registry is down\n' >&2
        exit 1
      fi
      printf 'OCI registry is down\n'
    else
      address=$(podman port "$id" 5000/tcp)
      if [[ $action == address ]]; then
        printf '%s\n' "$address"
      else
        printf 'OCI repository: oci://%s/helm-feature-releases\n' "$address"
      fi
    fi
    ;;
  down)
    if [[ -n $id ]]; then
      podman rm --force --ignore "$id" >/dev/null
      rm -f -- "$id_file"
    fi
    ;;
  *)
    printf 'Usage: bash scripts/registry.sh [up|address|status|down] [LAB_DIR]\n' >&2
    exit 2
    ;;
esac
