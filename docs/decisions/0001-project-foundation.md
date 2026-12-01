# ADR 0001: Project foundation

- **Status:** Accepted
- **Date:** 2026-12-01

## Context

The project aims to coordinate multiple AI coding agents and automate repository, pull request, and CI workflows. It must begin as an installable local developer tool while preserving a practical path to future multi-repository and cloud coordination.

The core should not depend on one agent vendor. It must also avoid keeping agents active merely to poll for external CI state. GitHub events and API reconciliation should drive the pull-request lifecycle.

## Decisions

### 1. Use Go for the orchestration core

Go is the primary language for the CLI, local daemon, orchestration runtime, event handling, and initial provider/agent adapters.

Reasons:

- straightforward distribution as platform-specific binaries;
- strong standard-library support for HTTP, concurrency, and process management;
- a single implementation language for the initial runtime;
- a good fit for a long-running local daemon and future worker processes.

Python may be introduced later for a clearly justified auxiliary task or optional integration. Rust is not part of the initial implementation plan.

### 2. Start local-first

The first release runs on a developer-controlled machine. Repository workspaces and agent execution remain local by default. A hosted backend is not a prerequisite.

The architecture should use explicit boundaries between orchestration, persistence, GitHub access, agent adapters, and workspace execution so a future cloud control plane can coordinate local workers without moving source code by default.

### 3. Start as a modular monolith

The initial implementation will be one Go codebase with clear internal package boundaries. Separate microservices are not justified before there is a demonstrated deployment or scaling need.

### 4. Use SQLite for initial local state

SQLite is the initial persistence choice for task state, event receipts, and execution metadata. The schema and repository boundary should avoid leaking SQLite-specific details into the orchestration domain.

### 5. Make agent integrations replaceable

Agent-specific behavior belongs behind adapters. The core should use normalized capabilities, task requests, lifecycle events, and outcomes. The first adapter contract should remain small until it has been validated against real agents.

### 6. Prefer event-driven CI coordination

GitHub webhook notifications are the preferred trigger for CI state changes. The orchestrator must validate and deduplicate events and reconcile the authoritative check state through the GitHub API before taking action.

A local daemon cannot normally receive inbound GitHub webhooks directly behind NAT. The product must support a clearly documented tunnel or optional relay model, with bounded polling as a fallback rather than assuming localhost is publicly reachable.

### 7. Bound autonomous actions and require explicit merge policy

Agent retries and execution must have configurable limits. Automatic merging is off by default and requires explicit authorization and policy checks.

## Consequences

- Go is the default language for the initial runtime.
- The first implementation can be developed and tested without cloud infrastructure.
- Adapter and provider contracts must be kept independent of vendor-specific types.
- Event processing requires durable deduplication and recovery behavior.
- Local webhook delivery is a product and deployment concern, not just an HTTP handler.
- The project must distinguish documented design from implemented behavior in its README and roadmap.

## Revisit when

Revisit these decisions if real agent integrations reveal incompatible execution models, SQLite becomes insufficient for a supported deployment, or cloud coordination introduces requirements that cannot be met by the current worker boundary.
