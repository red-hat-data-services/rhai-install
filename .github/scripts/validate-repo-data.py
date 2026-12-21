# /// script
# requires-python = ">=3.11"
# dependencies = ["PyYAML>=6,<7", "jsonschema>=4.23,<5"]
# ///
"""Run with uv run .github/scripts/validate-repo-data.py from the repository root."""

import json
import re
from pathlib import Path

import yaml
from jsonschema import Draft202012Validator
from jsonschema.exceptions import SchemaError


def require(condition, location, message):
    if not condition:
        raise ValueError(f"{location}: {message}")


def nonempty_text(value):
    return isinstance(value, str) and bool(value.strip())


class InventoryLoader(yaml.SafeLoader):
    def construct_mapping(self, node, deep=False):
        result = super().construct_mapping(node, deep)
        require(len(result) == len(node.value), node.start_mark, "duplicate YAML key")
        return result


def read_kind(root, kind):
    directory = root / kind
    schema = json.loads((directory / "schema.json").read_text(encoding="utf-8"))
    Draft202012Validator.check_schema(schema)
    validator = Draft202012Validator(schema)
    depth = 2 if kind == "components" else 1
    records = {}
    for path in sorted(directory.rglob("*.yaml")):
        key = path.relative_to(directory).with_suffix("")
        valid_id = all(re.fullmatch(r"[a-z][a-z0-9-]*", part) for part in key.parts)
        require(len(key.parts) == depth and valid_id, path, "invalid record path")
        require(not path.is_symlink(), path, "expected a local record")
        with path.open(encoding="utf-8") as stream:
            record = yaml.load(stream, Loader=InventoryLoader)
        error = next(validator.iter_errors(record), None)
        if error:
            raise ValueError(f"{path} {error.json_path}: {error.message}")
        for field in ("provides", "managementAPIs", "consumes", "images", "dependencies"):
            values = record.get(field, [])
            require(list(values) == sorted(values), path, f"sort {field}")
        records[str(key)] = record
    require(records, directory, "no inventory records")
    return records


def validate_inventory(root):
    require(not any(root.glob("*.yaml")), root, "place records in their kind directory")
    modules = read_kind(root, "modules")
    dependencies = read_kind(root, "dependencies")
    for name, module in modules.items():
        path = root / "modules" / f"{name}.yaml"
        for provider in module["dependencies"]:
            require(provider in dependencies, path, f"unknown dependency {provider}")
        routes = [(w["type"], w["intercepts"] or [], w["targets"] or []) for w in module["webhooks"]]
        require(routes == sorted(routes), path, "sort webhooks by type, intercepts and targets")
        require(all(a != b for a, b in zip(routes, routes[1:])), path, "merge identical webhook routes")

    components = read_kind(root, "components")
    for key, component in components.items():
        name = key.split("/")[0]
        require(name in modules, key, "unknown parent module")
        require(set(component["provides"]).isdisjoint(modules[name]["managementAPIs"]),
                key, "component APIs duplicated on module")

    operators = read_kind(root, "operators")
    directory = root / "operators"
    require("retired" in operators and "retired" in operators["retired"], directory, "missing retired fields")
    require(operators.get("opendatahub-operator", {}).get("role") == "platform", directory, "missing platform operator")
    covered = set()
    for name, operator in operators.items():
        if name == "retired":
            continue
        path = directory / f"{name}.yaml"
        role = operator.get("role")
        require(role, path, "expected operator record")
        require((role == "platform") == (name == "opendatahub-operator"), path, "unexpected platform operator")
        require((role == "module") == name.endswith("-module-operator"), path, "module operator suffix mismatch")
        if role != "platform":
            module = operator["module"]
            require(module in modules, path, f"unknown module {module}")
            if role == "operand":
                key = f"{module}/{operator['component']}"
                require(key in components, path, f"unknown component {key}")
            else:
                require(module not in covered, path, f"duplicate operator for {module}")
                covered.add(module)
        validate_operator_doc(path, operator)

    missing = modules.keys() - covered
    require(not missing, directory, f"missing operator records for {sorted(missing)}")
    for doc in directory.glob("*.md"):
        if doc.name != "README.md":
            require(doc.stem in operators and doc.stem != "retired", doc, "unpaired operator document")


def validate_operator_doc(path, operator):
    doc = path.with_suffix(".md")
    require(doc.is_file() and not doc.is_symlink(), path, "missing local operator evidence")
    opening, separator, body = doc.read_text(encoding="utf-8").partition("\n---\n")
    require(opening.startswith("---\n") and separator, doc, "expected YAML frontmatter")
    metadata = yaml.load(opening.removeprefix("---\n"), Loader=InventoryLoader)
    expected = {"kind": "operator", "name": path.stem, "role": operator["role"]}
    if "module" in operator:
        expected["module"] = operator["module"]
    if operator["role"] == "operand":
        expected["component"] = operator["component"]
    require(metadata == expected, doc, f"expected frontmatter {expected}")
    require(f"({path.name})" in body, doc, f"expected a link to {path.name}")
    if operator["role"] == "operand":
        component = f"../components/{operator['module']}/{operator['component']}.yaml"
        require(f"]({component})" in body, doc, f"expected a link to {component}")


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
    checks = [(validate_inventory, Path("docs/inventory"))]
    skills = sorted(Path(".agents/skills").glob("*/SKILL.md"))
    checks.extend((validate_skill, path) for path in skills)
    failed = False
    for validate, path in checks:
        try:
            validate(path)
        except (OSError, ValueError, SchemaError, yaml.YAMLError) as error:
            print(f"{path}: {error}" if isinstance(error, yaml.YAMLError) else error)
            failed = True
    return int(failed)


if __name__ == "__main__":
    raise SystemExit(main())
