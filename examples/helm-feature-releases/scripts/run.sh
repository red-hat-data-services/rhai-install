#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd "$(dirname "$0")" && pwd)
if [[ ${1:-} == --lab && ( $# == 2 || $# == 3 ) ]]; then
  registry_address=$(bash "$script_dir/registry.sh" address "$2")
  kubeconfig="$2/kubeconfig"
  context=$(kubectl --kubeconfig "$kubeconfig" config current-context)
  set -- "$registry_address" "$kubeconfig" "$context" "${3:-all}"
fi

if [[ ( $# != 3 && $# != 4 ) || ! $1 =~ ^127\.0\.0\.1:[0-9]+$ ]]; then
  printf 'Usage: bash scripts/run.sh {127.0.0.1:PORT KUBECONFIG CONTEXT|--lab LAB_DIR} [EXPERIMENT]\n' >&2
  exit 2
fi

experiments=(single feature feature-same-base feature-combined feature-scoped-base
             feature-cross-namespace feature-standalone-base base-repeat-upgrade)
experiment=${4:-all}
if [[ $experiment != all ]]; then
  case " ${experiments[*]} " in
    *" $experiment "*) experiments=("$experiment") ;;
    *) printf 'Unknown experiment: %s\n' "$experiment" >&2; exit 2 ;;
  esac
fi

cluster=(--kubeconfig "$2" --context "$3")
helm_cluster=(--kubeconfig "$2" --kube-context "$3")
export HELM_DRIVER=secret
scratch=$(mktemp -d)
export HELM_CACHE_HOME="$scratch/helm-cache"
export HELM_CONFIG_HOME="$scratch/helm-config"
export HELM_DATA_HOME="$scratch/helm-data"
namespaces=()

cleanup() {
  local name
  if [[ -n "${role_to_clean:-}" ]]; then
    kubectl "${cluster[@]}" delete clusterrole "$role_to_clean" --ignore-not-found >/dev/null
  fi
  for name in "${namespaces[@]:-}"; do
    if [[ -n "$name" ]]; then
      kubectl "${cluster[@]}" delete namespace "$name" --wait=false >/dev/null
    fi
  done
  rm -rf -- "$scratch"
}
trap cleanup EXIT

new_namespace() {
  namespace=$(kubectl "${cluster[@]}" create -f - -o jsonpath='{.metadata.name}' <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  generateName: helm-feature-test-
EOF
  )
  namespaces+=("$namespace")
  printf 'Namespace %s\n' "$namespace"
}

release() {
  helm "$@" "${helm_cluster[@]}" --namespace "$namespace"
}

resource() {
  kubectl "${cluster[@]}" --namespace "$namespace" get configmap "$1" -o json
}

owner() {
  resource "$1" | jq -r '.metadata.annotations["meta.helm.sh/release-name"]'
}

identity() {
  resource "$1" | jq -r '[.metadata.uid, .metadata.resourceVersion] | @tsv'
}

revision() {
  release history "$1" -o json | jq -r 'last.revision'
}

expect() {
  if [[ "$1" != "$2" ]]; then
    printf 'FAIL %s\n  expected: %s\n  observed: %s\n' "$3" "$2" "$1" >&2
    exit 1
  fi
  printf 'PASS %s [%s]\n' "$3" "$1"
}

expect_absent() {
  local object
  object=$(kubectl "${cluster[@]}" --namespace "$namespace" get configmap "$1" --ignore-not-found -o name)
  expect "$object" '' "$1 is absent"
}

expect_ownership_conflict() {
  local conflicting_object=$1 error
  shift
  if error=$(release install "$@" --plain-http 2>&1); then
    printf 'Expected an ownership conflict, but the install succeeded\n' >&2
    exit 1
  fi
  printf '%s\n' "$error"
  [[ "$error" == *"$conflicting_object"* && "$error" == *'invalid ownership metadata'* ]]
}

helm version --short
kubectl "${cluster[@]}" version

chart_refs=$(bash "$script_dir/publish.sh" "$1")
base=$(awk '$1 == "shared-base" {print $2}' <<< "$chart_refs")
serving=$(awk '$1 == "feature-serving" {print $2}' <<< "$chart_refs")
pipelines=$(awk '$1 == "feature-pipelines" {print $2}' <<< "$chart_refs")
combined=$(awk '$1 == "features-together" {print $2}' <<< "$chart_refs")

run_single() {
  printf '\nOne component chart installed as its own release\n'
  new_namespace
  release install shared "$base" --plain-http
  expect "$(release list -o json | jq -r 'map(.name) | join(",")')" shared 'one component release'
  expect "$(revision shared)" 1 'component release starts at revision 1'
  expect "$(owner shared-base)" shared 'component release owns the base ConfigMap'
  release uninstall shared
  expect_absent shared-base
}

run_feature() {
  printf '\nOne coordination chart with three subcharts\n'
  new_namespace
  release install serving "$serving" --plain-http
  expect "$(release list -o json | jq -r 'map(.name) | join(",")')" serving 'one Helm release'
  expect "$(kubectl "${cluster[@]}" -n "$namespace" get secrets -l owner=helm -o json | jq -r '.items[].metadata.name')" \
    sh.helm.release.v1.serving.v1 'one Helm release Secret'
  for component in shared-base serving-controller serving-gateway; do
    expect "$(owner "$component")" serving "$component owner"
  done
  controller_before=$(identity serving-controller)
  gateway_before=$(identity serving-gateway)
  release upgrade serving "$serving" --plain-http --set serving-gateway.marker=updated
  expect "$(revision serving)" 2 'parent revision after changing one subchart'
  expect "$(identity serving-controller)" "$controller_before" 'sibling UID and resourceVersion'
  expect "$(resource serving-gateway | jq -r .data.marker)" updated 'gateway data after upgrade'
  expect "$(identity serving-gateway | cut -f 1)" "${gateway_before%%$'\t'*}" 'gateway UID after upgrade'
}

run_feature_same_base() {
  printf '\nTwo coordination charts embedding the same fixed-name base\n'
  new_namespace
  release install serving "$serving" --plain-http
  base_before=$(identity shared-base)
  expect_ownership_conflict 'ConfigMap "shared-base"' pipelines "$pipelines"
  expect "$(owner shared-base)" serving 'conflicting install preserves base owner'
  expect "$(identity shared-base)" "$base_before" 'base UID and resourceVersion after conflict'
  expect "$(release list -o json | jq -r 'map(.name) | join(",")')" serving 'only the first release exists'
  expect_absent pipelines-controller
}

render_combined_resources() {
  local manifest
  manifest=$(helm template combined "$combined" --namespace "$namespace" --plain-http --dry-run=client "$@")
  if [[ -n $manifest ]]; then
    printf '%s\n' "$manifest" | kubectl "${cluster[@]}" --namespace "$namespace" \
      create --dry-run=client --validate=false -f - -o name | LC_ALL=C sort
  fi
}

expect_live_combined_resources() {
  local rendered=$1 expected live
  expected=$(printf '%s\n' "$rendered" | LC_ALL=C sort -u)
  live=$(kubectl "${cluster[@]}" --namespace "$namespace" get configmaps -o json | jq -r \
    '.items[] | select(.metadata.name != "kube-root-ca.crt") | "configmap/\(.metadata.name)"' | LC_ALL=C sort)
  expect "$live" "$expected" 'live ConfigMaps match the unique rendered resources'
}

run_feature_combined() {
  local expected rendered manifest feature source component base_before
  printf '\nTwo features share a transitive subchart under one release\n'
  new_namespace
  expected=$(printf '%s\n' configmap/pipelines-controller configmap/serving-controller \
    configmap/serving-gateway configmap/shared-base configmap/shared-base)
  rendered=$(render_combined_resources)
  expect "$rendered" "$expected" 'helm template with both features, including both base documents'
  release install combined "$combined" --plain-http
  expect_live_combined_resources "$rendered"
  expect "$(release list -o json | jq -r 'map(.name) | join(",")')" combined 'one release for both features'
  expect "$(kubectl "${cluster[@]}" -n "$namespace" get secrets -l owner=helm -o json | jq -r '.items[].metadata.name')" \
    sh.helm.release.v1.combined.v1 'Helm creates one release Secret on install'
  manifest=$(release get manifest combined)
  for feature in feature-serving feature-pipelines; do
    source="# Source: features-together/charts/$feature/charts/shared-base/templates/configmap.yaml"
    expect "$(printf '%s\n' "$manifest" | grep -Fx "$source")" "$source" "$feature renders its copy of the base"
  done
  for component in shared-base serving-controller serving-gateway pipelines-controller; do
    expect "$(owner "$component")" combined "$component owner"
  done
  base_before=$(identity shared-base)
  rendered=$(render_combined_resources --is-upgrade --set feature-serving.enabled=false)
  expected=$(printf '%s\n' configmap/pipelines-controller configmap/shared-base)
  expect "$rendered" "$expected" 'helm template with only pipelines enabled'
  release upgrade combined "$combined" --plain-http --set feature-serving.enabled=false
  expect_live_combined_resources "$rendered"
  expect "$(revision combined)" 2 'combined revision after disabling serving'
  expect_absent serving-controller
  expect_absent serving-gateway
  expect "$(owner pipelines-controller)" combined 'pipelines survives disablement of serving'
  expect "$(identity shared-base)" "$base_before" 'shared base UID and resourceVersion after disabling serving'
  rendered=$(render_combined_resources --is-upgrade --set feature-serving.enabled=false --set feature-pipelines.enabled=false)
  expect "$rendered" '' 'helm template with both features disabled'
  release upgrade combined "$combined" --plain-http --set feature-serving.enabled=false --set feature-pipelines.enabled=false
  expect_live_combined_resources "$rendered"
  expect_absent pipelines-controller
  expect_absent shared-base
}

run_feature_scoped_base() {
  printf '\nTwo coordination charts embedding a release-scoped base\n'
  new_namespace
  release install serving "$serving" --plain-http --set shared-base.releaseScoped=true
  release install pipelines "$pipelines" --plain-http --set shared-base.releaseScoped=true
  expect "$(owner serving-shared-base)" serving 'first base owner'
  expect "$(owner pipelines-shared-base)" pipelines 'second base owner'
  expect "$(kubectl "${cluster[@]}" -n "$namespace" get cm serving-shared-base pipelines-shared-base -o json | jq '[.items[].metadata.uid] | unique | length')" 2 'distinct base UIDs'
  release uninstall serving
  expect_absent serving-shared-base
  expect_absent serving-controller
  expect_absent serving-gateway
  expect "$(owner pipelines-shared-base)" pipelines 'second base survives removal of first feature'
}

run_feature_cross_namespace() {
  printf '\nThe same base chart across two namespaces\n'
  new_namespace
  serving_namespace=$namespace
  cluster_role="$namespace-base"
  release install serving "$serving" --plain-http --set-string "shared-base.clusterRoleName=$cluster_role"
  role_to_clean=$cluster_role
  serving_base_uid=$(resource shared-base | jq -r .metadata.uid)
  new_namespace
  expect_ownership_conflict "ClusterRole \"$cluster_role\"" pipelines "$pipelines" \
    --set-string "shared-base.clusterRoleName=$cluster_role"
  expect_absent shared-base
  release install pipelines "$pipelines" --plain-http
  expect "$(owner shared-base)" pipelines 'the namespaced base can coexist'
  pipelines_base_uid=$(resource shared-base | jq -r .metadata.uid)
  if [[ "$serving_base_uid" == "$pipelines_base_uid" ]]; then
    printf 'FAIL bases in different namespaces share a UID\n' >&2
    exit 1
  fi
  printf 'PASS bases in different namespaces have distinct UIDs\n'
  namespace=$serving_namespace
  release uninstall serving
  role_to_clean=
}

run_feature_standalone_base() {
  printf '\nOne separate base release with two feature consumers\n'
  new_namespace
  release install shared "$base" --plain-http
  base_before=$(identity shared-base)
  expect_ownership_conflict 'ConfigMap "shared-base"' serving "$serving"
  expect "$(owner shared-base)" shared 'conflicting install preserves standalone base owner'
  release install serving "$serving" --plain-http --set shared-base.enabled=false
  release install pipelines "$pipelines" --plain-http --set shared-base.enabled=false
  expect "$(owner serving-controller)" serving 'serving controller owner'
  expect "$(owner pipelines-controller)" pipelines 'pipelines controller owner'
  expect "$(revision shared)" 1 'base release revision after installing both consumers'
  expect "$(identity shared-base)" "$base_before" 'base UID and resourceVersion after installing both consumers'
  release uninstall serving
  expect "$(owner shared-base)" shared 'base owner after removing serving'
  expect "$(owner pipelines-controller)" pipelines 'pipelines survives removal of serving'
  release uninstall pipelines
  expect "$(identity shared-base)" "$base_before" 'base persists after removing both consumers'
}

run_base_repeat_upgrade() {
  printf '\nRepeat upgrade --install with the same base digest and values\n'
  new_namespace
  release install shared "$base" --plain-http
  base_before=$(identity shared-base)
  release upgrade --install shared "$base" --plain-http
  expect "$(revision shared)" 2 'explicit repeat of upgrade --install advances base revision'
  expect "$(identity shared-base | cut -f 1)" "${base_before%%$'\t'*}" 'base UID after explicit repeat'
  release uninstall shared
  expect_absent shared-base
}

for experiment in "${experiments[@]}"; do
  "run_${experiment//-/_}"
done

printf '\nAll Helm release checks passed.\n'
