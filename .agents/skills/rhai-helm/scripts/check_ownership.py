"""Exercise the checked-in Helm ownership fixtures without a cluster or OCI registry."""

from collections import Counter
from pathlib import Path
import shutil
import subprocess
import tempfile

import yaml

CHARTS = Path(__file__).resolve().parents[4] / "examples/helm-feature-releases/charts"


def stage_charts(destination):
    """Stage local dependencies in order, leaving the source charts untouched."""
    available = {
        "shared-base",
        "serving-controller",
        "serving-gateway",
        "pipelines-controller",
    }
    for name in ("feature-serving", "feature-pipelines", "features-together"):
        chart = destination / name
        metadata = yaml.safe_load((chart / "Chart.yaml").read_text())
        for dependency in metadata["dependencies"]:
            child = dependency["name"]
            if child not in available:
                raise ValueError(f"Unexpected chart dependency {child!r}")
            source = destination / child
            version = yaml.safe_load((source / "Chart.yaml").read_text())["version"]
            if version != dependency["version"]:
                raise ValueError(
                    f"{name} requires {child} {dependency['version']}, found {version}"
                )
            shutil.copytree(source, chart / "charts" / child)
        available.add(name)


def render(charts, name, namespace="demo", *settings):
    command = ["helm", "template", name, str(charts / name), "--namespace", namespace]
    for setting in settings:
        command.extend(["--set", setting])
    output = subprocess.check_output(command, text=True)
    objects = Counter()
    for obj in yaml.safe_load_all(output):
        if obj is None:
            continue
        kind = obj["kind"]
        metadata = obj["metadata"]
        if kind == "ConfigMap":
            scope = metadata.get("namespace", namespace)
        elif kind == "ClusterRole":
            scope = "<cluster>"
        else:
            raise ValueError(
                f"Unexpected fixture kind {kind}. Check its scope before comparing."
            )
        group = obj["apiVersion"].rpartition("/")[0] or "core"
        objects[group, kind, scope, metadata["name"]] += 1
    return objects


def check(label, objects, expected):
    if objects != expected:
        raise ValueError(f"{label}: expected {expected}, got {objects}")
    print(f"PASS  {label}")


def exercise(charts):
    for chart in sorted(charts.iterdir()):
        if (chart / "Chart.yaml").is_file():
            subprocess.run(["helm", "lint", str(chart)], check=True)

    base = Counter({("core", "ConfigMap", "demo", "shared-base"): 1})
    serving = render(charts, "feature-serving")
    pipelines = render(charts, "feature-pipelines")
    expected = Counter(
        ("core", "ConfigMap", "demo", name)
        for name in (
            "shared-base",
            "serving-controller",
            "serving-gateway",
            "pipelines-controller",
        )
    )
    check(
        "four distinct ConfigMaps across both releases", serving | pipelines, expected
    )
    check("two releases claim the same ConfigMap", serving & pipelines, base)

    combined = render(charts, "features-together")
    check(
        "combined release renders both dependency paths", combined, serving + pipelines
    )
    check(
        "combined release has one duplicate", combined - Counter(combined.keys()), base
    )
    partial = render(
        charts, "features-together", "demo", "feature-serving.enabled=false"
    )
    check("disabling serving retains the pipelines base", partial, pipelines)

    role = "shared-base.clusterRoleName=demo-role"
    first = render(charts, "feature-serving", "first", role)
    second = render(charts, "feature-pipelines", "second", role)
    check(
        "only the ClusterRole collides across namespaces",
        first & second,
        Counter(
            {("rbac.authorization.k8s.io", "ClusterRole", "<cluster>", "demo-role"): 1}
        ),
    )

    standalone = render(charts, "shared-base")
    check("standalone release owns the base", standalone, base)
    for chart, expected in (
        ("feature-serving", serving),
        ("feature-pipelines", pipelines),
    ):
        consumer = render(charts, chart, "demo", "shared-base.enabled=false")
        check(f"{chart} omits only the shared base", consumer + standalone, expected)


def main():
    with tempfile.TemporaryDirectory() as temporary:
        charts = Path(temporary) / "charts"
        shutil.copytree(
            CHARTS, charts, ignore=shutil.ignore_patterns("charts", "*.tgz")
        )
        stage_charts(charts)
        exercise(charts)


if __name__ == "__main__":
    main()
