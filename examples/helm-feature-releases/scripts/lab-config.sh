# Shared paths and resource names for the cluster and registry scripts.
example_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
lab_dir=${1:-"$example_dir/.lab"}
if [[ $lab_dir != /* ]]; then
  lab_dir="$PWD/$lab_dir"
fi
lab_name="helm-feature-lab-$(printf '%s' "$lab_dir" | cksum | cut -d ' ' -f 1)"
