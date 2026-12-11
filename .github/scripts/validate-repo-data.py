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


def validate_inventory(path):
    inventory = yaml.safe_load(path.read_text(encoding="utf-8"))
    require(
        isinstance(inventory, dict) and set(inventory) == {"platform", "accelerators", "components"},
        path,
        "expected platform, accelerators, and components sections",
    )
    platform = validate_dependencies(
        inventory["platform"], f"{path}.platform", require_requirement=False
    )
    validate_dependencies(inventory["accelerators"], f"{path}.accelerators")
    components = inventory["components"]
    require(isinstance(components, dict), path, "components must be a mapping")
    for name, component in components.items():
        location = f"{path}.components.{name}"
        validate_dependencies(component, location, platform)
        consumes = component.get("consumes")
        require(
            isinstance(consumes, list) and all(map(nonempty_text, consumes)),
            location,
            "consumes must be a list of API names",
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
