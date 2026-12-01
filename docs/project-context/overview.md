# Universal Project Context and Agent Compatibility

> **Status:** Planned architecture. This document defines the intended context model and safety properties; no discovery, generation, or synchronization functionality is implemented yet.

## 1. Problem

Developers increasingly use multiple AI coding agents across the same repository. Those agents can discover instructions through different file names, directory conventions, import mechanisms, and precedence rules.

Maintaining separate, manually duplicated project guidance for every agent creates drift. Maintaining only one generic file is also insufficient because not every agent discovers or interprets the same formats.

The platform should let a developer maintain project knowledge once and produce compatible instruction entrypoints for the agents they actually use.

## 2. Goals

- Maintain a canonical, human-reviewable source of project context.
- Reuse existing repository documentation rather than creating unnecessary duplicates.
- Discover useful repository facts through bounded, read-only inspection.
- Describe agent instruction capabilities explicitly per product, client surface, and supported version.
- Render only the formats needed by enabled agent profiles.
- Preview all generated changes and require approval before applying them.
- Preserve developer-authored files and detect changes to generated files.
- Keep repository content local by default.
- Keep guidance separate from security authorization and execution policy.

## 3. Non-goals

The first context-system implementation will not:

- require an LLM to inspect or understand a repository;
- execute project scripts, builds, tests, or arbitrary shell commands during discovery;
- overwrite existing agent instructions without explicit review and approval;
- claim universal support for one instruction filename;
- silently change architecture or coding decisions based on inferred repository facts;
- upload source code or project context to a hosted service;
- treat generated Markdown as a security boundary;
- automatically configure MCP servers, hooks, or other executable integrations.

## 4. Context source model

The context manager should distinguish four source classes.

### 4.1 Canonical project context

Developer-owned, reviewable Markdown that expresses stable project knowledge and expectations. The proposed convention is:

~~~text
docs/
  agent-context/
    project.md
    architecture.md
    coding-standards.md
    testing.md
    security.md
    workflow.md
~~~

This is an optional convention, not a mandatory set of files. A small repository may need only a project overview and testing instructions. A developer may register existing documentation instead of duplicating it.

### 4.2 Existing repository documentation

Existing README files, architecture documents, contribution guides, and other selected documents can be registered as context sources. The platform should record their paths and ownership. It should not rewrite them merely because they are used as context.

### 4.3 Discovered repository facts

A deterministic discovery pass may inspect known manifests, configuration files, directory names, and repository metadata to identify languages, frameworks, build tools, test locations, and likely commands.

Each fact should retain provenance, such as the file and location from which it was derived, plus a freshness marker. Inferred facts should be labelled as inferred and should not silently override developer-authored context.

Discovery must be read-only and bounded. It must not execute scripts, source shell profiles, load environment files, or read private keys and secret stores. Build/test commands belong to a later, separately authorized execution workflow.

### 4.4 Existing agent instruction files

The platform should detect known instruction files and preserve them. It may report their locations and offer to register them as context sources, but it must not automatically normalize, rewrite, or replace them.

Existing instructions may conflict with canonical context. The platform should surface the conflict for human resolution instead of silently choosing one.

## 5. Canonical model and configuration

The canonical context model should represent:

- project identity and purpose;
- languages, frameworks, and repository layout;
- architecture boundaries and important decisions;
- coding conventions and dependency rules;
- build, test, and validation expectations;
- security and privacy requirements;
- contribution and delivery workflow;
- source provenance, ownership, and freshness.

Platform configuration is separate from project knowledge. The proposed `.orchestrator/config.yaml` should select enabled agent profiles, registered context sources, generation preferences, and safety settings. It should not become an opaque copy of all documentation.

The context model must support scoped guidance where an agent profile supports it, such as repository-wide instructions and directory-specific rules. When a target profile does not support scoped rules, the renderer must choose a safe supported alternative and explain any loss of specificity.

## 6. Agent capability registry

Instruction support is separate from task-execution support. A profile should identify the product, client surface, and tested version range.

A descriptor may declare:

- stable agent/product identifier and client profile identifier;
- tested version range and relevant settings;
- project-level instruction entrypoints;
- directory-scoped instruction locations;
- accepted formats and frontmatter requirements;
- instruction discovery and precedence behavior;
- support for imports, references, or hierarchical context;
- official evidence URLs, last verification date, and compatibility fixtures.

Capabilities must be version-aware and evidence-based. The platform must not infer that an agent supports a file merely because another agent supports the same file. When support is unknown, report it as unknown and avoid writing that format automatically.

The registry should allow third parties to add an agent profile and renderer without changes to the orchestration core.

For the current Codex, Claude Code, Cursor, GitHub Copilot, and Gemini CLI compatibility matrix and default output policy, see [Agent instruction compatibility and file generation](agent-compatibility.md).

## 7. Context compilation and rendering

The context compiler should:

1. resolve the exact enabled agent profile and its verified capabilities;
2. select canonical context and registered sources relevant to that profile;
3. apply explicit scope and precedence rules;
4. respect supported context-size budgets;
5. render the selected content into the profile's native instruction format;
6. validate output paths, format, frontmatter, and imports;
7. produce a preview diff before any write.

A renderer may generate a short entrypoint that references canonical documents only if the target profile supports that reference mechanism. Otherwise it must inline essential instructions or create the appropriate native files. The renderer should avoid duplicating large documentation unnecessarily.

The first implementation should be deterministic and template-based. Optional AI-assisted summarization can be evaluated later, must be disabled by default, and must produce reviewable proposals rather than silently changing canonical context.

## 8. Generated-file ownership and safe updates

The proposed `.orchestrator/generated-context.json` manifest records platform-managed output paths, their profile/renderer identity, the profile version or capability revision, and the content hash last written by the platform.

Safe update rules:

1. Never overwrite an existing file that is not recorded as platform-managed.
2. If a target path already exists, report a collision and show a diff or offer a separate path.
3. If a managed file's current content hash differs from the recorded hash, report manual edits or drift and require an explicit resolution.
4. Write files atomically and only within the selected repository.
5. Reject path traversal and symlink escapes.
6. During cleanup, remove only files known to be platform-managed, unchanged since the last generation, and explicitly selected for removal.
7. Never silently delete or rewrite developer-authored canonical context.

The manifest is bookkeeping, not proof that a file is safe or trusted. A missing or damaged manifest must lead to conservative behavior, not broad overwrite.

## 9. Context refresh and drift

Context can become stale when manifests, source layout, tests, architecture documents, or build configuration change.

The platform may compare current discovery facts and source hashes with the last reviewed context state. It should present a drift report and proposed updates. It must not silently rewrite developer-owned canonical context based only on repository inference.

A developer may choose to regenerate agent-specific outputs after reviewing canonical changes. Only enabled and verified renderers should produce files.

## 10. Security and privacy

- Treat all repository content and instruction files as untrusted input.
- Clearly label provenance and distinguish facts from instructions.
- Do not allow repository-provided Markdown to override platform policy or grant permissions.
- Enforce permissions, retry limits, process restrictions, and merge rules in the orchestrator, not in Markdown.
- Exclude secret-bearing files and values from discovery.
- Keep discovery read-only and do not execute repository code.
- Keep context local by default and do not require telemetry or source upload.
- If optional AI-assisted analysis is introduced, disclose exactly what content is sent to which provider and require opt-in.

A generated instruction file can guide an agent, but it cannot guarantee that the agent obeys the instruction. All security-sensitive actions must be checked by trusted platform code.

## 11. Initial implementation sequence

1. Define the canonical context types and source provenance model.
2. Add config parsing for context source registration and selected agent profiles.
3. Implement bounded static discovery for a small set of repository manifests.
4. Define the surface- and version-aware agent instruction capability descriptor.
5. Implement a deterministic renderer for the first verified agent profile.
6. Add preview/diff and explicit apply.
7. Add generated-file manifest, collision protection, and drift detection.
8. Add further renderers only after compatibility fixtures and product-version checks verify their behavior.

## 12. Acceptance criteria for the first usable slice

- A repository can be inspected without executing its code.
- Discovered facts identify their source and are not presented as confirmed developer decisions.
- A developer can review the proposed canonical context.
- The renderer emits only a format declared by an enabled, evidence-backed profile.
- A dry run shows exact file additions and changes without modifying the repository.
- Applying output never overwrites an unmanaged file.
- A subsequent run is idempotent when inputs are unchanged.
- Manual edits to managed outputs are detected before an update.
- Tests cover path traversal, symlink escapes, collisions, and drift.
- Compatibility evidence distinguishes documentation support from actual runtime verification.
