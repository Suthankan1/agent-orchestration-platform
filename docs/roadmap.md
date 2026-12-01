# Roadmap

This roadmap describes the intended development order. It is not a delivery-date commitment. Scope may change as the architecture is tested against real coding-agent and GitHub workflows.

## M0 — Open-source foundation

**Status: Completed**

- [x] Public repository created.
- [x] Apache License 2.0 added.
- [x] Contribution, conduct, and security policies documented.
- [x] Initial architecture and project principles documented.
- [x] Initial roadmap published.

## M1 — Go CLI foundation

**Status: Planned**

- [ ] Establish the Go module and supported Go version.
- [ ] Create a small, testable CLI entry point.
- [ ] Add version and help output.
- [ ] Establish configuration discovery and validation.
- [ ] Add the first GitHub Actions checks for formatting, tests, and static analysis.

## M2 — Local orchestration foundation

**Status: Planned**

- [ ] Define task and execution lifecycle models.
- [ ] Add SQLite persistence and schema migration strategy.
- [ ] Implement task status inspection.
- [ ] Add a local daemon lifecycle and graceful shutdown.
- [ ] Make task state recoverable across daemon restarts.

## M3 — Agent-neutral adapter contract

**Status: Planned**

- [ ] Define the minimum adapter capabilities.
- [ ] Define normalized execution events and outcomes.
- [ ] Implement a fake adapter for deterministic tests.
- [ ] Integrate the first real coding agent.
- [ ] Support cancellation and bounded execution.

## M4 — Isolated Git workspaces

**Status: Planned**

- [ ] Discover and validate local repositories.
- [ ] Create and clean up task-specific Git worktrees.
- [ ] Track branches and commits per task.
- [ ] Define safe cleanup and recovery behavior.
- [ ] Evaluate process isolation for untrusted repository commands.

## M5 — GitHub integration

**Status: Planned**

- [ ] Choose and document the least-privilege authentication model.
- [ ] Discover repositories and pull requests.
- [ ] Create and update task branches and pull requests.
- [ ] Retrieve required checks, reviews, and approval state.
- [ ] Add a documented local event-delivery setup.

## M6 — Event-driven CI lifecycle

**Status: Planned**

- [ ] Validate and normalize GitHub webhook deliveries.
- [ ] Deduplicate events and tolerate out-of-order delivery.
- [ ] Reconcile check state through the GitHub API.
- [ ] Aggregate required checks by commit and task.
- [ ] Reactivate an agent only for actionable terminal failures.
- [ ] Enforce retry, time, concurrency, and usage budgets.

## M7 — Review and merge policies

**Status: Planned**

- [ ] Model review and approval requirements.
- [ ] Add explicit human approval gates.
- [ ] Keep automatic merge disabled by default.
- [ ] Add auditable policy decisions and task history.

## M8 — Multi-repository and cloud evolution

**Status: Future**

- [ ] Coordinate multiple repositories from one local installation.
- [ ] Define authenticated local worker registration.
- [ ] Design an optional cloud control plane.
- [ ] Support centralized policies and team visibility.
- [ ] Evaluate remote execution as an explicit opt-in mode.

## Scope discipline

Each milestone will be split into small, independently testable changes. A roadmap item is not complete merely because its design is documented; implementation, tests, and user-facing documentation must support the completion claim.
