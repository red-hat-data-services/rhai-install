"""Check repeatability, offline CLI inventory coverage and negative cases."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

import yaml


def check(directory, binary, target, context):
    env = dict(os.environ, KUBECONFIG=str(directory / "absent"),
               RHAI_MOCK_STATE=str(directory / "state.json"))
    result = subprocess.run([binary, "--demo", "install", "--context", context,
                             "--product", "rhai-inference", "--dry-run", "--format", "json"],
                            capture_output=True, env=env)
    review = json.loads(result.stdout)
    if result.returncode != 1 or review["preview"]["executable"] or result.stderr:
        raise ValueError("expected non-executable offline review")
    expected = {(r["kind"], r["scope"]) for step in review["preview"]["steps"]
                for r in step.get("expectedResources", [])}
    inventory = json.loads((directory / target / "inventory.json").read_text())
    actual = {(r["kind"], "namespace" if r["namespace"] else "cluster")
              for stage in inventory["stages"] for r in stage["resources"]}
    # The two namespace prerequisites precede all chart installations.
    if expected != actual | {("Namespace", "cluster")}:
        raise ValueError(f"resource scope mismatch for {context}: {expected ^ actual}")
    pins = {im["source"] for step in review["preview"]["steps"] for im in step.get("sourceImages", [])}
    if not pins.issubset(inventory["images"]):
        raise ValueError("missing source images")
    if target == "kind" and any(name in actual for name in
                                [("Gateway", "namespace"), ("Issuer", "namespace")]):
        raise ValueError("unexpected shared dependency creation")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("sources", type=Path)
    parser.add_argument("binary", type=Path)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as temp:
        root = Path(temp)
        a, b = root / "first", root / "second"
        for path in (a, b):
            subprocess.run([sys.executable, Path(__file__).with_name("render.py"),
                            args.sources, path], check=True)
            subprocess.run([sys.executable, "-B", Path(__file__).with_name("reference.py"),
                            args.sources, path / "reference"], check=True)
        reference = a / "reference"
        for line in (Path(__file__).resolve().parents[1] / "internal/reference/pins.txt").read_text().splitlines():
            digest, name = line.split()
            if hashlib.sha256((reference / name).read_bytes()).hexdigest() != digest:
                raise ValueError(f"reference input differs from CLI pin: {name}")
        gateway = json.loads((reference / "inference-gateway.yaml").read_text())
        listener, = gateway["spec"]["listeners"]
        models = {"kubernetes.io/metadata.name": "rhai-models"}
        if (gateway["metadata"]["annotations"]["networking.istio.io/service-type"] != "ClusterIP"
                or listener["protocol"] != "HTTPS"
                or listener["allowedRoutes"]["namespaces"] != {
                    "from": "Selector", "selector": {"matchLabels": models}}):
            raise ValueError("reference gateway is not private")
        hooks = yaml.safe_load_all((reference / "serving-webhooks.yaml").read_text())
        pod_hooks = [h for obj in hooks for h in obj["webhooks"]
                     if any("pods" in rule["resources"] for rule in h["rules"])]
        if not pod_hooks or any(h["namespaceSelector"]["matchLabels"] != models for h in pod_hooks):
            raise ValueError("unexpected pod admission scope")
        files = {p.relative_to(a) for p in a.rglob("*") if p.is_file()}
        if files != {p.relative_to(b) for p in b.rglob("*") if p.is_file()} or any(
                (a / name).read_bytes() != (b / name).read_bytes() for name in files):
            raise ValueError("non-deterministic packages")
        check(a, args.binary.resolve(), "openshift", "demo-ocp")
        check(a, args.binary.resolve(), "kind", "demo-kind")
        chart = next((a / "kind").glob("kserve-*.tgz"))
        for extra in (["--set", "unknown=true"], ["--namespace", "other"]):
            proc = subprocess.run(["helm", "template", "kserve", chart, "-n", "rhai-inference",
                                   *extra], capture_output=True)
            if proc.returncode == 0:
                raise ValueError(f"accepted invalid override: {extra}")
        print("Repeatable packages, CLI coverage and override rejection passed")


if __name__ == "__main__":
    main()
