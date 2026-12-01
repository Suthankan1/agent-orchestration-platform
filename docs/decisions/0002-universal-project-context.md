# ADR 0002: Universal project context and agent-specific instruction generation

- **Status:** Accepted
- **Date:** 2026-12-01

## Context

Developers may use multiple AI coding agents in the same repository. Each agent can have different instruction file names, discovery rules, hierarchy, reference mechanisms, and version-specific behavior.

Duplicating project guidance manually across vendor-specific files creates drift. Depending on a single generic instruction file does not provide reliable compatibility across agents.

The platform needs a vendor-neutral source of project knowledge and a safe way to render that knowledge into the formats supported by each enabled agent.

## Decisions

### 1. Maintain canonical project context

The initial convention is developer-owned Markdown under `docs/agent-context/`, while existing project documentation may be registered as sources. This convention is optional and should not force duplicate documentation.

### 2. Separate context sources from agent-specific outputs

Canonical project knowledge and registered documentation are sources. Agent-native files are generated outputs. The renderer must not make a vendor-specific format the canonical source of truth.

### 3. Use capability-driven renderers

Each agent integration declares its supported instruction paths, formats, discovery behavior, references, scoping, and version constraints. The platform generates only formats that have been declared and validated for that agent.

There is no assumption that every agent reads `AGENTS.md` or can import shared Markdown.

### 4. Preserve developer ownership

Existing user-authored instruction files are never silently overwritten. Generated files are tracked in a manifest with content hashes. Collisions and manual edits require an explicit developer decision.

### 5. Make discovery read-only and bounded

Initial repository discovery inspects known files and manifests without executing repository code or reading secret-bearing files. Discovered facts include provenance and do not silently override developer-authored context.

### 6. Keep optional AI analysis separate

The initial context compiler is deterministic and template-based. AI-assisted summaries may be added later only as an opt-in, reviewable proposal workflow.

### 7. Keep context guidance separate from enforcement

Markdown instructions are advisory context, not authorization. The orchestration core and policy engine enforce permissions, retry limits, process boundaries, and merge rules independently.

### 8. Keep context local by default

The local-first product does not require uploading source code or context to a hosted service. Any future provider-based analysis must disclose data handling and require explicit opt-in.

## Consequences

- The platform needs a canonical context model and a source-provenance model.
- Agent instruction rendering is a distinct capability from agent task execution.
- The context compiler and file manager need deterministic tests, preview support, collision handling, and drift detection.
- Agent compatibility claims must be verified against actual supported versions.
- The first context milestone can be implemented locally before cloud services or agent execution orchestration exist.

## Revisit when

Revisit this decision if real integrations show that the proposed canonical model cannot represent important agent-specific instruction semantics, or if maintaining the context format creates unnecessary duplication for common repository layouts.
