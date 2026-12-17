"""Compare documented rhai usages and shared options between two Git revisions."""

import argparse
from collections import defaultdict
import re
import subprocess


REFERENCE = "docs/cli/cli-interface.md"
REPOSITORY = "https://github.com/red-hat-data-services/rhai-install"
COMMAND = re.compile(r"^rhai(?: [a-z][a-z0-9-]*(?= |$))*")
FLAG = re.compile(r"(?<![\w-])(?:--[a-z][a-z0-9-]*|-[a-z])\b")
USAGE = re.compile(
    r"^\*\*Usage\*\*(?:[^\n]*`[^\n]*|[ \t]*\n\s*```[^\n]*\n.*?^```[ \t]*$)",
    re.MULTILINE | re.DOTALL,
)
USAGE_TABLE = re.compile(r"^\| Usage \|[^\n]*\n(?:^\|[^\n]*\n)+", re.MULTILINE)
SYNTAX_LINE = re.compile(r"^rhai(?: |$)")
# Preserve alternatives and nested optional arguments as one usage fragment.
OPTION_GROUP = re.compile(r"\[(?:[^\[\]]|\[[^\[\]]*\])*\]")


def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()


def parse_reference(document):
    commands = defaultdict(set)
    locations = {}
    overview = re.search(r"^\| `rhai` \|", document, re.MULTILINE)
    if overview:
        commands["rhai"].add("rhai")
        locations["rhai"] = document.count("\n", 0, overview.start()) + 1

    reference = re.search(
        r"^## Command reference\n(.*?)(?=^## |\Z)", document, re.MULTILINE | re.DOTALL
    )
    if not reference:
        raise ValueError("CLI reference has no Command reference section")

    section = reference[1]
    usages = list(USAGE.finditer(section)) + list(USAGE_TABLE.finditer(section))
    for usage in sorted(usages, key=lambda match: match.start()):
        line = document.count("\n", 0, reference.start(1) + usage.start()) + 1
        source = usage[0]
        if "```" in source:
            lines = source.split("```", 2)[1].splitlines()[1:]
            syntax = re.split(r"\n(?=rhai(?: |$))", "\n".join(lines).strip())
        else:
            syntax = re.findall(r"`([^`\n]+)`", source)
        for entry in syntax:
            normalized = " ".join(entry.split())
            if SYNTAX_LINE.match(normalized):
                command = COMMAND.match(normalized)[0]
                commands[command].add(normalized)
                locations.setdefault(command, line)

    if not usages or not commands.keys() - {"rhai"}:
        raise ValueError("No command usages could be read from the CLI reference")

    options = re.search(r"^### Options and input resolution\n(.*?)(?=^#{2,4} |\Z)",
                        document, re.MULTILINE | re.DOTALL)
    shared_flags = set()
    if options:
        for row in re.finditer(r"^\| [^|\n]+ \| (.+?) \|", options[1], re.MULTILINE):
            tokens = re.findall(r"`([^`\n]+)`", row[1])
            shared_flags.update(flag for token in tokens for flag in FLAG.findall(token))
    return commands, locations, shared_flags


def flags(usages):
    return {flag for usage in usages for flag in FLAG.findall(usage)}


def format_code(values):
    return ", ".join(f"`{value}`" for value in sorted(values)) or "—"


def option_groups(usages):
    return {group for usage in usages for group in OPTION_GROUP.findall(usage)}


def summarize(base, head):
    before, old_lines, old_shared = parse_reference(git("show", f"{base}:{REFERENCE}"))
    after, new_lines, new_shared = parse_reference(git("show", f"{head}:{REFERENCE}"))

    print("## CLI command diff\n")
    print(f"Compared `{base[:12]}` → `{head[:12]}` using the documented usage and shared-option rows.\n")

    rows = []
    combinations = defaultdict(list)
    for command in sorted(before.keys() | after.keys()):
        old = before.get(command, set())
        new = after.get(command, set())
        if old == new:
            continue
        if new:
            revision, line = head, new_lines[command]
        else:
            revision, line = base, old_lines[command]
        status = "Added" if not old else "Removed" if not new else "Usage changed"
        link = f"{REPOSITORY}/blob/{revision}/{REFERENCE}#L{line}"
        old_flags, new_flags = flags(old), flags(new)
        rows.append((f"[`{command}`]({link})", status, new_flags - old_flags, old_flags - new_flags))
        if old and new:
            previous, current = option_groups(old), option_groups(new)
            for group in previous ^ current:
                if len(flags([group])) > 1:
                    change = "Added" if group in current else "Removed"
                    combinations[change, group].append(command)

    if old_shared != new_shared:
        link = f"{REPOSITORY}/blob/{head}/{REFERENCE}#options-and-input-resolution"
        rows.append((f"[Shared options]({link})", "Flags changed",
                     new_shared - old_shared, old_shared - new_shared))

    if not rows:
        print("No documented command or flag changes.")
        return

    print("| Command | Change | Flags added | Flags removed |")
    print("| --- | --- | --- | --- |")
    for label, status, added, removed in rows:
        print(f"| {label} | {status} | {format_code(added)} | {format_code(removed)} |")
    if combinations:
        print("\n### Changed flag combinations\n")
        for (change, group), commands in sorted(combinations.items(), reverse=True):
            syntax = group.replace("`", "")
            print(f"- {change} `{syntax}` for {format_code(commands)}.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("base")
    parser.add_argument("head")
    args = parser.parse_args()
    try:
        revisions = [git("rev-parse", "--verify", "--end-of-options", f"{ref}^{{commit}}")
                     for ref in (args.base, args.head)]
        summarize(*revisions)
    except (ValueError, subprocess.CalledProcessError) as error:
        parser.exit(1, f"CLI command diff unavailable: {error}\n")


if __name__ == "__main__":
    main()
