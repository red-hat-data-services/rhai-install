"""Build review-only CPU chart packages from the locked sources, without a cluster."""

import argparse
import gzip
import hashlib
import io
import json
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile

import yaml

HERE = Path(__file__).resolve().parent
NS = "rhai-inference"
RUNTIME = "csr-kserve-vllm-cpu-x86"
SOURCE = "f4d172447ecc578535743eab64bb582ff0fae6de"
TREE = "ac2576baba2d1fc4112376bd08df92422ef6d8061d0e2458fb080c54291f30a2"
CERT = "cert-manager-v1.21.4.tgz"
CERT_SHA = "5c5c7bc9ef81192ea5b4e3f32cf5d1524557d39c26b86ef4f3ebd96429750ae2"
# Published multi-architecture manifest lists for the sample provider.
JETSTACK = {
    "controller": "797e6681925f16de9db1661c1aa59404ee47588e0a0a2ab2223a5747bc81a287",
    "webhook": "28d1af89de94754473c10924624a9089cf6eaaf5881e119ec2ea89a53ce71924",
    "cainjector": "453ca3e493397081a3331ae22109eda02c37cda0f6798d6117c2645f3127f520",
    "acmesolver": "f057492e8473fdb09018bd534fa293dfe554356a90a0e753b3bdd3b680a7c3fa",
}
WEBHOOKS = {"ValidatingWebhookConfiguration", "MutatingWebhookConfiguration"}
TARGETS = {"openshift": "1.35.11", "kind": "1.36.1"}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(data):
    return "sha256:" + hashlib.sha256(data).hexdigest()


def extract(source, dest):
    # Only import these two chart trees and the CPU runtime. Check the tree
    # instead of GitHub's gzip wrapper, which can change between downloads.
    h = hashlib.sha256()
    with tarfile.open(source / "source.tar.gz") as archive:
        for member in sorted(archive, key=lambda m: m.name):
            path = member.name.partition("/")[2]
            runtime = path.endswith(f"/{RUNTIME}.yaml")
            if not member.isfile() or not (runtime or path.startswith(
                    ("charts/kserve-resources/", "charts/kserve-crd/"))):
                continue
            require(".." not in Path(path).parts, "invalid source path")
            data = archive.extractfile(member).read()
            h.update(path.encode() + b"\0" + hashlib.sha256(data).digest())
            target = dest / ("runtime.yaml" if runtime else path)
            target.parent.mkdir(parents=True, exist_ok=True)
            with target.open("xb") as f:
                f.write(data)
    require(h.hexdigest() == TREE, "KServe source tree mismatch")
    cert = (source / CERT).read_bytes()
    require(hashlib.sha256(cert).hexdigest() == CERT_SHA, "provider archive mismatch")
    (dest / CERT).write_bytes(cert)


def helm(*args):
    proc = subprocess.run(["helm", *args], text=True, capture_output=True)
    require(proc.returncode == 0, proc.stderr + proc.stdout)
    return proc.stdout


def render(chart, name, namespace, version, *options):
    raw = helm("template", name, str(chart), "--namespace", namespace,
               "--kube-version", version, *options)
    return [obj for obj in yaml.safe_load_all(raw) if obj]


def provider(work, version):
    docs = render(work / CERT, "cert-manager", "cert-manager", version,
                  "--set", "crds.enabled=true,startupapicheck.enabled=false")
    raw = json.dumps(docs)
    for role, sha in JETSTACK.items():
        repo = "quay.io/jetstack/cert-manager-" + role
        require(repo + ":v1.21.4" in raw, "missing provider image " + role)
        raw = raw.replace(repo + ":v1.21.4", repo + "@sha256:" + sha)
    return json.loads(raw)


def controller(work, version, gateway, scheme, images):
    values = {"kserve": {"controller": {"deploymentMode": "Standard", "gateway": {
        "urlScheme": scheme, "domain": "example.invalid",
        "ingressGateway": {"enableGatewayApi": True, "kserveGateway": gateway}
    }}}}
    config = work / "controller.json"
    config.write_text(json.dumps(values))
    for obj in render(work / "charts/kserve-resources", "kserve", NS, version, "-f", str(config)):
        kind = obj["kind"]
        if kind == "Issuer" or kind == "Secret":
            # The binding supplies the issuer. cert-manager owns the TLS Secret.
            continue
        if kind == "Certificate":
            obj["spec"]["issuerRef"] = {"name": "serving-issuer", "kind": "Issuer"}
        if kind == "ConfigMap":
            data = obj["data"]
            for key in ("_example", "explainers", "router", "localModel", "kernelcache"):
                data.pop(key, None)
            for key in ("agent", "batcher", "logger", "storageInitializer"):
                value = json.loads(data[key])
                value["image"] = images["storage-initializer" if key == "storageInitializer" else "kserve-agent"]
                data[key] = json.dumps(value, sort_keys=True)
            ingress = json.loads(data["ingress"])
            require(ingress["enableGatewayApi"] and ingress["kserveIngressGateway"] == gateway
                    and ingress["urlScheme"] == scheme, "unexpected endpoint")
            require(json.loads(data["deploy"])["defaultDeploymentMode"] == "Standard"
                    and not json.loads(data["service"])["serviceClusterIPNone"], "unexpected serving mode")
        if kind == "Deployment":
            for container in obj["spec"]["template"]["spec"]["containers"]:
                name = container["name"]
                container["image"] = images["kserve-controller" if name == "manager" else name]
        if kind == "ClusterStorageContainer":
            obj["spec"]["container"]["image"] = images["storage-initializer"]
        yield obj


def assemble(work, target, images):
    version = TARGETS[target]
    managed = target == "openshift"
    stages = {}
    if managed:
        cm = provider(work, version)
        stages["cert-manager-crds"] = [x for x in cm if x["kind"] == "CustomResourceDefinition"]
        stages["cert-manager"] = [x for x in cm if x["kind"] != "CustomResourceDefinition"]
    stages["serving-crds"] = render(work / "charts/kserve-crd", "serving-crds", NS, version)
    gateway = "external/gateway"
    if managed:
        # Compile only the issuer and endpoint wiring. Controller and runtime
        # resources always come from the pinned source, never the fake client.
        wiring = work / "wiring"
        (wiring / "templates").mkdir(parents=True)
        (wiring / "Chart.yaml").write_text("apiVersion: v2\nname: wiring\nversion: 0.1.0\n")
        for name in ("serving-issuer", "inference-gateway"):
            template = HERE.parent / "internal/rehearsal/templates" / (name + ".yaml")
            (wiring / "templates/resource.yaml").write_bytes(template.read_bytes())
            stages[name] = render(wiring, name, NS, version, "--set", "class=example-external")
        listener = stages["inference-gateway"][0]["spec"]["listeners"][0]
        listener["hostname"] = "*.example.invalid"
        gateway = NS + "/inference-gateway"
    docs = list(controller(work, version, gateway, "https" if managed else "http", images))
    stages["kserve"] = [x for x in docs if x["kind"] not in WEBHOOKS]
    stages["serving-webhooks"] = [x for x in docs if x["kind"] in WEBHOOKS]
    runtime = yaml.safe_load((work / "runtime.yaml").read_text())
    runtime["metadata"] = {"name": RUNTIME}
    container = runtime["spec"]["containers"][0]
    container["image"] = images["vllm-cpu"]
    container["resources"] = {"requests": {"cpu": "2", "memory": "4Gi"},
                              "limits": {"cpu": "2", "memory": "7Gi"}}
    stages["serving-runtimes"] = [runtime]
    return stages


def package(directory, name, namespace, docs, version, *, reference=False):
    # These are fixed review inputs. Preserve literal KServe Go templates.
    meta = {"apiVersion": "v2", "version": "0.1.0-poc", "name": name,
            "description": "Offline review only, unqualified CPU proposal"}
    if reference:
        meta["description"] = "OpenShift CPU reference experiment, unqualified"
    schema = {"type": "object", "properties": {}, "additionalProperties": False}
    files = {"Chart.yaml": json.dumps(meta), "values.yaml": "{}",
             "values.schema.json": json.dumps(schema)}
    guard = ('{{ if or (ne .Release.Name "' + name + '") (ne .Release.Namespace "' +
             namespace + '") }}{{ fail "unexpected target" }}{{ end }}\n')
    for i, doc in enumerate(docs):
        files[f"objects/{i}.json"] = json.dumps(doc, sort_keys=True)
        files[f"templates/{i}.yaml"] = guard + '{{ .Files.Get "objects/' + str(i) + '.json" }}\n'
    path = directory / (name + "-0.1.0-poc.tgz")
    with path.open("xb") as f, gzip.GzipFile(filename="", fileobj=f, mode="wb", mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w") as tar:
            for member, text in sorted(files.items()):
                data = text.encode()
                info = tarfile.TarInfo(name + "/" + member)
                info.size = len(data)
                tar.addfile(info, io.BytesIO(data))
    helm("lint", "--strict", "--namespace", namespace, str(path))
    result = render(path, name, namespace, version)
    require(sorted(json.dumps(x, sort_keys=True) for x in docs) ==
            sorted(json.dumps(x, sort_keys=True) for x in result), "round trip failed: " + name)
    return path


def build(work, output, target, images):
    directory = output / target
    directory.mkdir()
    inventory = {"executable": False, "target": target, "kubeVersion": TARGETS[target],
                 "source": SOURCE, "helm": helm("version", "--short").strip(), "stages": []}
    seen = set()
    for name, docs in assemble(work, target, images).items():
        require(docs, "empty stage: " + name)
        namespace = "cert-manager" if name.startswith("cert-manager") else NS
        stage = {"name": name, "namespace": namespace, "resources": []}
        for obj in docs:
            meta = obj["metadata"]
            group = obj["apiVersion"].rpartition("/")[0]
            key = (group, obj["kind"], meta.get("namespace", ""), meta["name"])
            require(key not in seen, "duplicate ownership: " + str(key))
            seen.add(key)
            require(obj["kind"] not in {"Subscription", "GatewayClass", "Secret"}, "unexpected provider takeover")
            require((obj["kind"] == "CustomResourceDefinition") == name.endswith("-crds"), "CRD in release")
            stage["resources"].append(dict(zip(("group", "kind", "namespace", "name"), key)))
        raw = "\n---\n".join(json.dumps(x, indent=2, sort_keys=True) for x in docs) + "\n"
        stage["manifestDigest"] = digest(raw.encode())
        (directory / (name + ".yaml")).write_text(raw)
        if not name.endswith("-crds") and name != "serving-webhooks":
            path = package(directory, name, namespace, docs, TARGETS[target])
            stage.update(chart=path.name, chartDigest=digest(path.read_bytes()))
        inventory["stages"].append(stage)
    rendered = "".join(p.read_text() for p in sorted(directory.glob("*.yaml")))
    pins = list(images.values())
    if target == "openshift":
        pins += ["quay.io/jetstack/cert-manager-" + role + "@sha256:" + sha for role, sha in JETSTACK.items()]
    for pin in pins:
        require(re.fullmatch(r"[^ ]+@sha256:[a-f0-9]{64}", pin) and pin in rendered, "missing pin: " + pin)
    # Includes arguments and late pulls encoded inside ConfigMap JSON.
    actual = set(re.findall(r'[\w.-]+(?:/[\w.-]+)+(?:@sha256:[a-f0-9]+|:[\w.-]+)', rendered))
    require(actual == set(pins), "unexpected image references: " + str(actual ^ set(pins)))
    inventory["images"] = sorted(pins)
    (directory / "inventory.json").write_text(json.dumps(inventory, indent=2) + "\n")
    print(target, len(seen), "resources,", len(pins), "image pins, review only")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("sources", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    require(helm("version", "--short").startswith("v4."), "use Helm 4")
    proposal = json.loads((HERE.parent / "internal/core/inference-proposal.json").read_text())
    images = {i["name"]: i["source"] for c in proposal["components"] for i in c["images"]}
    with tempfile.TemporaryDirectory() as tmp:
        work = Path(tmp)
        extract(args.sources, work)
        args.output.mkdir()
        for target in TARGETS:
            build(work, args.output, target, images)


if __name__ == "__main__":
    main()
