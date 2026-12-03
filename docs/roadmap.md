# Roadmap

This roadmap describes the intended development order. It is not a delivery-date commitment. Scope may change as the architecture is tested against real coding-agent and GitHub workflows.

See the [issue-driven task index](development/task-index.md) for detailed tasks, prerequisites, validation plans and acceptance criteria. GitHub issues track implementation work; roadmap checkboxes change only when work is verified.

## M0 — Open-source foundation

**Status: Completed**

- [x] Public repository created.
- [x] Apache License 2.0 added.
- [x] Contribution, conduct, and security policies documented.
- [x] Initial architecture and project principles documented.
- [x] Initial roadmap published.

## M1 — Go CLI foundation

**Status: In progress**

- [x] Establish the Go module and supported Go version.
- [x] Create a small, testable CLI entry point.
- [x] Add version and help output.
- [ ] Establish configuration discovery and validation.
- [ ] Add the first GitHub Actions checks for formatting, tests, and static analysis.

## M2 — Universal project context and agent compatibility

**Status: Planned**

- [ ] Define the canonical, repository-owned project context model.
- [ ] Establish the optional `docs/agent-context/` convention and context-source registration.
- [ ] Add bounded, read-only repository discovery with source provenance.
- [ ] Define version- and client-surface-aware agent instruction capability profiles.
- [ ] Maintain an evidence-backed compatibility matrix for Codex, Claude Code, Cursor, GitHub Copilot, and Gemini CLI.
- [ ] Implement deterministic renderers for supported native instruction formats.
- [ ] Preview generated changes and require explicit approval before applying them.
- [ ] Preserve unmanaged instruction files and detect edits to platform-managed outputs.
- [ ] Add renderer fixtures, profile compatibility checks, path-safety tests, and context drift tests.

## M3 — Local orchestration foundation

**Status: Planned**

- [ ] Define task and execution lifecycle models.
- [ ] Add SQLite persistence and schema migration strategy.
- [ ] Implement task status inspection.
- [ ] Add a local daemon lifecycle and graceful shutdown.
- [ ] Make task state recoverable across daemon restarts.

## M4 — Agent-neutral execution adapter contract

**Status: Planned**

- [ ] Define the minimum task-execution adapter capabilities.
- [ ] Define normalized execution events and outcomes.
- [ ] Implement a fake adapter for deterministic tests.
- [ ] Integrate the first real coding agent.
- [ ] Support cancellation and bounded execution.
- [ ] Connect agent execution to the project context manager.

## M5 — Isolated Git workspaces

**Status: Planned**

- [ ] Discover and validate local repositories.
- [ ] Create and clean up task-specific Git worktrees.
- [ ] Track branches and commits per task.
- [ ] Define safe cleanup and recovery behavior.
- [ ] Evaluate process isolation for untrusted repository commands.

## M6 — GitHub integration

**Status: Planned**

- [ ] Choose and document the least-privilege authentication model.
- [ ] Discover repositories and pull requests.
- [ ] Create and update task branches and pull requests.
- [ ] Retrieve required checks, reviews, and approval state.
- [ ] Add a documented local event-delivery setup.

## M7 — Event-driven CI lifecycle

**Status: Planned**

- [ ] Validate and normalize GitHub webhook deliveries.
- [ ] Deduplicate events and tolerate out-of-order delivery.
- [ ] Reconcile check state through the GitHub API.
- [ ] Aggregate required checks by commit and task.
- [ ] Reactivate an agent only for actionable terminal failures.
- [ ] Enforce retry, time, concurrency, and usage budgets.

## M8 — Review and merge policies

**Status: Planned**

- [ ] Model review and approval requirements.
- [ ] Add explicit human approval gates.
- [ ] Keep automatic merge disabled by default.
- [ ] Add auditable policy decisions and task history.

## M9 — Multi-repository and cloud evolution

**Status: Future**

- [ ] Coordinate multiple repositories from one local installation.
- [ ] Define authenticated local worker registration.
- [ ] Design an optional cloud control plane.
- [ ] Support centralized policies and team visibility.
- [ ] Evaluate remote execution as an explicit opt-in mode.

## Scope discipline

Each milestone will be split into small, independently testable changes. A roadmap item is not complete merely because its design is documented; implementation, tests, and user-facing documentation must support the completion claim.
