# Red Hat AI Install

Red Hat AI Install is the home for work on installation, upgrade, and migration experiences across Red Hat AI products.

## Project status

This project is in its early architecture and prototyping stages. The current proposal uses a shared Go installer core with CLI and TUI adapters; implementation details remain subject to validation through the pilot.

Start with these design documents:

- [Installer architecture](docs/architecture/installer-architecture.md)
- [CLI interface](docs/cli/cli-interface.md)
- [TUI proposal](docs/cli/cli-tui.md)
- [Modular-operator component migration](docs/architecture/modular-operator-component-migration.md)
- [RHOAI 3.7 hybrid management decision](docs/architecture/rhoai-3.7-hybrid-management-decision.md)
- [Independent variant promotion decision](docs/architecture/independent-variant-promotion-decision.md)
- [CLI implementation language decision](docs/architecture/cli-implementation-language-decision.md)
- [Helm transition pilot](docs/pilot-proposal.md)

## Current scope

Use this repository to:

- Report installation, upgrade, and migration use cases or problems.
- Discuss requirements and proposed behavior.
- Capture architectural proposals, decisions, and design notes.
- Coordinate work that may later become part of a CLI or UI.

## Contributing

Start with a GitHub issue before proposing a substantial change. Describe the use case, expected outcome, and any constraints that should influence the design.

Contribution guidelines and development instructions will be added as the project takes shape.

## License

This project is licensed under the [Apache License 2.0](LICENSE).
