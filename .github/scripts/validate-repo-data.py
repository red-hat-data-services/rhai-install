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
    checks = [(validate_inventory, Path("docs/inventory/dependencies.yaml"))]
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
