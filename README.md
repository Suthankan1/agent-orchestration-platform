# Agent Orchestration Platform

An open-source, agent-neutral platform for orchestrating AI coding agents and automating repository, pull request, and CI workflows.

> **Project status: Pre-alpha.** This repository is currently in its foundation and architecture stage. There is no installable CLI or production-ready agent integration yet. Interfaces and configuration formats may change before the first release.

## Why this project?

AI coding agents can make code changes, but the surrounding software-development lifecycle still requires developers to coordinate workspaces, branches, pull requests, CI results, retries, and merge decisions.

This project aims to provide one local-first orchestration layer that can work with different coding agents instead of tying the workflow to a single vendor.

A central goal is **event-driven agent coordination**: when an agent opens or updates a pull request, the orchestrator should wait for the relevant CI checks and react to meaningful results. It should not keep an agent awake or repeatedly ask it to poll for status. When required checks finish with an actionable failure, the orchestrator can send the failure context back to the responsible agent within configured retry and execution limits.

## Project principles

- **Agent-neutral:** integrations belong behind adapters; the orchestration core should not depend on one agent vendor or command-line interface.
- **Shared project context:** maintain project knowledge once and render compatible, agent-specific instruction files without making one vendor's format the source of truth.
- **Local-first:** the initial product runs on a developer's machine. Repository contents and agent execution remain local by default.
- **Event-driven:** prefer verified events and authoritative state reconciliation over tight polling loops.
- **Bounded autonomy:** retries, execution time, concurrency, and other resource budgets must be configurable and enforced.
- **Human-controlled changes:** automatic merging is disabled by default and must be explicitly enabled through policy.
- **Secure by default:** use least-privilege credentials, isolate workspaces, validate incoming events, and avoid exposing source code or secrets.
- **Cloud-compatible, not cloud-dependent:** keep clear boundaries so a future control plane can coordinate local workers without requiring cloud infrastructure in the first release.

## Universal project context

Different coding agents discover and interpret project instructions differently. The platform is intended to keep canonical project context separate from those vendor-specific entrypoints.

The planned context system will:

- maintain human-reviewable project context in a canonical, repository-owned location;
- discover useful repository facts without executing project code;
- describe each agent's supported instruction locations and capabilities through a surface- and version-aware registry;
- render only the instruction files needed by enabled agent profiles;
- preview changes and preserve existing developer-authored instruction files;
- detect manual edits and context drift instead of silently overwriting files.

This capability is planned, not implemented. See [Project context and agent compatibility](docs/project-context/overview.md) and the [agent instruction compatibility matrix](docs/project-context/agent-compatibility.md) for the design.

## Intended workflow

The following describes the target workflow; it is not implemented yet.

1. A developer asks the orchestrator to work on a task in a repository.
2. The orchestrator creates or selects an isolated Git workspace and starts a configured coding agent through an adapter.
3. The agent makes changes and the orchestrator coordinates the branch and pull request lifecycle.
4. The orchestrator waits for the required GitHub checks to reach a terminal state.
5. If checks fail, it gathers the relevant results and reactivates the responsible agent with actionable context, subject to retry and resource limits.
6. If checks pass, the orchestrator evaluates review, approval, and merge policies.
7. The task is completed only when the configured completion conditions are satisfied.

The orchestrator should avoid waking an agent for every individual check update. It should correlate events to the relevant commit and required checks, reconcile the current state with GitHub, and act only when the aggregate result requires action.

## Planned architecture

The initial implementation is planned as a Go-based local CLI and daemon, organized as a modular monolith.

| Area | Initial direction |
| --- | --- |
| Core runtime and CLI | Go |
| Local state | SQLite |
| Project context | Canonical, repository-owned context with agent-specific renderers |
| Source control | Git and isolated worktrees |
| First hosting integration | GitHub API and webhooks |
| Agent integrations | Pluggable, vendor-neutral adapters |
| Local execution | Developer-controlled machine |
| Future coordination | Optional cloud control plane and local workers |

See [Architecture overview](docs/architecture/overview.md) for component boundaries, event handling, security considerations, and the local-to-cloud evolution.

## Current status

**Available now**
- Public GitHub repository
- Apache License 2.0
- Project contribution, conduct, and security guidance
- Initial architecture, project-context design, and roadmap documentation

**Not available yet**
- Installable CLI or local daemon
- Project context discovery, generation, or synchronization
- Agent adapters
- GitHub App or webhook implementation
- Automated pull request or CI orchestration
- Cloud control plane

See the [roadmap](docs/roadmap.md) for the planned implementation sequence. No feature should be considered available unless it is documented as implemented and covered by tests.

## Design boundaries

The first release is not intended to:
- build or host an AI model;
- replace the coding agents it coordinates;
- require a hosted backend or upload source code to a cloud service;
- run unbounded agent retries or unattended shell commands;
- treat Markdown instructions as security enforcement or permission controls;
- merge pull requests automatically without an explicit, auditable policy.

## Contributing

Contributions, design feedback, and issue reports are welcome. The project is at an early stage, so please read [CONTRIBUTING.md](CONTRIBUTING.md) before opening a substantial pull request.

Please also review the [Code of Conduct](CODE_OF_CONDUCT.md) and [Security Policy](SECURITY.md).

## License

This project is licensed under the [Apache License 2.0](LICENSE).
