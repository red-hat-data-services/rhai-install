"""Ask about proposed resource verbs. Never create, update or delete those resources."""

import argparse
import json
from pathlib import Path
import re
import subprocess
import sys


def requests(inventory):
    resources = {("namespaces", "")}
    for stage in inventory["stages"]:
        for obj in stage["resources"]:
            group = obj["group"]
            kind = obj["kind"]
            ns = obj["namespace"]
            if not re.fullmatch("[A-Za-z]+", kind) or not re.fullmatch("[a-z0-9.-]*", group + ns):
                raise ValueError("invalid inventory entry")
            # Every supported kind in this CPU composition has a regular plural.
            resources.add((kind.lower() + "s" + ("." + group if group else ""), ns))
    for resource, ns in sorted(resources):
        for verb in ("get", "create", "patch"):
            yield verb, resource, ns


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("inventory", type=Path)
    parser.add_argument("--context", required=True)
    args = parser.parse_args()
    if not args.context.strip():
        parser.error("choose a kubeconfig context")
    checks = []
    for verb, resource, ns in requests(json.loads(args.inventory.read_text())):
        cmd = ["oc", "--context", args.context, "--request-timeout=10s", "auth", "can-i",
               verb, resource]
        if ns:
            cmd.extend(["--namespace", ns])
        else:
            cmd.append("--all-namespaces")
        try:
            result = subprocess.run(cmd, capture_output=True, text=True, timeout=20)
        except subprocess.TimeoutExpired:
            checks.append(dict(verb=verb, resource=resource, namespace=ns, state="unverified"))
            continue
        answer = result.stdout.strip()
        # Discovery warnings include APIs missing until the CRD stage.
        state = "unverified"
        if answer == "no":
            state = "denied"
        elif result.returncode == 0 and answer == "yes" and not result.stderr.strip():
            state = "allowed"
        checks.append(dict(verb=verb, resource=resource, namespace=ns, state=state))
    print(json.dumps(dict(context=args.context, executable=False, checks=checks), indent=2))
    return int(any(c["state"] != "allowed" for c in checks))


if __name__ == "__main__":
    sys.exit(main())
