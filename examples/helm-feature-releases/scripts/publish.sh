#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd "$(dirname "$0")" && pwd)
if [[ $# == 2 && $1 == --lab ]]; then
  registry_address=$(bash "$script_dir/registry.sh" address "$2")
  set -- "$registry_address"
fi

if [[ $# != 1 || ! $1 =~ ^127\.0\.0\.1:[0-9]+$ ]]; then
  printf 'Usage: bash scripts/publish.sh 127.0.0.1:PORT | --lab LAB_DIR\n' >&2
  exit 2
fi

registry="oci://$1/helm-feature-releases"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
export HELM_CACHE_HOME="$scratch/helm-cache"
export HELM_CONFIG_HOME="$scratch/helm-config"
export HELM_DATA_HOME="$scratch/helm-data"

publish() {
  local chart=$1 output digest
  helm lint "$scratch/charts/$chart" >&2
  helm package "$scratch/charts/$chart" --destination "$scratch" >&2
  output=$(helm push "$scratch/$chart-0.1.0.tgz" "$registry" --plain-http 2>&1) || {
    printf '%s\n' "$output" >&2
    return 1
  }
  printf '%s\n' "$output" >&2
  digest=$(printf '%s\n' "$output" | sed -n 's/^Digest: //p')
  [[ "$digest" =~ ^sha256:[a-f0-9]{64}$ ]]
  printf '%s %s/%s@%s\n' "$chart" "$registry" "$chart" "$digest"
}

bundle() {
  local chart=$1 chart_file
  chart_file="$scratch/charts/$chart/Chart.yaml"
  sed "s|oci://127.0.0.1:5000/helm-feature-releases|$registry|g" "$chart_file" > "$chart_file.tmp"
  mv "$chart_file.tmp" "$chart_file"
  helm dependency update "$scratch/charts/$chart" --plain-http --skip-refresh >&2
  publish "$chart"
}

cp -R "$script_dir/../charts" "$scratch/charts"
for chart in shared-base serving-controller serving-gateway pipelines-controller; do
  publish "$chart"
done
for chart in feature-serving feature-pipelines features-together; do
  bundle "$chart"
done
