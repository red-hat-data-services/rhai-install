# Serving runtime inventory

Compare [the pinned definitions](https://github.com/red-hat-data-services/kserve/tree/f4d172447ecc578535743eab64bb582ff0fae6de/kserve-module/prefetched-manifests-rhoai/modelcontroller/runtimes)
with `inventory.yaml` on refresh. The inventory includes all 26 manifests,
including OpenShift Templates. Resolve each image variable through
[images.go](https://github.com/red-hat-data-services/kserve/blob/f4d172447ecc578535743eab64bb582ff0fae6de/kserve-module/pkg/kservemodule/images.go)
and the [shipped values](https://github.com/red-hat-data-services/RHOAI-Build-Config/blob/250dc8a62d0b3bf2b842550530205d74c9e0cbeb/helm/rhai-on-xks-chart/values.yaml).

The ppc64le/s390x pair uses two source variables, `vllm-cpu-image` and
`vllm-cpu-pz-image`. The first maps to a missing ODH build key and the
second has no mapping. The inventory records the matching CPU_PZ build
as a candidate for both. Neither is enabled or qualified.

The [runtime chart](../../charts/kserve-runtimes/values.yaml) ships only
`csr-kserve-vllm-cpu-x86.yaml`. Copy the upstream manifest unchanged.
Helm replaces the image placeholder with the configured `image` and leaves
the predictor name for KServe to expand.
