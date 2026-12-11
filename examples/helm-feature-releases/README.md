# Helm feature packaging experiment

This experiment tests how Helm packages several components as one feature and what happens when two features use the same subchart. The component charts render one ConfigMap each. The shared base can also render an empty ClusterRole to test cluster-scoped ownership. [PR #9](https://github.com/red-hat-data-services/rhai-install/pull/9)

**Main finding.** A parent chart gives its subcharts one Helm release and revision history. Separate feature releases conflict if both render the same base object. Installing the base once as a standalone release lets both features coexist while keeping its revision and resources intact.

## Run

You need `make`, Bash, Helm 4, `kubectl`, `jq`, Kind, and a running Podman runtime. If the Kind node and OCI registry images are absent locally, Podman pulls them on the first run. Run the Make target from the repository root.

```bash
make helm-feature-releases
```

`make run` in this directory runs the same experiment. Both commands start Kind and the loopback-only OCI registry when needed. Later runs reuse them. The runner removes its test namespaces after each run. The cluster, registry, and published charts remain available until `make down`.

| Target in this directory | What it does |
| --- | --- |
| `make up` | Start or reuse Kind and the registry. |
| `make cluster` | Start or reuse just Kind. |
| `make registry` | Start or reuse just the local OCI registry. |
| `make publish` | Publish all seven charts to OCI and print their digest references. This only requires the registry. |
| `make run` | Publish the fixtures and run the Helm checks on the reusable lab. |
| `make status` | Show the kubeconfig and context for Kind and the live OCI repository address. |
| `make down` | Remove this lab's Kind cluster and registry. |
| `make run-once` | Use a separate disposable lab and remove it when finished. From the repository root, use `make helm-feature-releases-once`. |

Run an individual experiment from this directory or the repository root. Each target uses a fresh namespace in the reusable lab.

| Target | Experiment |
| --- | --- |
| `make run/single` | Install one component chart as a Helm release. |
| `make run/feature` | Install one feature with three subcharts and update one subchart. |
| `make run/feature-same-base` | Install two feature releases that render the same base object. |
| `make run/feature-combined` | Install two features in one release and disable them in sequence. |
| `make run/feature-scoped-base` | Give each feature release its own copy of the base. |
| `make run/feature-cross-namespace` | Compare namespaced and cluster-scoped resources across releases. |
| `make run/feature-standalone-base` | Install the base separately and reuse it across both features. |
| `make run/base-repeat-upgrade` | Repeat `helm upgrade --install` with the same base digest and values. |

### Render the combined chart

Run this from the repository root or this directory to see the raw `helm template` YAML. It publishes the OCI fixtures using the local registry without starting Kind. [Helm template reference](https://helm.sh/docs/helm/helm_template/)

```bash
make --no-print-directory -s template/feature-combined
```

From this directory, pass Helm flags directly to the script to preview a different configuration.

```bash
bash scripts/template.sh .lab --is-upgrade --set feature-serving.enabled=false
```

`make run/feature-combined` compares the exact rendered resource names with the live ConfigMaps in Kind after each operation. It verifies the Helm release Secret separately.

- **Both features enabled.** Helm renders five ConfigMap documents. Kind has four live ConfigMaps.
  - `pipelines-controller`, `serving-controller`, and `serving-gateway` each appear once in the YAML and once in Kind.
  - `shared-base` appears twice in the YAML and once in Kind.
- **Only pipelines enabled.** The YAML and Kind both contain `pipelines-controller` and `shared-base`.
- **Both features disabled.** Helm renders zero ConfigMaps, and Kind has zero ConfigMaps from the release.

Helm creates `sh.helm.release.v1.combined.v1` on install to store release metadata. The live comparison excludes the `kube-root-ca.crt` ConfigMap that Kubernetes supplies to the namespace.

### Read the run log

A successful run exits with status zero and prints `All Helm release checks passed.` The full suite includes three intentional Helm `INSTALLATION FAILED` messages. The runner checks that each failure is the expected ownership conflict before continuing.

To save the full log in your temporary directory while preserving the Make exit status, run this from the repository root.

```bash
bash -o pipefail -c 'make helm-feature-releases 2>&1 | tee "${TMPDIR:-/tmp}/helm-feature-releases.log"'
```

To run against an existing disposable cluster and local HTTP OCI registry, run this from this directory. The script creates and removes its own test namespaces and uses an isolated Helm cache.

```bash
bash scripts/run.sh 127.0.0.1:5000 /path/to/kubeconfig kind-helm-lab
```

## Experiment setup

The Makefile delegates to the scripts in `scripts/`, which store the lab's kubeconfig and registry container ID in `.lab/`. From this directory, `bash scripts/registry.sh up` starts just the registry and `bash scripts/registry.sh status` displays its address. Use `bash scripts/registry.sh down` to remove it independently of Kind.

`scripts/publish.sh` pushes the four component charts, runs `helm dependency update` against the OCI `repository` entries in each parent `Chart.yaml`, and publishes the three parent packages with those dependencies bundled. `scripts/run.sh` installs the published packages by digest. The fixtures render ConfigMaps and an optional empty ClusterRole.

The runner checks release revisions, release ownership annotations, and the Kubernetes UID and `resourceVersion` of the base. The UID identifies the live object. The resource version lets the experiment detect a write to that object even if the UID stays the same.

| Chart | OCI chart dependencies |
| --- | --- |
| `feature-serving` | `shared-base`, `serving-controller`, `serving-gateway` |
| `feature-pipelines` | `shared-base`, `pipelines-controller` |
| `features-together` | `feature-serving`, `feature-pipelines` |

To inspect or distribute a chart within the lab, copy an `oci://…@sha256:…` reference from `make publish` and pass it to `helm pull --plain-http`. For example, with the registry on port `5000`, this pulls the tagged bundle with its subcharts included.

```bash
helm pull oci://127.0.0.1:5000/helm-feature-releases/features-together --version 0.1.0 --plain-http
```

## Observed results

All 59 checks passed on Helm `v4.3.3` with its default server-side apply behavior and Kind Kubernetes `v1.37.0`.

| Setup | Result |
| --- | --- |
| Install one component chart | Helm created a release at revision 1. The release owned the base ConfigMap and removed it on uninstall. |
| Install serving with three subcharts | Helm created one release Secret, `sh.helm.release.v1.serving.v1`. The `serving` release owned all three ConfigMaps. Changing the gateway value advanced the parent to revision 2 and updated the gateway in place. The controller kept its UID and `resourceVersion`. |
| Install serving and pipelines with the same base name in one namespace | Pipelines failed the Helm ownership check on `shared-base`. The base kept its UID, `resourceVersion`, and serving owner. The pipelines release and its ConfigMap were absent. |
| Install both features through `features-together` | Helm stored two `shared-base` manifests, one from each dependency path, in the same release. Both targeted one live ConfigMap owned by `combined`. Disabling serving removed its components and kept the base UID and `resourceVersion`. Disabling pipelines as well removed the base. |
| Give each embedded base a release-scoped name | Both installs succeeded and produced distinct base objects with different owners. Uninstalling serving removed its base, controller, and gateway. The pipelines base survived. |
| Use the same base chart in two namespaces | The namespaced ConfigMaps coexisted as distinct objects. Rendering the same cluster-scoped ClusterRole in both releases still caused an ownership conflict. |
| Install the base separately and set `shared-base.enabled=false` for both features | Both features installed while the base kept revision 1, its UID, and `resourceVersion`. It survived uninstalling both consumers. Leaving the dependency enabled still caused an ownership conflict with the standalone base. |
| Repeat `helm upgrade --install` for the standalone base with the identical OCI digest and values | The base release advanced to revision 2. Its ConfigMap kept the same UID. |

The combined case supplied the same base chart and values through both features. The two `# Source:` paths from `helm get manifest combined` show that Helm rendered each dependency path. The ConfigMap name, namespace, and ownership annotation explain why both paths targeted a single Kubernetes object. Disabling features advanced the combined release revision.

For PR #9, a coordination chart puts its subcharts on one release timeline. A base shared across feature releases needs one lifecycle owner and a plan that omits its resources from the consumers' releases. The installer can skip base operations when the resolved base is unchanged. It can use the remaining consumers and the retention policy to decide when removal is appropriate. [Helm chart dependency documentation](https://helm.sh/docs/topics/charts/#operational-aspects-of-using-dependencies)
