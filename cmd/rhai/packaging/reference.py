"""Prepare the isolated OpenShift CPU reference experiment. No cluster access."""

import argparse
import json
import shutil
from pathlib import Path
import tempfile

import render

MODELS = "rhai-models"
DOMAIN = MODELS + ".svc.cluster.local"
NS = render.NS


def configure(stages, images):
    # cert-manager is independently installed and remains externally owned.
    stages.pop("cert-manager")
    stages.pop("cert-manager-crds")
    gateway, = stages["inference-gateway"]
    gateway["metadata"]["annotations"] = {"networking.istio.io/service-type": "ClusterIP"}
    gateway["spec"]["gatewayClassName"] = "openshift-default"
    listener = gateway["spec"]["listeners"][0]
    listener["allowedRoutes"]["namespaces"] = {
        "from": "Selector", "selector": {"matchLabels": {"kubernetes.io/metadata.name": MODELS}}}
    listener["hostname"] = "*." + DOMAIN
    listener["tls"]["certificateRefs"] = [{"name": "inference-gateway-tls"}]
    stages["serving-issuer"].append({
        "kind": "Certificate", "apiVersion": "cert-manager.io/v1",
        "metadata": {"namespace": NS, "name": "inference-gateway"},
        "spec": {"dnsNames": [listener["hostname"]], "secretName": "inference-gateway-tls",
                 "issuerRef": {"kind": "Issuer", "name": "serving-issuer"}}})
    for obj in stages["kserve"]:
        if obj["kind"] == "ConfigMap":
            # The distro controller injects this sidecar into new predictors.
            obj["data"]["oauthProxy"] = json.dumps({
                "image": images["kube-rbac-proxy"], "memoryRequest": "64Mi",
                "memoryLimit": "128Mi", "cpuRequest": "100m", "cpuLimit": "200m"})
            ingress = json.loads(obj["data"]["ingress"])
            ingress["ingressDomain"] = DOMAIN
            obj["data"]["ingress"] = json.dumps(ingress, sort_keys=True)
    for obj in stages["serving-webhooks"]:
        for hook in obj["webhooks"]:
            hook["admissionReviewVersions"] = ["v1", "v1beta1"]
            # Never intercept other namespaces' pod creation.
            if any("pods" in rule["resources"] for rule in hook["rules"]):
                hook["namespaceSelector"] = {"matchLabels": {"kubernetes.io/metadata.name": MODELS}}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("sources", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    proposal = json.loads((render.HERE.parent / "internal/core/inference-proposal.json").read_text())
    images = {i["name"]: i["source"] for c in proposal["components"] for i in c["images"]}
    with tempfile.TemporaryDirectory() as tmp:
        work = Path(tmp)
        render.extract(args.sources, work)
        stages = render.assemble(work, "openshift", images)
        configure(stages, images)
        args.output.mkdir()
        for name in ("openshift-tls.yaml", "model-cleanup.yaml", "opt-125m.yaml"):
            shutil.copyfile(render.HERE / name, args.output / name)
        shutil.copyfile(work / render.CERT, args.output / render.CERT)
        values = {"crds": {"enabled": True}, "startupapicheck": {"enabled": False},
                  "global": {"leaderElection": {"namespace": "cert-manager"}}}
        for role, sha in render.JETSTACK.items():
            target = values if role == "controller" else values.setdefault(role, {})
            target["image"] = {"digest": "sha256:" + sha}
        (args.output / "cert-values.json").write_text(json.dumps(values, sort_keys=True))
        for name, objects in stages.items():
            raw = "\n---\n".join(json.dumps(obj, sort_keys=True, indent=2) for obj in objects)
            render.require("example.invalid" not in raw and "example-external" not in raw, name)
            (args.output / (name + ".yaml")).write_text(raw + "\n")
            if name not in ("serving-crds", "serving-webhooks"):
                render.package(args.output, name, NS, objects, render.TARGETS["openshift"], reference=True)


if __name__ == "__main__":
    main()
