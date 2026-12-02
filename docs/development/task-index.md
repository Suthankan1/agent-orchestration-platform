# Development task index

The following GitHub issues track the remaining roadmap. Each issue specifies scope, acceptance criteria, validation, dependencies and a PR definition of done. Existing CLI bootstrap and version command are already on main; they are not reopened as pending work. Milestone IDs are roadmap identifiers, not GitHub milestone objects. Future tasks are planning items, not release promises.

Follow the dependencies described in each issue; numeric order is not a strict execution schedule (for example, safe workspace/isolation work precedes real unattended agent execution). Start with M1.4A, then M1.4B and M1.4C. PR governance and CI can proceed independently of configuration where appropriate.

## M1 — CLI foundation and PR governance

- [#1 — [M1.0] Establish issue-driven contribution and pull request quality gates](https://github.com/Suthankan1/agent-orchestration-platform/issues/1)
- [#2 — [M1.4A] Define typed configuration and safe defaults](https://github.com/Suthankan1/agent-orchestration-platform/issues/2)
- [#3 — [M1.4B] Load repository configuration and resolve its location](https://github.com/Suthankan1/agent-orchestration-platform/issues/3)
- [#4 — [M1.4C] Validate configuration and expose read-only CLI inspection](https://github.com/Suthankan1/agent-orchestration-platform/issues/4)
- [#5 — [M1.5] Add reproducible Go CI and regression checks](https://github.com/Suthankan1/agent-orchestration-platform/issues/5)
- [#6 — [M1.6] Establish versioned CLI build and release packaging](https://github.com/Suthankan1/agent-orchestration-platform/issues/6)

## M2 — Universal project context

- [#7 — [M2.1] Define canonical context and source provenance](https://github.com/Suthankan1/agent-orchestration-platform/issues/7)
- [#8 — [M2.2] Implement bounded static repository discovery](https://github.com/Suthankan1/agent-orchestration-platform/issues/8)
- [#9 — [M2.3] Detect and preserve existing instruction files](https://github.com/Suthankan1/agent-orchestration-platform/issues/9)
- [#10 — [M2.4] Define version- and surface-aware agent capability registry](https://github.com/Suthankan1/agent-orchestration-platform/issues/10)
- [#11 — [M2.5] Render shared AGENTS.md for Codex and compatible profiles](https://github.com/Suthankan1/agent-orchestration-platform/issues/11)
- [#12 — [M2.6] Render Claude Code and Gemini CLI native instruction entrypoints](https://github.com/Suthankan1/agent-orchestration-platform/issues/12)
- [#13 — [M2.7] Render Cursor and Copilot native scoped instruction files](https://github.com/Suthankan1/agent-orchestration-platform/issues/13)
- [#14 — [M2.8] Build preview, explicit apply and managed-file ownership](https://github.com/Suthankan1/agent-orchestration-platform/issues/14)
- [#15 — [M2.9] Add standalone context CLI, drift detection and compatibility verification](https://github.com/Suthankan1/agent-orchestration-platform/issues/15)

## M3 — Local orchestration

- [#16 — [M3.1] Model task and execution lifecycle transitions](https://github.com/Suthankan1/agent-orchestration-platform/issues/16)
- [#17 — [M3.2] Persist local orchestration state in SQLite](https://github.com/Suthankan1/agent-orchestration-platform/issues/17)
- [#18 — [M3.3] Expose task submission and status inspection](https://github.com/Suthankan1/agent-orchestration-platform/issues/18)
- [#19 — [M3.4] Implement local daemon lifecycle and restart reconciliation](https://github.com/Suthankan1/agent-orchestration-platform/issues/19)

## M4 — Agent execution adapters

- [#20 — [M4.1] Specify vendor-neutral agent execution contract and fake adapter](https://github.com/Suthankan1/agent-orchestration-platform/issues/20)
- [#21 — [M4.2] Build safe bounded agent subprocess runner](https://github.com/Suthankan1/agent-orchestration-platform/issues/21)
- [#22 — [M4.3] Integrate first real coding agent (Codex CLI candidate)](https://github.com/Suthankan1/agent-orchestration-platform/issues/22)
- [#23 — [M4.4] Prove portability with a second coding-agent adapter](https://github.com/Suthankan1/agent-orchestration-platform/issues/23)

## M5 — Git workspace isolation

- [#24 — [M5.1] Discover and validate Git repositories and workspace identity](https://github.com/Suthankan1/agent-orchestration-platform/issues/24)
- [#25 — [M5.2] Create and recover task-specific Git worktrees](https://github.com/Suthankan1/agent-orchestration-platform/issues/25)
- [#26 — [M5.3] Define and validate safe execution isolation boundaries](https://github.com/Suthankan1/agent-orchestration-platform/issues/26)

## M6 — GitHub integration

- [#27 — [M6.1] Define least-privilege GitHub authentication and API client](https://github.com/Suthankan1/agent-orchestration-platform/issues/27)
- [#28 — [M6.2] Implement repository and pull request discovery](https://github.com/Suthankan1/agent-orchestration-platform/issues/28)
- [#29 — [M6.3] Implement explicit branch publication and pull request creation](https://github.com/Suthankan1/agent-orchestration-platform/issues/29)
- [#30 — [M6.4] Implement authoritative required-check and review-state retrieval](https://github.com/Suthankan1/agent-orchestration-platform/issues/30)
- [#31 — [M6.5] Document and implement local CI event-delivery mode](https://github.com/Suthankan1/agent-orchestration-platform/issues/31)

## M7 — Event-driven CI lifecycle

- [#32 — [M7.1] Authenticate and normalize GitHub webhook events](https://github.com/Suthankan1/agent-orchestration-platform/issues/32)
- [#33 — [M7.2] Persist event receipts and reconcile duplicate/out-of-order delivery](https://github.com/Suthankan1/agent-orchestration-platform/issues/33)
- [#34 — [M7.3] Aggregate required CI results for the exact PR head](https://github.com/Suthankan1/agent-orchestration-platform/issues/34)
- [#35 — [M7.4] Dispatch bounded CI repair attempts with minimal context](https://github.com/Suthankan1/agent-orchestration-platform/issues/35)
- [#36 — [M7.5] Add end-to-end CI lifecycle observability and budget enforcement](https://github.com/Suthankan1/agent-orchestration-platform/issues/36)

## M8 — Review and merge policies

- [#37 — [M8.1] Model review, approval and merge eligibility policies](https://github.com/Suthankan1/agent-orchestration-platform/issues/37)
- [#38 — [M8.2] Implement authorized merge execution and race-safe verification](https://github.com/Suthankan1/agent-orchestration-platform/issues/38)
- [#39 — [M8.3] Expose auditable task history and human approval workflow](https://github.com/Suthankan1/agent-orchestration-platform/issues/39)

## M9 — Multi-repository and cloud

- [#40 — [M9.1] Support multiple local repositories with isolated scheduling](https://github.com/Suthankan1/agent-orchestration-platform/issues/40)
- [#41 — [M9.2] Design authenticated outbound local worker and optional cloud control plane](https://github.com/Suthankan1/agent-orchestration-platform/issues/41)
- [#42 — [M9.3] Prototype centralized repository and worker coordination (future)](https://github.com/Suthankan1/agent-orchestration-platform/issues/42)

