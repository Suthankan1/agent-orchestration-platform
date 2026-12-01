# Architecture Overview

> **Status:** Initial architecture direction. This document describes intended boundaries and design constraints; it is not a specification of implemented APIs.

## 1. Goals

The platform coordinates coding agents and the software-delivery workflow around them. The initial system should:

- run locally on a developer-controlled machine;
- support different coding agents through replaceable adapters;
- maintain shared project context across agents with different instruction formats;
- coordinate Git workspaces, branches, pull requests, and CI;
- react to meaningful repository events instead of keeping agents in polling loops;
- enforce explicit execution, retry, and permission policies;
- preserve a path to multiple local workers and a future cloud control plane.

## 2. High-level system

~~~mermaid
flowchart TD
    DEV[Developer] --> CLI[CLI]
    CLI --> CORE[Local orchestration core]
    CORE --> CONTEXT[Project context manager]
    CONTEXT --> SOURCES[Canonical context and repository discovery]
    CONTEXT --> COMPILER[Agent-specific context renderers]
    COMPILER --> AGENTFILES[Native agent instruction files]
    CORE --> STATE[(Local state store)]
    CORE --> WORKSPACE[Git workspace manager]
    WORKSPACE --> WT[Isolated worktrees]
    CORE --> ADAPTER[Agent adapter interface]
    ADAPTER --> AGENT[Configured coding agent]
    CORE --> GH[GitHub provider]
    GH <--> API[GitHub API]
    API --> INGRESS[Webhook ingress or optional relay]
    INGRESS --> EVENTS[Event validation and normalization]
    EVENTS --> CORE
    CORE -. future .-> CLOUD[Optional cloud control plane]
    CLOUD <--> WORKER[Authenticated local worker]
~~~

The diagram is conceptual. Components may initially live in one Go process and one repository. Separate deployable services are not a first-release requirement.

## 3. Core boundaries

### CLI

The CLI is the developer-facing entry point for initialization, configuration validation, task submission, status inspection, and local daemon management. Exact commands will be defined as the first CLI slices are implemented.

### Orchestration core

The core owns task lifecycle state, scheduling, correlation, retry budgets, cancellation, and policy evaluation. It coordinates adapters and providers without embedding vendor-specific agent behavior or GitHub-specific event parsing in the task state machine.

### Agent adapter interface

An adapter translates the platform's agent-neutral task and execution model into the interface of a particular coding agent. It is responsible for starting an agent, delivering task context, collecting structured lifecycle/output events, and requesting cancellation where supported.

The core should reason about capabilities and normalized outcomes, not assume that every agent has the same CLI, API, session model, or feature set. Initial adapter contracts will be kept deliberately small and validated against real integrations before being stabilized.

### Project context manager and instruction compiler

The project context manager maintains a canonical, agent-neutral representation of project knowledge. The context compiler renders that knowledge into the instruction entrypoints and formats supported by each enabled agent profile.

These are separate responsibilities:

- **Canonical context** describes the repository and its development expectations without assuming a particular AI vendor.
- **Agent capability profiles** declare how a specific product/client surface discovers instructions, which file locations and formats it supports, whether it supports hierarchical rules or imports, and relevant version constraints.
- **Renderers** translate selected canonical context into the profile's native instruction format. They create only the smallest useful set of entrypoints and use native references only when the target profile supports them.
- **The file manager** previews and applies generated changes safely, tracks files managed by the platform, and detects later edits or drift.

The initial canonical context is planned to live in repository-owned Markdown under `docs/agent-context/`, with platform configuration and generated-file metadata under `.orchestrator/`. Existing project documentation can also be registered as context sources.

Compatibility is surface- and version-specific, not just vendor-specific. For example, GitHub Copilot Chat, Copilot CLI, cloud agent, and code review do not all support the same instruction mechanisms. The system must not assume that one universal instruction file is sufficient, nor generate every possible vendor-specific file. See [Agent instruction compatibility and file generation](../project-context/agent-compatibility.md) for the current matrix and generation policy.

The system must not assume that every agent can import or reference shared Markdown. If a profile lacks a documented import mechanism, its renderer must include essential instructions in the native entrypoint or use another verified mechanism. Capability claims must be version-aware and testable.

### Workspace manager

The workspace manager owns repository discovery, branch operations, and isolated Git worktrees. Each active task should have a clearly identified workspace so concurrent tasks do not accidentally modify the same working tree.

Agent-generated code and build scripts must be treated as untrusted input. A Git worktree provides separation from the developer's primary working tree, but it is not by itself a security sandbox. Stronger process or container isolation will be evaluated before executing untrusted workloads automatically.

### GitHub provider

The first source-control hosting integration is GitHub. The provider boundary should keep GitHub API models and authentication details out of the orchestration core.

The provider is expected to support repository and pull request operations, required-check discovery, check/status reconciliation, and review/approval state retrieval. The exact permission set should be least-privilege and documented before credentials are requested.

### Event ingress and event processor

The event layer accepts external notifications, validates their authenticity, normalizes them into internal events, deduplicates deliveries, and passes them to the orchestrator.

Webhook payloads are notifications, not the final source of truth. Events can be duplicated, delayed, or delivered out of order. After receiving a relevant notification, the provider should reconcile the current state with GitHub before the orchestrator makes a decision.

## 4. Universal project context lifecycle

The context system should support the full lifecycle below without making an LLM mandatory:

1. **Discover:** inspect repository structure and known manifests using bounded, read-only discovery. Do not execute project scripts or build commands during discovery.
2. **Collect:** combine developer-authored canonical context, explicitly selected project documentation, existing agent instruction files, and discovered repository facts.
3. **Normalize:** represent sources with provenance, ownership, and freshness metadata. Discovered facts are evidence, not unquestionable truth.
4. **Review:** present proposed summaries or changes to the developer. Optional AI-assisted summarization may be added later, but must be opt-in and reviewable.
5. **Render:** resolve each selected agent/client profile and render only its documented native instruction formats.
6. **Preview and apply:** show a diff before writing. Applying generated files requires explicit developer approval.
7. **Verify and monitor:** validate generated paths and format, record managed-file hashes, and detect manual edits or source drift.

### Canonical context layout

The initial convention is:

~~~text
docs/
  agent-context/
    project.md
    architecture.md
    coding-standards.md
    testing.md
    security.md
    workflow.md

.orchestrator/
  config.yaml
  generated-context.json
~~~

Not every repository needs every Markdown file. The developer may register existing documentation instead of duplicating it. The canonical context is human-reviewable and should be version-controlled with the repository when appropriate. `.orchestrator/config.yaml` stores platform settings; `generated-context.json` records which files the platform manages, their renderer/profile identity, and the content hashes used for drift detection.

### Source ownership and conflict handling

The platform must distinguish developer-owned source material from generated output:

- Existing instruction files are discovered and preserved. They may be indexed as context inputs, but are never silently replaced.
- Canonical context is developer-reviewable source material, not an opaque generated cache.
- Generated agent entrypoints are outputs. They should contain only the context needed by the target profile and may link to canonical sources only when that profile supports the reference mechanism.
- If an output path already exists and is not recorded as platform-managed, report a collision and offer a preview or a separate output path. Do not overwrite it.
- If a managed file has changed since the last generation, report drift and require an explicit resolution before updating or deleting it.
- File writes should be atomic and confined to the repository. Reject path traversal and symlink escapes; never delete user-authored files during cleanup.

### Agent capability registry

Each profile should declare:

- product and client-surface identifiers;
- supported project-level and directory-level instruction locations;
- accepted formats and required frontmatter;
- discovery, import, hierarchy, and precedence behavior;
- version constraints and relevant settings;
- official evidence URLs, last verification date, and compatibility fixtures.

A custom agent should be able to provide its own descriptor and renderer without changes to the orchestration core. Unsupported or unverified capabilities must be reported honestly rather than guessed.

### Context safety and limits

Repository files, existing instructions, issue descriptions, and generated summaries are untrusted input. They must not override platform-enforced permissions or policies. Markdown instructions guide agent behavior; they do not grant authorization or enforce security.

Discovery must avoid reading secret-bearing files such as environment files and private keys. It should not execute repository code. Context generation and agent delivery should have configurable size limits, and the renderer should avoid duplicating large documents unnecessarily. Source code and context remain local by default; no upload or telemetry is required for the local-first workflow.

## 5. Event-driven CI coordination

Reducing unnecessary agent activity is a primary design goal.

The intended flow is:

1. An agent pushes a commit or updates a pull request.
2. The orchestrator records the commit SHA and the checks required by the task's policy.
3. The task enters an awaiting-CI state. The agent process should not need to poll GitHub repeatedly.
4. GitHub sends check, status, or pull-request notifications to a configured ingress path.
5. The event processor validates and deduplicates the delivery, then asks the GitHub provider to reconcile the authoritative state for the relevant commit.
6. The orchestrator aggregates the configured required checks. Individual check updates should not each trigger a new agent run.
7. When all required checks have reached terminal states:
   - on an actionable failure, the orchestrator creates one bounded repair attempt and sends the relevant failure summary to the responsible agent;
   - on success, the orchestrator evaluates the review, approval, and completion policy;
   - on cancellation or another non-success terminal outcome, the policy decides whether to stop, wait for a human, or take another explicitly configured action.

The event processor must correlate notifications to the repository, pull request, commit SHA, task, and expected check set. It must be idempotent so duplicate deliveries cannot create duplicate repair runs.

### Delivering events to a local machine

GitHub cannot directly reach a typical developer machine that is behind NAT or a firewall. A local HTTP listener alone does not solve webhook delivery.

The local-first design therefore needs one or more explicit delivery modes:

- a user-managed secure tunnel or public webhook endpoint;
- an optional relay that receives GitHub webhooks and forwards authenticated event notifications over an outbound connection from the local daemon;
- a bounded API polling fallback for environments where webhook delivery is unavailable.

The initial release should not require a hosted control plane. The selected delivery mode, network exposure, and credentials must be visible to the developer.

## 6. Bounded autonomy and merge policy

Every task should be subject to explicit limits, including:

- maximum agent repair attempts;
- maximum wall-clock execution time;
- maximum concurrent tasks and agent processes;
- configurable cooldowns and cancellation behavior;
- optional token or monetary budgets where the agent provider exposes reliable usage data.

Limits must be enforced by the orchestrator rather than left only as instructions to the agent.

Automatic merging is disabled by default. A future merge policy must check the configured CI requirements, repository review/approval rules, branch state, and the user's explicit authorization. Passing CI alone must not silently authorize a merge.

## 7. State and persistence

The first local implementation is expected to use SQLite for durable task, workspace, event-receipt, and execution metadata. State transitions and event receipts should be persisted so a daemon restart does not silently duplicate work or lose the reason a task is waiting.

Repository source files should remain in their local Git workspaces by default. Logs and persisted metadata must avoid storing access tokens, secrets, or unnecessary source content.

## 8. Security boundaries

Security must be designed into the initial implementation:

- prefer a narrowly scoped GitHub App installation over broad personal access tokens where practical;
- validate webhook signatures and apply replay and duplicate-delivery protection;
- keep credentials out of source control, command output, logs, and task prompts;
- use the operating system's secure credential storage where available;
- treat agent output, repository content, issue text, CI logs, and instruction files as untrusted data;
- make filesystem, process, network, and Git permissions explicit;
- do not treat Markdown instructions as authorization or as a substitute for policy enforcement;
- require an explicit policy for destructive actions and merging;
- do not upload repository contents to a cloud service by default.

A worktree is not a sandbox. Before unattended execution of untrusted repository code, the project must define and test an appropriate isolation model.

## 9. Local-first to cloud evolution

The first product is a local CLI and daemon. The orchestration core, provider interfaces, adapter contracts, context model, and persisted task model should avoid assumptions that prevent a future remote control plane.

A future cloud control plane may coordinate repositories, policies, and workers. Local workers should establish authenticated outbound connections so developers do not need to expose their machines directly to inbound traffic. Source code should remain on the local worker unless a developer explicitly chooses a remote execution mode.

Cloud execution and team management are future directions, not part of the initial local release.

## 10. Initial technology direction

| Concern | Direction |
| --- | --- |
| Core language | Go |
| Application shape | Modular monolith |
| Local interface | CLI and daemon |
| Local persistence | SQLite |
| Project context | Canonical Markdown plus surface-aware capability-driven renderers |
| Git operations | Git and worktrees |
| First hosting provider | GitHub |
| Agent integrations | Pluggable, vendor-neutral adapters |
| Future coordination | Optional cloud control plane |

See [ADR 0001: Project foundation](../decisions/0001-project-foundation.md), [ADR 0002: Universal project context](../decisions/0002-universal-project-context.md), and [ADR 0003: Surface-aware agent compatibility](../decisions/0003-agent-compatibility-and-rendering.md) for the initial decisions and their trade-offs.
