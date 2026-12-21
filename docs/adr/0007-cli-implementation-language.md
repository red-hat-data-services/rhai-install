---
title: "ADR 0007: Use Go for the installer core, CLI and TUI"
status: proposed
date: 2026-12-16
role: architecture decision record
---

# ADR 0007: Use Go for the installer core, CLI and TUI

Terminology follows the [shared glossary](../glossary.md).

## Proposed decision

Implement the `rhai` command-line interface, terminal user interface, and shared installer core in **Go**.

- Use Cobra for the CLI command tree, flags, validation, help, and generated command documentation.
- Use Bubble Tea v2 for the TUI.
- Use the Kubernetes Go client and API machinery for discovery, authentication, watches, Server-Side Apply, Leases, and resource operations.
- Use the Helm Go SDK where the installer needs Helm rendering, release, upgrade, status, or rollback behavior in process.
- Keep the installer core independent of Cobra, Bubble Tea, terminal capabilities, and rendered output. The CLI and TUI remain thin adapters over the same typed requests, plans, events, and results.

This decision applies to the `rhai` application. It does not require independently released product components, migration tools, or component controllers to use Go, although Go remains the natural default for Kubernetes controllers when no component-specific reason favors another language.

## Context

`rhai` is more than a command parser. Its shared core must:

- Discover and classify live Kubernetes and OpenShift resources.
- Verify the [signed payload](0006-independent-variant-promotion.md), resolve [product bindings and runtime selections](0009-product-composition-and-release-model.md#runtime-selection) and check the whole installation and requested changes against the signed scope rules.
- Produce deterministic plans and approval digests.
- Coordinate mutations with Leases and fencing.
- Install and upgrade Helm releases.
- Apply resources with explicit field ownership.
- Watch long-running operations and emit typed progress.
- Persist checkpoints and resume interrupted work.
- Perform ownership transfer, verification, commit, and eligible rollback.
- Support connected, disconnected, proxy, FIPS, and multi-architecture environments.
- Present the same behavior through a CLI and a TUI.

Go and Rust can both produce portable, memory-safe, single-binary command-line applications. Both have mature command and terminal-interface libraries. The decision therefore turns on Kubernetes and Helm integration, operational support, and team-wide maintenance rather than raw execution performance or basic CLI capabilities.

## Options considered

### Go with Cobra and Bubble Tea

Go provides the first-party Kubernetes `client-go` library and the API machinery used throughout the Kubernetes ecosystem. Helm provides an official Go SDK whose action packages are also used by the Helm CLI. This allows `rhai` to perform Kubernetes and Helm operations in process without locating an external executable, parsing human-oriented output, or maintaining a second implementation of Helm release behavior.

The language and libraries also align with the likely implementation of the remaining Kubernetes controllers. That does not mean the CLI and controllers should share all implementation details, but they can share selected API types, test utilities, conventions, build expertise, and dependency knowledge.

Cobra and Bubble Tea are mature enough for the proposed interfaces. More importantly, they can remain adapters around a UI-independent core, so their selection does not shape product lifecycle semantics.

### Rust with Clap, Ratatui, and kube-rs

Rust offers stronger compile-time enforcement of ownership, concurrency, exhaustive state handling, and error types. Enums and type-state patterns could make some invalid operation transitions difficult to represent. Its compiler can also provide precise feedback during human- or agent-assisted implementation.

Clap, Ratatui, and kube-rs make a Rust implementation technically credible. The principal disadvantage is not the CLI or TUI ecosystem. It is the integration boundary around Helm and, to a lesser degree, Kubernetes API machinery. Kubernetes classifies Rust clients as community-maintained rather than officially maintained, and Helm does not provide an equivalent native Rust SDK. A Rust implementation would therefore need to:

- Execute a separately distributed Helm binary and define a stable wrapper around it;
- Adopt and maintain Rust Helm libraries with a smaller compatibility surface; or
- Reimplement the required portions of Helm rendering, release storage, upgrade, and rollback behavior.

Each choice adds dependencies or product behavior that the Go SDK already supplies. Using Rust for `rhai` while most controllers remain in Go would also create two toolchains and two Kubernetes client ecosystems for closely related platform code.

## Decision drivers

### Kubernetes and Helm integration

This is the decisive factor. Deep Kubernetes integration and embedded Helm operations are central to the design, not incidental features. Go offers the shortest supported path to both.

### Correctness and safety

Rust has the stronger compiler-enforced model. Go nevertheless provides memory safety, explicit error handling, race detection, static analysis, and a simple concurrency model.

The installer's largest risks are semantic and distributed-system risks: incorrect resource ownership, stale plans, incomplete rollback prerequisites, incompatible component combinations, partial migration, CRD lifecycle errors, and inaccurate health verification. Neither language prevents these failures. The design must address them through typed domain models, narrow interfaces, deterministic encoding, invariant tests, integration tests, failure injection, and cluster-version qualification.

Rust's additional compile-time guarantees are valuable, but they do not outweigh Go's direct access to the ecosystem in which these operations occur.

### CLI and TUI quality

Neither language has a decisive advantage. Cobra and Clap can both implement the command contract. Bubble Tea and Ratatui can both implement a responsive TUI. The shared-core boundary matters more than the selected presentation framework.

### FIPS and supported distribution

FIPS is a build, crypto-module, runtime, and validation concern rather than a language label. Selecting Go does not make an arbitrary binary FIPS compliant. The release process must use the approved Red Hat build path, avoid unapproved cryptographic implementations, define supported execution environments, and verify TLS and signature operations in those environments.

Go has an established OpenShift and Red Hat precedent, including FIPS-compatible compiler and system-crypto integration paths. Rust can use approved system cryptography, but the precise crate features, linking model, runtime dependencies, and validation boundary would need additional product qualification. Go therefore presents lower delivery risk for the initial implementation.

### Performance and binary distribution

Both languages can produce fast, portable executables with no language runtime installation on the administrator's system. Network and cluster reconciliation latency will dominate local CPU performance. Runtime speed and small differences in binary size are not decision drivers.

For the initial pilot, publish tagged CLI archives for the required client platforms through GitHub Releases in this repository — the installer POC monorepo proposed by [ADR 0002](0002-poc-monorepo.md). Attach [`checksums.txt`](../../cmd/rhai/.goreleaser.yaml) so administrators and CI can verify the downloaded archive and use a pinned release. Pilot users and CI need download access if the repository is private. This is an initial distribution approach that can evolve as product channels, packaging, and update requirements mature.

### Maintainability and staffing

Go is common in Kubernetes and OpenShift projects and keeps the installer closer to the libraries, examples, debugging practices, and engineering skills used by the surrounding platform. Rust may prevent some implementation errors earlier, but it also has a steeper ownership and lifetime model and would require project-specific expertise for Kubernetes and cryptographic integration.

Agent-assisted development does not reverse this tradeoff. Strong compiler feedback is useful, but generated code still requires maintainers who understand its libraries, operational behavior, and failure modes. Ecosystem fit and long-term human ownership remain the primary considerations.

## Consequences

### Positive

- `rhai` can call Helm functionality directly through the supported Go SDK.
- Kubernetes behavior uses the official Go client and API machinery.
- The CLI, TUI, and core ship as one executable without requiring a separately installed Helm binary.
- The project uses one primary Kubernetes language and toolchain alongside Go-based controllers.
- Existing Go testing, race detection, profiling, and cross-compilation tooling can be used.
- The current Cobra and Bubble Tea proposal remains valid.

### Negative

- Some invalid domain states that Rust could exclude at compile time will instead require constructors, validation, encapsulation, and tests.
- Go's error and state modeling is less expressive than Rust's enums and type-state patterns.
- The project must actively prevent command and screen packages from leaking into the installer core.
- FIPS compliance still requires an approved build and verification process; it is not an automatic consequence of selecting Go.

### Neutral

- Component artifacts and contracts remain language-independent.
- Independent migration jobs and component-specific utilities may use another language when their owners have a justified reason.
- External JSON schemas, release records, saved plans, and installation records remain the interoperability boundary; Go structs are not the product contract.

## Required implementation safeguards

Selecting Go increases the importance of explicit domain constraints. The implementation must:

1. Represent operation states and checkpoints with closed typed values and reject invalid transitions centrally.
2. Construct plans through validated APIs rather than allowing arbitrary mutation of plan structures.
3. Keep canonical serialization and digest calculation in one package with golden contract tests.
4. Treat rollback eligibility as a verified capability with recorded prerequisites, not a Boolean supplied by a front end.
5. Use context cancellation, bounded retries, Lease fencing, and compare-and-swap rules consistently.
6. Run the Go race detector and static analysis in CI where supported.
7. Test failure and restart behavior against representative supported Kubernetes versions.
8. Keep CLI and TUI contract tests over the same core requests and results.
9. Document and test the approved cryptographic build path before claiming FIPS compatibility.

## Conditions for reconsidering Rust

Revisit this decision if one or more of the following materially changes:

- The design no longer embeds Helm and intentionally standardizes on an external Helm executable.
- A supported Rust Helm SDK covers the release, upgrade, status, and rollback behavior required by `rhai`.
- The accountable implementation and support team has substantially stronger Rust expertise than Go expertise.
- Product security requirements favor Rust strongly enough to justify the additional Kubernetes, Helm, build, and support integration.
- A validated Rust distribution path demonstrates equal or lower FIPS and multi-architecture delivery risk.
- The installer core becomes largely independent of Kubernetes and Helm rather than merely keeping its user interfaces independent.

If evidence is needed before implementation begins, compare one thin vertical slice in both languages. The slice should authenticate with a kubeconfig, discover a live release, acquire and fence a Lease, perform Server-Side Apply, execute or wrap a Helm upgrade, watch readiness, persist a checkpoint, and exercise rollback. Compare integration complexity, failure behavior, testability, dependency and supply-chain surface, FIPS build evidence, and maintainability. Do not decide from command-parsing or TUI prototypes alone.

## References

- Kubernetes identifies `client-go` as an officially maintained client and Rust clients as community maintained: [Kubernetes client libraries](https://kubernetes.io/docs/reference/using-api/client-libraries/)
- Helm exposes chart and release operations through the same Go action packages used by its CLI: [Helm Go SDK](https://helm.sh/docs/v3/sdk/gosdk/)
- kube-rs provides a Rust Kubernetes client and controller runtime: [kube-rs](https://github.com/kube-rs/kube)
- Bubble Tea v2 provides Go primitives for keyboard input, asynchronous commands, and terminal rendering. [Bubble Tea v2](https://pkg.go.dev/charm.land/bubbletea/v2)
- Ratatui provides Rust terminal-interface primitives and widgets: [Ratatui](https://ratatui.rs/)
- OpenShift documents its FIPS-compatible Go compiler and approved cryptographic-module model: [OpenShift FIPS support](https://docs.redhat.com/en/documentation/openshift_container_platform/4.18/pdf/installation_overview/installing-fips#page=45)
