# Contributing

Thank you for considering a contribution to Agent Orchestration Platform.

The project is in its pre-alpha foundation stage. The architecture is still being validated, so focused discussion before large implementation changes is especially valuable.

## Before you start

1. Check the README and [roadmap](docs/roadmap.md) to understand the current project status.
2. Search existing issues and pull requests before proposing duplicate work.
3. For a substantial feature or architectural change, open an issue first so the scope and design can be discussed.
4. For small documentation fixes, typo corrections, or clearly scoped bug fixes, a pull request is welcome.

Please do not assume a planned feature is already implemented.

## Development workflow

When implementation begins, use this workflow:

1. Fork the repository and create a focused branch from `main`.
2. Make one logically independent change per pull request.
3. Add or update tests for behavior changes.
4. Update documentation when user-visible behavior, configuration, or architecture changes.
5. Run the relevant checks locally.
6. Open a pull request with the supplied template and explain the motivation, implementation, and validation.

Suggested branch prefixes:

- `feat/` — new functionality
- `fix/` — bug fixes
- `docs/` — documentation
- `test/` — tests
- `chore/` — maintenance and tooling

## Issue-driven development and required PR format

All human and AI-assisted changes must start from a tracked issue. Use the [task index](docs/development/task-index.md) to find planned work and satisfy its dependencies. For an unplanned fix, create an issue first. Fork or branch from the current `main`; use a focused Conventional Commit and open a PR instead of pushing implementation directly to `main`.

Use the complete [PR template](.github/PULL_REQUEST_TEMPLATE.md), including when creating a PR via the CLI or API. Put `Closes #N` in the Issue section only if the linked task is fully resolved; otherwise use `Refs #N`. Explain acceptance evidence, exact checks run, not-run checks, and security/compatibility impact. Never fabricate test results, approve your own work as a substitute for independent review, or bypass required checks. Keep the issue open for incomplete work.

The PR metadata workflow checks structure and issue-reference syntax, not whether a referenced issue exists, whether claims are true, or whether all task criteria are satisfied. Maintainers must review those separately. The workflow uses base-branch instructions and event metadata only, with no PR-code checkout, secrets, or write permissions. After it is merged, enable a repository ruleset or branch protection for `main` requiring PRs and the **PR template and issue linkage** status check, plus Go CI checks when available. Select the check only after a real successful workflow run. Enable required approvals according to contributor availability; review exceptions explicitly. Repository settings must be verified separately; this documentation does not enable protection.

## Commit messages

Use concise, imperative Conventional Commit-style messages:

- `feat: add local task initialization`
- `fix: reject duplicate webhook deliveries`
- `docs: clarify local webhook delivery options`
- `test: cover completed check aggregation`
- `chore: update development tooling`

Keep commits focused. Avoid mixing unrelated refactoring, formatting, and behavior changes.

## Go conventions

The orchestration core is planned to use Go. Once Go modules and source code are present:

- Format Go files with `gofmt`.
- Add focused tests for new behavior and regression tests for bug fixes.
- Run `go test ./...` and `go vet ./...` before submitting Go changes.
- Keep dependencies small and justify new runtime dependencies.
- Prefer standard-library functionality unless an additional dependency provides clear value.

If a check cannot be run, state that clearly in the pull request rather than implying it passed.

## Pull request expectations

A good pull request should:

- solve one clearly described problem;
- explain the user or engineering impact;
- include tests or explain why tests are not applicable;
- include documentation updates where needed;
- identify security, privacy, and compatibility implications;
- avoid unrelated generated files, secrets, credentials, and local environment data.

Maintainers may request changes, narrow the scope, or defer a proposal until its architectural dependencies are ready.

## Security-sensitive changes

Changes involving credentials, webhook validation, process execution, filesystem access, Git operations, agent permissions, or automatic merging require particular care.

Do not include real tokens, private repository data, personal information, or exploitable vulnerability details in public issues or pull requests. Follow [SECURITY.md](SECURITY.md) for private vulnerability reporting.

## Code of conduct

Participation in this project is governed by the [Code of Conduct](CODE_OF_CONDUCT.md).

## License of contributions

By intentionally submitting a contribution for inclusion in this repository, you agree that it is provided under the repository's Apache License 2.0, subject to that license's terms. If you are not the copyright holder, ensure you have permission to submit the contribution.
