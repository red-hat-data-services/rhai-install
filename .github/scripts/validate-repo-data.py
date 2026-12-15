"""Validate the dependency inventory and repository skills."""

import json
from pathlib import Path

import yaml


def require(condition, location, message):
    if not condition:
        raise ValueError(f"{location}: {message}")


def nonempty_text(value):
    return isinstance(value, str) and bool(value.strip())


def validate_dependencies(group, location, platform_names=None, *, require_requirement=True):
    require(isinstance(group, dict), location, "expected a mapping")
    dependencies = group.get("dependencies")
    require(isinstance(dependencies, list), location, "dependencies must be a list")
    names = set()
    for index, dependency in enumerate(dependencies):
        entry = f"{location}.dependencies[{index}]"
        require(isinstance(dependency, dict), entry, "expected a mapping")
        name = dependency.get("name")
        require(nonempty_text(name), entry, "expected a dependency name")
        entry = f"{entry} ({name})"
        require(name not in names, entry, "duplicate dependency")
        require(name > max(names, default=""), entry, "dependencies must be lexically ordered by name")
        names.add(name)

        if platform_names is None or "refs" in dependency or "provides" in dependency:
            # Platform and accelerator entries are definitions, as are inline
            # component dependencies. Entries without refs and provides refer to platform definitions.
            require(
                platform_names is None or name not in platform_names,
                entry,
                "use the existing platform definition instead of an inline definition",
            )
            refs = dependency.get("refs")
            require(isinstance(refs, dict) and refs, entry, "expected install refs")
            for mechanism, ref in refs.items():
                require(
                    isinstance(ref, dict)
                    and all(
                        key in ref and (ref[key] is None or nonempty_text(ref[key]))
                        for key in ("id", "version")
                    ),
                    f"{entry}.refs.{mechanism}",
                    "id and version must each be a string or null",
                )
            provides = dependency.get("provides")
            require(
                isinstance(provides, list) and all(map(nonempty_text, provides)),
                entry,
                "provides must be a list of API names",
            )
            require(
                provides == sorted(provides),
                f"{entry}.provides",
                "provides must be a lexically ordered list of API names",
            )
        else:
            require(name in platform_names, entry, "undefined platform dependency")

        requirement = dependency.get("requirement")
        if require_requirement or "requirement" in dependency:
            require(
                requirement in ("required", "conditional", "optional"),
                entry,
                "requirement must be required, conditional, or optional",
            )
        if requirement == "conditional":
            require(nonempty_text(dependency.get("when")), entry, "conditional dependency needs when")
    return names


COVERAGE_STATES = ("complete", "partial", "unknown")
WEBHOOK_TYPES = ("mutating", "validating", "conversion")


def api_name(value):
    return isinstance(value, str) and bool(value.strip())


def api_list(value, entry):
    require(isinstance(value, list) and all(map(api_name, value)), entry, "expected a list of API names")
    require(value == sorted(value), entry, "expected a sorted, unique list of API names (duplicates are never merged)")


def webhook_sort_key(webhook):
    return (
        webhook["type"],
        tuple(webhook["intercepts"] or [""]),
        tuple(webhook["targets"] or [""]),
    )


def validate_modules(modules, platform, path):
    require(isinstance(modules, dict), path, "modules must be a mapping")
    for name, module in modules.items():
        location = f"{path}.modules.{name}"
        require(
            set(module) == {"dependencies", "consumes", "components", "provides", "webhooks", "images", "coverage"},
            location,
            "expected dependencies, consumes, components, provides, webhooks, images, and coverage",
        )
        validate_dependencies(module, location, platform)
        api_list(module["consumes"], f"{location}.consumes")

        components = module["components"]
        require(isinstance(components, list), f"{location}.components", "components must be a list")
        child_names = set()
        child_apis = set()
        require(
            [component["name"] for component in components]
            == sorted({component["name"] for component in components}),
            f"{location}.components",
            "component names must be sorted",
        )
        for index, component in enumerate(components):
            entry = f"{location}.components[{index}]"
            require(isinstance(component, dict), entry, "expected a mapping")
            require(
                set(component) <= {"name", "purpose", "provides", "coverage", "when"},
                entry,
                "unexpected component fields",
            )
            require(api_name(component.get("name")), entry, "expected a component name")
            entry = f"{entry} ({component['name']})"
            require(component["name"] not in child_names, entry, "duplicate component name in module")
            child_names.add(component["name"])
            if "when" in component:
                require(nonempty_text(component["when"]), entry, "component needs a condition or no when field")
            provides = component.get("provides")
            api_list(provides, f"{entry}.provides")
            child_apis.update(provides)
            coverage = component.get("coverage")
            require(
                isinstance(coverage, dict) and coverage.get("provides") in COVERAGE_STATES,
                f"{entry}.coverage",
                "expected provides coverage: complete, partial, or unknown",
            )

        api_list(module["provides"], f"{location}.provides")
        require(
            child_apis <= set(module["provides"]),
            location,
            "module provides is missing APIs provided by its components",
        )

        webhooks = module["webhooks"]
        require(isinstance(webhooks, list), f"{location}.webhooks", "webhooks must be a list")
        for index, webhook in enumerate(webhooks):
            entry = f"{location}.webhooks[{index}]"
            require(isinstance(webhook, dict), entry, "expected a mapping")
            require(
                set(webhook) == {"type", "intercepts", "targets", "description"},
                entry,
                "expected exactly type, intercepts, targets, and description",
            )
            entry = f"{entry} ({webhook['type']})"
            require(webhook["type"] in WEBHOOK_TYPES, entry, "type must be mutating, validating, or conversion")
            for field in ("intercepts", "targets"):
                value = webhook[field]
                if value is None:
                    continue
                require(isinstance(value, list) and value, entry, f"{field} must be a non-empty list or null")
                require(
                    all(isinstance(item, str) and item.strip() for item in value),
                    entry,
                    f"{field} must be a list of resource identifiers",
                )
            description = webhook["description"]
            require(
                description is None or nonempty_text(description),
                entry,
                "description must be a non-empty sentence or null",
            )
        require(
            webhooks == sorted(webhooks, key=webhook_sort_key),
            f"{location}.webhooks",
            "webhook records must be lexically ordered by (type, intercepts, targets)",
        )

        images = module["images"]
        require(
            isinstance(images, list) and all(map(nonempty_text, images)) and images == sorted(images),
            f"{location}.images",
            "images must be a sorted list of RELATED_IMAGE_* names",
        )

        coverage = module["coverage"]
        require(
            isinstance(coverage, dict)
            and set(coverage) == {"components", "provides", "webhooks", "images"}
            and all(state in COVERAGE_STATES for state in coverage.values()),
            f"{location}.coverage",
            "expected components, provides, webhooks, and images coverage states",
        )


def validate_inventory(path):
    inventory = yaml.safe_load(path.read_text(encoding="utf-8"))
    require(
        isinstance(inventory, dict) and set(inventory) == {"platform", "accelerators", "modules"},
        path,
        "expected platform, accelerators, and modules sections",
    )
    platform = validate_dependencies(
        inventory["platform"], f"{path}.platform", require_requirement=False
    )
    validate_dependencies(inventory["accelerators"], f"{path}.accelerators")
    validate_modules(inventory["modules"], platform, f"{path}")


def validate_openshell_cases(path):
    fixture = yaml.safe_load(path.read_text(encoding="utf-8"))
    require(
        isinstance(fixture, dict)
        and set(fixture) == {"schemaVersion", "commonTarget", "cases"},
        path,
        "expected schemaVersion, commonTarget, and cases",
    )
    require(
        fixture["schemaVersion"] == "openshell-agent-sandboxing-v1",
        path,
        "unsupported schemaVersion",
    )

    target = fixture["commonTarget"]
    require(isinstance(target, dict), f"{path}.commonTarget", "expected a mapping")
    require(
        set(target)
        == {
            "productVersion",
            "featureBundle",
            "supportLevel",
            "openshellVersion",
            "agentSandbox",
            "runtimeCompanion",
            "authorization",
        },
        f"{path}.commonTarget",
        "unexpected target fields",
    )
    require(
        target["featureBundle"] == "agent-sandboxing",
        f"{path}.commonTarget.featureBundle",
        "expected agent-sandboxing",
    )
    require(
        target["supportLevel"] == "general-availability",
        f"{path}.commonTarget.supportLevel",
        "expected general-availability",
    )
    sandbox_target = target["agentSandbox"]
    require(
        isinstance(sandbox_target, dict)
        and set(sandbox_target)
        == {"requiredAPI", "requiredSupportLevel", "qualifiedVersion"},
        f"{path}.commonTarget.agentSandbox",
        "unexpected Agent Sandbox target fields",
    )
    companion_target = target["runtimeCompanion"]
    require(
        isinstance(companion_target, dict)
        and set(companion_target)
        == {
            "version",
            "statusResource",
            "serviceAccountScope",
            "clusterRoleBindingRequired",
            "clusterScopedWrites",
            "permittedWrites",
            "forbiddenWrites",
        },
        f"{path}.commonTarget.runtimeCompanion",
        "unexpected runtime-companion target fields",
    )
    require(
        companion_target["statusResource"] == "FeatureBundle/agent-sandboxing",
        f"{path}.commonTarget.runtimeCompanion.statusResource",
        "expected the agent-sandboxing FeatureBundle status resource",
    )
    require(
        companion_target["serviceAccountScope"] == "namespaced"
        and companion_target["clusterRoleBindingRequired"] is False
        and companion_target["clusterScopedWrites"] == [],
        f"{path}.commonTarget.runtimeCompanion",
        "the companion must use namespaced RBAC with no cluster-scoped writes",
    )
    permitted_writes = companion_target["permittedWrites"]
    require(
        isinstance(permitted_writes, list)
        and set(permitted_writes)
        == {"feature-bundle-status", "declared-bundle-owned-integration"},
        f"{path}.commonTarget.runtimeCompanion.permittedWrites",
        "unexpected companion write authority",
    )
    forbidden_writes = companion_target["forbiddenWrites"]
    require(
        isinstance(forbidden_writes, list)
        and set(forbidden_writes)
        == {"component-lifecycle", "dependency-provider-lifecycle"},
        f"{path}.commonTarget.runtimeCompanion.forbiddenWrites",
        "expected component and dependency lifecycle writes to be forbidden",
    )

    authorization = target["authorization"]
    require(
        isinstance(authorization, dict)
        and set(authorization)
        == {
            "publishedRole",
            "decision",
            "roleNameMatching",
            "permissionsDerivedFromPlan",
            "providerProvisioning",
        },
        f"{path}.commonTarget.authorization",
        "unexpected authorization fields",
    )
    require(
        authorization["publishedRole"] == "rhai-agent-sandboxing-admin"
        and authorization["decision"] == "subject-access-review"
        and authorization["roleNameMatching"] is False
        and authorization["permissionsDerivedFromPlan"] is True,
        f"{path}.commonTarget.authorization",
        "authorization must derive permission checks from the plan without role-name matching",
    )
    provisioning = authorization["providerProvisioning"]
    require(
        isinstance(provisioning, dict)
        and provisioning
        == {
            "package": "agent-sandbox-operator",
            "preflightPermission": "create:subscriptions.operators.coreos.com",
            "onDenied": "wait-for-external-provider",
        },
        f"{path}.commonTarget.authorization.providerProvisioning",
        "provider provisioning must preflight Subscription creation",
    )

    cases = fixture["cases"]
    require(isinstance(cases, list) and cases, f"{path}.cases", "expected case entries")
    ids = set()
    for index, case in enumerate(cases):
        location = f"{path}.cases[{index}]"
        require(
            isinstance(case, dict) and set(case) == {"id", "input", "expected"},
            location,
            "expected id, input, and expected",
        )
        case_id = case["id"]
        require(nonempty_text(case_id), location, "expected a case ID")
        require(case_id not in ids, location, f"duplicate case ID {case_id}")
        ids.add(case_id)
        require(isinstance(case["input"], dict), f"{location}.input", "expected a mapping")

        expected = case["expected"]
        require(isinstance(expected, dict), f"{location}.expected", "expected a mapping")
        result = expected.get("result")
        require(
            result in {"ready", "blocked", "waiting"},
            f"{location}.expected.result",
            "invalid result",
        )
        required_fields = {
            "result",
            "featureBundle",
            "openshell",
            "runtimeCompanion",
            "agentSandbox",
            "writesAllowed",
        }
        if result in {"blocked", "waiting"}:
            required_fields.add("reason")
        if result == "waiting":
            required_fields.add("nextAction")
        require(
            set(expected) == required_fields,
            f"{location}.expected",
            "expected object must be complete and contain no extra fields",
        )
        require(
            type(expected["writesAllowed"]) is bool
            and not (result in {"blocked", "waiting"} and expected["writesAllowed"]),
            f"{location}.expected.writesAllowed",
            "blocked and waiting decisions cannot allow writes",
        )
        if case["input"].get("operation") == "status":
            require(
                expected["writesAllowed"] is False,
                f"{location}.expected.writesAllowed",
                "status is read-only",
            )
        elif result == "ready":
            require(
                expected["writesAllowed"] is True,
                f"{location}.expected.writesAllowed",
                "ready mutation decisions must allow writes",
            )
        if result in {"blocked", "waiting"}:
            require(nonempty_text(expected["reason"]), f"{location}.expected.reason", "expected a reason")
        if result == "waiting":
            require(
                nonempty_text(expected["nextAction"]),
                f"{location}.expected.nextAction",
                "expected a next action",
            )

        feature = expected["featureBundle"]
        require(
            isinstance(feature, dict) and set(feature) == {"selected", "supportLevel"},
            f"{location}.expected.featureBundle",
            "unexpected feature-bundle fields",
        )
        require(type(feature["selected"]) is bool, f"{location}.expected.featureBundle", "selected must be boolean")
        require(
            feature["supportLevel"] == target["supportLevel"],
            f"{location}.expected.featureBundle.supportLevel",
            "support level must match the common target",
        )

        openshell = expected["openshell"]
        require(
            isinstance(openshell, dict) and set(openshell) == {"action", "targetManager"},
            f"{location}.expected.openshell",
            "unexpected OpenShell fields",
        )
        require(
            all(nonempty_text(value) for value in openshell.values()),
            f"{location}.expected.openshell",
            "OpenShell values must be non-empty strings",
        )

        companion = expected["runtimeCompanion"]
        require(
            isinstance(companion, dict)
            and set(companion)
            == {
                "action",
                "targetManager",
                "statusResource",
                "componentLifecycleAuthority",
                "dependencyLifecycleAuthority",
            },
            f"{location}.expected.runtimeCompanion",
            "unexpected runtime-companion fields",
        )
        require(
            all(
                nonempty_text(companion[field])
                for field in ("action", "targetManager", "statusResource")
            ),
            f"{location}.expected.runtimeCompanion",
            "runtime-companion action, manager, and status resource must be non-empty strings",
        )
        require(
            companion["statusResource"] == companion_target["statusResource"],
            f"{location}.expected.runtimeCompanion.statusResource",
            "status resource must match the common target",
        )
        require(
            companion["componentLifecycleAuthority"] is False
            and companion["dependencyLifecycleAuthority"] is False,
            f"{location}.expected.runtimeCompanion",
            "the companion must have no component or dependency lifecycle authority",
        )

        sandbox = expected["agentSandbox"]
        require(
            isinstance(sandbox, dict)
            and set(sandbox) == {"action", "provider", "lifecycleOwner", "consumersAfter"},
            f"{location}.expected.agentSandbox",
            "unexpected Agent Sandbox fields",
        )
        require(
            all(nonempty_text(sandbox[field]) for field in ("action", "provider", "lifecycleOwner")),
            f"{location}.expected.agentSandbox",
            "Agent Sandbox action, provider, and owner must be non-empty strings",
        )
        consumers = sandbox["consumersAfter"]
        require(
            isinstance(consumers, list)
            and len(consumers) == len(set(consumers))
            and all(map(nonempty_text, consumers)),
            f"{location}.expected.agentSandbox.consumersAfter",
            "consumers must be unique non-empty strings",
        )


def validate_skill(path):
    opening, frontmatter, _ = path.read_text(encoding="utf-8").partition("\n---\n")
    require(opening.startswith("---\n") and frontmatter, path, "expected YAML frontmatter")
    metadata = yaml.safe_load(opening.removeprefix("---\n"))
    require(isinstance(metadata, dict), path, "expected a frontmatter mapping")
    require(metadata.get("name") == path.parent.name, path, "name must match the skill directory")
    require(nonempty_text(metadata.get("description")), path, "expected a description")

    eval_path = path.parent / "evals" / "evals.json"
    if not eval_path.is_file():
        return
    suite = json.loads(eval_path.read_text(encoding="utf-8"))
    require(isinstance(suite, dict), eval_path, "expected an eval suite object")
    require(suite.get("skill_name") == metadata["name"], eval_path, "skill_name must match SKILL.md")
    evals = suite.get("evals")
    require(isinstance(evals, list), eval_path, "evals must be an array")
    ids = set()
    for index, case in enumerate(evals):
        entry = f"{eval_path}: evals[{index}]"
        require(isinstance(case, dict), entry, "expected an eval object")
        case_id = case.get("id")
        require(type(case_id) is int, entry, "expected an integer eval ID")
        require(case_id not in ids, entry, f"duplicate eval ID {case_id}")
        ids.add(case_id)
        for field in ("prompt", "expected_output"):
            require(nonempty_text(case.get(field)), entry, f"expected {field}")


def main():
    checks = [
        (validate_inventory, Path("docs/inventory/dependencies.yaml")),
        (
            validate_openshell_cases,
            Path("docs/architecture/fixtures/openshell-agent-sandboxing.yaml"),
        ),
    ]
    skills = sorted(Path(".agents/skills").glob("*/SKILL.md"))
    checks.extend((validate_skill, path) for path in skills)
    failed = False
    for validate, path in checks:
        try:
            validate(path)
        except (OSError, ValueError, yaml.YAMLError) as error:
            print(f"{path}: {error}" if isinstance(error, yaml.YAMLError) else error)
            failed = True
    return int(failed)


if __name__ == "__main__":
    raise SystemExit(main())
