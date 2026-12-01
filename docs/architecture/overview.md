# Architecture Overview

> **Status:** Initial architecture direction. This document describes intended boundaries and design constraints; it is not a specification of implemented APIs.

## 1. Goals

The platform coordinates coding agents and the software-delivery workflow around them. The initial system should:

- run locally on a developer-controlled machine;
- support different coding agents through replaceable adapters;
- coordinate Git workspaces, branches, pull requests, and CI;
- react to meaningful repository events instead of keeping agents in polling loops;
- enforce explicit execution, retry, and permission policies;
- preserve a path to multiple local workers and a future cloud control plane.

## 2. High-level system

~~~mermaid
flowchart TD
    DEV[Developer] --> CLI[CLI]
    CLI --> CORE[Local orchestration core]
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

### Workspace manager

The workspace manager owns repository discovery, branch operations, and isolated Git worktrees. Each active task should have a clearly identified workspace so concurrent tasks do not accidentally modify the same working tree.

Agent-generated code and build scripts must be treated as untrusted input. A Git worktree provides separation from the developer's primary working tree, but it is not by itself a security sandbox. Stronger process or container isolation will be evaluated before executing untrusted workloads automatically.

### GitHub provider

The first source-control hosting integration is GitHub. The provider boundary should keep GitHub API models and authentication details out of the orchestration core.

The provider is expected to support repository and pull request operations, required-check discovery, check/status reconciliation, and review/approval state retrieval. The exact permission set should be least-privilege and documented before credentials are requested.

### Event ingress and event processor

The event layer accepts external notifications, validates their authenticity, normalizes them into internal events, deduplicates deliveries, and passes them to the orchestrator.

Webhook payloads are notifications, not the final source of truth. Events can be duplicated, delayed, or delivered out of order. After receiving a relevant notification, the provider should reconcile the current state with GitHub before the orchestrator makes a decision.

## 4. Event-driven CI coordination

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

## 5. Bounded autonomy and merge policy

Every task should be subject to explicit limits, including:

- maximum agent repair attempts;
- maximum wall-clock execution time;
- maximum concurrent tasks and agent processes;
- configurable cooldowns and cancellation behavior;
- optional token or monetary budgets where the agent provider exposes reliable usage data.

Limits must be enforced by the orchestrator rather than left only as instructions to the agent.

Automatic merging is disabled by default. A future merge policy must check the configured CI requirements, repository review/approval rules, branch state, and the user's explicit authorization. Passing CI alone must not silently authorize a merge.

## 6. State and persistence

The first local implementation is expected to use SQLite for durable task, workspace, event-receipt, and execution metadata. State transitions and event receipts should be persisted so a daemon restart does not silently duplicate work or lose the reason a task is waiting.

Repository source files should remain in their local Git workspaces by default. Logs and persisted metadata must avoid storing access tokens, secrets, or unnecessary source content.

## 7. Security boundaries

Security must be designed into the initial implementation:

- prefer a narrowly scoped GitHub App installation over broad personal access tokens where practical;
- validate webhook signatures and apply replay and duplicate-delivery protection;
- keep credentials out of source control, command output, logs, and task prompts;
- use the operating system's secure credential storage where available;
- treat agent output, repository content, issue text, and CI logs as untrusted data;
- make filesystem, process, network, and Git permissions explicit;
- require an explicit policy for destructive actions and merging;
- do not upload repository contents to a cloud service by default.

A worktree is not a sandbox. Before unattended execution of untrusted repository code, the project must define and test an appropriate isolation model.

## 8. Local-first to cloud evolution

The first product is a local CLI and daemon. The orchestration core, provider interfaces, adapter contracts, and persisted task model should avoid assumptions that prevent a future remote control plane.

A future cloud control plane may coordinate repositories, policies, and workers. Local workers should establish authenticated outbound connections so developers do not need to expose their machines directly to inbound traffic. Source code should remain on the local worker unless a developer explicitly chooses a remote execution mode.

Cloud execution and team management are future directions, not part of the initial local release.

## 9. Initial technology direction

| Concern | Direction |
| --- | --- |
| Core language | Go |
| Application shape | Modular monolith |
| Local interface | CLI and daemon |
| Local persistence | SQLite |
| Git operations | Git and worktrees |
| First hosting provider | GitHub |
| Agent integrations | Adapter interface |
| Future coordination | Optional cloud control plane |

See [ADR 0001: Project foundation](../decisions/0001-project-foundation.md) for the initial decisions and their trade-offs.
