# ADR 0003: Surface-aware agent instruction compatibility and generation

- **Status:** Accepted
- **Date:** 2026-12-01

## Context

The project context system must support Codex, Claude Code, Cursor, GitHub Copilot, and Gemini CLI. These products do not share one instruction filename or one uniform discovery model. Support can also differ between clients of the same product and between product versions.

Generating every possible vendor-specific file would create duplication, consume unnecessary context, and risk changing how an agent loads instructions. Generating only one shared file would fail to configure some clients, especially GitHub Copilot surfaces that require their own repository-wide instruction file.

## Decisions

### 1. Model compatibility by product, client surface, and version

A registry profile is identified by the agent product and the specific client or feature surface. For example, Copilot VS Code Chat, Copilot CLI, GitHub.com Copilot Chat, Copilot cloud agent, and Copilot code review are separate profiles.

Every capability must carry evidence, a last-verified date, and a status such as `verified`, `conditional`, `unsupported`, or `unknown`. Documentation-derived support is not the same as runtime verification.

### 2. Use AGENTS.md as the shared baseline where supported

The platform generates a concise root `AGENTS.md` as the shared project instruction baseline for the selected profiles that support it. It may add nested `AGENTS.md` files only for real component-specific boundaries.

The platform does not generate a singular `AGENT.md` as a substitute.

### 3. Generate native wrappers only where they add compatibility

- **Claude Code:** for supported versions (v2.1.277+), use `AGENTS.md` by default when no applicable project `CLAUDE.md` exists. Do not generate `CLAUDE.md` by default. An optional compatibility wrapper may import `@AGENTS.md` for older or explicitly configured sessions. Use `.claude/rules/*.md` only for additional scoped guidance.
- **Cursor:** use `AGENTS.md` for shared instructions. Generate `.cursor/rules/*.mdc` only for Cursor-specific or path-scoped guidance, with valid native frontmatter.
- **GitHub Copilot:** generate a concise, self-contained `.github/copilot-instructions.md` for surfaces that support repository-wide Copilot instructions. Generate `.github/instructions/**/*.instructions.md` only when scoped guidance is needed and the selected client supports it. Keep Copilot clients as separate profiles.
- **Gemini CLI:** generate a small `GEMINI.md` entrypoint importing `@AGENTS.md` when the default context filename is in use. Respect a developer's customized `context.fileName` setting.
- **Codex CLI:** use `AGENTS.md` and its documented directory hierarchy.

### 4. Keep canonical context separate from generated files

Developer-owned canonical context remains under the optional `docs/agent-context/` convention or in registered existing documents. Generated entrypoints are outputs and must not become independent sources of truth.

### 5. Minimize context duplication

The generator emits the smallest correct set of files for selected profiles. It must not create full duplicate instruction files just because an agent has a possible filename. Imports are used only where supported and must not be described as token-saving when imported text is loaded into the context.

### 6. Preserve user ownership and require approval

Existing files are never silently overwritten. Unmanaged-file collisions, manual edits to managed files, and removals require an explicit user decision. Generation must provide a dry-run diff before applying changes.

### 7. Keep advanced customization formats out of the first renderer

Prompt templates, skills, custom agents, MCP configuration, hooks, and ignore/context-exclusion files are separate future capabilities. MCP configuration and hooks require their own security review and explicit approval; they are not part of the initial instruction renderer.

### 8. Validate compatibility with fixtures and real clients

Golden-file tests validate our output format but do not prove that an agent loads it. The project must distinguish documentation evidence, fixture validation, and runtime verification. Profiles must be re-reviewed as upstream products evolve.

## Consequences

- The capability registry is keyed by agent surface and version, not only by vendor.
- The default five-agent output set is `AGENTS.md`, `GEMINI.md`, and `.github/copilot-instructions.md`, with Cursor and Claude scoped-rule files generated only when needed.
- Modern Claude Code does not require a generated `CLAUDE.md` merely to consume shared project instructions.
- Copilot compatibility requires client-specific support data.
- Renderers need native-format fixtures, version metadata, and safe file ownership tracking.
- Advanced agent customization formats can be added without expanding the initial context compiler's security scope.

## Revisit when

Revisit this decision when official agent documentation changes, runtime compatibility tests reveal a different discovery model, or a newly supported agent requires a capability that cannot be represented by the current registry.
