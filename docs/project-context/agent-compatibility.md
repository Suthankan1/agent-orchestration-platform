# Agent Instruction Compatibility and File Generation

> **Status:** Design baseline, not implemented. Compatibility was reviewed against the official documentation linked below on 2026-12-01. Agent behavior can change by product surface and version; the registry must be updated when evidence changes.

## 1. Purpose

The platform should help developers who use different AI coding agents maintain one coherent set of project engineering expectations.

It must not assume that every agent reads the same filename or supports the same import, hierarchy, or path-scoping behavior. The context system therefore separates:

- **Canonical project context:** developer-owned project knowledge, independent of any agent vendor.
- **Agent instruction entrypoints:** native files that a specific agent product or client actually discovers.
- **Agent capability profiles:** version- and surface-aware declarations of supported locations and behaviors.
- **Renderers:** deterministic transformations from canonical context into native instruction files.

The goal is not to generate the maximum number of files. It is to generate the smallest correct set for the agents and client surfaces the developer selected.

## 2. Compatibility is surface- and version-specific

An agent brand is not a sufficient compatibility key. GitHub Copilot has different instruction support across VS Code, Copilot CLI, GitHub.com Chat, cloud agent, and code review. Cursor's editor and CLI should also be treated as separate profiles until their behavior is covered by our own fixtures.

The initial profiles are:

- Codex CLI
- Claude Code CLI
- Cursor Agent in the editor
- Cursor CLI Agent (separate profile; verify independently)
- GitHub Copilot for VS Code Chat/Agent
- GitHub Copilot CLI
- GitHub.com Copilot Chat
- GitHub.com Copilot cloud agent
- GitHub.com Copilot code review
- Gemini CLI

The support statements below describe documented behavior, not a guarantee that every user has the required version, setting, plugin, or feature enabled.

## 3. Compatibility matrix

| Product profile | Repository-wide entrypoint | Scoped or hierarchical guidance | Important conditions |
| --- | --- | --- | --- |
| Codex CLI | `AGENTS.md` | Nested `AGENTS.md` files from repository root toward the working directory | Codex CLI discovers instruction files along the directory path. The stable default output is `AGENTS.md`; do not invent a Codex-only filename. |
| Claude Code CLI | `AGENTS.md` or `CLAUDE.md` | Nested instruction files and `.claude/rules/*.md` with optional `paths` frontmatter | Direct `AGENTS.md` support requires Claude Code v2.1.277+. By default, a project `CLAUDE.md` or `CLAUDE.local.md` in the working directory or an ancestor causes Claude to load CLAUDE files instead of AGENTS files. |
| Cursor Agent (editor) | `AGENTS.md` | Nested `AGENTS.md`; `.cursor/rules/*.mdc` | Project Rules use the `.mdc` extension and frontmatter such as `description`, `globs`, and `alwaysApply`. A plain `.md` file in `.cursor/rules` is not a Project Rule. |
| Cursor CLI Agent | `AGENTS.md`; root `CLAUDE.md` is also documented | `.cursor/rules/*.mdc` | Keep this as a separate capability profile and verify against the installed CLI version before relying on editor parity. |
| Copilot in VS Code Chat/Agent | `.github/copilot-instructions.md`; root `AGENTS.md` is supported | `.github/instructions/**/*.instructions.md`; AGENTS hierarchy depends on the workspace/client configuration | Support for agent instructions outside the workspace root can require an explicit VS Code setting. |
| Copilot CLI | `.github/copilot-instructions.md`; `AGENTS.md`, `CLAUDE.md`, and `GEMINI.md` are recognized agent-instruction files | `.github/instructions/**/*.instructions.md` | User-level instructions also exist; they are outside repository generation and must not be changed by this tool. |
| GitHub.com Copilot Chat | `.github/copilot-instructions.md` | No repository path-specific or agent-file support is listed for this surface in the current support matrix | Do not assume `AGENTS.md` alone configures this surface. |
| GitHub.com Copilot cloud agent | `.github/copilot-instructions.md`; `AGENTS.md`, `CLAUDE.md`, or `GEMINI.md` | `.github/instructions/**/*.instructions.md` | Agent-instruction support is explicitly documented for this surface. |
| GitHub.com Copilot code review | `.github/copilot-instructions.md`; `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, or `REVIEW.md` | `.github/instructions/**/*.instructions.md` | Support differs from VS Code code review. Do not assume the same profile across clients. |
| Gemini CLI | `GEMINI.md` by default | Hierarchical `GEMINI.md` files and just-in-time context discovery | Supports `@file.md` imports. The configured `context.fileName` setting can change the recognized filename or filenames. |

### 3.1 Codex CLI

Use root `AGENTS.md` for repository-wide guidance. Add nested `AGENTS.md` files only when a directory or subproject has genuinely different rules. Codex CLI discovers instruction files from the repository path toward the current working directory and combines them in order.

The platform should keep the root file concise and place component-specific rules near the component only when needed. The exact fallback-name behavior should be represented in a tested profile rather than assumed by the renderer.

### 3.2 Claude Code CLI

Claude Code now supports `AGENTS.md` directly in supported versions. For Claude Code v2.1.277 and later, the default project-instruction behavior is:

- If there is an `AGENTS.md` and no applicable `CLAUDE.md` or `CLAUDE.local.md`, Claude can load the AGENTS file.
- If an applicable `CLAUDE.md` or `CLAUDE.local.md` exists, Claude loads CLAUDE files instead of AGENTS files by default.
- A `CLAUDE.md` can import shared instructions with `@AGENTS.md`.
- The Project instructions setting can also be configured to load both file types.

**Generation decision:** do not create `CLAUDE.md` by default for a modern Claude Code profile. Let Claude consume the shared `AGENTS.md`. Generate `.claude/rules/*.md` only when topic- or path-scoped guidance is useful. Offer a `CLAUDE.md` compatibility wrapper only for an older or explicitly configured profile, and make the import behavior visible in the preview.

Claude imports expand into the context; they organize content but do not reduce the amount of imported text. Keep the shared instructions compact.

### 3.3 Cursor Agent

Use `AGENTS.md` for straightforward repository-wide and nested instructions. Use `.cursor/rules/*.mdc` only for additional rules that need Cursor-specific activation, descriptions, or file globs.

The renderer must produce valid MDC frontmatter. It must not write plain Markdown files with a `.md` extension into `.cursor/rules` and claim that they are active Project Rules.

Cursor CLI is a distinct profile. The current documentation describes its own instruction loading behavior; do not silently assume it is identical to every editor release.

### 3.4 GitHub Copilot

Copilot must be modeled by client and feature, not as one undifferentiated adapter.

- Generate `.github/copilot-instructions.md` for supported repository-wide instruction surfaces.
- Generate `.github/instructions/*.instructions.md` only when path-specific guidance is needed and the selected surface supports it.
- Keep `AGENTS.md` as the shared agent-instruction file for surfaces that support it.
- Do not generate `CLAUDE.md` or `GEMINI.md` just for Copilot when the selected surface already supports `AGENTS.md`.
- Treat GitHub.com Copilot Chat, cloud agent, code review, VS Code, and Copilot CLI as separate capability profiles.

The Copilot repository-wide file must be short and self-contained. Do not assume that it can import `AGENTS.md` or canonical Markdown through a vendor-neutral import syntax. It may point agents to relevant repository documents, but essential always-on rules should be present in the file itself.

### 3.5 Gemini CLI

Use `GEMINI.md` as the default native entrypoint. Gemini CLI supports hierarchical context files and `@file.md` imports.

When the default filename is active, the preferred generated wrapper is:

~~~markdown
@AGENTS.md

## Gemini CLI-specific guidance

Follow the shared repository instructions above.
Read the relevant architecture and testing documents before
making changes in those areas.
~~~

Before generating this wrapper, inspect or ask about `context.fileName` when configuration is available. If the developer has customized the context filename list, avoid generating a second copy of the same context or silently modifying their settings.

Gemini imports expand content into the model context. They improve organization, not token efficiency.

## 4. Default generation plan for the five selected agents

For Codex, Claude Code, Cursor, GitHub Copilot, and Gemini CLI, the default plan is deliberately smaller than a full set of vendor-specific files.

| Output path | Default action | Reason |
| --- | --- | --- |
| `AGENTS.md` | Generate one concise root file | Shared baseline for Codex, Cursor, supported Claude Code versions, and Copilot surfaces that recognize agent instructions. |
| `GEMINI.md` | Generate a small `@AGENTS.md` wrapper when Gemini uses its default filename | Uses Gemini's documented import mechanism instead of duplicating shared instructions. |
| `.github/copilot-instructions.md` | Generate a concise, self-contained file | Needed for Copilot surfaces that rely on repository-wide Copilot instructions. |
| `.cursor/rules/*.mdc` | Generate only when scoped or Cursor-specific rules are needed | Avoids duplicating the shared baseline in a second always-on file. |
| `.claude/rules/*.md` | Generate only when Claude-specific or path-scoped rules are needed | Modern Claude Code can use `AGENTS.md` directly; rules add only genuinely scoped guidance. |
| `CLAUDE.md` | Do not generate by default | On modern Claude Code it is unnecessary for shared instructions and can change which instruction files load. An optional compatibility wrapper may import `@AGENTS.md`. |
| Nested `AGENTS.md` / `GEMINI.md` | Generate only for confirmed component boundaries | Avoids needless hierarchy and duplicated context. |

Do not generate a file merely because the selected agent has a possible filename for it. Generate only when it adds a real compatibility or scoping benefit.

## 5. Canonical context and generated outputs

The proposed source layout remains:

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

Canonical Markdown is the human-reviewable source of truth. Generated agent files are compact delivery formats, not independent copies to be edited separately.

Each generated entrypoint should contain:

- a concise project summary;
- essential always-on engineering rules;
- explicit pointers to canonical documents that the agent should read when relevant;
- only the native metadata required by that agent.

Do not assume that a plain Markdown link automatically loads the linked document. Use native imports only when the target agent documents and supports them. Otherwise, put essential instructions in the entrypoint and ask the agent to read the relevant canonical document when doing work in that area.

## 6. Capability registry design

An instruction capability profile is separate from an execution adapter. The same agent may have multiple client profiles.

A registry entry should contain at least:

| Field | Meaning |
| --- | --- |
| `agent_id` | Stable vendor/product identifier, e.g. `github-copilot` |
| `profile_id` | Specific client or surface, e.g. `copilot-vscode-chat` |
| `version_constraint` | Tested product version or version range |
| `entrypoints` | Supported project-level instruction paths |
| `scoped_rules` | Supported nested or path-specific rule paths |
| `formats` | Markdown, MDC, or other accepted format |
| `imports` | Whether imports are supported and the exact syntax |
| `hierarchy` | How ancestor and nested files are discovered |
| `precedence` | Documented combination and override behavior |
| `source_urls` | Official documentation used as evidence |
| `verified_at` | Date of the last compatibility review |
| `status` | `verified`, `conditional`, `unsupported`, or `unknown` |
| `fixtures` | Tests or sample projects validating generated output |

The registry must not claim runtime verification merely because a documentation page mentions a filename. Keep documentation-derived support and locally tested support distinguishable.

A third-party agent should be able to contribute a profile and renderer without changing the orchestration core. Unknown capabilities must remain unknown; the generator must not write speculative files.

## 7. File generation and conflict policy

The context compiler follows this sequence:

1. Resolve the exact agent product and client surface.
2. Detect or ask for the installed version and relevant settings when required.
3. Load only capabilities supported by the selected profile.
4. Select canonical context and registered source documents.
5. Decide the smallest compatible output set.
6. Render deterministic content and native metadata.
7. Validate paths, formats, import targets, and size limits.
8. Show a complete diff and explain any unsupported or degraded scope.
9. Apply only after explicit developer approval.
10. Record managed paths, renderer/profile version, and content hashes.

Ownership rules:

- Never overwrite an existing file that is not recorded as platform-managed.
- If a target exists, show a collision and offer to skip, choose another path, or review a merge proposal.
- If a managed file changed since its recorded hash, report drift and require explicit resolution.
- Never silently remove or rewrite user-authored files.
- Use atomic writes confined to the selected repository; reject path traversal and symlink escapes.
- If the manifest is missing or inconsistent, fail conservatively and do not assume ownership.

## 8. Context size, imports, and duplication

The context compiler should optimize for relevant context, not maximum file count.

- Keep root instruction files concise.
- Keep essential rules inline; move detailed explanations to canonical documentation.
- Use imports only when the agent's native import mechanism is documented.
- Remember that Claude and Gemini imports load imported text into the context; they do not save tokens by themselves.
- Prefer path-scoped rules for content that is relevant only to one component, where the selected agent supports them.
- Detect when multiple enabled profiles would load the same shared content more than once and warn about avoidable duplication.
- Do not automatically create both `AGENTS.md` and a full duplicate `CLAUDE.md` for modern Claude Code.

## 9. Future agent customization formats

The first context renderer focuses on project instructions. Other customization mechanisms are separate capabilities and must not be generated automatically just because an agent supports them.

| Capability | Examples | Planned treatment |
| --- | --- | --- |
| Prompt templates | Copilot `.prompt.md`, other native prompt formats | Future optional renderer |
| Skills | Agent Skills directories and `SKILL.md` | Future portable workflow package |
| Custom agents / subagents | Copilot `.agent.md`, Claude subagents, vendor-specific profiles | Future adapter-specific capability |
| MCP configuration | Agent-specific MCP server configuration | Separate integration setup with explicit approval |
| Hooks | Lifecycle hooks and command execution | Separate security-sensitive feature; never enable silently |
| Ignore/context exclusion | Agent-specific ignore files | Future opt-in capability |

MCP configuration and hooks can expose tools, credentials, or execute commands. They require a separate threat model, validation, and explicit user approval. They are not part of the initial instruction-file generation scope.

## 10. Compatibility validation strategy

Every renderer must have deterministic fixtures for:

- expected paths and filenames;
- required extensions and frontmatter;
- import syntax and target existence;
- nested/scoped rule behavior;
- unsupported capability rejection;
- existing-file collisions;
- manual-edit drift;
- idempotent regeneration;
- path traversal and symlink escape attempts;
- maximum output size.

A golden-file test proves that our renderer emits the expected text; it does not prove that an agent loads the file. For each supported profile, maintain a separate compatibility check using the actual product/version where feasible. Record whether evidence is documentation-only, fixture-tested, or runtime-verified.

Recheck official documentation before each renderer release because these formats and client support matrices change independently.

## 11. Official documentation references

The following sources were reviewed on 2026-12-01:

- OpenAI Codex CLI instruction discovery: [Codex Prompting Guide — Using AGENTS.md](https://developers.openai.com/cookbook/examples/gpt-5/codex_prompting_guide)
- Claude Code instructions, AGENTS.md compatibility, imports, and scoped rules: [How Claude remembers your project](https://code.claude.com/docs/en/memory)
- Cursor project rules and AGENTS.md: [Cursor Rules](https://cursor.com/docs/rules)
- Cursor CLI instruction behavior: [Using Agent in CLI](https://cursor.com/docs/cli/using)
- GitHub Copilot client support matrix: [Support for different types of custom instructions](https://docs.github.com/en/copilot/reference/custom-instructions-support)
- GitHub Copilot CLI instruction files: [Adding custom instructions for GitHub Copilot CLI](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-custom-instructions)
- Gemini CLI context hierarchy and imports: [Provide context with GEMINI.md files](https://geminicli.com/docs/cli/gemini-md/)

## 12. Initial acceptance criteria

The first usable compatibility slice is complete only when:

- the selected agent and client surface are explicit;
- the registry reports capability status and evidence;
- the renderer emits only documented, enabled formats;
- the default five-agent plan avoids unnecessary duplicate files;
- Claude Code's AGENTS.md/CLAUDE.md precedence is handled correctly;
- Copilot client differences are represented rather than flattened;
- Gemini imports and Cursor MDC frontmatter are generated correctly;
- existing developer-owned files are preserved;
- dry-run output is complete and applying changes requires approval;
- tests cover output fixtures, idempotency, collisions, drift, and unsafe paths;
- runtime compatibility is not claimed without a real agent verification.
